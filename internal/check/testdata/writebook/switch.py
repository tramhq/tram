"""Compare anonymous fixture GETs at one loopback address. For the disposable lab only."""

from contextlib import ExitStack
import hashlib
from http.client import HTTPConnection
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
import os
import re
import select
import socket
import sqlite3
import subprocess
from threading import Thread
import time
from typing import NamedTuple, Optional


HOST = "book.test"
TAG = re.compile(r'W/"[0-9a-f]{32}"')
IDENTITY = [("accept-encoding", "identity")]
HEADERS = ("cache-control", "etag", "vary", "expires", "last-modified", "location")
HIDDEN = ("private", "cross_book", "missing", "trashed")
RAILS, TRAM, FALLBACK = "Rails", "Tram", "Tram 404 then Rails"


class Response(NamedTuple):
    status: int
    content_type: Optional[str]
    body: bytes
    headers: dict


DEFERRED = "Tram 501 then Rails"
USE_PUBLISHER = Response(501, "text/plain; charset=utf-8", b"Use publisher", {"cache-control": "no-store"})


def require(ok, message):
    if not ok:
        raise AssertionError(message)


def line(process, name):
    # One reply per request. Bound the wait even for a partial line.
    deadline = time.monotonic() + 60
    data = bytearray()
    while not data.endswith(b"\n"):
        timeout = max(0, deadline - time.monotonic())
        require(select.select([process.stdout], [], [], timeout)[0], name + " timed out")
        chunk = os.read(process.stdout.fileno(), 65536)
        require(chunk and len(data) < 1048576, name + " did not send a complete reply")
        data.extend(chunk)
    return data


def command(rails, op, **params):
    rails.stdin.write(json.dumps(dict(op=op, **params)) + "\n")
    rails.stdin.flush()
    reply = json.loads(line(rails, "Rails " + op))
    require("error" not in reply, "Rails failed during " + op)
    return reply


def snapshot(db):
    with db:
        db.execute("BEGIN")
        digest = hashlib.sha256()
        for record in db.iterdump():
            digest.update(record.encode() + b"\0")
        return digest.digest(), db.execute("PRAGMA data_version").fetchone()


def get(address, path, tag=None):
    request = {"Host": HOST}
    if tag is not None:
        require(TAG.fullmatch(tag), "unexpected fixture tag")
        request["If-None-Match"] = tag
    client = HTTPConnection(*address, timeout=70)
    try:
        client.request("GET", path, headers=request)
        reply = client.getresponse()
        if reply.status == 304:
            require(reply.getheader("Content-Length") is None and reply.getheader("Content-Type") is None,
                    "unexpected 304 content headers")
            # HTTPResponse.read() would silently discard bytes after a 304.
            if client.sock is not None:
                client.sock.shutdown(socket.SHUT_WR)
            require(not reply.fp.read(1), "unexpected 304 body")
        headers = {h: reply.getheader(h) for h in HEADERS if reply.getheader(h) is not None}
        return Response(reply.status, reply.getheader("Content-Type"), reply.read(), headers)
    finally:
        client.close()


def route(paths, method, path, headers):
    # http.client adds identity encoding. Allow one exact weak validator after it.
    if method == "GET" and path in paths and headers[:1] == IDENTITY:
        if len(headers) == 1 or (len(headers) == 2 and headers[1][0] == "if-none-match"
                                 and TAG.fullmatch(headers[1][1])):
            return TRAM
    return RAILS


class Frontend(BaseHTTPRequestHandler):
    timeout = 5

    def log_message(self, *args):
        pass

    def do_GET(self):
        server = self.server
        try:
            require(self.headers.get_all("Host") == [HOST], "unexpected host")
            headers = [(k.lower(), v) for k, v in self.headers.items() if k.lower() != "host"]
            backend = route(server.paths, self.command, self.path, headers)
            # The anonymous Rails adapter accepts only our fixture requests.
            path, tag = server.pending
            expected = IDENTITY if tag is None else IDENTITY + [("if-none-match", tag)]
            require(self.path == path and headers == expected, "unexpected frontend request")
            direct = None
            if backend == TRAM:
                direct = reply = get(server.reader, path, tag)
                if direct.status == 404:
                    backend = FALLBACK
                elif direct == USE_PUBLISHER:
                    backend = DEFERRED
            if backend != TRAM:
                data = command(server.rails, "get", path=path, tag=tag)
                reply = Response(data["status"], data["content_type"], data["body"].encode(),
                                 {k: v for k, v in data["headers"].items() if k in HEADERS})
            server.receipt = backend, direct
            self.send_response(reply.status)
            if reply.status != 304:
                self.send_header("Content-Type", reply.content_type)
                self.send_header("Content-Length", str(len(reply.body)))
            for key, value in reply.headers.items():
                self.send_header(key, value)
            self.end_headers()
            self.wfile.write(reply.body)
        except Exception as exc:
            server.error = exc
            self.send_error(502)


