# Replay a chapter handoff

From the repository root on Linux, as a non-root user with Go 1.26+, Python 3.9+ with SQLite and local Docker access, run

```sh
python3 internal/check/testdata/rails/replay.py
```

This optional experiment downloads the pinned Ruby image, public gems and any missing Go modules. The CLI, `tram new reader` app, gems and SQLite database live in a temporary directory. The usual Docker and Go caches persist. No host Ruby installation is needed. After Bundler runs, Rails runs offline in a disposable container as your user with only the database directory writable in the fixture.

[Rails](library.rb) migrates and seeds an invented library. A loopback [reader](reader/main.go) serves published chapters from the same SQLite file in read-only mode. The [route](reader/config/routes.go) replaces the starter welcome page. `go tool tram generate` builds the dispatcher and `routes.ChapterPath(book, chapter)` from the empty Tram schema and the app files. The [controller](reader/app/controllers/chapters.go) keeps the exact missing-page response and renders a [typed view](reader/app/views/chapters/show.html). The [model](reader/app/models/chapter.go) explicitly queries the Rails tables. Never run Tram migrations against this file. Edit files here and rerun to regenerate and rebuild from scratch.

## Build the reader without access to Rails

The [build step](replay.py) runs before the library is available. It unsets both database URLs, installs Tram from the candidate checkout and starts with `tram new reader`. Only use these steps on the new reader. The existing Rails app keeps its code and migrations.

1. Replace the starter's welcome route with [the chapter route](reader/config/routes.go). Retire the starter controller, its test and its views. Add the [chapter controller](reader/app/controllers/chapters.go), [model](reader/app/models/chapter.go), [HTML view](reader/app/views/chapters/show.html) and [request tests](reader/main_test.go).
2. Replace the starter’s startup file with [the reader's main.go](reader/main.go). Remove its standalone migration action and leave out the separate `cmd/migrate` directory. Require an explicit `LIBRARY_DB`. Keep the generated app's empty `db/schema.json`. No chapter model needs to be inferred from the old tables.
3. From `reader/` run `go tool tram generate`, `go mod tidy`, `go tool tram test` and `go build -o reader .`. The tests make their own temporary SQLite files. The [request tests](reader/main_test.go) use the generated `apptest.NewReader(t)` to test the route against a small copy of the old schema. A separate test checks the app’s real connection settings. After changing a route or view, regenerate and rebuild even if a plain build still succeeds.
4. Start the reader on loopback with the path to an existing SQLite copy or the PostgreSQL URL for the limited reader role. Forward only the agreed chapter reads. Keep direct links to books on Rails. Verify the original path, a known draft, a withdrawal and a return to the original app before widening the handoff.

The comparison below takes care of the last step with disposable data. A real app must decide its own publication and access rules.

## Switch one read and switch back

The replay visits bookmarks such as `/books/coast/chapters/ferry.html/` at one loopback address for the whole run. Each app sets its own `X-Library-App` header, including on missing chapters. The local [switch](replay.py) passes that header through. It sends Rails requests over a pipe to Rack so Rails needs no network access.

1. Start with Rails. Visit [six paths](before.json) with no suffix, `.html`, `/` and `.html/`. Follow every published chapter’s book link and check the book heading in Rails.
2. Move only those 24 GETs to Tram. Rails edits, withdraws and republishes the chapter while Tram stays running. Both books have a chapter named `ferry`. Withdrawing one must leave the other readable. Book pages stay on Rails.
3. Return the GETs to Rails. Visit them while Tram is still running, then stop Tram and visit them again. Repeat withdrawal and publication in Rails.

Every pass compares the serving app, status, HTML media type, parsed title, heading, paragraph and book link or trimmed error text. It checks the responses against direct Rails reads and frozen expectations. It also compares the schema and every row, allowing only the expected chapter change and its update timestamp.

Two deliberate faults must be detected. Leaving just `ferry.html/` on Tram during rollback returns matching content from the wrong app. After shutdown the same stale rule returns 502. Removing the publication filter in the temporary reader must make its test catch a draft returned with status 200.

This synthetic replay covers local, sequential reads. It leaves production traffic switching, user sessions, other formats and concurrent load open. Snapshots cannot rule out transient writes or changes to SQLite side files.

## Try the same handoff on PostgreSQL

```sh
python3 internal/check/testdata/rails/replay.py --postgres
```

Use a local Linux Docker daemon with Unix socket bind mounts. This starts a pinned PostgreSQL 17 container with networking disabled. Its only listener is a Unix socket in a private temporary directory. The replay creates separate Rails and reader logins with temporary password files. It ignores existing database URLs. It stops the container and removes the files on exit.

Rails migrates and owns the same invented library. The [reader](reader/main.go) opens a PostgreSQL URL with `db.OpenReader`. Each connection starts with read-only transactions by default. Its role can select books and chapters, including drafts. The [query](reader/app/models/chapter.go) still decides which chapters are public. A [test](permissions_test.go) uses the same role through an ordinary `db.Open` connection to check that PostgreSQL denies reading subscriptions, changing chapter and book data, and creating permanent or temporary tables. It checks the reader’s read-only default separately. A write can fail because of that default even when the role has too much access. Each checkpoint also compares sequence values. These checks cover the fixture’s grants and data. A PostgreSQL URL alone does not make an application read-only.
