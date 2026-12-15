# Tram roadmap

[Vision](VISION.md) · [Run the blog](REFERENCE.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Journey | What you can try on main |
| --- | --- |
| First afternoon | [Start with `tram new`](README.md#quick-start) or [just Go](REFERENCE.md#start-from-an-empty-directory), [check what a form saved](REFERENCE.md#check-what-the-scaffold-saved) and [check which copy Go selected](REFERENCE.md#check-which-copy-go-selected) even with a [broken controller](REFERENCE.md#find-the-action-behind-a-url). |
| Next maintainer | [Test the archive](REFERENCE.md#test-the-archive-page-while-another-controller-is-broken) or [add citations](REFERENCE.md#add-citations-while-another-controller-is-broken) while another controller is broken, [share a source](REFERENCE.md#cite-one-source-from-two-posts), [upgrade an old story](REFERENCE.md#test-a-migration-with-existing-rows), [check pending jobs](REFERENCE.md#check-a-job-left-by-the-previous-version), [check an open form](REFERENCE.md#check-a-form-across-a-deployment), [try a new reply field](REFERENCE.md#check-a-new-reply-field), [check competing edits](REFERENCE.md#check-a-title-at-the-moment-of-the-write) and [keep the editor’s email consistent](REFERENCE.md#publish-while-the-editor-digest-runs) while someone publishes. |
| Production | [Follow a discussion on two servers](REFERENCE.md#keep-a-discussion-current-on-two-servers), [finish a reply on another copy](REFERENCE.md#finish-a-reply-on-another-server), [see a reply on two busy servers](REFERENCE.md#start-a-fourth-copy-while-replies-wait), [switch editions](REFERENCE.md#switch-editions-with-a-warm-discussion), [find a delay](REFERENCE.md#find-out-why-a-reply-is-waiting), [check a deployment](REFERENCE.md#check-the-deployed-blogs-migration-records), [add a weekly job](REFERENCE.md#start-another-copy-during-a-job), [keep ready jobs moving](REFERENCE.md#keep-unrelated-schedules-moving) and [retry a reply after a restore](REFERENCE.md#retry-an-accepted-reply-after-a-restore). |
| Moving from Rails | [Read existing data](REFERENCE.md#start-a-reader) without migrating. [Interrupt a title correction and switch back](REFERENCE.md#hand-one-correction-back-to-rails). [Keep the notices](REFERENCE.md#keep-notices-when-the-writer-changes) and [add a reason](REFERENCE.md#record-why-a-title-changed). [Reply during an import](REFERENCE.md#reply-during-a-rails-import). [Remove the temporary path](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). |
| Databases | SQLite is the default. PostgreSQL is supported. [Check the schema on reconnect](REFERENCE.md#keep-the-same-startup-options-on-reconnect) and [interrupt a generated insert](REFERENCE.md#check-a-generated-create). [Keep MySQL](DECISIONS.md#d147-keep-mysql-in-production) is a long-term commitment. Try the [native and Rails exercises](internal/check/testdata/mysql/) or [regenerate a reply](internal/check/testdata/mysql/#regenerate-a-reply). MySQL and Aurora MySQL remain unsupported. Neither is required for V1. |
| Next | [Check what happens when a reader starts a transaction](#try-next). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore in a separate app with distributed versions including a release candidate. Check access, sessions, links, records and file bytes. Submit open forms and finish pending work across upgrade and rollback. Check the result of each request before sending the next. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

Does opening a transaction change what a reader can write? [Try two connections and their replacements](db/reader_test.go).

```sh
go test -count=1 -run '^TestOpenReader$' ./db
```

Expect ordinary writes to fail on SQLite and PostgreSQL. Now try the same operation through `Begin` and through a library that checks migration status. Verify the tables afterward. Test with an isolated owner and with a reader limited to `SELECT`. Keep ordinary writers working.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](REFERENCE.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](REFERENCE.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* **Codebase growth.** Every Linux save must finish in under a second. [Repairing a test](DEV_LOOP.md#fixing-one-test-in-a-large-app) passed at 64 resources. [Change a form](REFERENCE.md#explain-a-rejected-story-on-one-desk) at 192. [Changing a model](DEV_LOOP.md#changing-the-model-in-the-same-journal) still missed at 64 and 128. A [private move](DECISIONS.md#editing-a-model-across-desks) reduced the rebuild but broke a downgrade. [Two desks and an importer](REFERENCE.md#share-a-rule-with-an-import-preview) can share a rule. A [comment on its public function](DEV_LOOP.md#editing-a-shared-title-rule) rebuilt 128 views.
* **Database work.** A [scaffold after retiring Rails](DECISIONS.md#d216-keep-a-reason-for-a-title-correction) needs the inherited tables in its fresh test database. [Time a fresh test database](REFERENCE.md#time-a-fresh-sqlite-test-database) as migrations accumulate. A page of [20 orders](DECISIONS.md#d160-read-one-page-of-invoices) or [25 replies](REFERENCE.md#check-the-work-behind-25-replies) can still scan thousands of unrelated records. [Add payments after paging invoices](REFERENCE.md#add-payments-after-paging-invoices). The scaffold still uses `All`. [Count calls](REFERENCE.md#count-sql-calls-on-a-page) and [measure rows](REFERENCE.md#check-a-private-list-as-other-accounts-grow) separately.
* **Multiple copies.** [Returning to a saved search](REFERENCE.md#keep-a-saved-list-open) costs a read. [Cheaper signals](REFERENCE.md#notice-a-save-from-another-device) missed changes. [More mail senders](REFERENCE.md#compare-mail-senders-on-postgresql) can exhaust the relay. [One reply can still produce two emails](REFERENCE.md#lose-a-sender-after-the-relay-accepts-mail). [Give the service a stable key](REFERENCE.md#change-the-mail-service).
* **Upgrades.** [Jobs alone](REFERENCE.md#choose-a-migration-target) cannot justify migrating an existing `books` table. [Migration history](DECISIONS.md#d126-use-the-checked-migration-history) alone cannot establish ownership or prove that the schema matches. [Compare installations](REFERENCE.md#compare-two-installations) and [recover a leftover model](REFERENCE.md#recover-a-model-after-a-partial-restore). Verify [all four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging.
