# Tram roadmap

[Vision](VISION.md) · [Try the blog](README.md#run-the-reference-blog) · [Decisions](DECISIONS.md) · [Timings](DEV_LOOP.md) · [How we work](AGENTS.md)

| Where we are | What a developer can show |
| --- | --- |
| New app | [Create a blog](README.md#start-from-an-empty-directory) with Go alone. The first command downloads Tram. The app pins its own version. [Try the reference blog](README.md#test-the-blog-from-source) from source. |
| In the blog | [Resume a private draft](README.md#resume-a-private-draft) and [publish exactly what you reviewed](README.md#publish-the-saved-draft). Attach a file, [follow replies](README.md#watch-replies-arrive), [retry mail](DECISIONS.md#retry-mail-after-an-interrupted-read) and [replace the container](README.md#verify-live-updates-and-container-replacement). |
| Migration | Retry a [rejected field](README.md#recover-after-a-failed-migration) or [conflicting model name](DECISIONS.md#d93-reserve-generated-package-names-before-recording-a-new-table). Test upgrades and fresh installs. [Earlier versions stay committed](DECISIONS.md#d92-retry-a-rejected-migration). |
| Upgrade | [Restore an app and check its uploads](README.md#match-each-attachment-to-its-post). A [separate app](DECISIONS.md#start-without-a-checkout) kept four posts and their files through new writes on two different binaries. [Switch the blog back with a private draft](README.md#check-a-rollback-with-a-private-draft). |
| Rails | [Give a bookmarked chapter back to Rails](README.md#moving-one-rails-feature). Keep a members-only edition out of the guest reader. |
| Next | Rehearse a change in access with requests already in flight. Find out which requests must finish before switching a Rails link or stopping the old reader. Keep writes and signed-in requests on Rails. |
| Before [public release](VISION.md#4-the-reference-app-the-golden-path-executable) | Still unproved with a release candidate. Install, deploy and upgrade a separate app between real distributed versions. Verify access, links and data, including attachments, before and after restoring a backup. Drew approves the release. |

**For Drew.** Bring a developer’s need or an app file that feels awkward. The Lead owns planning, engineering, review and GitHub. The Lead can publish and merge routine changes after review and checks. Drew decides direction, vision changes, releases, spending and other hard-to-undo steps. There is no second backlog to maintain.

**Checks.** [Review a change](AGENTS.md#how-i-review-a-change) against the user’s goal. The [race detector runs alongside the blog](DECISIONS.md#run-race-tests-alongside-the-blog). [Compare the wait](DEV_LOOP.md#how-long-review-checks-took) across PRs. Verify all five jobs on the current proposed merge. The [one-second Linux limit](DEV_LOOP.md#starting-from-a-public-go-module) still applies to every edit. Report every miss, including on WSL2.

**Try next.** On a fresh checkout run `go -C blog tool tram generate --check`. Run the [sequential chapter handoff](internal/check/testdata/rails/README.md#when-rails-changes-who-can-read-a-chapter) on both databases. Hold one request at the old reader. Check which app answers before, during and after switching the route. Verify status, content and cache headers for both guests and members.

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
