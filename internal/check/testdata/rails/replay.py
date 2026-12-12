"""Check an isolated chapter handoff. Run from the repository root on Linux."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import contextlib
from html import unescape
from html.parser import HTMLParser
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
CLUB = {"heading": "Club timetable", "text": "Private sailing at noon"}
MEMBER = {"Cookie": "library=member"}
WRITES = ("edit", "withdraw", "publish", "restrict", "reopen")
SUFFIXES = ("", ".html", "/", ".html/")
BOOKMARKS = tuple(FERRY + suffix for suffix in SUFFIXES)
MISSING = {"status": 404, "type": "text/plain", "body": "Not found"}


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

    # Reconstruct the earlier query only in the disposable app. Build both
    # binaries before Rails starts and prove each missing predicate matters.
    chapter_test()
    path = src/"app/models/chapter.go"
    current = path.read_text()
    for predicate, slug in ((" AND c.published = TRUE", "storm"), (" AND c.members_only = FALSE", "ferry")):
        equal(current.count(predicate), 1, "reader predicate "+predicate)
        path.write_text(current.replace(predicate, ""))
        chapter_test(slug)
        if slug == "ferry":
            subprocess.run(["go", "build", "-o", work/"previous", "."], cwd=src, check=True)
        path.write_text(current)


def chapter_test(slug=None):
    command = ["go", "test", "-count=1", "-v", "-run", "^TestChapterLinks$", "."]
    test = subprocess.run(command, cwd=src,
                          stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    if not slug:
        if test.returncode or "--- PASS: TestChapterLinks (" not in test.stdout:
            raise SystemExit("Expected TestChapterLinks to pass before changing the query: "+test.stdout)
        return
    lines = test.stdout.splitlines()
    disclosed = any(request.endswith("GET /books/coast/chapters/"+slug)
                    and failure.endswith("want HTTP 404, got 200")
                    for request, failure in zip(lines, lines[1:]))
    if (test.returncode != 1 or "--- FAIL: TestChapterLinks (" not in test.stdout
            or not disclosed):
        raise SystemExit(f"Expected isolated test to catch {slug} disclosure: "+test.stdout)
    print(f"TestChapterLinks caught {slug} returning 200 instead of 404.", flush=True)


def get(port, path, headers=None, timeout=3):
    client = http.client.HTTPConnection("127.0.0.1", port, timeout=timeout)
    try:
        client.request("GET", path, headers=headers or {})
        response = client.getresponse()
        return (response.status, response.getheader("Content-Type", ""),
                response.read().decode(), response.getheader("X-Library-App"), response.getheader("Cache-Control"))
    finally:
        client.close()


def rack_request(path, headers):
    return {"path": path, "headers": {"HTTP_"+k.upper(): v for k, v in headers.items()}}


class Gateway(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        identity = {k: self.headers[k] for k in ("Cookie", "Authorization") if k in self.headers}
        if self.path in self.server.moved and not identity:
            pause = self.server.pause
            if pause:
                selected, resume = pause
                selected.set()
                if not resume.wait(30):
                    self.send_error(504)
                    return
            try:
                status, kind, body, app, cache = get(port, self.path)
            except ConnectionRefusedError:
                self.send_error(502, "Reader refused connection")
                return
        else:
            status, kind, body, app, cache = rails("get", rack_request(self.path, identity))
        self.send_response(status)
        self.send_header("Content-Type", kind)
        self.send_header("X-Library-App", app)
        self.send_header("Cache-Control", cache)
        self.end_headers()
        self.wfile.write(body.encode())

    def log_message(self, *args):
        pass


@contextlib.contextmanager
def gateway():
    with http.server.ThreadingHTTPServer(("127.0.0.1", 0), Gateway) as server:
        server.moved = set()
        server.pause = None
        thread = threading.Thread(target=server.serve_forever)
        thread.start()
        try:
            yield server
        finally:
            server.shutdown()
            thread.join()


@contextlib.contextmanager
def serve(binary):
    env = dict(os.environ, ADDR=f"127.0.0.1:{port}", **reader_env)
    process = subprocess.Popen([work/binary], env=env, cwd=src)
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
    if action in WRITES:
        ferry = planned["chapters"][0]
        equal(ferry["slug"], "ferry", "fixture order")
        ferry["updated_at"] = actual["chapters"][0]["updated_at"]
        if action in ("restrict", "reopen"):
            public = pages("publish")[FERRY]
            chapter = CLUB if action == "restrict" else public
            ferry.update(members_only=action == "restrict", title=chapter["heading"], body=chapter["text"])
        elif action == "edit":
            ferry["body"] = EDIT
        else:
            ferry["published"] = int(action == "publish")
    equal(sorted(actual), sorted(planned), "database objects")
    for key in planned:
        equal(actual[key], planned[key], action+" "+key)


def upgrade():
    equal(front.moved, set(), "return all routes before changing the publisher")
    rails("upgrade")
    # Account for the additive migration without accepting a new snapshot
    # as the baseline. Rows, other tables, grants and sequences must survive.
    planned["schema_migrations"].append({"version": "20240101000000"})
    for chapter in planned["chapters"]:
        chapter["members_only"] = False
    schema = planned["schema"]
    if pg:
        end = schema.index("\n);", schema.index("CREATE TABLE public.chapters ("))
        planned["schema"] = schema[:end] + ",\n    members_only boolean DEFAULT false NOT NULL" + schema[end:]
        pg.check_permissions(src)
    else:
        for i, (*fields, sql) in enumerate(schema):
            if fields[:2] == ["table", "chapters"]:
                end = sql.index(", CONSTRAINT")
                schema[i] = (*fields, sql[:end] + ', "members_only" boolean DEFAULT FALSE NOT NULL' + sql[end:])
    check_db("upgrade")


def pages(action):
    expected = json.loads((HERE/"before.json").read_text())
    if action in ("withdraw", "restrict", "restricted"):
        expected[FERRY] = MISSING
    elif action == "member":
        expected[FERRY].update(CLUB, title=CLUB["heading"]+" | Coast & Sound")
    elif action != "initial":
        expected[FERRY]["text"] = EDIT
    return {path + suffix: page for path, page in expected.items()
            for suffix in SUFFIXES}


class PageText(HTMLParser):
    def __init__(self, body):
        super().__init__(convert_charrefs=True)
        self.parts = []
        self.feed(body)
        self.close()

    def handle_data(self, data):
        self.parts.append(data)

    def text(self):
        return " ".join("".join(self.parts).split())


def visit(path, expected, owner, headers=None, direct=False, obsolete=False):
    response = get(port if direct else front.server_port, path, headers)
    return verify(response, path, expected, owner, headers, obsolete)


def verify(response, path, expected, owner, headers=None, obsolete=False):
    status, kind, body, app, cache = response
    if status == 502:
        raise SystemExit(f"{path} reader unavailable (502)")
    equal(app, owner, "backend "+path)
    equal(cache, "no-store", "cache policy "+path)
    request = rack_request(path, headers or {})
    old, actual = rails("compare", dict(request, response=[status, kind, body]))
    equal(old, expected, "Rails "+path)
    if obsolete:
        equal(actual, pages("member")[path], "obsolete reader disclosure "+path)
        return actual
    equal(actual, old, "response "+path)
    # Parsed fields alone would miss private text elsewhere in a public page.
    forbidden = ["PRIVATE draft", "Unreleased weather notes"]
    if expected.get("heading") != CLUB["heading"]:
        forbidden.extend(CLUB.values())
    samples = [body]
    if actual["type"] == "text/html":
        samples.extend([unescape(body), PageText(body).text()])
    if any(marker in sample for marker in forbidden for sample in samples):
        raise SystemExit(f"Private content in response for {path}")
    return actual


def check(action, owner, direct=False):
    if action in WRITES:
        rails(action)
        check_db(action)
    chapters = pages(action)
    equal(len(chapters), 24, "chapter links")
    for path, page in chapters.items():
        chapter = visit(path, page, owner, direct=direct)
        if not direct and path in BOOKMARKS:
            member = pages("member")[path] if action in ("restrict", "restricted") else page
            visit(path, member, "Rails", MEMBER)
            visit(path, page, "Rails", {"Cookie": "library=invalid"})
            visit(path, page, "Rails", {"Authorization": "Example"})
        if chapter["status"] == 200:
            title = chapter["link"]
            visit(chapter["href"], {"status": 200, "type": "text/html", "title": title,
                                    "heading": title, "text": None, "link": None, "href": None}, "Rails")
    if not direct and action in ("restrict", "restricted"):
        print(f"Four bookmarks: {owner} guest 404, Rails member 200, invalid cookie and Authorization 404.", flush=True)
    check_db("read")
    print("Direct" if direct else "Gateway", owner, action, "24 links, Rails books and database OK", flush=True)


def overlap(drain):
    path = FERRY + ".html/"
    public = pages("publish")[path]
    # Pause the gateway after it picks Tram but before it connects.
    selected, resume = threading.Event(), threading.Event()
    with ThreadPoolExecutor(max_workers=1) as pool, contextlib.ExitStack() as reader:
        reader.enter_context(serve("previous"))
        front.moved = {path}
        front.pause = selected, resume
        held = pool.submit(get, front.server_port, path, timeout=45)
        try:
            equal(selected.wait(5), True, "gateway selected earlier reader")
            front.moved = set()
            if not drain:
                reader.close()
            visit(path, public, "Rails")
            visit(path, public, "Rails", MEMBER)
            equal(held.done(), False, "guest still waiting")
        finally:
            front.pause = None
            resume.set()
        answer = held.result()
        if drain:
            verify(answer, path, public, "Tram")
        else:
            status, _, _, app, _ = answer
            equal((status, app), (502, None), "stopped reader")
    visit(path, public, "Rails")
    visit(path, public, "Rails", MEMBER)
    check_db("read")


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
        with serve("previous"):
            front.moved = set(pages("initial"))
            for action in ("initial", "edit", "withdraw", "publish"):
                check(action, "Tram")
            front.moved = set()
            stale_rule(live=True)
            check("rollback", "Rails")
        stale_rule(live=False)
        for action in ("fallback", "withdraw", "publish"):
            check(action, "Rails")
        overlap(drain=False)
        overlap(drain=True)
        print("Assigned guest got 502 on immediate stop and Tram 200 when drained. New visits reached Rails.", flush=True)
        upgrade()
        check("restrict", "Rails")
        with serve("previous"):
            # Only direct probes see this deliberately obsolete reader.
            for path in BOOKMARKS:
                visit(path, MISSING, "Tram", direct=True, obsolete=True)
            print("Obsolete reader exposed the restricted chapter on all four aliases.", flush=True)
            check("restricted", "Rails")
        with serve("server"):
            check("restricted", "Tram", direct=True)
            front.moved = set(pages("restricted"))
            for action in ("restricted", "reopen", "restrict"):
                check(action, "Tram")
            front.moved = set()
            check("restricted", "Rails")
        check("restricted", "Rails")
