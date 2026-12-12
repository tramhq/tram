# Tram roadmap

[Vision](VISION.md) · [Try the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| In the initial source snapshot | [Build and run the blog](README.md#run-the-reference-blog). [Publish with a file](README.md#who-can-publish), [follow replies](README.md#watch-replies-arrive), [preview mail](README.md#preview-a-notification) and [replace the container](README.md#verify-live-updates-and-container-replacement). [Check someone else’s change](README.md#check-a-change-before-testing-it) and [edit the blog](README.md#save-and-refresh) without scanning the default upload store. |
| Check it yourself | [Test the blog](README.md#test-the-blog-from-source) on SQLite without installing a CLI. From the root, run `go test ./db -run TestSQLiteOutputCollision` to check that [a conflicting schema dump](README.md#choose-a-migration-target) leaves existing data untouched. |
| Next | Resume an unpublished draft after a restart. Keep each author’s work private and separate from public posts. |
| Earlier private trials | Publish the reviewed draft once even with two tabs open. Hand one archive page back to the publisher. Correct a rejected migration without losing a post. Restore an installed app from backup and compare every recorded file. |
| Before [public release](VISION.md#4-the-reference-app-the-golden-path-executable) | Still unproved with a release candidate. Install, deploy and upgrade a separate app between real distributed versions. Verify access, links and data, including attachments, before and after restoring a backup. Drew approves the release. |

**For Drew.** Bring a developer’s need or an app file that feels awkward. The Lead owns planning, engineering, review and GitHub. Drew decides direction, changes to the vision and anything public or hard to undo. There is no second backlog to maintain.

**History.** This snapshot starts a new Git history. Earlier measurements, trial versions and review numbers belong to the private project. See the [local checks](README.md#checks) for results you can reproduce.

**Development speed.** [A private Linux run](DEV_LOOP.md#keeping-a-database-out-of-the-schema-dump) peaked at 901 ms on GitHub Linux. [Local trials](DEV_LOOP.md#keeping-a-database-out-of-the-schema-dump) include a 5,354 ms edit with 4,300 ms in the file write. The unchanged repeat peaked at 729 ms. The final migration trial peaked at 657 ms on WSL2 and 1,630 ms on native Windows. Keep the one-second Linux limit.

A [second trial](DEV_LOOP.md#checking-a-change-once-on-windows) compared local runs after changing when GitHub requests Windows. The first WSL2 attempt missed the limit on 12 of 30 edits. The unchanged repeat passed all 30, worst 804 ms.

**Try next.** Run `go -C blog tool tram generate --check` before testing. A stale submission names the files it would change and leaves them alone. With a [dedicated test database](README.md#checks), run `go run ./internal/check test d3 cgo` to check both modules, broken builds and the standalone app. With Chrome and local Linux Docker, run `go run ./internal/check phase2 phase3`.

## Which app goes where

Keep the framework and CLI in one Go module in `tramhq/tram`. Keep [the blog](blog/) in its own module beside them. Change the app, generator and check together.

* **An agent inherits an app.** Give a fresh maintainer its [own guide](blog/README.md), a feature request and the pinned dependency. Ask for the first missing instruction, files changed and proof from a clean build. The [outside journal](DECISIONS.md#d57-exercise-tram-from-a-separate-app) used four private GitHub commits. It kept its login, links and file through a local upgrade and restore. Follow the [tested order](README.md#upgrade-an-installed-app).
* **A Rails team moves one feature.** Keep the original app in charge of writes and verify an old link in both directions. The [chapter replay](internal/check/testdata/rails/) compares 24 bookmarks on SQLite and PostgreSQL with invented data. It catches a stale rule and a deliberately exposed draft. [The reader](db/reader.go) can open existing tables. [The test harness](apptest/reader_test.go) tests the old columns in isolation [inside the reader](DECISIONS.md#d78-test-a-reader-against-the-old-schema).
* **A real Rails bookmark.** [Replay one guest read with Writebook](README.md#follow-one-writebook-link) on synthetic SQLite data. Check content, headers and who answered. On a [repeat visit](DECISIONS.md#d89-check-a-returning-visitors-request), check the status and bytes again after an edit or withdrawal. Titles can change after a reader saves a link. Let Rails keep requests [the reader cannot reproduce](DECISIONS.md#let-the-original-app-keep-a-link-when-the-title-changes).
* **A separate app.** Choose a workflow with people, history and links worth preserving. With Drew’s agreement, maintain it privately under `tramhq` using documented Tram APIs and a pinned dependency. Start with a private Linux deployment and durable storage. Prove restart, upgrade and restoration on a clean host. A new repository, hosting, spending and public access each need Drew’s decision.

## Evidence and open choices

* [Round 2](rounds/) preserved the original work. See [the view](blog/app/views/posts/show.html), [a partial](blog/app/views/partials/discussion.html) and [the alternatives](DECISIONS.md#d36-compiled-html-views).
* [Phase 1](internal/check/benchmark.go) starts with an empty directory. [Phase 2](internal/check/phase2.go) follows one author through recovery, publication, restart and delivery. [Phase 3](internal/check/phase3.go) covers live updates, cache privacy and container replacement. Keep all three checks running.
* [The first migration](README.md#choose-a-migration-target) refuses an existing app schema without Tram history. Keep the database separate from the schema dump and SQLite journals. A valid migration history alone cannot identify which Tram app owns the database.
* [The query surface](DECISIONS.md#d31-the-query-surface) is still open. Look for repeated app code before expanding it. See [the decision log](DECISIONS.md) for the chronology.
* [Scaffold an invoice](README.md#scaffold-an-invoice) and [add sign-in](README.md#add-sign-in-to-your-app). In the blog, [set a reading time](README.md#store-a-whole-number), [correct a title](README.md#correct-a-published-title) and [download the original Markdown](README.md#download-the-post-source).
