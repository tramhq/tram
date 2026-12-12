"""Build a fresh Tram reader, then compare it against disposable Writebook data."""

import os
from pathlib import Path
import platform
import shutil
import signal
import subprocess
import sys
import tarfile
import tempfile

sys.dont_write_bytecode = True
import baseline
import switch

HERE = Path(__file__).resolve().parent
CHECKOUT = HERE.parents[3]


def prerequisites():
    if sys.platform != "linux" or platform.machine() != "x86_64":
        raise SystemExit("The pinned Writebook dependencies require Linux x86-64")
    if os.getuid() == 0:
        raise SystemExit("Run as a nonroot user with local Docker access")
    if sys.version_info < (3, 9) or not hasattr(tarfile, "data_filter"):
        raise SystemExit("Use Python 3.9+ with tarfile.data_filter, included in Python 3.12+")
    for name in ("go", "docker"):
        if not shutil.which(name):
            raise SystemExit(f"Install {name} and put it on PATH")

    # Inspect local configuration before making any daemon request. Pin the
    # socket so baseline's empty Docker config uses exactly the same daemon.
    def docker(*args):
        return subprocess.check_output(["docker", *args], text=True, timeout=20).strip()

    host = os.getenv("DOCKER_HOST")
    if host and not host.startswith("unix:///"):
        raise SystemExit("DOCKER_HOST must point to a local Unix socket")
    endpoint = docker("context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
    if not endpoint.startswith("unix:///"):
        raise SystemExit("Select a Docker context with a local Unix socket")
    os.environ.pop("DOCKER_CONTEXT", None)
    os.environ["DOCKER_HOST"] = endpoint
    if docker("version", "--format", "{{.Server.Os}}/{{.Server.Arch}}") != "linux/amd64":
        raise SystemExit("Use a local Docker engine running Linux amd64 containers")


def build(work):
    env = {k: os.environ[k] for k in ("PATH", "HOME", "TMPDIR", "GOCACHE", "GOMODCACHE",
                                     "GOPATH", "XDG_CACHE_HOME") if k in os.environ}
    env.update(GOWORK="off", CGO_ENABLED="0")

    def run(cwd, *args):
        print("+", *args, flush=True)
        with subprocess.Popen(args, cwd=cwd, env=env, start_new_session=True) as proc:
            try:
                if proc.wait(timeout=300):
                    raise subprocess.CalledProcessError(proc.returncode, args)
            except (subprocess.TimeoutExpired, KeyboardInterrupt):
                os.killpg(proc.pid, signal.SIGKILL)
                raise

    cli, app, binary = work / "tram", work / "reader", work / "server"
    run(CHECKOUT, "go", "build", "-o", cli, "./cmd/tram")
    run(work, cli, "new", "--reader", "reader")
    if (app / "cmd/migrate").exists():
        raise SystemExit("tram new --reader generated cmd/migrate")
    shutil.rmtree(app / "app/views/pages")
    for name in ("pages.go", "pages_test.go"):
        (app / "app/controllers" / name).unlink()
    shutil.copytree(HERE / "reader", app, dirs_exist_ok=True)
    run(app, "go", "tool", "tram", "generate")
    run(app, "go", "mod", "tidy")
    run(app, "go", "tool", "tram", "test")
    run(app, "go", "build", "-o", binary, ".")
    return binary


def main():
    for name in ("DATABASE_URL", "TRAM_TEST_POSTGRES_URL", "LIBRARY_DB"):
        os.environ.pop(name, None)
    prerequisites()
    with tempfile.TemporaryDirectory(prefix="tram-writebook-") as tmp:
        work = Path(tmp).resolve()
        binary = build(work)
        print("Preparing disposable Writebook", baseline.WRITEBOOK, flush=True)
        with baseline.start(work) as (rails, db_path):
            switch.check(rails, db_path, binary)


if __name__ == "__main__":
    main()
