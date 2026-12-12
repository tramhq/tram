"""Shared setup for the synthetic Rails replays."""
import contextlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import threading

HERE = Path(__file__).resolve().parent
# ruby:3.4-bookworm
RUBY = "ruby@sha256:8b4e620562223c4b0e97fc2b6c2ba4251c9f932c8c19c9f1c64056970188bd0c"


def equal(actual, expected, label):
    if actual != expected:
        raise SystemExit(f"{label} got {actual!r}, expected {expected!r}")


def docker():
    return ["docker", "run", "--rm", "--user", f"{os.getuid()}:{os.getgid()}",
            "-w", "/library", "-e", "HOME=/tmp", "-e", "BUNDLE_APP_CONFIG=/tmp", "-e", "BUNDLE_FROZEN=true",
            "-e", "BUNDLE_PATH=/library/gems"]


def prepare(fixture, *sources):
    if not os.getuid():
        raise SystemExit("Run as a non-root user with local Docker access")
    if not os.environ.get("DOCKER_HOST", "unix://").startswith("unix://"):
        raise SystemExit("Use a local Docker socket")
    endpoint = subprocess.check_output(["docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}"], text=True)
    if not endpoint.startswith("unix://"):
        raise SystemExit("Use a local Docker socket")
    fixture.mkdir()
    for name in ("Gemfile", "Gemfile.lock", *sources):
        copy = shutil.copytree if (HERE/name).is_dir() else shutil.copy
        copy(HERE/name, fixture/name)
    (fixture/"db").mkdir()
    (fixture/"gems").mkdir()
    print("Installing the locked bundle in a temporary directory...", flush=True)
    subprocess.run([*docker(), "-v", f"{fixture}:/library:ro", "-v", f"{fixture}/gems:/library/gems", RUBY,
                    "bundle", "install", "--jobs=3", "--quiet"], check=True)


@contextlib.contextmanager
def library(fixture, pg, script):
    args = [*docker(), *(pg.rails_args if pg else []), "--network=none", "--pull=never", "-i",
            "-v", f"{fixture}:/library:ro", "-v", f"{fixture}/db:/library/db",
            RUBY, "bundle", "exec", "ruby", script]
    with subprocess.Popen(args, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True) as process:
        lock = threading.Lock()

        def call(action, data=None):
            with lock:
                print(json.dumps([action, data]), file=process.stdin, flush=True)
                return json.loads(process.stdout.readline())

        try:
            yield call
        finally:
            process.stdin.close()
            equal(process.wait(timeout=10), 0, "Rails shutdown")


def snapshot(database, pg):
    if pg:
        return pg.snapshot()
    with contextlib.closing(sqlite3.connect(database.as_uri()+"?mode=ro", uri=True)) as db:
        db.row_factory = sqlite3.Row
        schema = [tuple(row) for row in db.execute("SELECT * FROM sqlite_schema ORDER BY name")]
        tables = {name: [dict(row) for row in db.execute(f'SELECT * FROM "{name}" ORDER BY rowid')]
                  for kind, name, *_ in schema if kind == "table"}
        return {"schema": schema, **tables}
