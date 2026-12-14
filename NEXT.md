# Tram roadmap

[Vision](VISION.md) · [Run the blog](REFERENCE.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](REFERENCE.md#start-from-an-empty-directory) with a pinned CLI. [Find one customer’s orders](REFERENCE.md#check-an-index-for-one-customer). [Keep a deleted story’s link and form from reaching another story](DECISIONS.md#d135-keep-a-saved-address-with-one-record). [Open the first page](DECISIONS.md#d128-open-the-first-page-when-the-address-appears) when the address appears. [Save twice while Go builds](REFERENCE.md#save-and-refresh). [Submit a blank reply](DEV_LOOP.md#finish-a-validation-response-in-development) and see the error. [Follow a request](REFERENCE.md#find-the-action-behind-a-url) with a broken controller. |
| Inherited app | [Count SQL calls on a saved list](REFERENCE.md#count-sql-calls-on-a-page), [merge migrations](REFERENCE.md#check-merged-migrations), [upgrade generated models](REFERENCE.md#upgrade-generated-models), [upgrade a table with replies and files](REFERENCE.md#keep-older-links-valid-after-deletes), [keep replies out of post history](REFERENCE.md#keep-the-post-history-accurate) and [test a job](REFERENCE.md#test-a-job-without-building-the-web-pages) or [export](REFERENCE.md#test-the-export-during-an-unrelated-edit) during an unrelated edit. |
| Growth | [Grow to 128 unrelated resources](DEV_LOOP.md#growing-with-controller-aliases). All 50 saves passed. With [three collections per parent](DEV_LOOP.md#editing-the-form-in-its-own-package), all 60 saves and 228 creation tests passed. The slowest edit took 884 ms. [An extra count](DECISIONS.md#count-posts-still-waiting-for-a-first-reply) held up a guest on SQLite. |
| Operations | [Queue a digest on publication](REFERENCE.md#queue-a-digest-when-a-draft-is-published), [pause a backfill between batches](REFERENCE.md#keep-serving-guests-during-a-backfill), [read before a write](REFERENCE.md#read-before-a-write), [reconnect after a broken stream](REFERENCE.md#watch-replies-arrive), [retry a guest reply](REFERENCE.md#retry-a-guest-reply), [keep a draft during maintenance](REFERENCE.md#keep-a-guest-reply-during-maintenance), [time mail behind a burst](REFERENCE.md#time-one-reply-behind-a-burst), [isolate a backup](REFERENCE.md#when-the-backup-is-older-than-the-live-site), [upgrade with pending work](REFERENCE.md#upgrade-a-worker-with-pending-jobs) and [switch back with queued mail](REFERENCE.md#check-a-rollback-with-saved-posts-and-queued-replies). |
| Rails | [Read existing data](REFERENCE.md#start-a-reader) without migrating. [Retire the guest switch and add the next chapter](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). [Interrupt a title correction and verify its history](REFERENCE.md#hand-one-correction-back-to-rails). |
| MySQL | [Check a URL](REFERENCE.md#check-a-database-url). [Keep the production database](DECISIONS.md#d147-keep-mysql-in-production). Try a [migration](internal/check/testdata/mysql/#interrupt-a-migration-and-save-a-reply), [invoice count](internal/check/testdata/mysql/#count-open-invoices) and [busy queue](internal/check/testdata/mysql/#publish-while-two-jobs-are-running). Move a [Rails read](internal/check/testdata/mysql/#read-a-rails-post-during-two-corrections) and [retry a write](internal/check/testdata/mysql/#retry-a-guest-reply-across-the-handoff). MySQL and Aurora MySQL remain unsupported. Neither is required for V1. |
| Next | [Deliver one public reply to 96 readers](#try-next). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore with a separate app and real distributed versions including a release candidate. Verify access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

```sh
go -C blog test -count=1 -v ./app/controllers -run '^TestGuestReplyDelivery$'
```

Expect a new reply and at most four more SQL calls when one guest is watching. [Count until the update arrives](REFERENCE.md#count-sql-through-delivery). Try eight readers, then 96. Finish all the opening reads first. Keep the extra work at the cost of one public refresh for the same discussion on one router. Check the attachment too. A fresh connection must see a direct edit even if nobody sent a notification.

In an [earlier blog](https://github.com/tramhq/tram/blob/7ecde694adb97a70bc272eeed1f4463cb93c98f6/blog/app/controllers/comments.go) one reader added four calls. With 96 the cost reached 268 on SQLite and 284 on PostgreSQL. Reject any design that shares a reader’s private form, retains updates after delivery or makes a new reader wait for an older stalled read. Recheck [the browser](REFERENCE.md#watch-replies-arrive) with `go run ./internal/check live`.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](REFERENCE.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](REFERENCE.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* Verify the [four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging. Keep [WSL2 misses](DEV_LOOP.md#filtering-saved-posts-by-reply-availability) visible. Every Linux save must take less than a second.
* [Check a long migration history](DECISIONS.md#d126-use-the-checked-migration-history). It records versions. It cannot establish ownership of a database or prove its schema matches the app.
* [A customer index](REFERENCE.md#check-an-index-for-one-customer) helps find one customer’s orders. [An unpaged list](internal/generate/seed/controller.tmpl) still loads every one of them. Paging reduced a 10,000-order response from over a megabyte to about 5 KiB in a trial. Opening history erased the unsent form in the same frame. Compare with [the blog’s separate history](DECISIONS.md#d122-keep-a-long-discussion-readable).
* [A busy archive](REFERENCE.md#open-a-busy-monthly-archive) shows 20 links while its command exports every post. [Check each entry in order](DECISIONS.md#d141-read-a-whole-page-in-a-controller-test). The first page can still scan the table on both databases.
* [25 visible replies](REFERENCE.md#check-the-work-behind-25-replies) can still cost thousands of unrelated reads. [Drain writers](REFERENCE.md#upgrade-a-long-discussion) before building the index.
* In a [long discussion](blog/app/models/reply_page_test.go), inserting 25 backdated replies with new IDs displaced every live reply on the first page. Keeping history on separate pages survived an interrupted import and a switch back to the old app in a trial. The archive’s foreign key blocked a post deletion. No importer ships.
* [The query surface](DECISIONS.md#d31-the-query-surface) remains open. Look for independent uses of [the same filter](DECISIONS.md#d96-find-a-post-by-part-of-its-title) before adding framework methods.
* **Future pressure test.** Set `TRAM_TEST_POSTGRES_URL` to a [dedicated test database](REFERENCE.md#checks) and run [`go run ./internal/check burst`](REFERENCE.md#time-one-reply-behind-a-burst) for the one-worker baseline. We still need to repeat the burst with two copies of the blog sharing PostgreSQL. Compare mail delivered per second, database work and Quiet’s wait. Stop one copy after it claims a job. Can the survivor deliver the pending mail? A saved reply missing on the other copy or a queue that never drains would break the promise.
