<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/tram-banner-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset=".github/assets/tram-banner-light.svg">
  <img width="100%" alt="Tram — Rails, dubbed into Go." src=".github/assets/tram-banner-light.svg">
</picture>

<p align="center">
  <a href="https://github.com/tramhq/tram/actions/workflows/reference.yml"><img alt="Reference blog" src="https://github.com/tramhq/tram/actions/workflows/reference.yml/badge.svg"></a>
  <a href="https://github.com/tramhq/tram/actions/workflows/gaps.yml"><img alt="Acceptance" src="https://github.com/tramhq/tram/actions/workflows/gaps.yml/badge.svg"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.26+" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/License-MIT-blue.svg"></a>
</p>

<p align="center"><strong>Tram is a full-stack web framework for Go — Rails conventions, generators, and integrated tests, compiled into a single static binary with no Node.js or C toolchain.</strong></p>

<p align="center"><a href="#quick-start">Quick Start</a> · <a href="#what-an-app-looks-like">Code Tour</a> · <a href="#whats-in-the-box">Features</a> · <a href="#moving-from-rails">Moving from Rails</a> · <a href="#documentation">Docs</a> · <a href="NEXT.md">Roadmap</a> · <a href="#contributing--security">Contributing</a></p>

> [!NOTE]
> Tram is [MIT licensed](LICENSE) and **pre-release**, with no public release tag yet (see [the roadmap](NEXT.md)). Tram supports Linux, including WSL2, with Go 1.26 or 1.27.
>
> SQLite is the zero-configuration default. PostgreSQL is first-class. We’re committed to [first-class MySQL](DECISIONS.md#d147-keep-mysql-in-production) so teams can keep their database when adopting Tram. MySQL is still unsupported and outside the V1 requirements. Aurora MySQL needs separate validation.

## Quick Start

Start in an empty directory outside a Go workspace, with `DATABASE_URL` and `TRAM_TEST_POSTGRES_URL` unset for local SQLite. The example works without installing a CLI.

**To install the CLI**, run `go install github.com/tramhq/tram/cmd/tram@latest` once. With Go’s bin directory on `PATH`, use `tram new blog` in place of the first line below.

```sh
go run github.com/tramhq/tram/cmd/tram@latest new blog
cd blog
go tool tram generate scaffold Post title:string body:text
go tool tram generate scaffold Comment post:references body:text
go tool tram db:migrate
go tool tram test
go tool tram dev
```

Open [http://127.0.0.1:3000/posts](http://127.0.0.1:3000/posts) as soon as Tram prints the address. The first visit waits up to 30 seconds for the initial build. The forms are public. Add a sample post and reply inline, then edit a view or controller, save and refresh to try the [sub-second Linux development loop](DEV_LOOP.md).

In a new or inherited app, use `go tool tram` from the folder with the app’s `go.mod`. Run [`go tool tram --help`](REFERENCE.md#get-help-from-the-apps-version-of-tram) for the commands in that version.

[Start from an empty directory](REFERENCE.md#start-from-an-empty-directory) · [Add sign-in to the public scaffold](REFERENCE.md#add-sign-in-to-your-app)

<details><summary>Installing the CLI, pinned versions, and <code>GOWORK</code></summary>

* If your shell can’t find `tram` after installation, run `go env GOBIN`. If it prints a blank line, look in `bin` under the first directory listed by `go env GOPATH`. To continue without changing `PATH`, use the `go run` line above.
* `tram --help` describes the installed CLI. Try `tram new --help` to compare starters.
* In the app, run `go list -m github.com/tramhq/tram` to see which version Go selected. Until the first release, `@latest` selects a pseudo-version. Replace `latest` with a full public commit SHA to pin a particular revision.
* If the version looks wrong or Go reports `no such tool "tram"`, check `go env GOWORK`. A parent `go.work` can override the version or hide the tool. Run `export GOWORK=off` in this shell to use the app’s `go.mod` and retry.
* For framework development, run `go install ./cmd/tram` from the checkout root. Apps created with that binary get a local `replace` pointing to the checkout.

</details>

<details><summary>Test and run the reference blog from source</summary>

From the repository root, test on isolated SQLite databases without installing the CLI.

```sh
(
  unset DATABASE_URL TRAM_TEST_POSTGRES_URL
  export GOWORK=off
  go -C blog tool tram generate --check &&
  go -C blog tool tram test
)
```

The blog is a separate Go module, so `go test ./...` at the root skips it. [blog/go.mod](blog/go.mod) declares `tool github.com/tramhq/tram/cmd/tram` and `replace github.com/tramhq/tram => ..`.

Expect a silent check, then `ok` beside `example.com/blog/app/controllers`. If `generate --check` finds stale generated files, it prints `tram: generated files are out of date` and stops before `test` can regenerate them.

The subshell leaves your environment unchanged. For local SQLite, make sure `DATABASE_URL` and `TRAM_TEST_POSTGRES_URL` are unset in your shell too.

```sh
cd blog
go tool tram db:migrate
go run . author:add --dev
go tool tram test
go tool tram dev
```

`go run . author:add --dev` prompts for an ASCII email address and a password of at least 15 characters. Sign in and publish a post in the [reference blog](REFERENCE.md#run-the-reference-blog). Follow **All posts**, change “New post” in [the index view](blog/app/views/posts/index.html), save and refresh to see your edit.

</details>

## What an app looks like

Follow a reply through the [reference blog](blog/). A guest posts to `/posts/7/comments`. What keeps a submitted `post_id` from sending the reply to a different story?

### Routes and migrations

[The route](blog/config/routes.go) takes the post ID from the URL. `Permit` prevents mass assignment by accepting only `body`.

```go
{Name: "comments", Under: "posts", Only: route.Index | route.Create, Permit: []string{"body"}},
```

[The migration](blog/db/migrate/2026121101_create_blog.go) requires each comment to reference an existing post.

```go
return m.CreateTable("comments", func(t *db.Table) {
	t.References("post").Null(false).ForeignKey(true)
	t.Text("body").Null(false)
	t.Timestamps()
})
```

### Model validation and controller

The [generated `Create` method](blog/app/models/comment_gen.go) calls [the model’s validation rule](blog/app/models/comment.go) before writing.

```go
func (c CommentParams) Validate() error {
	if strings.TrimSpace(c.Body) == "" {
		return db.Invalid("A comment cannot be empty.")
	}
	return nil
}
```

Inside [`CommentsController.Create`](blog/app/controllers/comments.go), the reply and its notification share a transaction. If queuing fails, the comment rolls back too; after commit, the server signals connected subscribers in the same process.

```go
func (c *CommentsController) Create(ctx *app.Context, postID int64, params models.CommentParams) error {
	// ...
	err := ctx.Transaction(func(tx *app.Tx) error {
		// ...
		comment, err := post.Comments().Create(tx, params)
		if err != nil {
			return err
		}
		return mailers.CommentNotification(post, comment).DeliverLater(tx)
	})
	// ...
	ctx.Broadcast(routes.PostCommentsPath(post.ID))
	return ctx.Redirect(routes.PostPath(post.ID))
}
```

### Compiled HTML views

The [post view](blog/app/views/posts/show.html) shares its discussion with the comments page. Tram escapes values in context. Go checks field names, route helpers and arguments at compile time.

```html
{{ view Show(post models.Post, replies models.Discussion, filename string, signedIn bool, owner bool, uploadToken string) }}
{{ layout layouts.Page(post.Title) }}
<a href="{{ routes.PostsPath() }}">← All posts</a>
{{ if post.ReadingMinutes > 0 }}
  · {{ post.ReadingMinutes }} min read
{{ end }}
<h1>{{ post.Title }}</h1>
{{ render discussion(post, replies) }}
```

### Isolated, parallel tests

Each `apptest.New(t)` gets an isolated SQLite database or PostgreSQL schema. [`TestCreateComment`](blog/app/controllers/comments_test.go) loads two named fixtures and tries to override the parent on a typed route. It checks the saved reply, escaped HTML and exact message in the fake mail queue.

```go
func TestCreateComment(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	post := s.Fixtures().Post("first")
	other := s.Fixtures().Post("other")

	res := s.Post(routes.PostCommentsPath(post.ID), apptest.Form{
		"body":    "Hi <script>alert(1)</script>",
		"post_id": strconv.FormatInt(other.ID, 10),
	})

	comment := apptest.Last(s, post.Comments())
	res.AssertRedirect(routes.PostPath(post.ID))
	s.AssertEmailEnqueued(mailers.CommentNotification(post, comment))
	if comment.PostID != post.ID || comment.Body != "Hi <script>alert(1)</script>" {
		t.Fatalf("unexpected associated comment: %+v", comment)
	}
	page := s.Get(routes.PostPath(post.ID))
	page.AssertContains("Hi &lt;script&gt;alert(1)&lt;/script&gt;")
	page.AssertContains(post.Published())
	page.AssertContains(comment.Published())
	s.Get(routes.PostPath(other.ID)).AssertContains("No comments yet.")
}
```

## What’s in the box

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

* **Code generation replaces runtime magic.** Open a generated Go file to see how a request reaches its action.
* **One static binary.** The server, assets, workers and scheduler ship together without Node.js or cgo.
* **SQLite first, PostgreSQL native.** We test both engines and have committed to first-class MySQL support.
* **Sub-second Linux reloads.** [Every timed edit](REFERENCE.md#checks) on the reference blog must reach the HTTP response in under a second.
* **Recovery tools work during a broken build.** List routes, migrate and regenerate even when a controller won’t compile.

## Project layout

In the [blog module](blog/), you own the sources. Tram writes `db/schema.json` and `*_gen.go`. Commit them together.

```text
blog/
├── main.go                       # You own startup and commands
├── config/routes.go              # Public actions and permitted fields
├── db/
│   ├── migrate/                  # Your migrations
│   └── schema.json               # Generated schema dump
├── app/
│   ├── models/comment.go         # Your methods and validation
│   ├── models/*_gen.go           # Generated types and queries
│   ├── controllers/              # Actions and request tests
│   ├── views/*/*.html            # Your templates
│   ├── views/*/*_gen.go          # Generated views
│   ├── jobs/                     # Background work
│   └── mailers/                  # Messages
├── apptest/                      # Test harness (app_gen.go) and fixtures
├── routes/paths_gen.go           # Generated path helpers
└── internal/router/              # Generated router (router_gen.go)
```

Outside `tram dev`, run these commands from the app directory.

| After editing | Next step |
| --- | --- |
| A new or pending migration | `go tool tram db:migrate` |
| Routes or HTML views | `go tool tram generate` |
| Controller or model methods | Rebuild |

Use [`go tool tram generate --check`](REFERENCE.md#check-a-change-before-testing-it) on a clean checkout to detect stale output before running tests.

## Moving from Rails

Move one feature at a time without migrating the database or taking Rails offline. Start with a reader and test it before connecting to Rails.

```sh
go run github.com/tramhq/tram/cmd/tram@latest new --reader library
cd library
go tool tram routes
go tool tram generate --check
go tool tram test
```

[`db.OpenReader`](REFERENCE.md#read-an-existing-database) opens an existing SQLite file read-only. On PostgreSQL, give the reader a role with only the reads it needs. Keep writes in Rails and hand the route back if the two apps disagree.

[Replay 24 chapter links on SQLite and PostgreSQL](REFERENCE.md#moving-one-rails-feature), [compare a Writebook Markdown link](REFERENCE.md#follow-one-writebook-link) or [hand a title correction back to Rails](REFERENCE.md#hand-one-correction-back-to-rails).

## Documentation

| Source | What you’ll find |
| --- | --- |
| Live CLI and package docs | Inside your app, `go tool tram --help` and `go tool tram routes` use its pinned Tram version. For matching package docs, replace `...` in `go doc github.com/tramhq/tram/...` with a package name such as `db`. |
| [blog/](blog/) and [blog/README.md](blog/README.md) | Reference app tested on every commit and a starter guide for maintainers |
| [REFERENCE.md](REFERENCE.md) | Commands and runbooks for upgrades, backups, Rails handoffs, deployment and checks |
| [VISION.md](VISION.md) | Project goals, invariants and how decisions are made |
| [DECISIONS.md](DECISIONS.md) | Design choices, alternatives and evidence |
| [DEV_LOOP.md](DEV_LOOP.md) | Sub-second reload timings and measurements |
| [NEXT.md](NEXT.md) | Current roadmap and release goals |
| [openwiki/index.md](openwiki/index.md) | Generated source tour. This snapshot may lag behind rapid changes. |

## Contributing & security

Read [Contributing](CONTRIBUTING.md) before opening a pull request. [Report security issues privately](SECURITY.md). Tram is available under the [MIT License](LICENSE).

This public repository starts a fresh Git history. Earlier Tram commits, pull requests and CI logs remain private.

## The name

A tram is a small, self-contained vehicle that still runs on rails.
