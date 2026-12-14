# Tram roadmap

[Vision](VISION.md) · [Run the blog](REFERENCE.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](REFERENCE.md#start-from-an-empty-directory) with a [pinned CLI](REFERENCE.md#run-a-command-from-a-subdirectory), [wait for an invoice](REFERENCE.md#wait-for-an-invoice-to-appear), [show a count](REFERENCE.md#show-how-many-comments-are-on-this-page), [repair a test while the app runs](REFERENCE.md#save-and-refresh) and [find an action](REFERENCE.md#find-the-action-behind-a-url) with a broken controller. |
| Inherited app | [Find an old order](REFERENCE.md#look-up-an-old-order), [count calls](REFERENCE.md#count-sql-calls-on-a-page) and [check work per page](REFERENCE.md#check-a-private-list-as-other-accounts-grow) on a saved list, [keep it open across two tabs](REFERENCE.md#keep-a-saved-list-open), [merge migrations](REFERENCE.md#check-merged-migrations), [upgrade generated models](REFERENCE.md#upgrade-generated-models) and [test one job](REFERENCE.md#test-a-job-without-building-the-web-pages) during an unrelated edit. |
| Growth | [Grow to 128 unrelated resources](DEV_LOOP.md#growing-with-controller-aliases). All 50 saves passed. [Compare the idle cost](DEV_LOOP.md#leaving-a-large-app-open) between saves. [Edit the shared form](REFERENCE.md#edit-a-post-with-three-child-collections) and [measure a test repair](DEV_LOOP.md#fixing-one-test-in-a-large-app). All 64 saves passed. In separate 128-resource trials a repair and a later view edit each exceeded one second. [An extra count](DECISIONS.md#count-posts-still-waiting-for-a-first-reply) held up a guest on SQLite. |
| Operations | [Keep serving guests during a backfill](REFERENCE.md#keep-serving-guests-during-a-backfill). On two servers [follow a discussion](REFERENCE.md#keep-a-discussion-current-on-two-servers), [measure overlap](REFERENCE.md#count-sql-across-reading-servers) and [read the same file](REFERENCE.md#read-an-upload-through-a-second-copy). [Read a cancellation](REFERENCE.md#read-a-cancellation-in-the-server-log) and [upgrade a worker with pending jobs](REFERENCE.md#upgrade-a-worker-with-pending-jobs). [Queue work for one post](REFERENCE.md#queue-work-for-one-post), [start a second worker](REFERENCE.md#start-another-copy-during-a-job) and [read while replies wait](REFERENCE.md#read-a-story-while-replies-wait). After a restore, [retry a reply](REFERENCE.md#retry-an-accepted-reply-after-a-restore) and [save a second story](REFERENCE.md#save-a-second-story-after-a-restore). |
| Rails | [Read existing data](REFERENCE.md#start-a-reader) without migrating. [Retire the guest switch and add the next chapter](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). [Interrupt a title correction and verify its history](REFERENCE.md#hand-one-correction-back-to-rails). |
| MySQL | [Check a URL](REFERENCE.md#check-a-database-url). [Keep the production database](DECISIONS.md#d147-keep-mysql-in-production). Try a [migration](internal/check/testdata/mysql/#interrupt-a-migration-and-save-a-reply), [invoice count](internal/check/testdata/mysql/#count-open-invoices) and [busy queue](internal/check/testdata/mysql/#publish-while-two-jobs-are-running). Move a [Rails read](internal/check/testdata/mysql/#read-a-rails-post-during-two-corrections), [keep an invoice link](internal/check/testdata/mysql/#follow-a-rails-invoice-link-across-the-signed-limit), [save the next invoice](internal/check/testdata/mysql/#save-a-rails-invoice-and-hand-the-next-back) and [retry a write](internal/check/testdata/mysql/#retry-a-guest-reply-across-the-handoff). MySQL and Aurora MySQL remain unsupported. Neither is required for V1. |
| Next | [Compare two installations that show the same versions](#try-next). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore with a separate app and real distributed versions including a release candidate. Verify access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

From the repository root with `TRAM_TEST_POSTGRES_URL` unset, run

```sh
go test -count=1 -v ./db -run '^TestMigrateAfterAnotherCommit$'
```

Expect the second author to be able to save “Station”. The [test](db/migrate_test.go) uses different versions. Now give two branches the *same* version and deploy them one at a time on disposable data. Let one require unique titles and the other require unique titles per author. Compare an upgrade with a fresh install of the second branch.

Can a new maintainer spot the difference before reopening the app? Check [status and the generated models](REFERENCE.md#check-merged-migrations) and try that second save on each copy. Compare the cost and coverage of a migration file check with testing the actual operation.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](REFERENCE.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](REFERENCE.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* Verify the [four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging. Keep [WSL2 misses](DEV_LOOP.md#filtering-saved-posts-by-reply-availability) visible. Every Linux save must take less than a second.
* [Check a long migration history](DECISIONS.md#d126-use-the-checked-migration-history). [Stop before the next pending step](DECISIONS.md#d170-stop-before-the-next-migration) when the count changes. Versions cannot establish ownership or prove the schema matches the app.
* [Paging one account](DECISIONS.md#d160-read-one-page-of-invoices) kept each response to 20 orders in a shop trial. The scaffold still uses `All`. Even with [a paired index](REFERENCE.md#check-an-index-for-one-customer), one link can [walk past 100,000 other orders](DECISIONS.md#try-a-returning-customer).
* [A busy archive](REFERENCE.md#open-a-busy-monthly-archive) shows 20 links while its command exports every post. [Check each entry in order](DECISIONS.md#d141-read-a-whole-page-in-a-controller-test). The first page can still scan the table on both databases.
* [25 visible replies](REFERENCE.md#check-the-work-behind-25-replies) can still cost thousands of unrelated reads. [Drain writers](REFERENCE.md#upgrade-a-long-discussion) before building the index.
* In a [long discussion](blog/app/models/reply_page_test.go), inserting 25 backdated replies with new IDs displaced every live reply on the first page. Keeping history on separate pages survived an interrupted import and a switch back to the old app in a trial. The archive’s foreign key blocked a post deletion. No importer ships.
* [The query surface](DECISIONS.md#d31-the-query-surface) remains open. Look for independent uses of [the same filter](DECISIONS.md#d96-find-a-post-by-part-of-its-title) before adding framework methods.
* [Compare one, two, four and eight copies](REFERENCE.md#compare-mail-senders-on-postgresql) on a dedicated PostgreSQL test database. With two slots at the local relay, eight copies drained the queue about as fast as four. [Stop one after acceptance](REFERENCE.md#lose-a-sender-after-the-relay-accepts-mail). A single saved reply can still produce two emails.
