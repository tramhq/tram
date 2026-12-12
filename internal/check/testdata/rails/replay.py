"""Check an isolated chapter handoff. Run from the repository root on Linux."""
import argparse
import contextlib
import http.client
import http.server
import json
import os
from pathlib import Path
import shutil
import signal
import socket
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time

sys.dont_write_bytecode = True
import postgres

HERE = Path(__file__).resolve().parent
# ruby:3.4-bookworm
RUBY = "ruby@sha256:8b4e620562223c4b0e97fc2b6c2ba4251c9f932c8c19c9f1c64056970188bd0c"
FERRY = "/books/coast/chapters/ferry"
EDIT = 'Rails revised this <em>literally</em> & kept "quotes".'
MISSING = {"status": 404, "body": "Not found"}


def equal(actual, expected, label):
    if actual != expected:
        raise SystemExit(f"{label} got {actual!r}, expected {expected!r}")


def prepare():
    if not os.getuid():
        raise SystemExit("Run as a non-root user with local Docker access")
    fixture.mkdir()
    for name in ("Gemfile", "Gemfile.lock", "library.rb"):
        shutil.copy(HERE/name, fixture)
    shutil.copytree(HERE/"migrate", fixture/"migrate")
    (fixture/"db").mkdir()
    (fixture/"gems").mkdir()
    print("Installing the locked bundle in a temporary directory...", flush=True)
    subprocess.run([*docker, "-v", f"{fixture}:/library:ro", "-v", f"{fixture}/gems:/library/gems", RUBY,
                    "bundle", "install", "--jobs=3", "--quiet"], check=True)


@contextlib.contextmanager
def library():
    args = [*docker, "--network=none", "--pull=never", "-i",
            "-v", f"{fixture}:/library:ro", "-v", f"{fixture}/db:/library/db",
            RUBY, "bundle", "exec", "ruby", "library.rb"]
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


def build():
    os.environ.pop("TRAM_TEST_POSTGRES_URL", None)
    os.environ.pop("DATABASE_URL", None)
    os.environ.update(GOWORK="off", GOBIN=str(work))
    subprocess.run(["go", "install", "./cmd/tram"], check=True)
    subprocess.run([work/"tram", "new", "reader"], cwd=work, check=True)
    shutil.rmtree(src/"cmd/migrate")
    for name in ("pages.go", "pages_test.go"):
        (src/"app/controllers"/name).unlink()
    shutil.rmtree(src/"app/views/pages")
    shutil.copytree(HERE/"reader", src, dirs_exist_ok=True)
    for args in (["tool", "tram", "generate"], ["mod", "tidy"], ["tool", "tram", "test"],
                 ["build", "-o", work/"server", "."]):
        subprocess.run(["go", *args], cwd=src, check=True)


