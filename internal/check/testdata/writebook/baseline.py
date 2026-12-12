"""Run the pinned Writebook app on synthetic SQLite data in disposable containers."""

import hashlib
import io
import json
import os
import select
import shutil
import subprocess
import sys
import tarfile
import tempfile
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
from pathlib import Path

HERE = Path(__file__).resolve().parent
# Official ruby:3.4-bookworm with Ruby 3.4.13, Bundler 2.6.9.
RUBY = "ruby@sha256:8b4e620562223c4b0e97fc2b6c2ba4251c9f932c8c19c9f1c64056970188bd0c"
WRITEBOOK = "45422f2d243e364d9ec69baae28eafca5f330164"
RAILS = "439aad5ac9b0af1c24ef0aa0ff05b0d07c9da9a7"
USERAGENT = "433ca320a42db1266c4b89df74d0abdb9a880c5e"


def download(url, digest):
    with urllib.request.urlopen(url, timeout=45) as response:
        data = response.read(32 * 1024 * 1024)
    if hashlib.sha256(data).hexdigest() != digest:
        raise ValueError(f"Unexpected SHA-256 for {url}")
    return data


def unpack(url, digest, folder, target):
    # Isolate each extraction. Only move the expected top-level tree into place.
    data = download(url, digest)
    with tempfile.TemporaryDirectory(dir=target.parent) as tmp:
        with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as archive:
            archive.extractall(tmp, filter="data")
        (Path(tmp) / folder).rename(target)


def prepare(root):
    app = root / "app"
    github = "https://codeload.github.com"
    unpack(f"{github}/basecamp/writebook/tar.gz/{WRITEBOOK}",
           "f1088ebbd2d9af680af9a5d75c20c3176d5a05c9a9caf6e200aeb4caa9acb565",
           f"writebook-{WRITEBOOK}", app)
    shutil.copyfile(HERE / "harness.rb", root / "harness.rb")

    # Supply Bundler's local Git cache at the exact revisions in Gemfile.lock.
    cache = app / "vendor/cache"
    cache.mkdir(parents=True)
    for repo, revision, digest in [
        ("rails/rails", RAILS, "0e23ca3289fe70697c4b7d3f84510124ba9b71b63ce920e3b838368fbb4915d8"),
        ("basecamp/useragent", USERAGENT, "b86a30e46ac77e224f3a61ada6b44c9268c886b2e1a66d3ebcf45ace97648cf4"),
    ]:
        name = repo.split("/")[-1]
        target = cache / f"{name}-{revision[:12]}"
        unpack(f"{github}/{repo}/tar.gz/{revision}", digest, f"{name}-{revision}", target)
        (target / ".bundlecache").touch()

    # The upstream initializer requires libvips. This binary exports its C API.
    unpack("https://registry.npmjs.org/@img/sharp-libvips-linux-x64/-/sharp-libvips-linux-x64-1.2.4.tgz",
           "43c132f5a31dc0d38aff8376fdce66b4761118a451e41dfa36f9829d9607c07c",
           "package", root / "vips")
    (root / "vips/lib/libvips.so.42").symlink_to("libvips-cpp.so.8.17.3")

    def fetch_gem(line):
        digest, filename = line.split()
        data = download(f"https://rubygems.org/gems/{filename}", digest)
        (cache / filename).write_bytes(data)

    with ThreadPoolExecutor(max_workers=6) as pool:
        list(pool.map(fetch_gem, (HERE / "gems.sha256").read_text().splitlines()))


@contextmanager
def start(directory):
    """Yield a text-mode JSON lines process and the ready SQLite database path."""
    if os.getuid() == 0:
        raise RuntimeError("Run the comparison as a nonroot user")
    with tempfile.TemporaryDirectory(dir=directory) as tmp:
        root = Path(tmp).resolve() / "lab"
        root.mkdir()
        prepare(root)
        # No host credentials. Docker may pull the pinned image. Both the
        # frozen bundle install and Rails itself run without networking.
        docker = ["docker", "--config", str(root.parent / "docker"), "run", "--rm",
                  "--platform", "linux/amd64", "--network", "none", "--read-only",
                  "--user", f"{os.getuid()}:{os.getgid()}", "--cap-drop", "ALL",
                  "--security-opt", "no-new-privileges", "--cpus", "2",
                  "--pids-limit", "192", "--memory", "2g",
                  "--tmpfs", "/tmp:rw,exec,mode=1777", "-v", f"{root}:/lab", "-w", "/lab/app",
                  "-e", "HOME=/tmp", "-e", "LD_LIBRARY_PATH=/lab/vips/lib",
                  "-e", "BUNDLE_PATH=/lab/gems", "-e", "BUNDLE_APP_CONFIG=/tmp/bundle",
                  "-e", "BUNDLE_FROZEN=true", "-e", "BUNDLE_WITHOUT=development:test",
                  "-e", "RAILS_ENV=test"]
        subprocess.run([*docker, RUBY, "timeout", "-k", "5", "600", "bundle", "install", "--local", "--jobs=2"],
                       check=True, timeout=900, stdout=sys.stderr)
        command = [*docker, "-i", RUBY, "timeout", "-k", "5", "300", "bundle", "exec", "ruby", "/lab/harness.rb"]
        with subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                              encoding="utf-8", bufsize=1) as process:
            try:
                process.stdin.write('{"op":"info"}\n')
                if not select.select([process.stdout], [], [], 60)[0]:
                    raise TimeoutError("Writebook took over one minute to boot")
                ready = process.stdout.readline()
                if not ready or "paths" not in json.loads(ready):
                    raise RuntimeError("Writebook failed to boot")
                yield process, root / "app/storage/db/test.sqlite3"
            finally:
                process.stdin.close()
                try:
                    process.wait(timeout=10)
                except subprocess.TimeoutExpired:
                    process.terminate()
                    try:
                        process.wait(timeout=5)
                    except subprocess.TimeoutExpired:
                        process.kill()
