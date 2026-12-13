# Tram roadmap

[Vision](VISION.md) · [Run the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](README.md#start-from-an-empty-directory) with Go. The app pins its own CLI. [Follow a request](README.md#find-the-action-behind-a-url) even if a controller won’t compile. |
| Inherited app | [Resume a draft](README.md#resume-a-private-draft), [filter saved posts](DECISIONS.md#d112-filter-saved-posts-before-paging) and [test two people signed in](README.md#keep-two-people-signed-in). |
| Operations | [Inspect migrations](README.md#inspect-migrations-before-applying-them), [stop during a reply](README.md#stop-a-linux-service) and [restore uploads](README.md#match-each-attachment-to-its-post). Switch back with [a draft](README.md#check-a-rollback-with-a-private-draft) or [a save and queued replies](README.md#check-a-rollback-with-saved-posts-and-queued-replies). |
| Rails | [Keep old addresses](README.md#choose-a-public-url-for-a-collection). [Read existing data](README.md#start-a-reader) without migrating. [Return a corrected title with its history](README.md#hand-one-correction-back-to-rails). |
| Next | [Change one post as the app grows](#try-next). Keep the edit under a second and protect unrelated code. |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore with a separate app and real distributed versions including a release candidate. Verify access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

Run `go -C blog tool tram generate --check`. Follow [Start from an empty directory](README.md#start-from-an-empty-directory) through `cd blog` only. Run `go tool tram generate scaffold Post title:string body:text` and `go tool tram db:migrate`. Start `go tool tram dev`, change the heading in `app/controllers/posts.go`, check `/posts` and stop the server.

Add a migration under `db/migrate`. Give it a new 14-digit UTC timestamp later than all the scaffolds. Use the filename without `.go` as the version in `db.Migration`. From the [reading time example](blog/db/migrate/2026121105_add_reading_minutes.go), reuse only `return m.AddInteger("posts", "reading_minutes")`. Run `go tool tram db:migrate` again, check for `ReadingMinutes int64` and run `go test -count=1 -run '^TestCreatePost$' ./app/controllers`. Copying the example’s older version passed on an existing database but failed on fresh SQLite and PostgreSQL databases because the posts table did not exist yet.

Repeat with 8, 32, 64 and 128 resources including Post. Before migrating, add enough unrelated scaffolds named Note01 through Note127 with the same fields as Post to reach each size. Look for lost edits, unrelated changes or a field of the wrong type. In the [first trial](DEV_LOOP.md#growing-one-generated-app), all five controller saves at 128 resources missed the one-second limit twice. Keep measuring save to HTTP separately from the focused test. Check stale output and recovery after a failed write before adopting a shortcut.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](README.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](README.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## What gets harder as the app grows?

Keep the [15-Minute App](VISION.md#10-v1-acceptance-benchmark-the-15-minute-app) running alongside the [15-Year-Old App](VISION.md#13-the-15-year-old-app). After the growth trial, test a burst of replies with [queued mail](jobs/serve.go) and a fixed connection budget. Check quieter accounts, interrupt a worker and measure recovery. For Rails, retire a temporary handoff and compare the next product change with the same change in a new Tram app.

## Evidence and open choices

* Verify the [four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging. Keep [WSL2 misses](DEV_LOOP.md#filtering-saved-posts-by-reply-availability) visible. Every Linux save must take less than a second.
* A [migration history](README.md#choose-a-migration-target) alone cannot identify which app owns the database. Keep it separate from the schema dump and SQLite journals.
* [The query surface](DECISIONS.md#d31-the-query-surface) remains open. Look for independent uses of [the same filter](DECISIONS.md#d96-find-a-post-by-part-of-its-title) before adding framework methods.
