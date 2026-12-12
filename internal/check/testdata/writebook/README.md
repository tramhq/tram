# Move one Writebook read and give it back

An editor changes a page in [Writebook](https://github.com/basecamp/writebook/tree/45422f2d243e364d9ec69baae28eafca5f330164). A reader has saved `/1/field-notes/1/intro.md`. Can a separate Tram reader serve the same Markdown, keep that bookmark after both titles change, and stop serving the page when the editor takes it down?

From the Tram root, run

```sh
python3 internal/check/testdata/writebook/replay.py
```

This optional local comparison needs Linux x86-64, Go 1.26 or later, Python 3.12 or a Python 3.9+ build with `tarfile.data_filter`, and access as a nonroot user to a local Linux Docker engine. It uses a Unix socket and a temporary directory visible to Docker. It creates only invented books and ignores existing database settings. It does not need an existing installation or an account on a publishing site.

## What runs

1. [Build a reader](replay.py) before the publication exists. Build the CLI from this checkout, run `tram new --reader reader`, check that `cmd/migrate` is absent, remove the welcome page and add [the app files](reader/). The custom startup requires an existing SQLite file and listens on loopback. Generate, tidy, run the app tests and build a static binary. A separate installation trial is described in [D83](../../../../DECISIONS.md#d83-keep-a-public-markdown-address).
2. [Fetch a pinned Rails application](baseline.py) into temporary storage. This downloads Writebook, the Git dependencies at the revisions in its lockfile, [Ruby gems](gems.sha256) and a prebuilt libvips library needed to boot the app. Downloads are checked against SHA-256 digests. Docker can pull a pinned Ruby image. The bundle installation and the Rails process run without container networking. No host Ruby or JavaScript runtime is required.
3. [Make the books](harness.rb) through the original models. The public book includes an active page, a section with punctuation in its title and a trashed page. Another book is private. Use the Rails test environment with local debugging disabled so a guest gets the site's missing-page response. Send actual Rack requests over a pipe.
4. [Compare the responses](switch.py) through one loopback address. The test moves only a known list of anonymous Markdown GETs. The original and renamed URLs, plus a bookmark with old slugs, keep working. Rails edits the content, renames the book and page, takes the book down and republishes it, then trashes and restores the page. The same reader process serves the whole sequence. Hand the URLs back to Rails, verify them while Tram is still running and check again after stopping it.

An ordinary run prints one result per stage and finishes with `Rails rollback matched with reader stopped`. The temporary directory and containers go away on exit. Docker images and Go build and module caches can remain. Upstream Ruby warnings can appear during setup.

## What to inspect

* [The route](reader/config/routes.go) preserves the original leading ID and required `.md` suffix. [The action](reader/app/controllers/leaf_exports.go) looks up the two IDs and uses current slugs in the canonical URL. [The query](reader/app/models/leaf.go) checks the public book, membership and active state in one statement. Rails owns the schema and all writes. The reader opens only the existing SQLite file.
* For a published page compare status, exact bytes, content type, cache control, entity tag, Vary, expiry, last modification and redirect location. [The app](reader/internal/router/response.go) buffers a single leaf to reproduce the publisher's cache policy. [The controller tests](reader/app/controllers/leaf_exports_test.go) cover escaped titles, raw source, both link spellings and withdrawals.
* Visit the original bookmark with the previous public `ETag` in `If-None-Match`. Only a single weak tag in the publisher's format is admitted. Compare the 304, including an empty body and absent content type and length. After an edit or rename require the new bytes. A withdrawn or trashed page must stay hidden. Repeat both rollback checks with a tag.
* The reader must return a real 404 for a private book, an ID in a different book, a trashed leaf or a missing one. Its short text cannot reproduce the site's error page. The test frontend sends those misses to Rails and compares what the visitor sees. If the reader misses a public page the check fails even if Rails could supply it.
* Rename the book to **Café Notes** and the page to **Café**. Rails stores the book slug in the table. The reader can still serve the section. For the page, Rails calculates a slug from the current title. An old ASCII bookmark cannot tell you whether that title changed. Require the reader to return exactly `501 Use publisher` with `no-store` on a public page with a non-ASCII title, then let Rails serve it. A trashed page with a similar title must still return 404. After renaming the page back to plain text, require Tram to serve both links. The handoff is internal to this fixture.
* Compare the SQLite schema, rows and connection's data version between intentional mutations. Verify that the comparison catches a wrong serving app during rollback, a false 404, a changed entity tag, an incorrect 304 after a change, a full page for a matching tag and stale public content after withdrawal.

This is a test fixture with sequential requests. It covers Markdown from pages and sections, including the handoff above, on one SQLite version of the app. It does not establish compatibility for arbitrary transliteration, pictures, all response headers, other conditional requests, authorization or concurrent traffic. A query is sent to Rails. Additional headers, unrelated paths, JSON and other methods are checked at the routing decision only. Keep those requests and writes with the existing app. The loopback adapter is unsuitable as a deployment proxy.

For an invented library with more URL spellings, SQLite and PostgreSQL roles, see [the chapter replay](../rails/).
