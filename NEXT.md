# Tram roadmap

[Vision](VISION.md) · [Run the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](README.md#start-from-an-empty-directory) with a pinned CLI. [Keep a deleted story’s link and form from reaching another story](DECISIONS.md#d135-keep-a-saved-address-with-one-record). [Open the first page](DECISIONS.md#d128-open-the-first-page-when-the-address-appears) when the address appears. [Save twice while Go builds](README.md#save-and-refresh). [Follow a request](README.md#find-the-action-behind-a-url) with a broken controller. |
| Inherited app | [Merge migrations](README.md#check-merged-migrations), [upgrade generated models](README.md#upgrade-generated-models), [upgrade a table with replies and files](README.md#keep-older-links-valid-after-deletes), [keep replies out of post history](README.md#keep-the-post-history-accurate) and [test a job](README.md#test-a-job-without-building-the-web-pages) or [export](README.md#test-the-export-during-an-unrelated-edit) during an unrelated edit. |
| Growth | [Grow from one to 128 resources](DEV_LOOP.md#growing-with-a-versioned-dump). All 50 saves passed. At 128 the worst took 893 ms. The first test after migration took 2.78 s. [An extra count](DECISIONS.md#count-posts-still-waiting-for-a-first-reply) held up a guest on SQLite. |
| Operations | [Keep a guest reply during maintenance](README.md#keep-a-guest-reply-during-maintenance), [run two mail workers](README.md#time-a-quiet-editors-mail), [isolate a backup](README.md#when-the-backup-is-older-than-the-live-site), [upgrade with pending work](README.md#upgrade-a-worker-with-pending-jobs) and [switch back with queued mail](README.md#check-a-rollback-with-saved-posts-and-queued-replies). |
| Rails | [Read existing data](README.md#start-a-reader) without migrating. [Retire the guest switch and add the next chapter](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). [Return a corrected title with its history](README.md#hand-one-correction-back-to-rails). |
| Next | [Open a busy monthly archive](#try-next) without reading every title. |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore with a separate app and real distributed versions including a release candidate. Verify access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

```sh
go -C blog test -count=1 ./app/models/monthly -run '^TestArchiveRead$' -v
```

[The query test](blog/app/models/monthly/month_test.go) reads two February entries and at most two neighbors from six posts. Try a busy February and one followed by a large import just after midnight in March. Keep the [command](README.md#read-an-existing-database) complete. Keep the website to 20 links. Follow the older link after another post arrives. Count which rows reached the app on both pages. A trial stopped after 20 visible links but still took in 25,000 rows from PostgreSQL. Repeating a limited query on SQLite could sort the same March rows hundreds of times.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](README.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](README.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* Verify the [four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging. Keep [WSL2 misses](DEV_LOOP.md#filtering-saved-posts-by-reply-availability) visible. Every Linux save must take less than a second.
* [Check a long migration history](DECISIONS.md#d126-use-the-checked-migration-history). It records versions. It cannot establish ownership of a database or prove its schema matches the app.
* In a separate trial PostgreSQL examined 49,999 unrelated orders to find one customer’s latest order. Compare the generated [association queries](internal/generate/model.go.tmpl) with the blog’s [reply index](blog/db/migrate/2026121302_index_comments_by_post.go).
* [25 visible replies](README.md#check-the-work-behind-25-replies) can still cost thousands of unrelated reads. [Drain writers](README.md#upgrade-a-long-discussion) before building the index.
* In a [long discussion](blog/app/models/reply_page_test.go), inserting 25 backdated replies with new IDs displaced every live reply on the first page. Keeping history on separate pages survived an interrupted import and a switch back to the old app in a trial. The archive’s foreign key blocked a post deletion. No importer ships.
* [The query surface](DECISIONS.md#d31-the-query-surface) remains open. Look for independent uses of [the same filter](DECISIONS.md#d96-find-a-post-by-part-of-its-title) before adding framework methods.
