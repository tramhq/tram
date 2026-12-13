"""Replay a title handoff and an interrupted edit on SQLite and PostgreSQL. Run from the repo root."""
from datetime import datetime, timedelta, timezone
import html
import json
import os
from operator import itemgetter
from pathlib import Path
import re
import select
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
import postgres
from fixture import equal, library, prepare, snapshot


def timestamp(value):
    # PostgreSQL may omit trailing fractional zeros. Both adapters store UTC.
    seconds, _, fraction = value.partition(".")
    return datetime.fromisoformat(seconds + "." + fraction.ljust(6, "0"))


def utc_now():
    return datetime.now(timezone.utc).replace(tzinfo=None)


def writer_for(title):
    # Decide before dispatch. Never send a failed Go request on to Rails.
    return "Rails" if "\0" in title else "Go"


def replay(work, fixture, pg):
    database = fixture/"db/library.sqlite3"
    with library(fixture, pg, "editor/posts.rb") as rails:
        rails("seed")
        if pg:
            editor = pg.grant_editor()
            reader = dict(DATABASE_URL=pg.reader_env["LIBRARY_DB"], PGPASSFILE=pg.reader_env["PGPASSFILE"])
        else:
            editor = dict(TRAM_EDITOR_DB=str(database))
            reader = dict(DATABASE_URL=str(database))
        planned = snapshot(database, pg)
        history = planned["title_changes"]
        equal(history, [dict(post_id=2, revision=4, author_id=1, old_title="Rain", new_title="Storm")],
              "draft history")
        post = planned["posts"][0]
        # Each new owner has another post at the same revision during a Go write.
        equal([(p["id"], p["author_id"], p["lock_version"]) for p in planned["posts"]],
              [(1, 1, 3), (2, 1, 4), (3, 2, 6)], "seed")
        equal(post["title"], "Fog & Ferrys", "seed title")
        equal(timestamp(post["created_at"]), datetime(2018, 1, 6, microsecond=123456), "seed created_at")

        def check(label, started=None, **changes):
            ended = utc_now()
            actual = snapshot(database, pg)
            if changes:
                updated = actual["posts"][0]["updated_at"]
                skew = timedelta(seconds=2)  # Allow for local Docker clock skew.
                if not started - skew <= timestamp(updated) <= ended + skew:
                    raise SystemExit(f"{label} updated_at outside write window: {updated}")
                if timestamp(updated) <= timestamp(post["updated_at"]):
                    raise SystemExit(f"{label} did not advance updated_at")
                if "title" in changes:
                    history.append(dict(post_id=post["id"], revision=post["lock_version"] + 1,
                                        author_id=post["author_id"], old_title=post["title"],
                                        new_title=changes["title"]))
                post.update(**changes, lock_version=post["lock_version"] + 1, updated_at=updated)
            for rows in (actual, planned):
                rows["title_changes"].sort(key=itemgetter("post_id", "revision"))
            equal(sorted(actual), sorted(planned), label+" database objects")
            for key in planned:
                equal(actual[key], planned[key], label+" "+key)
            fresh = rails("read", dict(id=1))
            expected = post.copy()
            for column in ("created_at", "updated_at"):
                expected[column] = timestamp(post[column]).isoformat(timespec="microseconds")+"Z"
            equal(fresh, expected, label+" Rails reload")

        def archive():
            # The blog archive has no publication filter. Only check this fixture month.
            check("before archive")
            january = [(p["id"], p["published"]) for p in planned["posts"] if p["created_at"].startswith("2018-01")]
            equal(january, [(1, True)], "January posts")
            page = subprocess.check_output([work/"blog", "archive", "2018-01"], cwd=work,
                                           env={**os.environ, **reader}, text=True)
            equal(page.count("<article>"), 1, "January entries")
            links = re.findall(r'<h2><a href="([^"]+)">([^<]*)</a></h2>', page)
            equal(links, [("/posts/1", html.escape(post["title"]))], "January links")
            path = links[0][0]
            equal(rails("get", dict(path=path)), [200, post["title"]], "Rails public link")
            equal(rails("get", dict(path="/posts/2")), [404, "Not found"], "Rails draft")
            check("after archive")
            print("January 2018", path, "Rails 200", repr(post["title"]), "draft 404", flush=True)

        # Only the four interruption cases below overlap edits.
        def correct(writer, revision, title, expected, actor=1, id=1):
            data = dict(id=id, actor_id=actor, lock_version=revision, title=title)
            label = f"{writer} post {id} revision {revision} by {actor} {title!r}"
            started = utc_now()
            if writer == "Rails":
                action = "probe_null_byte" if "\0" in title else "correct"
                outcome = rails(action, data)
            else:
                result = subprocess.run([work/"editor"], cwd=work, env={**os.environ, **editor},
                                        input=json.dumps(data), capture_output=True, text=True)
                if expected == "history_conflict":
                    equal((result.returncode, result.stdout, result.stderr),
                          (1, "", "cannot correct the fixture post\n"), label)
                    check(label)
                    return
                result.check_returncode()
                outcome = json.loads(result.stdout)
            equal(outcome, expected, label)
            changes = dict(title=title) if expected == "saved" and title != post["title"] else {}
            check(label, started, **changes)

        def retry(writer, revision, title):
            # Occupy the next key. Only the history insert should fail.
            conflict = dict(post_id=1, revision=revision + 1, author_id=2,
                            old_title=post["title"], new_title="Occupied")
            rails("block_revision", conflict)
            history.append(conflict)
            check("occupied revision")
            correct(writer, revision, title, "history_conflict", actor=2)
            rails("unblock_revision", conflict)
            history.remove(conflict)
            check("released revision")
            correct(writer, revision, title, "saved", actor=2)
            print(writer, "rolled back a history conflict and retried the same edit", flush=True)

        print("PostgreSQL" if pg else "SQLite", "Rails seed at revision 3", flush=True)
        archive()
        for writer, revision, title in (("Rails", 3, "  Fog & Ferries  "), ("Go", 4, "  Mist & Ferries\u2028⚓  ")):
            correct(writer, revision, "Unknown", "missing", id=999)
            correct(writer, revision, "Someone else", "missing", actor=2)
            correct(writer, revision, "\t\u00a0\u3000 ", "invalid")
            correct(writer, revision, title, "saved")
            correct(writer, revision + 1, title, "saved")
            correct(writer, revision, title, "stale")
            correct(writer, revision, "Late edit", "stale")
            correct(writer, revision, "", "invalid")
            print(writer, "checked owner, missing post, blank, save, no-op and stale edits", flush=True)
            archive()
            if writer == "Rails":
                correct("Go", revision, "Before Rails saved", "stale")

        started = utc_now()
        rails("transfer", dict(id=1, author_id=2))
        check("transfer", started, author_id=2)
        correct("Go", 6, "Former owner", "missing")
        writer = writer_for("Last ferry")
        equal(writer, "Go", "portable title")
        retry(writer, 6, "Last ferry")
        archive()
        correct("Rails", 6, "Open form", "stale", actor=2)
        print("Rails rejected an open form after the new owner saved in Go", flush=True)
        retry("Rails", 7, "Homeward ferry")
        archive()

        # Pause a writer after the lookup. Let the other one commit first.
        def interrupt_go(submitted, rails_title):
            revision = post["lock_version"]
            data = dict(id=1, actor_id=2, lock_version=submitted, title="Late crossing")
            with subprocess.Popen([work/"editor", "--pause-after-read"], cwd=work,
                                  env={**os.environ, **editor}, stdin=subprocess.PIPE,
                                  stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True) as process:
                try:
                    print(json.dumps(data), file=process.stdin, flush=True)
                    if not select.select([process.stdout], [], [], 10)[0]:
                        raise SystemExit("Timed out waiting for Go to read the post")
                    equal(os.read(process.stdout.fileno(), 64), f"{revision}\n".encode(), "Go read before Rails")
                    correct("Rails", revision, rails_title, "saved", actor=2)
                    out, err = process.communicate("resume\n", timeout=10)
                finally:
                    if process.poll() is None:
                        process.kill()
                check("after interrupted Go edit")
                equal((process.returncode, out, err), (0, '"stale"\n', ""), "interrupted Go edit")

        def interrupt_rails(submitted, go_title):
            revision = post["lock_version"]
            data = dict(id=1, actor_id=2, lock_version=submitted, title="Late return")
            equal(rails("pause_after_read", data), revision, "Rails read before Go")
            correct("Go", revision, go_title, "saved", actor=2)
            outcome = rails("resume")
            check("after interrupted Rails edit")
            equal(outcome, "stale", "interrupted Rails edit")

        # Try a current revision and a revision that only matches after the other writer saves.
        interrupt_go(8, "Ferry at dusk")
        interrupt_rails(10, "Ferry at dawn")
        interrupt_go(11, "Morning crossing")
        interrupt_rails(11, "Homeward crossing")
        print("Both writers rejected interrupted edits without changing history", flush=True)
        archive()

        # Probe the editor separately from the request we choose to keep on Rails.
        correct("Go", 12, "Go\0probe", "invalid", actor=2)
        title = "Night\0crossing"
        writer = writer_for(title)
        equal(writer, "Rails", "embedded null byte")
        correct(writer, 12, title, "argument_error" if pg else "saved", actor=2)
        print("Rails rejected the null byte" if pg else "Rails saved the null byte", flush=True)
        print("PostgreSQL" if pg else "SQLite", "Rails → Go → Rails OK", flush=True)


def main():
    for name in list(os.environ):
        if name.startswith("PG") or name in ("DATABASE_URL", "TRAM_TEST_POSTGRES_URL", "TRAM_EDITOR_DB", "LIBRARY_DB"):
            del os.environ[name]
    with tempfile.TemporaryDirectory(dir="/tmp") as temp:
        work = Path(temp)
        fixture = work/"fixture"
        prepare(fixture, "editor")
        for name, source in (("blog", "."), ("editor", "./testdata/rails_editor")):
            subprocess.run(["go", "-C", "blog", "build", "-o", work/name, source], check=True)
        replay(work, fixture, None)
        with postgres.start(work) as pg:
            replay(work, fixture, pg)


if __name__ == "__main__":
    main()
