---
type: Reference
title: "Trace a post request"
description: "Follow a post from its route through the controller, model and compiled view. Show how to change it and test it."
verified:
  - by: openwiki/0.9.0
    at: 2026-12-12T23:12:04.493Z
sources:
  - id: openwiki-source-d2366744d34084f00af1f67b
    resource: repo://app/http.go
  - id: openwiki-source-6a93884c00e68549327ac90d
    resource: repo://apptest/session.go
  - id: openwiki-source-c5b3824cb4dd1f7166edebf9
    resource: repo://blog/app/controllers/posts.go
  - id: openwiki-source-dd707be883042cca63392fa4
    resource: repo://blog/app/models/post.go
  - id: openwiki-source-4a98225c6d742b4b289091c3
    resource: repo://blog/app/views/posts/show.html
  - id: openwiki-source-71191955da32386d2b1404e2
    resource: repo://blog/config/routes.go
  - id: openwiki-source-b35c781afef76d3268df5bd8
    resource: repo://view/view.go
generated: { by: "tram-batch", at: "2026-12-12T23:12:04.493Z" }
---

# Trace a post request

## The route entry

Everything for a blog post starts at one line in `blog/config/routes.go`:

```go
{Name: "posts", Root: true, Only: route.Index | route.Show | route.Create, Permit: []string{"title", "body", "byline", "reading_minutes"}},
```

`Only` limits the resource to three actions: `Index`, `Show` and `Create`. `Permit` lists the form fields that `Create` may bind. `Root: true` is documented in the file comment as redirecting `/` to the collection. The controller and views build links with generated helpers such as `routes.PostsPath()` and `routes.PostPath(id)` rather than literal URLs.

## Creating a post: `PostsController.Create`

In `blog/app/controllers/posts.go`, `Create` receives an already bound `models.PostParams`:

1. `auth.Require(ctx)` must succeed. The controller then sets `params.AuthorID = session.ID`, so the author never comes from the form.
2. `models.Posts().Create(ctx, params)` saves the post. The model validation in `blog/app/models/post.go` rejects a blank title or body (`"A title and body are required."`) and negative `ReadingMinutes` (`"Reading minutes cannot be negative."`), both via `db.Invalid`.
3. On an `app.Invalid` error, if the submitted title, byline and body pass `db.ValidateText`, the action rebuilds the index data, copies the message and draft, and re-renders `posts.Index` with HTTP 422. It re-reads `reading_minutes` from the raw form because, per the comment, the bound integer loses blanks, a leading plus and leading zeros.
4. On success it calls `ctx.Redirect(routes.PostPath(post.ID))`. In `app/http.go`, `Redirect` uses `http.StatusSeeOther` (303).

Any other error is returned. `Router.Handle` in `app/http.go` turns it into a status: `sql.ErrNoRows` and an invalid id become 404, `Unauthorized` 401, `Forbidden` 403, `Invalid` 422. Anything unrecognised is logged by route pattern only and answered with 500.

## Showing a post: `PostsController.Show`

`Show(ctx, id int64)` loads the post with `models.Posts().Find`, then its public replies, attachment info and the current session. It derives two flags:

- `owner := post.OwnedBy(session.ID)`. `OwnedBy` returns false for an empty account ID, so signed-out readers are never owners.
- `uploadToken` is set to the session form token only when the reader owns the post and no file is attached yet.

It then returns `ctx.HTML(posts.Show(post, replies, file.Name, session.ID != "", owner, uploadToken))`. `HTMLStatus` renders the complete page before writing the status, so a rendering error can still become a proper error response.

## The compiled view

`blog/app/views/posts/show.html` opens with a function declaration that must match the controller call:

```
{{ view Show(post models.Post, replies models.Discussion, filename string, signedIn bool, owner bool, uploadToken string) }}
{{ layout layouts.Page(post.Title) }}
```

The template calls model methods directly: `post.PublishedDate()` for the `datetime` attribute and `post.Published()` for display (formatted `2 Jan 2006` in UTC). It prints `· N min read` only when `post.ReadingMinutes > 0`, the byline only when non-empty, owner-only links for corrections and reply settings, and the upload form only when `uploadToken` is non-empty.

The package doc in `view/view.go` explains the workflow: run `go tool tram generate` after editing the HTML, and `go tool tram test` to regenerate and test. Go checks both branches of each `if` at compile time and reports bad fields and argument types at their HTML source lines. Ordinary expressions accept strings and `int64` values and are escaped for their HTML context.

## Making a change

Suppose the product now needs a reading-time cap. This changes existing behavior. Start with `TestReadingMinutes` in `blog/app/controllers/reading_minutes_test.go`. It currently expects the maximum signed 64-bit integer to save, redirect and display. Replace that success case with the new upper bound and add a failure case just above it.

- Add the rule to `PostParams.Validate` in `blog/app/models/post.go`, returning `db.Invalid(...)` like the existing checks.
- Nothing in the controller needs to change. `Create` already turns an `app.Invalid` into a 422 re-render with `data.Message = invalid.Error()`.
- If you also change wording in `show.html` (for example the `min read` text), run `go tool tram generate` so the compiled `posts.Show` is updated.

Adding a new form field is wider. It needs the `Permit` list in `blog/config/routes.go`, the params type, validation and the view.

## Testing it

`apptest/session.go` drives the real router against an isolated database per test (`apptest.New(t, router, ...)`). Useful pieces for this path:

- `s.Post(path, form)` and `s.Get(path)` send requests and keep cookies in a jar.
- `Create` calls `auth.Require`, so sign the session in first. `UseFormToken` makes later posts include the `_csrf` token, unless the form sets `_csrf` explicitly.
- `s.Post(...).AssertRedirect(path)` checks for a 303 and an exact `Location`, which matches the success path.
- `AssertStatus(422)` returns a copy you can inspect, for example with `AssertContains` for the validation message. Other page helpers expect 200 by default.
- `apptest.Last(s, query)` fetches the most recent record from a query type that implements `Last`.

A test outline for the new rule: sign in, post an over-limit `reading_minutes` to `routes.PostsPath()`, call `AssertStatus(422)` and look for your message. The index view in `blog/app/views/posts/index.html` renders `data.Message` in an alert. Then post a valid form and call `AssertRedirect`. Run the suite with `go tool tram test`.

## In this guide

- [Run the reference blog](quickstart.md)
