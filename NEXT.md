# Tram roadmap

[Vision](VISION.md) · [Run the blog](REFERENCE.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Journey | What you can try on main |
| --- | --- |
| First afternoon | [Create a blog](REFERENCE.md#start-from-an-empty-directory), [check what a form saved](REFERENCE.md#check-what-the-scaffold-saved) and [use the pinned CLI](REFERENCE.md#run-a-command-from-a-subdirectory) even with a [broken controller](REFERENCE.md#find-the-action-behind-a-url). |
| Next maintainer | [Change a form](REFERENCE.md#give-a-form-its-own-fields), [check competing edits](REFERENCE.md#check-a-title-at-the-moment-of-the-write) and [keep the editor’s email consistent](REFERENCE.md#publish-while-the-editor-digest-runs) while someone publishes. |
| Production | [Follow a discussion on two servers](REFERENCE.md#keep-a-discussion-current-on-two-servers), [check a deployment](REFERENCE.md#check-the-deployed-blogs-migration-records), [upgrade a worker](REFERENCE.md#upgrade-a-worker-with-pending-jobs) and [retry a reply after a restore](REFERENCE.md#retry-an-accepted-reply-after-a-restore). |
| Moving from Rails | [Read existing data](REFERENCE.md#start-a-reader) without migrating. [Interrupt a title correction and switch back](REFERENCE.md#hand-one-correction-back-to-rails). [Reply during an import](REFERENCE.md#reply-during-a-rails-import). [Remove the temporary path](DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff). |
| Databases | SQLite is the default. PostgreSQL is supported. [Keep MySQL](DECISIONS.md#d147-keep-mysql-in-production) is a long-term commitment. Try the [native and Rails exercises](internal/check/testdata/mysql/). MySQL and Aurora MySQL remain unsupported. Neither is required for V1. |
| Next | [Keep the app’s version when a maintainer runs tram](#try-next). |
| Before [release](VISION.md#4-the-reference-app-the-golden-path-executable) | Prove install, deploy, upgrade and restore in a separate app with distributed versions including a release candidate. Check access, sessions, links, records and file bytes. [Earlier trials](DECISIONS.md#rehearse-an-upgrade-and-restore) used untagged commits. Drew approves release. |

## Try next

Which generator will edit your app? From the repository root run

```sh
go -C blog list -m github.com/tramhq/tram
go -C blog tool tram generate --check
```

Expect the checkout’s local replacement and a clean check. Now [start a disposable app](REFERENCE.md#start-from-an-empty-directory). Leave an [old CLI](https://github.com/tramhq/tram/commit/7ecde694adb97a70bc272eeed1f4463cb93c98f6) on the path while the app [updates](https://github.com/tramhq/tram/commit/2e1068e14aad26b5dee1f8030b589a84601d62c6). Compare `tram generate` and `go tool tram generate`. Check the test adapter, build and tests after each. Try a parent Go workspace that selects another app. Reject a command that silently writes the wrong files, changes databases or needs working controllers to recover.

## Which app goes where

* Keep the [blog](blog/) in its own module beside the framework and CLI. Change the app, generator and check together. For a [maintainer trial](AGENTS.md#how-i-run-tram), give a fresh reader the app, [its guide](blog/README.md), a feature request and the pinned dependency.
* Rehearse [upgrades](REFERENCE.md#upgrade-an-installed-app) locally with synthetic data. Drew decides on a new repository, hosting, spending and public access.
* For Rails, [replay 24 chapter links](internal/check/testdata/rails/) on both databases. [Try one real Writebook route](REFERENCE.md#follow-one-writebook-link) with synthetic data. Leave [unsupported reads](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes) with Rails.

## Evidence and open choices

* **Codebase growth.** Every Linux save must finish in under a second. [Repairing a test](DEV_LOOP.md#fixing-one-test-in-a-large-app) passed at 64 resources. [Changing a model](REFERENCE.md#change-a-date-and-a-validation-rule) missed at 64 and 128. [Moving one family](DEV_LOOP.md#sharing-a-rule-between-two-editions) left rollback problems.
* **Database work.** A page of [20 orders](DECISIONS.md#d160-read-one-page-of-invoices) or [25 replies](REFERENCE.md#check-the-work-behind-25-replies) can still scan thousands of unrelated records. The scaffold still uses `All`. [Count calls](REFERENCE.md#count-sql-calls-on-a-page) and [measure rows](REFERENCE.md#check-a-private-list-as-other-accounts-grow) separately.
* **Multiple copies.** [Returning to a saved search](REFERENCE.md#keep-a-saved-list-open) costs a read. [Cheaper signals](REFERENCE.md#notice-a-save-from-another-device) missed changes. [More mail senders](REFERENCE.md#compare-mail-senders-on-postgresql) can exhaust the relay. [One reply can still produce two emails](REFERENCE.md#lose-a-sender-after-the-relay-accepts-mail).
* **Upgrades.** [Migration history](DECISIONS.md#d126-use-the-checked-migration-history) alone cannot establish ownership or prove that the schema matches. [Compare installations](REFERENCE.md#compare-two-installations) and [recover a leftover model](REFERENCE.md#recover-a-model-after-a-partial-restore). Verify [all four Linux jobs](AGENTS.md#which-checks-to-expect) before and after merging.
