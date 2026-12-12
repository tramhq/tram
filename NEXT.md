# Tram roadmap

[Vision](VISION.md) · [Try the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| On main | [Build and run the blog](README.md#run-the-reference-blog). [Publish with a file](README.md#who-can-publish), [follow replies](README.md#watch-replies-arrive), [preview mail](README.md#preview-a-notification) and [replace the container](README.md#verify-live-updates-and-container-replacement). [Check someone else’s change](README.md#check-a-change-before-testing-it) and [edit the blog](README.md#save-and-refresh) without scanning the default upload store. |
| Check it yourself | [Test the blog](README.md#test-the-blog-from-source) on SQLite without installing a CLI. From the root, run `go test ./db -run TestSQLiteOutputCollision` to check that [a conflicting schema dump](README.md#choose-a-migration-target) leaves existing data untouched. |
| In the blog | [Resume one private draft](README.md#resume-a-private-draft) per author. [Publish the reviewed revision](README.md#publish-the-saved-draft) once, even with two tabs open. [Switch to the earlier binary](README.md#check-a-rollback-with-a-private-draft) and back. |
| Try an upgrade | [Correct a rejected field](README.md#recover-after-a-failed-migration) and retry the version. Exercise the same migrations on a fresh database. [Earlier versions stay committed](DECISIONS.md#d92-retry-a-rejected-migration). |
| Recovery | [Retry a notification](README.md#deliver-queued-mail) after a worker fails to read the queued message. Check the [reservation and retry boundaries](DECISIONS.md#retry-mail-after-an-interrupted-read). |
| Model names | With `posts` already present, [retry a conflicting migration](DECISIONS.md#d93-reserve-generated-package-names-before-recording-a-new-table) without leaving a broken `models` package. |
| Rails | [Give a bookmarked chapter back to Rails](README.md#moving-one-rails-feature). Keep a members-only edition out of the guest reader. |
| Restore | Stop writers and [check the backup](README.md#match-each-attachment-to-its-post). Confirm each uploaded file is still attached to the correct post. |
| Next | Try the installed CLI from an empty directory without a framework checkout. Have a new maintainer upgrade an existing app and check the same uploads before and after switching binaries. |
| Earlier trials | [An installed app](#which-app-goes-where) kept its records and files through upgrades and restores across two public commits. |
| Before [public release](VISION.md#4-the-reference-app-the-golden-path-executable) | Still unproved with a release candidate. Install, deploy and upgrade a separate app between real distributed versions. Verify access, links and data, including attachments, before and after restoring a backup. Drew approves the release. |

**For Drew.** Bring a developer’s need or an app file that feels awkward. The Lead owns planning, engineering, review and GitHub. The Lead can publish and merge routine changes after review and checks. Drew decides direction, vision changes, releases, spending and other hard-to-undo steps. There is no second backlog to maintain.

**Checks.** [Review a change](AGENTS.md#how-i-review-a-change) against the user’s goal. The [race detector runs alongside the blog](DECISIONS.md#run-race-tests-alongside-the-blog). Verify all five jobs on the current proposed merge. The [one-second Linux limit](DEV_LOOP.md#checking-the-restored-attachments) still applies to every edit. Report every miss, including on WSL2.

**Try next.** Verify the submitted blog with `go -C blog tool tram generate --check` before running anything that regenerates it. With Chrome and a [dedicated PostgreSQL database](README.md#checks), run `go run ./internal/check attachments` to check both engines. Check why [a file can still be wrong](DECISIONS.md#d94-check-recorded-attachments-against-a-stopped-backup) when every download works.

## Which app goes where

Keep the framework and CLI in one Go module in `tramhq/tram`. Keep [the blog](blog/) in its own module beside them. Change the app, generator and check together.

* **An agent inherits an app.** Give a fresh maintainer its [own guide](blog/README.md), a feature request and the pinned dependency. Ask for the first missing instruction, files changed and proof from a clean build. The [outside journal](DECISIONS.md#d57-exercise-tram-from-a-separate-app) first used private commits. In a local Linux rehearsal, anonymous installs of [the opening commit](https://github.com/tramhq/tram/commit/bd089bed84c58f7926116f703c0e403312ff4b28) and [the second merge](https://github.com/tramhq/tram/commit/733db4d6b40585d2474d45d0dd108c93e64952ea) worked without a framework checkout. On both databases the earlier binary wrote a fourth post after the newer one wrote a third. Backups taken before and after the upgrade restored the expected posts, sessions, links and file bytes. These are untagged commits. Follow the [tested order](README.md#upgrade-an-installed-app).
* **A Rails team moves one feature.** Keep the original app in charge of writes and verify an old link in both directions. The [chapter replay](internal/check/testdata/rails/) compares 24 bookmarks on SQLite and PostgreSQL with invented data. Check [who can follow each link](DECISIONS.md#change-who-may-follow-a-rails-bookmark) after the publisher changes its policy. The [reader](db/reader.go) can open existing tables. The [test harness](apptest/reader_test.go) tests the old columns in isolation [inside the reader](DECISIONS.md#d78-test-a-reader-against-the-old-schema).
* **A real Rails bookmark.** [Replay one guest read with Writebook](README.md#follow-one-writebook-link) on synthetic SQLite data. Check content, headers and who answered. On a [repeat visit](DECISIONS.md#d89-check-a-returning-visitors-request), check the status and bytes again after an edit or withdrawal. Titles can change after a reader saves a link. Let Rails keep requests [the reader cannot reproduce](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes).
* **A separate app.** Choose a workflow with people, history and links worth preserving. With Drew’s agreement, maintain it privately under `tramhq` using documented Tram APIs and a pinned dependency. Start with a private Linux deployment and durable storage. Prove restart, upgrade and restoration on a clean host. A new repository, hosting, spending and public access each need Drew’s decision.

## Evidence and open choices

* [Round 2](rounds/) preserved the original work. See [the view](blog/app/views/posts/show.html), [a partial](blog/app/views/partials/discussion.html) and [the alternatives](DECISIONS.md#d36-compiled-html-views).
* [Phase 1](internal/check/benchmark.go) starts with an empty directory. [Phase 2](internal/check/phase2.go) follows one author through recovery, publication, restart and delivery. [Phase 3](internal/check/phase3.go) covers live updates, cache privacy and container replacement. Keep all three checks running.
* [The first migration](README.md#choose-a-migration-target) refuses an existing app schema without Tram history. Keep the database separate from the schema dump and SQLite journals. A valid migration history alone cannot identify which Tram app owns the database.
* [The query surface](DECISIONS.md#d31-the-query-surface) is still open. Look for repeated app code before expanding it. See [the decision log](DECISIONS.md) for the chronology.
* [Scaffold an invoice](README.md#scaffold-an-invoice) and [add sign-in](README.md#add-sign-in-to-your-app). In the blog, [set a reading time](README.md#store-a-whole-number), [correct a title](README.md#correct-a-published-title) and [download the original Markdown](README.md#download-the-post-source).
