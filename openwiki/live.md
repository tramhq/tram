---
type: Reference
title: "Live discussions and caching"
description: "Trace a reply from submission to a browser update. Identify cache and privacy boundaries."
verified:
  - by: openwiki/0.9.0
    at: 2026-12-12T23:12:04.493Z
sources:
  - id: openwiki-source-025400f286ffff2f5161890e
    resource: repo://app/assets/streams.js
  - id: openwiki-source-47132b7c2a52f0df96adf3ae
    resource: repo://app/stream_test.go
  - id: openwiki-source-a0babfb2d7d6423a7d6916bc
    resource: repo://app/stream.go
  - id: openwiki-source-ff5dd6049311a0aa9dfc4b99
    resource: repo://blog/app/controllers/comments.go
  - id: openwiki-source-f83b5bdc85962867fa5d95c7
    resource: repo://blog/app/models/reply.go
  - id: openwiki-source-ec4d2f8e9ba308ca8797b53f
    resource: repo://blog/app/views/partials/discussion.html
  - id: openwiki-source-771a0b00fdc8ee589dd1431f
    resource: repo://blog/app/views/partials/replies.html
  - id: openwiki-source-0cab28868ccc92e15be3f733
    resource: repo://cache/fetch.go
generated: { by: "tram-batch", at: "2026-12-12T23:12:04.493Z" }
---

# Live discussions and caching

## The path of a reply

A reply starts in the form rendered by `blog/app/views/partials/discussion.html`. The form sits inside `<turbo-frame id="comments">` and posts its `body` textarea, which is marked `data-tram-draft`, to `routes.PostCommentsPath(post.ID)`.

`CommentsController.Create` in `blog/app/controllers/comments.go` handles the post inside `ctx.Transaction`. It does four things:

1. It loads the post with `models.Posts().FindForReply(tx, postID)`.
2. If `post.RepliesClosed` is set, it returns a local `closed` sentinel error.
3. Otherwise it creates the comment with `post.Comments().Create(tx, params)`.
4. It enqueues `mailers.CommentNotification(...).DeliverLater(tx)`, using the same transaction.

Only after the transaction succeeds does it call `ctx.Broadcast(routes.PostCommentsPath(post.ID))` and redirect to `routes.PostPath(post.ID)`. The failure branches re-render the discussion instead:

- **Closed replies:** the controller returns any error from `db.ValidateText(params.Body)`. If validation succeeds, it returns status 409 and echoes the draft.
- **`app.Invalid` errors:** it returns status 422 with the error message.
- **Any other error:** it is returned as-is.

## From broadcast to WebSocket message

`Broadcast` in `app/stream.go` carries no data. For each subscriber of the topic, it does a non-blocking send into a channel with a buffer of one. Signals therefore coalesce. In `TestStreamSnapshot` (`app/stream_test.go`), 100 broadcasts arrive during the first snapshot, yet the handler renders only two snapshots. The doc comment scopes the signal to "readers on this router" and says to call it after commit.

On the reading side, `<tram-stream src=...>` in the partial is defined in `app/assets/streams.js`. The element behaves as follows:

- It refuses cross-origin URLs, mismatched protocols, URLs with credentials, and URLs with a hash.
- It opens a `ws:` or `wss:` socket and hands it to Turbo via `connectStreamSource`.
- On close, it reconnects with a delay that starts at 250 ms and doubles up to 8000 ms.
- It stops on `pagehide` and restarts on a persisted `pageshow`.

The socket hits `CommentsController.Index`. When `ctx.StreamRequested()` is true (a GET carrying an `Upgrade: websocket` header), `Index` calls `ctx.StreamUpdates` with a topic chosen on the server. Its snapshot function builds the updates:

- It always returns an update for `post.RepliesID()`, rendered with `partials.Replies`.
- It adds an attachment update only when `file.Name` is non-empty. Per the `Update` docs, omitting an update leaves the element alone, while sending empty `Content` clears it.

`StreamUpdates` then runs the connection:

- It subscribes to the topic, and subscribing queues one pending signal, so the first snapshot is sent right away.
- It pings every 30 seconds.
- On each signal it sends one WebSocket message containing a `<turbo-stream action="update">` element for each target.
- Any snapshot or render error closes the stream without sending a partial message (`TestStreamSnapshotFailure`).
- Targets are escaped; the tests show `onload` injection attempts rendered as `&#34;`.

## Ordering in the browser

A redirected frame response and a stream snapshot can arrive in either order. `blog/app/views/partials/replies.html` wraps the replies in `data-tram-revision="{{ replies.Revision }}"`. The container div in `discussion.html` carries `data-tram-versioned`.

`streams.js` hooks `turbo:before-stream-render` and `turbo:before-frame-render`. Its `keepCurrent` check keeps the existing list when the current revision is numeric and either the incoming revision is missing or older-or-equal.

During a frame render, the script also preserves unsent edits in a `data-tram-draft` textarea. It only does this when the field's value differs from what was submitted.

## Cache boundary

`Post.PublicReplies` in `blog/app/models/reply.go` calls `cache.FetchVersioned` with key `setup.Discussion.Key(p.ID, "public-replies-v1")` and a 10-minute TTL. `cache/fetch.go` sets the rules for this cache:

- **Shared data only:** cached values must be safe to share across all readers of the key and must survive a JSON round trip.
- **Pools only:** only `*sql.DB` and `*db.Database` use the cache. Transactions and custom executors bypass it and yield an empty revision.
- **Revision checks:** the revision is read before loading and re-checked afterwards, with at most one retry. A second change yields an empty revision.
- **Separate namespace:** versioned entries are stored under a `verified/` prefix, apart from plain `Fetch`.
- **Size limit:** payloads over 128 KiB of JSON simply cost a cache miss.

An empty revision makes the client treat the snapshot as unordered. If you change the shape of `Reply`, change the `public-replies-v1` namespace, as the `Group.Key` comment instructs.

## Privacy boundary

- **Public data only.** The stream is documented as carrying "complete public updates", and the cached projection is shared across readers. Never put per-user fields into `Reply` or the snapshot.
- **Authorization.** The `StreamRequested` doc says to authorize the resource as for a normal GET before streaming. `Index` as shown only calls `models.Posts().Find`, so verify that is sufficient for your posts.
- **Origin check.** `StreamUpdates` returns `Forbidden` unless there is exactly one `Origin` header equal to scheme plus host. The scheme is `http://` only for loopback HTTP. `TestStreamOrigin` covers the rejection cases.
- **Read-only socket.** Clients cannot publish data or switch topics over an open stream.
- **No caching of drafts.** Full discussion renders call `ctx.NoStore()`, which matters because the 409 response echoes the user's draft. Draft textareas use `autocomplete="off"`, and only explicitly marked `data-tram-draft` fields follow a frame submission.

## In this guide

- [Run the reference blog](quickstart.md)
