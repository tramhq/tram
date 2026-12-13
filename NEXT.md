# Tram roadmap

[Vision](VISION.md) · [Run the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](README.md#start-from-an-empty-directory) with Go. The app pins its own CLI. [Check a rejected form](blog/README.md#check-a-rejected-form). [Check a scaffold Go skipped](README.md#find-a-scaffold-that-go-skipped). [Follow a request](README.md#find-the-action-behind-a-url) even if a controller won’t compile. |
| Inherited app | [Add a column](README.md#add-a-column-without-rebuilding-the-app), [resume a draft](README.md#resume-a-private-draft), [filter saved posts](DECISIONS.md#d112-filter-saved-posts-before-paging), [follow earlier replies](README.md#watch-replies-arrive) and [test two people signed in](README.md#keep-two-people-signed-in). |
| Operations | [Inspect migrations](README.md#inspect-migrations-before-applying-them), [restore uploads](README.md#match-each-attachment-to-its-post) and [switch back with saved posts and queued mail](README.md#check-a-rollback-with-saved-posts-and-queued-replies). [Keep replying while mail is stuck](README.md#keep-replying-while-mail-is-stuck), [upgrade with older jobs pending](README.md#upgrade-a-worker-with-pending-jobs) and [retire a schedule](README.md#retire-the-daily-digest). |
| Rails | [Read existing data](README.md#start-a-reader) without migrating. [Retire the guest switch and add the next chapter](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). [Return a corrected title with its history](README.md#hand-one-correction-back-to-rails). |
| Growth | [Test a job while a page is broken](README.md#test-a-job-without-building-the-web-pages). [Time a controller and view edit](README.md#time-the-same-edit-as-an-app-grows) with up to 128 resources. [Two runs passed all 100 saves](DEV_LOOP.md#live-saves-after-splitting-the-router) after [splitting router registration](DECISIONS.md#d116-register-each-resource-in-its-own-function). The first test after migration still takes nearly three seconds. |
| Next | [Trust the migration result](#try-next) on an inherited database. |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore with a separate app and real distributed versions including a release candidate. Verify access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

```sh
go test -count=1 ./db -run 'Test(InvalidHistory|MigrationRetry|MigrateMissingAppVersion)$'
```

Protect an upgrade after a partial restore. On a disposable database add a trigger that silently skips an insert into [Tram’s migration history](db/migrate.go). Add an index to a table with saved rows and inspect [status](README.md#inspect-migrations-before-applying-them). Today migration can report success with an index in place and the same version pending. Refuse before making changes and prove a normal retry keeps the rows. Check a long history separately. An unchanged database with 1,000 applied versions currently opens 1,000 transactions after reading the entire history.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](README.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](README.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* Verify the [four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging. Keep [WSL2 misses](DEV_LOOP.md#filtering-saved-posts-by-reply-availability) visible. Every Linux save must take less than a second.
* A [migration history](README.md#choose-a-migration-target) alone cannot identify which app owns the database. Keep it separate from the schema dump and SQLite journals.
* [25 visible replies](README.md#check-the-work-behind-25-replies) can still cost thousands of unrelated reads. [Drain writers](README.md#upgrade-a-long-discussion) before building the index.
* [The query surface](DECISIONS.md#d31-the-query-surface) remains open. Look for independent uses of [the same filter](DECISIONS.md#d96-find-a-post-by-part-of-its-title) before adding framework methods.