def negative_control():
    command = ["go", "test", "-count=1", "-v", "-run", "^TestChapterLinks$", "."]
    baseline = subprocess.run(command, cwd=src, text=True, stdout=subprocess.PIPE)
    if baseline.returncode or "--- PASS: TestChapterLinks (" not in baseline.stdout:
        raise SystemExit("Expected TestChapterLinks to pass before removing the publication check")
    path = src/"app/models/chapter.go"
    path.write_text(path.read_text().replace(" AND c.published = TRUE", ""))
    test = subprocess.run(command, cwd=src,
                          stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    lines = test.stdout.splitlines()
    disclosed = any(request.endswith("GET /books/coast/chapters/storm")
                    and failure.endswith("want HTTP 404, got 200")
                    for request, failure in zip(lines, lines[1:]))
    if (test.returncode != 1 or "--- FAIL: TestChapterLinks (" not in test.stdout
            or not disclosed):
        raise SystemExit("Expected storm to return 200 instead of 404 after removing the publication check")
    print("Removing publication check exposed storm. TestChapterLinks caught the 200.")


def get(port, path):
    client = http.client.HTTPConnection("127.0.0.1", port, timeout=3)
    try:
        client.request("GET", path)
        response = client.getresponse()
        return (response.status, response.getheader("Content-Type", ""),
                response.read().decode(), response.getheader("X-Library-App"))
    finally:
        client.close()


class Gateway(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path in self.server.moved:
            try:
                status, kind, body, app = get(port, self.path)
            except ConnectionRefusedError:
                self.send_error(502, "Reader refused connection")
                return
        else:
            status, kind, body, app = rails("get", self.path)
        self.send_response(status)
        self.send_header("Content-Type", kind)
        self.send_header("X-Library-App", app)
        self.end_headers()
        self.wfile.write(body.encode())

    def log_message(self, *args):
        pass


@contextlib.contextmanager
def gateway():
    with http.server.HTTPServer(("127.0.0.1", 0), Gateway) as server:
        server.moved = set()
        thread = threading.Thread(target=server.serve_forever)
        thread.start()
        try:
            yield server
        finally:
            server.shutdown()
            thread.join()


@contextlib.contextmanager
def serve():
    env = dict(os.environ, ADDR=f"127.0.0.1:{port}", **reader_env)
    process = subprocess.Popen([work/"server"], env=env, cwd=src)
    try:
        for _ in range(100):
            equal(process.poll(), None, "reader exited")
            try:
                get(port, FERRY)
                break
            except ConnectionRefusedError:
                time.sleep(.05)
        else:
            raise SystemExit("reader startup timed out")
        yield
        equal(process.poll(), None, "reader exited")
    finally:
        process.send_signal(signal.SIGINT)
        try:
            equal(process.wait(timeout=10), 0, "reader shutdown")
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()
            raise
    try:
        get(port, FERRY)
    except ConnectionRefusedError:
        return
    raise SystemExit("listener still accepts GET after shutdown")


def snapshot():
    if pg:
        return pg.snapshot()
    with contextlib.closing(sqlite3.connect(database.as_uri()+"?mode=ro", uri=True)) as db:
        db.row_factory = sqlite3.Row
        schema = [tuple(row) for row in db.execute("SELECT * FROM sqlite_schema ORDER BY name")]
        tables = {name: [dict(row) for row in db.execute(f'SELECT * FROM "{name}" ORDER BY rowid')]
                  for kind, name, *_ in schema if kind == "table"}
        return {"schema": schema, **tables}


def check_db(action):
    actual = snapshot()
    if action in ("edit", "withdraw", "publish"):
        ferry = planned["chapters"][0]
        equal(ferry["slug"], "ferry", "fixture order")
        ferry["updated_at"] = actual["chapters"][0]["updated_at"]
        if action == "edit":
            ferry["body"] = EDIT
        else:
            ferry["published"] = int(action == "publish")
    equal(sorted(actual), sorted(planned), "database objects")
    for key in planned:
        equal(actual[key], planned[key], action+" "+key)


def pages(action):
    expected = json.loads((HERE/"before.json").read_text())
    if action == "withdraw":
        expected[FERRY] = MISSING
    elif action != "initial":
        expected[FERRY]["text"] = EDIT
    return {path + suffix: page for path, page in expected.items()
            for suffix in ("", ".html", "/", ".html/")}


def visit(path, expected, owner):
    status, kind, body, app = get(front.server_port, path)
    if status == 502:
        raise SystemExit(f"{path} reader unavailable (502)")
    old, actual = rails("compare", {"path": path, "response": [status, kind, body]})
    equal(old, expected, "Rails "+path)
    equal(actual, old, "gateway "+path)
    equal(app, owner, "backend "+path)
    return actual


def check(action, owner):
    if action in ("edit", "withdraw", "publish"):
        rails(action)
        check_db(action)
    chapters = pages(action)
    equal(len(chapters), 24, "chapter links")
    for path, page in chapters.items():
        chapter = visit(path, page, owner)
        if chapter["status"] == 200:
            title = chapter["link"]
            visit(chapter["href"], {"status": 200, "type": "text/html", "title": title,
                                    "heading": title, "text": None, "link": None, "href": None}, "Rails")
    check_db("read")
    print(owner, action, "24 links, Rails books and database OK", flush=True)


def stale_rule(live):
    # An incomplete rollback can still return exactly the right chapter.
    path = FERRY + ".html/"
    expected = (f"backend {path} got 'Tram', expected 'Rails'" if live
                else f"{path} reader unavailable (502)")
    original = front.moved
    front.moved = original | {path}
    try:
        visit(path, pages("fallback")[path], "Rails")
    except SystemExit as error:
        equal(str(error), expected, "stale rule failure")
        print("Caught stale rule:", error, flush=True)
    else:
        raise SystemExit("missed stale rule for "+path)
    finally:
        front.moved = original


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--postgres", action="store_true", help="start a disposable local PostgreSQL container")
args = parser.parse_args()
if not os.environ.get("DOCKER_HOST", "unix://").startswith("unix://"):
    raise SystemExit("Use a local Docker socket")
endpoint = subprocess.check_output(["docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}"], text=True)
if not endpoint.startswith("unix://"):
    raise SystemExit("Use a local Docker socket")
if args.postgres:
    for name in list(os.environ):
        if name.startswith("PG"):
            del os.environ[name]

with tempfile.TemporaryDirectory(dir="/tmp") as temp, contextlib.ExitStack() as stack:
    work = Path(temp)
    fixture = work/"fixture"
    src = work/"reader"
    database = fixture/"db/library.sqlite3"
    docker = ["docker", "run", "--rm", "--user", f"{os.getuid()}:{os.getgid()}",
              "-w", "/library", "-e", "HOME=/tmp", "-e", "BUNDLE_APP_CONFIG=/tmp", "-e", "BUNDLE_FROZEN=true",
              "-e", "BUNDLE_PATH=/library/gems"]
    prepare()
    build()
    pg = stack.enter_context(postgres.start(work)) if args.postgres else None
    reader_env = pg.reader_env if pg else dict(LIBRARY_DB=str(database))
    if pg:
        docker.extend(pg.rails_args)
    with library() as rails, gateway() as front:
        rails("reset")
        if pg:
            pg.grant(src)
        planned = snapshot()
        print(f"Bookmarks at http://127.0.0.1:{front.server_port}", flush=True)
        check("initial", "Rails")
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        with serve():
            front.moved = set(pages("initial"))
            for action in ("initial", "edit", "withdraw", "publish"):
                check(action, "Tram")
            front.moved = set()
            stale_rule(live=True)
            check("rollback", "Rails")
        stale_rule(live=False)
        for action in ("fallback", "withdraw", "publish"):
            check(action, "Rails")
    negative_control()
