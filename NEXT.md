# Tram roadmap

[Vision](VISION.md) · [Run the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](README.md#start-from-an-empty-directory) with Go. The app pins its own CLI. [Follow a request](README.md#find-the-action-behind-a-url) even if a controller won’t compile. |
| Inherited app | [Resume a draft](README.md#resume-a-private-draft), [filter saved posts](DECISIONS.md#d112-filter-saved-posts-before-paging) and [test two people signed in](README.md#keep-two-people-signed-in). |
| Operations | [Inspect migrations](README.md#inspect-migrations-before-applying-them), [stop during a reply](README.md#stop-a-linux-service) and [restore uploads](README.md#match-each-attachment-to-its-post). Switch back with [a draft](README.md#check-a-rollback-with-a-private-draft) or [a save and queued replies](README.md#check-a-rollback-with-saved-posts-and-queued-replies). |
| Rails | [Keep old addresses](README.md#choose-a-public-url-for-a-collection). [Read existing data](README.md#start-a-reader) without migrating. [Return a corrected title with its history](README.md#hand-one-correction-back-to-rails). |
| Growth | [Time a controller and view edit](README.md#time-the-same-edit-as-an-app-grows) with up to 128 resources. [One save took 1,013 ms](DEV_LOOP.md#checking-both-headings-together). The first test after migration still takes nearly three seconds. |
| Next | [Give large apps more room under one second](#try-next). Then [keep replying while mail is stuck](#operate-the-blog). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore with a separate app and real distributed versions including a release candidate. Verify access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

Run `go run ./internal/check growth` by itself with a warm cache. The last miss spent 951 ms in `go build` and 17 ms in generation. Compare the [generated router](blog/internal/router/router_gen.go) with one registration function per resource. Keep the route order and permitted fields. Check the result on small apps too.

## Operate the blog

Run `go -C blog tool tram generate --check` and [check a rollback with saved posts and queued replies](README.md#check-a-rollback-with-saved-posts-and-queued-replies). That check drains ready mail. What happens when a worker stops in the middle of one delivery?

Use two authors and one post each. Give [the web app and mail worker](jobs/serve.go) one shared database connection. While local SMTP holds a delivery for the busy post, add several more replies and read and reply to the quiet post. Stop the process before the receiver accepts the first message. After restart, look for ready mail from both posts while the first message is still reserved. Check it arrives after the reservation expires. Compare baseline, steady traffic, burst and recovery on both databases. Count accepted replies and deliveries by post and body.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](README.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](README.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## What gets harder as the app grows?

Keep the [15-Minute App](VISION.md#10-v1-acceptance-benchmark-the-15-minute-app) running alongside the [15-Year-Old App](VISION.md#13-the-15-year-old-app). For Rails, retire a temporary handoff and compare the next product change with the same change in a new Tram app.

## Evidence and open choices

* Verify the [four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging. Keep [WSL2 misses](DEV_LOOP.md#filtering-saved-posts-by-reply-availability) visible. Every Linux save must take less than a second.
* A [migration history](README.md#choose-a-migration-target) alone cannot identify which app owns the database. Keep it separate from the schema dump and SQLite journals.
* [The query surface](DECISIONS.md#d31-the-query-surface) remains open. Look for independent uses of [the same filter](DECISIONS.md#d96-find-a-post-by-part-of-its-title) before adding framework methods.
