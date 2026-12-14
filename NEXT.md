# Tram roadmap

[Vision](VISION.md) · [Run the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](README.md#start-from-an-empty-directory) with a pinned CLI. [Find one customer’s orders](README.md#check-an-index-for-one-customer). [Keep a deleted story’s link and form from reaching another story](DECISIONS.md#d135-keep-a-saved-address-with-one-record). [Open the first page](DECISIONS.md#d128-open-the-first-page-when-the-address-appears) when the address appears. [Save twice while Go builds](README.md#save-and-refresh). [Submit a blank reply](DEV_LOOP.md#finish-a-validation-response-in-development) and see the error. [Follow a request](README.md#find-the-action-behind-a-url) with a broken controller. |
| Inherited app | [Merge migrations](README.md#check-merged-migrations), [upgrade generated models](README.md#upgrade-generated-models), [upgrade a table with replies and files](README.md#keep-older-links-valid-after-deletes), [keep replies out of post history](README.md#keep-the-post-history-accurate) and [test a job](README.md#test-a-job-without-building-the-web-pages) or [export](README.md#test-the-export-during-an-unrelated-edit) during an unrelated edit. |
| Growth | [Grow to 128 unrelated resources](DEV_LOOP.md#growing-with-controller-aliases). All 50 saves passed. With [three collections per parent](DEV_LOOP.md#editing-the-form-in-its-own-package), all 60 saves and 228 creation tests passed. The slowest edit took 884 ms. [An extra count](DECISIONS.md#count-posts-still-waiting-for-a-first-reply) held up a guest on SQLite. |
| Operations | [Read before a write](README.md#read-before-a-write), [reconnect after a broken stream](README.md#watch-replies-arrive), [keep a guest reply during maintenance](README.md#keep-a-guest-reply-during-maintenance), [time mail behind a burst](README.md#time-one-reply-behind-a-burst), [isolate a backup](README.md#when-the-backup-is-older-than-the-live-site), [upgrade with pending work](README.md#upgrade-a-worker-with-pending-jobs) and [switch back with queued mail](README.md#check-a-rollback-with-saved-posts-and-queued-replies). |
| Rails | [Read existing data](README.md#start-a-reader) without migrating. [Retire the guest switch and add the next chapter](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). [Interrupt a title correction and verify its history](README.md#hand-one-correction-back-to-rails). |
| Next | [Keep guests replying during a large import](#try-next). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore with a separate app and real distributed versions including a release candidate. Verify access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

```sh
go run ./internal/check pressure
```

[Run the guest workload](README.md#keep-replying-while-mail-is-stuck) on disposable data. A reply and its mail must survive a stopped worker. Now interrupt a second process filling missing reading times on an imported archive. Keep the guest traffic running through the restart.

In one trial with 32,000 posts on SQLite, short batches finished quickly but some readers waited over two seconds. Pausing between batches helped. Compare the same traffic with no maintenance, batches of 50 and the same batches with a pause. Fail the exercise if work never overlaps, any acknowledged reply or notification goes missing or an editor’s estimate changes. Keep [the blog’s existing meaning of zero](DECISIONS.md#d79-let-an-editor-supply-a-reading-time) outside the fixture.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](README.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](README.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* Verify the [four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging. Keep [WSL2 misses](DEV_LOOP.md#filtering-saved-posts-by-reply-availability) visible. Every Linux save must take less than a second.
* [Check a long migration history](DECISIONS.md#d126-use-the-checked-migration-history). It records versions. It cannot establish ownership of a database or prove its schema matches the app.
* [A customer index](README.md#check-an-index-for-one-customer) helps find one customer’s orders. [An unpaged list](internal/generate/seed/controller.tmpl) still loads every one of them. Paging reduced a 10,000-order response from over a megabyte to about 5 KiB in a trial. Opening history erased the unsent form in the same frame. Compare with [the blog’s separate history](DECISIONS.md#d122-keep-a-long-discussion-readable).
* [A busy archive](README.md#open-a-busy-monthly-archive) shows 20 links while its command exports every post. [Check each entry in order](DECISIONS.md#d141-read-a-whole-page-in-a-controller-test). The first page can still scan the table on both databases.
* [25 visible replies](README.md#check-the-work-behind-25-replies) can still cost thousands of unrelated reads. [Drain writers](README.md#upgrade-a-long-discussion) before building the index.
* In a [long discussion](blog/app/models/reply_page_test.go), inserting 25 backdated replies with new IDs displaced every live reply on the first page. Keeping history on separate pages survived an interrupted import and a switch back to the old app in a trial. The archive’s foreign key blocked a post deletion. No importer ships.
* [The query surface](DECISIONS.md#d31-the-query-surface) remains open. Look for independent uses of [the same filter](DECISIONS.md#d96-find-a-post-by-part-of-its-title) before adding framework methods.
