# Tram roadmap

[Vision](VISION.md) · [Run the blog](REFERENCE.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Journey | What you can try on main |
| --- | --- |
| First afternoon | [Start with `tram new`](README.md#quick-start) or [just Go](REFERENCE.md#start-from-an-empty-directory). [Follow a request](REFERENCE.md#find-the-action-behind-a-url) and [check what a form saved](REFERENCE.md#check-what-the-scaffold-saved). |
| Next maintainer | [Give a reader a way back](REFERENCE.md#give-a-reader-a-way-back), [add a calendar beside the news](REFERENCE.md#start-a-calendar-beside-the-news), [test one controller package](REFERENCE.md#test-the-archive-page-while-another-controller-is-broken) and [change a validation rule](REFERENCE.md#make-the-same-edits-in-a-separate-package). |
| Production | [Finish a reply on another server](REFERENCE.md#finish-a-reply-on-another-server), [keep jobs moving](REFERENCE.md#keep-unrelated-schedules-moving) and [restore a story while a migration waits](REFERENCE.md#restore-a-story-while-a-migration-waits). |
| Moving from Rails | [Read existing data](REFERENCE.md#start-a-reader), [hand a correction back](REFERENCE.md#hand-one-correction-back-to-rails), [keep the notices](REFERENCE.md#keep-notices-when-the-writer-changes) and [take over the schema](REFERENCE.md#start-tram-history-on-an-inherited-database). |
| Databases | SQLite is the default. PostgreSQL is supported. [MySQL and Aurora MySQL](DECISIONS.md#d147-keep-mysql-in-production) are long-term commitments. Both remain unsupported and outside V1 requirements. [Recover a migration on disposable MySQL](internal/check/testdata/mysql/#recover-the-editors-notes). |
| Next | [Keep a discussion summary current](#try-next). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deployment, upgrade and restore in an independent app using distributed versions including a release candidate. Check access, sessions, links, records and file bytes. Submit [open forms](REFERENCE.md#check-a-form-across-a-deployment), including [a changed question](REFERENCE.md#keep-a-reservation-across-rollback), and finish [pending work](REFERENCE.md#check-a-job-left-by-the-previous-version) in both directions. [Check the worker](REFERENCE.md#check-which-worker-will-run) and the result. Check each request before the next. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

An editor wants the latest reply and a count beside each story. A busy discussion gets a burst of replies. A quiet one gets a single reply. Does the editor see both changes after a worker restarts?

```sh
go -C blog tool tram generate --check
go -C blog test -count=1 -run '^TestDiscussionDigest$' ./app/jobs
```

Expect [the first story’s digest](blog/app/jobs/discussion_digest_test.go) to include the corrected title and two replies. In a disposable copy move the call that performs the first story’s job just above the creation of “A later reply”. Expect the check to fail with one reply.

Start with a direct query. Compare keeping a summary up to date with [jobs for one post](REFERENCE.md#queue-work-for-one-post). Accept another reply while a worker is writing the summary. Check what each reader sees and how long they wait with one server and with several. An empty queue with an old count is a failure. Keep [each notification](REFERENCE.md#finish-a-reply-on-another-server) separate.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](REFERENCE.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](REFERENCE.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* **Codebase growth.** [Try the same two edits](REFERENCE.md#change-a-date-and-a-validation-rule) in shared and separate packages. [Both edits missed](DEV_LOOP.md#changing-the-model-in-the-same-journal) at 64 and 128 resources in the shared package. [What changed with a package](DECISIONS.md#d224-add-a-calendar-without-moving-the-news) and [where it still misses](DEV_LOOP.md#adding-a-calendar-to-the-journal).
* **Database work.** [Test a scaffold on inherited tables](REFERENCE.md#test-an-inherited-database). A [small page](REFERENCE.md#check-the-work-behind-25-replies) can still scan thousands of rows. Count [page calls](REFERENCE.md#count-sql-calls-on-a-page), [writes in a model transaction](REFERENCE.md#count-calls-in-a-model-transaction) and [rows read](REFERENCE.md#check-a-private-list-as-other-accounts-grow) separately.
* **Several servers.** [Start another copy under load](REFERENCE.md#start-a-fourth-copy-while-replies-wait). One reply can still cause [two emails](REFERENCE.md#lose-a-sender-after-the-relay-accepts-mail). [Give the service a stable key](REFERENCE.md#change-the-mail-service).
* **Upgrades.** [Check the saved dump](REFERENCE.md#check-what-the-migration-program-saved), [compare installations](REFERENCE.md#compare-two-installations) and [recover a leftover model](REFERENCE.md#recover-a-model-after-a-partial-restore). [Migration history alone](DECISIONS.md#d126-use-the-checked-migration-history) cannot establish ownership or a matching schema. Check [all four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging.
