# Tram roadmap

[Vision](VISION.md) · [Run the blog](REFERENCE.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Journey | What you can try on main |
| --- | --- |
| First afternoon | [Create a blog](REFERENCE.md#start-from-an-empty-directory), [check what a form saved](REFERENCE.md#check-what-the-scaffold-saved) and [check which copy Go selected](REFERENCE.md#check-which-copy-go-selected) even with a [broken controller](REFERENCE.md#find-the-action-behind-a-url). |
| Next maintainer | [Check pending jobs](REFERENCE.md#check-a-job-left-by-the-previous-version), [check an open form](REFERENCE.md#check-a-form-across-a-deployment), [check competing edits](REFERENCE.md#check-a-title-at-the-moment-of-the-write) and [keep the editor’s email consistent](REFERENCE.md#publish-while-the-editor-digest-runs) while someone publishes. |
| Production | [Follow a discussion on two servers](REFERENCE.md#keep-a-discussion-current-on-two-servers), [follow a reply back to a busy server](REFERENCE.md#start-a-fourth-copy-while-replies-wait), [find a delay](REFERENCE.md#find-out-why-a-reply-is-waiting), [check a deployment](REFERENCE.md#check-the-deployed-blogs-migration-records), [add a weekly job](REFERENCE.md#start-another-copy-during-a-job), [keep ready jobs moving](REFERENCE.md#keep-unrelated-schedules-moving) and [retry a reply after a restore](REFERENCE.md#retry-an-accepted-reply-after-a-restore). |
| Moving from Rails | [Read existing data](REFERENCE.md#start-a-reader) without migrating. [Interrupt a title correction and switch back](REFERENCE.md#hand-one-correction-back-to-rails). [Reply during an import](REFERENCE.md#reply-during-a-rails-import). [Remove the temporary path](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). |
| Databases | SQLite is the default. PostgreSQL is supported. [Keep MySQL](DECISIONS.md#d147-keep-mysql-in-production) is a long-term commitment. Try the [native and Rails exercises](internal/check/testdata/mysql/). MySQL and Aurora MySQL remain unsupported. Neither is required for V1. |
| Next | [Time a maintainer’s change to a shared rule](#try-next). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore in a separate app with distributed versions including a release candidate. Check access, sessions, links, records and file bytes. Submit open forms and finish pending work across upgrade and rollback. Check the result of each request before sending the next. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

Can the two editions of a journal share one validation rule in the usual models package and still show the change in under a second? Run the [two model edits](REFERENCE.md#change-a-date-and-a-validation-rule) on Linux by themselves.

```sh
go run ./internal/check modelgrowth
```

Expect both edits to miss the one-second limit at 64 and 128 resources. On a disposable copy, adapt [the 128-resource app](internal/check/related.go) to try [the maintainer’s approach](DEV_LOOP.md#changing-one-rule-for-two-editions). Let `PostParams.Validate` and `Post01Params.Validate` call one private function in `app/models/desks.go`. Save [the title rule](internal/check/modelgrowth.go) there. Repeat from the same starting point with a comment explaining it. Check that both editions reject “Go” and save “Run”. Time each save to the first changed HTTP response. A second or more, or different results in the two editions, would rule out recommending this as a fix.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](REFERENCE.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](REFERENCE.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* **Codebase growth.** Every Linux save must finish in under a second. [Repairing a test](DEV_LOOP.md#fixing-one-test-in-a-large-app) passed at 64 resources. [Changing a model](REFERENCE.md#change-a-date-and-a-validation-rule) missed at 64 and 128. [Two desks and an importer](DEV_LOOP.md#changing-one-rule-for-two-editions) shared a rule. Adding a comment with the edit still rebuilt 128 views.
* **Database work.** A page of [20 orders](DECISIONS.md#d160-read-one-page-of-invoices) or [25 replies](REFERENCE.md#check-the-work-behind-25-replies) can still scan thousands of unrelated records. The scaffold still uses `All`. [Count calls](REFERENCE.md#count-sql-calls-on-a-page) and [measure rows](REFERENCE.md#check-a-private-list-as-other-accounts-grow) separately.
* **Multiple copies.** [Returning to a saved search](REFERENCE.md#keep-a-saved-list-open) costs a read. [Cheaper signals](REFERENCE.md#notice-a-save-from-another-device) missed changes. [More mail senders](REFERENCE.md#compare-mail-senders-on-postgresql) can exhaust the relay. [One reply can still produce two emails](REFERENCE.md#lose-a-sender-after-the-relay-accepts-mail).
* **Upgrades.** [Migration history](DECISIONS.md#d126-use-the-checked-migration-history) alone cannot establish ownership or prove that the schema matches. [Compare installations](REFERENCE.md#compare-two-installations) and [recover a leftover model](REFERENCE.md#recover-a-model-after-a-partial-restore). Verify [all four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging.
