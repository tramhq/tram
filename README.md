<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/tram-banner-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset=".github/assets/tram-banner-light.svg">
  <img width="100%" alt="Tram — Rails, dubbed into Go." src=".github/assets/tram-banner-light.svg">
</picture>

<p align="center">
  <a href="https://github.com/tramhq/tram/actions/workflows/reference.yml"><img alt="Reference app checks" src="https://github.com/tramhq/tram/actions/workflows/reference.yml/badge.svg"></a>
  <a href="https://github.com/tramhq/tram/actions/workflows/gaps.yml"><img alt="Acceptance checks" src="https://github.com/tramhq/tram/actions/workflows/gaps.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/License-MIT-blue.svg"></a>
</p>

<p align="center"><strong>Tram is a full-stack web framework for Go — Rails conventions, generators, and integrated tests, compiled into a single static binary with no Node.js or C toolchain.</strong></p>

<p align="center"><a href="#quick-start">Quick Start</a> · <a href="#what-an-app-looks-like">Code Tour</a> · <a href="#whats-in-the-box">Features</a> · <a href="#moving-from-rails">Moving from Rails</a> · <a href="#documentation">Docs</a> · <a href="NEXT.md">Roadmap</a> · <a href="#contributing--security">Contributing</a></p>

> [!NOTE]
> **Pre-release.** Tram has no release tag yet and is changing quickly. See [the roadmap](NEXT.md). It runs on Linux, including WSL2, with Go 1.26 or 1.27. SQLite and PostgreSQL are supported. We’ve [committed to first-class MySQL](DECISIONS.md#d147-keep-mysql-in-production), but it isn’t supported yet.

## Why Tram

* **Code generation replaces runtime magic.** Open a generated Go file to see how a request reaches its action.
* **One static binary.** The server, assets, workers and scheduler ship together without Node.js or cgo.
* **SQLite first, PostgreSQL native.** SQLite needs no setup. We test both engines.
* **Fast feedback.** Our [Linux checks](REFERENCE.md#checks) require every timed save to reach the HTTP response in under a second. See [where large apps still miss](DEV_LOOP.md#changing-one-model).
* **Recovery tools work during a broken build.** List routes, migrate and regenerate even when a controller won’t compile.

## Quick Start

Start in an empty directory outside a Go workspace. For local SQLite, unset `DATABASE_URL` and `TRAM_TEST_POSTGRES_URL` in this shell.

With Go’s bin directory on `PATH`, install `tram` once. Or [run the same example with just Go](REFERENCE.md#start-from-an-empty-directory).

```sh
go install github.com/tramhq/tram/cmd/tram@latest
tram new blog
cd blog
tram generate scaffold Post title:string body:text
tram generate scaffold Comment post:references body:text
tram db:migrate
tram test
tram dev
```

Open [http://127.0.0.1:3000/posts](http://127.0.0.1:3000/posts) when Tram prints the address. The first page waits for the initial build. Add a post and reply to it. The comment appears in place. Then edit a view or controller, save and refresh.

**Joining an app?** From the folder with `go.mod`, run `go tool tram --help` to see the app’s commands. No installation is needed. If `tram --help` says `tram uses Go's selected tool`, `tram test` is a shortcut for `go tool tram test`. [Check which version runs](REFERENCE.md#start-from-an-empty-directory) before upgrading an existing app.

Use sample data. Scaffolded forms stay public after you [add sign-in](REFERENCE.md#add-sign-in-to-your-app). Check access in each action that should be private.

<details><summary>Something not working?</summary>

* **Your shell can’t find `tram` after installing.** Run `go env GOBIN`. If it prints a blank line, look in `bin` under the first directory listed by `go env GOPATH`. To continue without changing `PATH`, [start with `go run`](REFERENCE.md#start-from-an-empty-directory).
* **Go reports `no such tool "tram"`, or the version looks wrong.** A parent `go.work` can hide the tool or override the version. Check `go env GOWORK`, run `export GOWORK=off` in this shell and retry. `go list -m github.com/tramhq/tram` shows the version Go selected.
* **Tram isn’t using SQLite.** Unset `DATABASE_URL` and `TRAM_TEST_POSTGRES_URL` in this shell.
* **You need a particular revision.** Until the first release, `@latest` selects a pseudo-version. Replace `latest` with a full commit SHA.

[Start from an empty directory](REFERENCE.md#start-from-an-empty-directory) covers each step in more detail.

</details>

## What an app looks like

The Quick Start leaves you with this app. Commit your source files together with the `db/schema.json` and `*_gen.go` files Tram generated.

```text
blog/
├── main.go               # Startup and commands
├── config/routes.go      # Public actions and permitted fields
├── db/
│   ├── migrate/          # Your migrations
│   └── schema.json       # Generated schema dump
├── app/
│   ├── models/           # Your methods and validation, generated types and queries
│   ├── controllers/      # Actions and request tests
│   └── views/            # Your HTML, generated Go beside it
├── apptest/              # Generated test harness, your fixtures
├── routes/               # Generated path helpers
└── internal/router/      # Generated router
```

Follow one reply through it. A guest posts a comment to `/posts/7/comments`.

**The route** in `config/routes.go` nests comments under posts. The post ID comes from the URL. `Permit` makes `body` the only form field Tram binds.

```go
{Name: "comments", Under: "posts", Only: route.Index | route.Create, Permit: []string{"body"}},
```

**The action** in `app/controllers/comments.go` receives both as typed arguments.

```go
func (c *CommentsController) Create(ctx *app.Context, parentID int64, submitted models.CommentParams) error {
```

**The model** in `app/models/comment.go` holds your rule. The generated `Create` calls it before writing.

```go
func (p CommentParams) Validate() error {
	if strings.TrimSpace(p.Body) == "" {
		return db.Invalid("Body is required.")
	}
	return nil
}
```

**The view** in `app/views/posts/show.html` is HTML that compiles to Go. Tram escapes the values. A misspelled field or route helper fails the build.

```html
{{ view Show(record models.Post, comments []models.Comment) }}
{{ layout layouts.Page(record.Title) }}
<a href="{{ routes.PostsPath() }}">← All posts</a>
<article>
  <time>{{ record.Published() }}</time>
  <h1>{{ record.Title }}</h1>
  <p>{{ record.Body }}</p>
</article>
<h2><a href="{{ routes.PostCommentsPath(record.ID) }}">Comments</a></h2>
{{ render commentList(record, comments) }}
```

**The test** in `app/controllers/comments_test.go` posts the form, checks the redirect and the saved comment, then looks for the reply on the post’s page. Each `apptest.New(t)` gets an isolated SQLite database or PostgreSQL schema, so tests run in parallel.

```go
func TestCreateComment(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	parent := s.Fixtures().Post("first")
	res := s.Post(routes.PostCommentsPath(parent.ID), apptest.Form{
		"body": "Sample Body",
	})
	res.AssertRedirect(routes.PostPath(parent.ID))
	record := apptest.Last(s, parent.Comments())
	if record.PostID != parent.ID {
		t.Fatal("wrong saved PostID")
	}
	if record.Body != "Sample Body" {
		t.Fatal("wrong saved Body")
	}
	s.Get(routes.PostPath(parent.ID)).AssertContains("Sample Body")
}
```

`go tool tram dev` regenerates as you save. [Outside it](REFERENCE.md#regenerate-the-app), run `go tool tram generate` after changing routes or views and `go tool tram db:migrate` after adding a migration.

This repository also keeps a larger [reference blog](blog/). It is the same kind of app with sign-in, drafts, uploads, mail, background jobs and live updates, and we [test it](.github/workflows/reference.yml) on pull requests and pushes to `main`. Read it when you want to see a feature in a full app.

## What’s in the box

If you know Rails, this is the map.

| Rails | Tram |
| --- | --- |
| `rails new`, `generate`, `server` | [CLI, scaffolds and live reload](REFERENCE.md#start-from-an-empty-directory) |
| Active Record migrations | [Go migrations](REFERENCE.md#choose-a-migration-target) and [typed models and queries](REFERENCE.md#round-2) |
| Action Controller and strong parameters | [Convention router, typed paths and `Permit`](REFERENCE.md#declare-routes-and-accepted-fields) |
| Action View and Turbo | [Compiled HTML views](REFERENCE.md#write-views-as-html) and [Turbo Frames](REFERENCE.md#inline-comments) |
| Minitest and fixtures | [`apptest`, named fixtures and separate browser sessions](REFERENCE.md#test-with-named-records) |
| Active Job and Solid Queue | [Database-backed jobs and cron](REFERENCE.md#schedule-an-editors-digest) |
| Action Mailer | [Queued mail and a development inbox at `/_tram/mail`](REFERENCE.md#preview-a-notification) |
| Active Storage | [Local files](REFERENCE.md#keep-uploads-across-restarts) and [private S3 buckets](REFERENCE.md#use-a-private-s3-bucket) |
| Rails authentication generator | [Session authentication and password reset generator](REFERENCE.md#add-sign-in-to-your-app) |
| Action Cable and Turbo Streams | [Live updates over WebSockets with Turbo Streams](REFERENCE.md#watch-replies-arrive) |
| Solid Cache | [In-memory and database caches](REFERENCE.md#reuse-public-replies) |
| Deployment | [Static binary](REFERENCE.md#deploy-one-file) and a [generated `scratch` Dockerfile](REFERENCE.md#package-the-app-with-docker) |

## Moving from Rails

On SQLite or PostgreSQL, you can move one feature at a time without migrating the database or taking Rails offline. A reader is a Tram app that serves pages from the database Rails already owns. Rails keeps every write, and you can hand a route back to it.

```sh
go run github.com/tramhq/tram/cmd/tram@latest new --reader library
```

The reader opens SQLite read-only. On PostgreSQL, give it a role with only the reads it needs. [Start a reader](REFERENCE.md#start-a-reader) shows how to test it before connecting to Rails. A [worked example](REFERENCE.md#moving-one-rails-feature) moves one page from a small Rails app to Tram and back, on SQLite and PostgreSQL.

## Documentation

| Source | What you’ll find |
| --- | --- |
| Inside your app | Run `go tool tram --help` and `go doc github.com/tramhq/tram/db` for the selected version. Your app’s `README.md` starts with a guide you can edit. |
| [REFERENCE.md](REFERENCE.md) | Step-by-step guides for sign-in, migrations, testing, mail and jobs, upgrades, backups and deployment |
| [blog/](blog/) | The reference blog, and [how to run it from a checkout](REFERENCE.md#run-the-reference-blog) |
| [NEXT.md](NEXT.md) | Current roadmap and release goals |
| [VISION.md](VISION.md) | Project goals, invariants and how decisions are made |
| [DECISIONS.md](DECISIONS.md) | Design choices, alternatives and evidence |
| [DEV_LOOP.md](DEV_LOOP.md) | Reload timings and measurements |
| [openwiki/index.md](openwiki/index.md) | Generated source tour. This snapshot may lag behind rapid changes. |

## Contributing & security

Read [Contributing](CONTRIBUTING.md) before opening a pull request. [Report security issues privately](SECURITY.md). Tram is available under the [MIT License](LICENSE).

## The name

A tram is a small, self-contained vehicle that still runs on rails.
