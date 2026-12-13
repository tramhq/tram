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
import subprocess
import sys
import tempfile
import threading
import time

sys.dont_write_bytecode = True
import postgres
from fixture import equal, library, prepare, snapshot

HERE = Path(__file__).resolve().parent
FERRY = "/books/coast/chapters/ferry"
EDIT = 'Rails revised this <em>literally</em> & kept "quotes".'
CLUB = {"heading": "Club timetable", "text": "Private sailing at noon"}
MEMBER = {"Cookie": "library=member"}
WRITES = ("edit", "withdraw", "publish", "restrict", "reopen")
SUFFIXES = ("", ".html", "/", ".html/")
BOOKMARKS = tuple(FERRY + suffix for suffix in SUFFIXES)
MISSING = {"status": 404, "type": "text/plain", "body": "Not found"}


def build():
    os.environ.pop("TRAM_TEST_POSTGRES_URL", None)
    os.environ.pop("DATABASE_URL", None)
    os.environ.update(GOWORK="off", GOBIN=str(work))
    subprocess.run(["go", "install", "./cmd/tram"], check=True)
    subprocess.run([work/"tram", "new", "--reader", "reader"], cwd=work, check=True)
    if (src/"cmd/migrate").exists():
        raise SystemExit("tram new --reader generated cmd/migrate")
    for name in ("pages.go", "pages_test.go"):
        (src/"app/controllers"/name).unlink()
    shutil.rmtree(src/"app/views/pages")
    shutil.copytree(HERE/"reader", src, dirs_exist_ok=True)
    for args in (["tool", "tram", "generate"], ["mod", "tidy"], ["tool", "tram", "test"],
                 ["build", "-o", work/"updated", "."]):
        subprocess.run(["go", *args], cwd=src, check=True)

    # Reconstruct the handoff before the first change in Tram, then the
    # original reader before the publisher added membership.
    chapter_test()
    path = src/"app/models/chapter.go"
    current = path.read_text()
    lookup = "\tif err == nil {\n\t\terr = c.findNext(ctx, bookID, chapter)\n\t}\n"
    equal(current.count(lookup), 1, "next chapter lookup")
    handoff = current.replace(lookup, "")
    path.write_text(handoff)
    subprocess.run(["go", "build", "-o", work/"server", "."], cwd=src, check=True)
    for predicate, slug in ((" AND c.published = TRUE", "storm"), (" AND c.members_only = FALSE", "ferry")):
        equal(handoff.count(predicate), 1, "reader predicate "+predicate)
        path.write_text(handoff.replace(predicate, ""))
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


def check_db(action):
    actual = snapshot(database, pg)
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
    check_private(path, body, expected)
    return actual


def check_private(path, body, expected, restricted=False):
    # Parsed fields alone would miss private text elsewhere in a public page.
    forbidden = ["PRIVATE draft", "Unreleased weather notes"]
    if expected.get("heading") != CLUB["heading"]:
        forbidden.extend(CLUB.values())
    if restricted:
        forbidden.extend([FERRY, "/books/coast/chapters/storm"])
    samples = [body]
    if expected["type"] == "text/html":
        samples.extend([unescape(body), PageText(body).text()])
    if any(marker in sample for marker in forbidden for sample in samples):
        raise SystemExit(f"Private content in response for {path}")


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


class ChapterPage(PageText):
    def __init__(self, body):
        self.fields = []
        self.links = []
        self.open = {}
        super().__init__(body)
        equal(self.open, {}, "unclosed elements")

    def handle_starttag(self, tag, attrs):
        if tag in ("title", "h1", "p", "a"):
            if tag in self.open:
                raise SystemExit("nested "+tag)
            self.open[tag] = (len(self.parts), dict(attrs))

    def handle_endtag(self, tag):
        if tag in self.open:
            start, attrs = self.open.pop(tag)
            text = "".join(self.parts[start:])
            if tag == "a":
                self.links.append((attrs.get("rel"), text, attrs.get("href")))
            else:
                self.fields.append((tag, text))


HILLS_FERRY = "/books/hills/chapters/ferry"
SUMMIT = "/books/hills/chapters/summit"
BAY = "/books/coast/chapters/bay"


def document(path, page):
    status, kind, body, app, cache = get(visitor_port, path)
    equal((status, kind, app, cache),
          (page["status"], page["type"]+"; charset=utf-8", "Tram", "no-store"), path)
    check_private(path, body, page, restricted=True)
    if status == 404:
        equal(body, "Not found", path)
        return
    return ChapterPage(body)


def standalone(path, page, following=False):
    html = document(path, page)
    if html is None:
        return
    equal(html.fields, [("title", page["title"]), ("h1", page["heading"]), ("p", page["text"])], path)
    links = [(None, page["link"], page["href"])]
    if following:
        if html.links == links:
            raise SystemExit("missing next chapter on "+path)
        links.append(("next", "Next chapter: Summit", SUMMIT))
    equal(html.links, links, "anchors "+path)
    _, title, href = html.links[0]
    book = document(href, {"status": 200, "type": "text/html"})
    equal(book.fields, [("title", title), ("h1", title)], href)
    equal(book.links, [], "anchors "+href)
    if following:
        return html.links[1][2]


def retired():
    chapters = pages("restricted")
    # The only later chapters in this book are restricted or unpublished.
    for suffix in SUFFIXES:
        chapters[BAY + suffix] = {"status": 200, "type": "text/html", "title": "Bay | Coast & Sound",
                                  "heading": "Bay", "text": "Low tide",
                                  "link": "Coast & Sound", "href": "/books/coast"}
    with serve("server"):
        for path, page in chapters.items():
            standalone(path, page)
        try:
            standalone(HILLS_FERRY, chapters[HILLS_FERRY], following=True)
        except SystemExit as error:
            equal(str(error), "missing next chapter on "+HILLS_FERRY, "earlier reader")
        else:
            raise SystemExit("expected the earlier reader to lack the next chapter")
    check_db("handoff")
    print(f"Rails and gateway stopped. Tram kept 24 bookmarks, Bay and book links at http://127.0.0.1:{visitor_port}"
          " but lacked the next link.", flush=True)

    with serve("updated"):
        ferry_links = {HILLS_FERRY + suffix for suffix in SUFFIXES}
        for path, page in chapters.items():
            following = path in ferry_links
            href = standalone(path, page, following)
            if following:
                standalone(href, chapters[SUMMIT])
    check_db("next chapter")
    print("Tram kept 24 bookmarks, linked Valley Ferry to Summit and ended at Summit and Bay.", flush=True)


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
if args.postgres:
    for name in list(os.environ):
        if name.startswith("PG"):
            del os.environ[name]

with tempfile.TemporaryDirectory() as temp, contextlib.ExitStack() as stack:
    work = Path(temp)
    fixture = work/"fixture"
    src = work/"reader"
    database = fixture/"db/library.sqlite3"
    prepare(fixture, "library.rb", "migrate")
    build()
    pg = stack.enter_context(postgres.start(work)) if args.postgres else None
    reader_env = pg.reader_env if pg else dict(LIBRARY_DB=str(database))
    with library(fixture, pg, "library.rb") as rails, gateway() as front:
        rails("reset")
        if pg:
            pg.grant(src)
        planned = snapshot(database, pg)
        visitor_port = front.server_port
        print(f"Bookmarks at http://127.0.0.1:{visitor_port}", flush=True)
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
    equal(front.socket.fileno(), -1, "gateway closed")
    # Reuse the visitor address for both standalone binaries.
    port = visitor_port
    del front, rails
    retired()