def compare(label, expected, frontend, receipt, defer=False):
    backend, direct = receipt
    if defer:
        require(expected.status in (200, 304) and direct == USE_PUBLISHER, label + " expected publisher handoff")
        require(backend == DEFERRED, label + " wrong handoff backend")
    elif expected.status in (200, 304):
        require(direct is not None and direct.status == expected.status,
                label + (" reader missed public page" if expected.status == 200 else " reader missed 304"))
        require(backend == TRAM, label + " wrong public backend")
        changed = [h for h in HEADERS if direct.headers.get(h) != expected.headers.get(h)]
        require(not changed, label + " reader changed headers " + ", ".join(changed))
        require(direct == expected, label + " reader changed Markdown or content type")
    else:
        require(direct is not None and direct.status == 404, label + " reader exposed hidden page")
        require(direct.body == b"Not found" and "location" not in direct.headers,
                label + " unexpected reader error response")
        require(backend == FALLBACK, label + " wrong error backend")
    require(frontend == expected, label + " changed frontend response")


def must_fail(message, fn, *args):
    try:
        fn(*args)
    except AssertionError as exc:
        require(str(exc) == message, "unexpected failure during " + message)
        return
    raise AssertionError("did not catch " + message)


def stop(reader):
    if reader.poll() is None:
        reader.kill()
    reader.wait(timeout=10)


