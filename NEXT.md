# Tram roadmap

[Vision](VISION.md) · [Run the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](README.md#start-from-an-empty-directory) with Go. The app pins its own CLI. [Open the first page](DECISIONS.md#d128-open-the-first-page-when-the-address-appears) when the address appears. [Check a rejected form](blog/README.md#check-a-rejected-form). [Check a scaffold Go skipped](README.md#find-a-scaffold-that-go-skipped). [Follow a request](README.md#find-the-action-behind-a-url) even if a controller won’t compile. |
| Inherited app | [Add a column](README.md#add-a-column-without-rebuilding-the-app), [resume a draft](README.md#resume-a-private-draft), [filter saved posts](DECISIONS.md#d112-filter-saved-posts-before-paging), [follow earlier replies](README.md#watch-replies-arrive) and [test two people signed in](README.md#keep-two-people-signed-in). |
| Operations | [Inspect migrations](README.md#inspect-migrations-before-applying-them), [restore uploads](README.md#match-each-attachment-to-its-post) and [switch back with saved posts and queued mail](README.md#check-a-rollback-with-saved-posts-and-queued-replies). [Keep replying while mail is stuck](README.md#keep-replying-while-mail-is-stuck), [upgrade with older jobs pending](README.md#upgrade-a-worker-with-pending-jobs), [keep unrelated schedules moving](README.md#keep-unrelated-schedules-moving) and [retire a schedule](README.md#retire-the-daily-digest). |
| Rails | [Read existing data](README.md#start-a-reader) without migrating. [Retire the guest switch and add the next chapter](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). [Return a corrected title with its history](README.md#hand-one-correction-back-to-rails). |
| Growth | [Test a job while a page is broken](README.md#test-a-job-without-building-the-web-pages). [One extra count](DECISIONS.md#count-posts-still-waiting-for-a-first-reply) held up a guest on SQLite. [Time a controller and view edit](README.md#time-the-same-edit-as-an-app-grows) with up to 128 resources. [Two runs passed all 100 saves](DEV_LOOP.md#live-saves-after-splitting-the-router) after [splitting router registration](DECISIONS.md#d116-register-each-resource-in-its-own-function). The first test after migration still takes nearly three seconds. |
| Next | [Protect open pages after a restore](#try-next). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore with a separate app and real distributed versions including a release candidate. Verify access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

```sh
go -C blog tool tram generate --check && go -C blog build -o blog .
```

[Verify a stopped backup](README.md#verify-a-backup) of the [standalone blog](README.md#deploy-one-file). Use disposable data and keep outgoing mail off. Leave a discussion open in Chrome with an unsent reply through an ordinary restart. Check the saved replies and submit the draft once.

Repeat the exercise with an **earlier snapshot** at a separate, isolated address. Rewinding data can reuse record numbers and go backwards in discussion revisions. Keep the old address offline. Check the old tab, another tab, saved links, mail and the restored records before considering a return to service. An old page must never save a reply on another story or lose the guest’s text.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](README.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](README.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* Verify the [four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging. Keep [WSL2 misses](DEV_LOOP.md#filtering-saved-posts-by-reply-availability) visible. Every Linux save must take less than a second.
* [Check a long migration history](DECISIONS.md#d126-use-the-checked-migration-history). It records versions. It cannot establish ownership of a database or prove its schema matches the app.
* [25 visible replies](README.md#check-the-work-behind-25-replies) can still cost thousands of unrelated reads. [Drain writers](README.md#upgrade-a-long-discussion) before building the index.
* In a [long discussion](blog/app/models/reply_page_test.go), inserting 25 backdated replies with new IDs displaced every live reply on the first page. Keeping history on separate pages survived an interrupted import and a switch back to the old app in a trial. The archive’s foreign key blocked a post deletion. No importer ships.
* An upgrade can work when a fresh install fails. Rename a parent migration while keeping a future version in its registration, then scaffold a child. [Scaffolds](internal/generate/scaffold.go) still order by file names. [Column additions](DECISIONS.md#d119-add-a-column-after-the-migrations-the-app-registered) can also confuse `links_to_posts.clicks` with `posts.clicks_to_links` in the same second.
* [The query surface](DECISIONS.md#d31-the-query-surface) remains open. Look for independent uses of [the same filter](DECISIONS.md#d96-find-a-post-by-part-of-its-title) before adding framework methods.
