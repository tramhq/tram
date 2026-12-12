---
type: Guide
title: "Run the reference blog"
description: "Start from a clean checkout, run the blog, make one edit and verify it. Distinguish the installed CLI from the checkout."
verified:
  - by: openwiki/0.9.0
    at: 2026-12-12T23:12:04.493Z
sources:
  - id: openwiki-source-f64b01eb0b2643c72539ed92
    resource: repo://blog/go.mod
  - id: openwiki-source-1b7dea26f409d7e683ed9add
    resource: repo://blog/main.go
  - id: openwiki-source-dd056eeba5d38fb163dc565a
    resource: repo://blog/README.md
  - id: openwiki-source-241772545cb8374852163009
    resource: repo://cmd/tram/help.go
  - id: openwiki-source-23775c3de52f3ab95a13cb8b
    resource: repo://README.md
generated: { by: "tram-batch", at: "2026-12-12T23:12:04.493Z" }
---

# Run the reference blog

## Start from a clean checkout

Use a current Go 1.26 or 1.27 patch on Linux, including WSL2. You do not need an installed CLI, an account or a database server. From the repository root, `README.md` gives this first check:

```sh
(
  unset DATABASE_URL TRAM_TEST_POSTGRES_URL
  export GOWORK=off
  go -C blog tool tram generate --check &&
  go -C blog tool tram test
)
```

The generation check is silent on success. If it reports stale files, the `&&` stops before the tests can regenerate them. In the test output, look for `ok` beside `example.com/blog/app/controllers`. Go may download public dependencies the first time.

The framework and the blog are separate Go modules. Running `go test ./...` at the repository root skips the blog.

## Which `tram` you are running

This is the most common source of confusion for a new maintainer.

- **The checkout's CLI.** `blog/go.mod` declares `tool github.com/tramhq/tram/cmd/tram` and `replace github.com/tramhq/tram => ..`. So `go tool tram` inside `blog/`, or `go -C blog tool tram` from the root, builds the CLI and framework from the checkout you are editing. `blog/README.md` puts it this way: `go tool tram` uses this app's version of Tram.
- **An installed CLI.** `go install github.com/tramhq/tram/cmd/tram@latest` installs a `tram` binary. Make sure the Go binary directory is on your `PATH`. `go install ./cmd/tram` from the repository root installs a build of the checkout. Either binary is a snapshot. It does not follow later edits to the framework.

Inside an app, `README.md` says to use `go tool tram` even when another CLI is on your path. Installing a newer global CLI cannot change an older app binary.

You can read help from the checkout's version even if a controller is broken:

```sh
go -C blog tool tram --help
go -C blog tool tram generate --check --help
```

In `cmd/tram/help.go`, `helpText` only matches `--help` or `-h` as the last argument. The help topics are fixed strings, so these requests do not build, serve, migrate or regenerate the app.

## Run the blog

The subshell above unset variables only inside itself. Check that `DATABASE_URL` and `TRAM_TEST_POSTGRES_URL` are also unset in your current shell before you continue:

```sh
cd blog
go tool tram db:migrate
go run . author:add --dev
go tool tram test
go tool tram dev
```

The generated files are checked in, so an unchanged checkout can run right after migration. `author:add --dev` prompts for an ASCII email address and a password of at least 15 characters. Run it once for each development author.

Open `http://127.0.0.1:3000/posts`. Sign in, publish a post and open it. Try a spaces-only comment, then a valid one. Leave the server running for the next exercise.

Defaults to know:

- The database is `blog/tram.sqlite3` unless `DATABASE_URL` is set.
- `ADDR` defaults to `127.0.0.1:3000`.

The same entry point, `blog/main.go`, also handles `migrate`, `author:add [--dev]`, `archive YYYY-MM` and `attachments:check`. Any other argument prints a usage error. Without arguments it serves through `jobs.Serve`, including the editor digest on the `0 8 * * *` schedule unless `BLOG_DIGEST_CRON` overrides it.

## Make one edit

With `go tool tram dev` still running, change the text "New post" in `blog/app/views/posts/index.html`. Save, then return to `/posts` and refresh. To change the page title instead, edit "Posts" in `blog/app/controllers/posts.go`.

The dev server watches Go sources, HTML views, the schema dump and module files. If you save a typo in a field name, the terminal shows the error and the last working page stays available. Save the fix and refresh. Run migrations explicitly. When you finish the exercise, stop the server with Ctrl+C before running the checks below.

## Verify the edit before handing it off

A passing `go tool tram test` alone is not enough evidence. The test command regenerates first, so it can pass even when the committed generated file is stale. A plain `go build` can also still serve the old page. For a view or route change, `README.md` gives this order:

```sh
go tool tram generate
go tool tram generate --check
go tool tram test
```

Review and commit the source and its generated sibling together, for example `app/views/posts/index_gen.go`. Never edit `_gen.go` files or `db/schema.json` by hand. On a clean copy of a stale commit, the check reports:

```text
tram: generated files are out of date
update app/views/posts/index_gen.go
run go tool tram generate
```

When you hand off the change, `blog/README.md` asks you to include:

- the path to try
- what a visitor can now see or do
- the files you edited
- the checks you ran
- anything still unverified

## In this guide

- [Trace a post request](requests.md)
- [Change generated code safely](generation.md)
- [Migrate and read data](database.md)
- [Sessions and recovery](accounts.md)
- [Deliver mail and scheduled jobs](jobs.md)
- [Live discussions and caching](live.md)
- [Store and serve attachments](files.md)