def check(rails, db_path, reader_binary):
    """Rails owns all writes and its caller owns its lifetime."""
    with ExitStack() as cleanup:
        paths = command(rails, "reset")["paths"]
        db = sqlite3.connect(db_path.as_uri() + "?mode=ro", uri=True)
        cleanup.callback(db.close)
        state = snapshot(db)
        server = cleanup.enter_context(HTTPServer(("127.0.0.1", 0), Frontend))
        server.rails, server.paths, server.pending = rails, set(), None
        Thread(target=server.serve_forever, daemon=True).start()
        cleanup.callback(server.shutdown)

        def visit(key, path, tag=None):
            server.receipt = server.error = None
            server.pending = path, tag
            reply = get(server.server_address, path, tag)
            server.pending = None
            if server.error:
                raise server.error
            require(server.receipt, key + " absent backend receipt")
            return reply, server.receipt

        def original(key, path, public):
            reply, receipt = visit(key, path)
            require(receipt == (RAILS, None), key + " expected Rails")
            if public:
                canonical = paths["section" if key == "section" else "page"][:-3]
                require(reply.status == 200 and reply.content_type.startswith("text/markdown")
                        and f'\nurl: "http://{HOST}{canonical}"\n'.encode() in reply.body,
                        key + " bad Rails Markdown or canonical URL")
                require({"cache-control", "etag", "vary"} <= reply.headers.keys()
                        and "location" not in reply.headers, key + " bad Rails headers")
            else:
                require(reply.status == 404 and b"(404)" in reply.body and b"\nurl: " not in reply.body,
                        key + " expected Rails error page")
            return reply

        def capture(public):
            server.paths = set()
            keys = ["page", "original", "stale", "section", *HIDDEN]
            if paths["page"] == paths["renamed"]:
                keys.extend(("renamed", "accented"))
            replies = {}
            for key in keys:
                allowed = key not in HIDDEN and (published if key == "section" else public)
                replies[key] = original(key, paths[key], allowed)
                if key in ("original", "stale", "renamed", "accented"):
                    require(replies[key] == replies["page"], key + " bookmark diverged in Rails")
            for key, reply in replies.items():
                if reply.status == 404:
                    require(reply == replies["missing"], key + " differed from missing page")
            return replies

        def returning(tag, expected):
            reply, receipt = visit("return", paths["original"], tag)
            require(receipt == (RAILS, None), "return expected Rails")
            require(reply == expected, "unexpected Rails response on return")
            return reply

        published = True
        expected = capture(True)
        live = expected["page"]
        require(snapshot(db) == state, "Rails reads changed database")
        reader = cleanup.enter_context(subprocess.Popen(
            [str(reader_binary)], env={"LIBRARY_DB": str(db_path)}, stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL))
        cleanup.callback(stop, reader)
        address = line(reader, "Tram").decode("ascii").strip()
        require(re.fullmatch(r"127\.0\.0\.1:[0-9]+", address), "invalid reader address")
        server.reader = ("127.0.0.1", int(address.split(":")[1]))

        for op in ("initial", "edit", "accent", "rename", "unpublish", "republish", "trash", "restore"):
            previous = live.headers["etag"]
            if op != "initial":
                info = command(rails, op)
                paths, published = info["paths"], info["published"]
                require(published == (op != "unpublish") and info["active"] == (op != "trash"),
                        op + " did not change expected visibility")
                address_key = {"edit": "original", "accent": "accented"}.get(op, "renamed")
                require(paths["page"] == paths[address_key], op + " unexpected page URL")
                changed = snapshot(db)
                require(changed[0] != state[0], op + " did not change database")
                state = changed
                expected = capture(op not in ("unpublish", "trash"))
                if op in ("edit", "accent", "rename"):
                    require(expected["page"].body != live.body, op + " invisible in Rails")
                    require(previous != expected["page"].headers["etag"], op + " unchanged Rails tag")
                    live = expected["page"]
                elif op in ("republish", "restore"):
                    require(expected["page"] == live, op + " changed restored response")

            # Return to the old bookmark with the last public tag, even after withdrawal.
            unchanged = live._replace(status=304, content_type=None, body=b"")
            current = expected["page"]
            matched = current.status == 200 and current.headers["etag"] == previous
            repeats = [(previous, returning(previous, unchanged if matched else current))]
            if op == "accent":
                tag = live.headers["etag"]
                repeats.append((tag, returning(tag, unchanged)))

            server.paths = {paths[key] for key in expected}
            require(all(re.fullmatch(r"/[1-9]\d*/[a-z0-9-]+/[1-9]\d*/[a-z0-9-]+\.md", p)
                        for p in server.paths), op + " unexpected fixture address")
            for tag, repeat in repeats:
                reply, receipt = visit("return", paths["original"], tag)
                compare(op + " return", repeat, reply, receipt, op == "accent")
            for key, baseline in expected.items():
                reply, receipt = visit(key, paths[key])
                defer = op == "accent" and key in ("page", "original", "stale")
                compare(op + " " + key, baseline, reply, receipt, defer)

            if op == "initial":
                page = paths["page"]
                require(original("query", page + "?test=1", True) == live, "query changed page")
                routing_checks(server.paths, page, previous)
                must_fail("return expected Rails", returning, previous, unchanged)
                must_fail("fault reader missed 304", compare, "fault", unchanged, unchanged, (TRAM, live))
                must_fail("rollback expected Rails", original, "rollback", page, True)
                must_fail("fault reader missed public page", compare, "fault", live, live,
                          (FALLBACK, expected["missing"]))
                bad = live._replace(headers={**live.headers, "etag": "changed"})
                must_fail("fault reader changed headers etag", compare, "fault", live, live, (TRAM, bad))
            elif op == "edit":
                must_fail("fault reader missed public page", compare, "fault", live, live, (TRAM, unchanged))
            elif op == "accent":
                must_fail("fault changed frontend response", compare, "fault", unchanged, live,
                          (DEFERRED, USE_PUBLISHER), True)
                must_fail("fault expected publisher handoff", compare, "fault", live, live, (TRAM, live), True)
                must_fail("fault expected publisher handoff", compare, "fault", live, live,
                          (FALLBACK, expected["missing"]), True)
                must_fail("fault wrong handoff backend", compare, "fault", live, live,
                          (TRAM, USE_PUBLISHER), True)
                must_fail("fault changed frontend response", compare, "fault", live, live._replace(body=b"stale"),
                          (DEFERRED, USE_PUBLISHER), True)
            elif op == "unpublish":
                must_fail("fault reader exposed hidden page", compare, "fault", expected["page"],
                          expected["page"], (TRAM, unchanged))
                must_fail("fault reader exposed hidden page", compare, "fault", expected["page"],
                          expected["page"], (TRAM, live))
            require(snapshot(db) == state, op + " reads changed database")
            print(op, "matched Rails, including hidden pages, bookmarks and return visits")

        server.paths = set()
        require(reader.poll() is None, "reader stopped before rollback")
        for stage in ("running", "stopped"):
            if stage == "stopped":
                stop(reader)
            require(capture(True) == expected, "rollback changed responses")
            returning(live.headers["etag"], unchanged)
            require(snapshot(db) == state, "rollback changed database")
            print("Rails rollback matched with reader", stage)


def routing_checks(paths, page, tag):
    headers = IDENTITY
    conditional = headers + [("if-none-match", tag)]
    for value in (tag[2:], tag + ", " + tag, "*"):
        require(route(paths, "GET", page, headers + [("if-none-match", value)]) == RAILS,
                "unsupported validator reached reader")
    for name in ("cookie", "authorization", "if-modified-since", "other"):
        require(route(paths, "GET", page, conditional + [(name, "")]) == RAILS,
                "extra header reached reader")
    require(route(paths, "GET", page, conditional + [("if-none-match", tag)]) == RAILS,
            "duplicate validator reached reader")
    for name in ("cookie", "authorization", "if-none-match", "if-modified-since"):
        require(route(paths, "GET", page, headers + [(name, "")]) == RAILS, name + " reached reader")
    for method, path in (("POST", page), ("GET", page[:-3] + ".json"), ("GET", "/other"),
                         ("GET", page + "?test=1")):
        for request in (headers, conditional):
            require(route(paths, method, path, request) == RAILS, "out-of-scope request reached reader")
