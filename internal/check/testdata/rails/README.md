# Replay a chapter handoff

From the repository root on Linux, as a non-root user with Go 1.26+, Python 3.9+ with SQLite and local Docker access, run

```sh
python3 internal/check/testdata/rails/replay.py
```

This optional experiment downloads the pinned Ruby image, public gems and any missing Go modules. The CLI, `tram new --reader reader` app, gems and SQLite database live in a temporary directory. The usual Docker and Go caches persist. No host Ruby installation is needed. After Bundler runs, Rails runs offline in a disposable container as your user with only the database directory writable in the fixture.

[Rails](library.rb) migrates and seeds an invented library. A loopback [reader](reader/main.go) serves public chapters from the same SQLite file in read-only mode. The [routes](reader/config/routes.go) replace the starter welcome page. `go tool tram generate` builds the dispatcher and `routes.ChapterPath(book, chapter)` from the empty Tram schema and the app files. The [controller](reader/app/controllers/chapters.go) keeps the exact missing-page response and renders a [typed view](reader/app/views/chapters/show.html). The [model](reader/app/models/chapter.go) explicitly queries the Rails tables. Never run Tram migrations against this file. Edit files here and rerun to regenerate and rebuild from scratch.

## Build the reader without access to Rails

The [build step](replay.py) runs before the library is available. It unsets `DATABASE_URL` and `TRAM_TEST_POSTGRES_URL`, installs Tram from the candidate checkout and starts with `tram new --reader reader`. Only use these steps on the new reader. The existing Rails app keeps its code and migrations.

1. Replace the starter's welcome route with [the chapter and book routes](reader/config/routes.go). Retire the starter controller, its test and its views. Add the [chapter controller](reader/app/controllers/chapters.go), [model](reader/app/models/chapter.go), [HTML view](reader/app/views/chapters/show.html) and [request tests](reader/main_test.go). To serve the linked book page after the handoff, include the [book controller](reader/app/controllers/books.go), [query](reader/app/models/book.go) and [view](reader/app/views/books/show.html).
2. The starter omits the migration command. Use [the chapter reader’s main.go](reader/main.go) to require `LIBRARY_DB` in place of `SOURCE_DATABASE_URL` and set `X-Library-App` on each response. Keep `db/schema.json` as `{}`. No chapter model needs to be inferred from the old tables.
3. From `reader/` run `go tool tram generate`, `go mod tidy`, `go tool tram test` and `go build -o reader .`. The tests make their own temporary SQLite files. The [request tests](reader/main_test.go) use the generated `apptest.NewReader(t)` to test the route against a small copy of the old schema. A separate test checks the app’s real connection settings. After changing a route or view, regenerate and rebuild even if a plain build still succeeds.
4. Check that the publisher already has the columns and rules the [query](reader/app/models/chapter.go) expects, including `members_only`. Start the reader on loopback with the path to an existing SQLite copy or the PostgreSQL URL for the limited reader role. Forward only the agreed chapter reads. Keep direct links to books on Rails while comparing the two apps. Verify the original path, a known draft, a withdrawal and a return to the original app before widening the handoff.

The comparison below takes care of the last step with disposable data. A real app must decide its own publication and access rules.

## Switch one read and switch back

The replay visits bookmarks such as `/books/coast/chapters/ferry.html/` at one loopback address for the whole run. Each app sets its own `X-Library-App` header, including on missing chapters. The local [switch](replay.py) passes that header and `Cache-Control: no-store` through. Only the listed GETs without Cookie or Authorization headers can move to Tram. It sends Rails requests over a pipe to Rack so Rails needs no network access.

1. Start with Rails. Visit [six paths](before.json) with no suffix, `.html`, `/` and `.html/`. Follow every published chapter’s book link and check the book heading in Rails.
2. Move only those 24 GETs to Tram. Rails edits, withdraws and republishes the chapter while Tram stays running. Both books have a chapter named `ferry`. Withdrawing one must leave the other readable. Book pages stay on Rails.
3. Return the GETs to Rails. Visit them while Tram is still running, then stop Tram and visit them again. Repeat withdrawal and publication in Rails.

Every pass compares the serving app, status and base media type. For HTML it compares the parsed title, heading, paragraph and book link. For a 404 it expects `text/plain` and compares the trimmed error text. It checks the responses against direct Rails reads and frozen expectations. It also compares the schema and every row, allowing only the expected chapter change and its update timestamp.

The replay checks for two faults during this first move. Leaving just `ferry.html/` on Tram during rollback returns matching content from the wrong app. After shutdown the same stale rule returns 502. Removing the publication filter in the temporary reader must make its test catch a draft returned with status 200.

## When a request is already on its way

A guest opens `/books/coast/chapters/ferry.html/`. The gateway chooses Tram, but has yet to connect. Return all new requests to Rails. A new guest and a member both see the public chapter on Rails. What happens to the first guest?

| When Tram stops | First guest | New guest and member |
| --- | --- | --- |
| As soon as the route changes | Gateway error 502 | Rails 200 |
| After the assigned read finishes | Tram 200 | Rails 200 |

The [replay](replay.py) starts the previous binary for one public bookmark in two separate trials before the migration. It holds the first guest at the gateway and checks both orders. The route can be correct and the old reader can have no active connections, yet stopping it can still break a bookmark. Check for work the gateway has already assigned. A successful new request alone cannot tell you when to stop.

Return new requests to Rails first. Let assigned reads finish while the chapter is still public. Stop the earlier reader before changing who can see the chapter. Then check the guest and member responses below.

## When Rails changes who can read a chapter

The publisher wants a members-only edition of a chapter readers have already bookmarked. It will stay published. A reader that checks only `published` can still run and give the wrong answer.

The replay builds the [current reader](reader/app/models/chapter.go) before starting Rails. It also builds the first version in a temporary copy by removing the membership condition. The [isolated test](reader/main_test.go) must catch each missing condition with a 200 where it expected a 404. The first move above uses the earlier binary and the original schema.

1. Return all bookmarks to Rails, finish assigned reads and stop the earlier reader before the [Rails migration](migrate/20240101000000_add_members_only_to_chapters.rb) adds the column. Rails restricts the ferry chapter and gives it a new title and text. Existing guest bookmarks must now return 404. A member still sees the revised chapter.
2. On disposable data only, start the earlier reader again and probe it directly. It must expose the exact members-only edition at all four addresses while the visitor address still gives a guest the Rails 404. Stop that reader.
3. Check all 24 addresses directly against the current reader before moving guest requests. At the visitor address, check the four bookmarks again with a member cookie, an invalid cookie and an Authorization header. All three stay on Rails. Only the member gets the chapter. Check for the fixture’s draft and members-only titles and sentences in the raw body, decoded HTML source and joined text nodes. This includes the public chapter with the same slug in another book.
4. Reopen and restrict the chapter again while the current reader runs. Hand the links back to Rails with the restriction in force. Verify them before and after stopping the reader. Keep the new policy during rollback.

The [Rails fixture](library.rb) switches policy in one Rack process and uses an invented cookie to represent a member. The comparison checks selected header values, HTML fields and exact private phrases. It does not exercise real sign-in, a browser cache, a request overlapping a policy write or a production gateway. Snapshots cannot rule out transient writes or changes to SQLite side files.

## Read the next chapter after Rails stops

The final exercise retires the switch for **guest reading**. Rails and the gateway close. Start Tram at the same host and port the guest used before. Read all 24 bookmarks and four spellings of the Bay address. Open each visible chapter’s book link and compare its title and heading. The fixture publishes book titles separately from chapter access. A real application needs to check its own rules before moving those pages.

The first Tram binary can open the chapters and books. It fails the next-link check at `/books/hills/chapters/ferry`. Stop it and start the updated binary at that same address. On all four spellings of Valley Ferry, follow the **Next chapter: Summit** link. Summit ends the book. Bay also has no next link. The later chapters in its book are restricted or unpublished.

The [model](reader/app/models/chapter.go) uses the guest rule for the current chapter and the next one. The [view](reader/app/views/chapters/show.html) links only to a usable path. [TestNextChapter](reader/main_test.go) changes access again and exercises older rows the Rails fixture cannot create. Rebuild with the commands above after a change. The replay builds the earlier versions from disposable copies. It checks that the expected source text still matches before removing a rule or the new lookup.

The reader still uses the publisher’s tables. It has no member sign-in, writes or schema migrations. The exercise stops between servers, so there can be a gap in service. To return guest traffic to Rails, restore the publisher **with the restriction in force** and check the old links there first. The previous guest binary with the membership check can read the same data without the new navigation. An earlier binary that ignores membership can disclose a private chapter. See [the maintainer comparison](../../../../DECISIONS.md#d118-follow-the-next-chapter-after-the-handoff).

## Try the same handoff on PostgreSQL

```sh
python3 internal/check/testdata/rails/replay.py --postgres
```

Use a local Linux Docker daemon with Unix socket bind mounts. This starts a pinned PostgreSQL 17 container with networking disabled. Its only listener is a Unix socket in a private temporary directory. The replay creates separate Rails and reader logins with temporary password files. It ignores existing database URLs. It stops the container and removes the files on exit.

Rails migrates and owns the same invented library. The [reader](reader/main.go) opens a PostgreSQL URL with `db.OpenReader`. Each connection starts with read-only transactions by default. Its role can select books and chapters, including drafts and restricted chapters. The [query](reader/app/models/chapter.go) still decides which chapters are public. A [test](permissions_test.go) uses the same role through an ordinary `db.Open` connection to check that PostgreSQL denies reading subscriptions, changing chapter and book data, and creating permanent or temporary tables. It checks the reader’s read-only default separately. A write can fail because of that default even when the role has too much access. Each checkpoint also compares sequence values. These checks cover the fixture’s grants and data. The replay checks permissions both before and after the new column. A PostgreSQL URL alone does not make an application read-only.

## Give a title correction back to Rails

From the repository root, with the same Linux prerequisites as the chapter replay and local Docker support for Unix socket mounts, run

```sh
python3 internal/check/testdata/rails/edit.py
```

For the smaller Go check run `go -C blog test -count=1 ./testdata/rails_editor`. The [regular test command](../../../../REFERENCE.md#checks) runs it once per configured database. It uses a second correction in Go to interrupt the first. Use the full comparison above to check the Rails writer and its callbacks.

This optional [test](edit.py) uses its own SQLite file and an isolated PostgreSQL 17 container. It downloads the locked Rails bundle and any missing images and Go modules. It ignores existing database settings. Run the script with disposable data only. The [Go editor](../../../../blog/testdata/rails_editor/main.go) can **write** to the database it receives. Keep it out of deployments. It trusts the actor supplied by the script and has no login or web endpoint.

1. [Rails](editor/posts.rb) migrates its own tables. It starts with a post at revision 3, a draft with a previous title, another author’s post and a comment. Its update callback records the author and both titles only when the title changes. The blog builds a January archive with the original `/posts/1` link. The test follows that exact link through the Rails router and checks the title and the draft’s 404.
2. Rails corrects the title. The Go editor refuses a stale revision, saves the next edit and leaves padding and Unicode intact. An unchanged title with a current revision succeeds without touching the row. A bad actor, missing post, blank title or stale edit must leave all rows alone.
3. Rails transfers the post. Go refuses the old owner. Block the next history entry, try a correction as the new owner and check that even the revision and timestamp are unchanged. Remove the conflicting row and retry the same correction. Rails rejects an already open form. Repeat the conflict and recovery in Rails. Check the draft’s history throughout.
4. [Interrupt each editor](../../../../DECISIONS.md#d140-keep-the-revision-that-supplied-the-old-title) twice after it loads the post. Let the other writer save. Require `stale` on resuming with the loaded revision or the next one. Check the winning title and history after every attempt.
5. Probe a null byte separately. The Go editor refuses it on both databases. For a separate title containing that byte, choose Rails up front. Rails saves it with a history entry on SQLite and refuses it on PostgreSQL. Never retry a failed write through the other program.
6. After each attempt compare the schema, Rails metadata, sequences, all rows and the post reloaded by Rails. Verify the new revision and UTC timestamp for each change. For Go saves starting at revisions 4 and 6, another post has the same owner and revision. Dropping the post ID from the update would silently change two titles. The check catches that mistake.

Keep one writer in charge. In four trials we pause one call after its lookup and complete a competing edit before resuming it. Other calls finish before the next one starts. There is no real traffic switch, login or guarantee about callbacks in a different app.

PostgreSQL gives the editor permission to read and update selected columns across posts and insert five columns into [the history table](editor/migrate/20210204090000_create_title_changes.rb). The editor checks ownership. A separate archive role sees only published rows and three columns. SQLite has no such role boundary. Before running the archive, the test checks that every January post is public. The archive itself does not filter drafts. See [D100](../../../../DECISIONS.md#d100-hand-one-title-correction-back-to-rails) for why the editor uses a separate query and [D108](../../../../DECISIONS.md#d108-keep-the-title-and-its-history-together) for the transaction.

## Change a default during the handoff

[The Go check](../../../../blog/testdata/rails_editor/main_test.go) tries two writers saving a title before either knows about the editor’s inbox. The [Rails check](editor/notices.rb) asks what happens if the team changes another column during that transition. From the repository root on Linux with the [locked gems](Gemfile.lock) available, run

```sh
ruby internal/check/testdata/rails/editor/notices.rb
```

The script uses the original Rails model in a new temporary SQLite database. The inbox holds only pending keys. With Active Record 8.1.4.1, changing the default for `published` drops the trigger that adds a key on each title correction. Check the new default, the title history and the inbox separately. Recover the one known missing correction. A notice already read should stay read. The next correction should appear too.

In this trial every writer advances `lock_version` and records the old and new titles together. A bulk update skipping history breaks that agreement. If a deployment still relies on the trigger, install and test it on a fresh database and on a restore. **Before enabling the trigger on PostgreSQL**, give the writer access to insert the two keys. Otherwise the [trigger runs as the writer](https://www.postgresql.org/docs/18/trigger-definition.html) and even the original title edit fails. In a disposable copy using [the fixture’s roles](postgres.py), add this grant after creating the table and include it in the column access check.

```sql
GRANT INSERT (post_id, revision) ON pending_titles TO editor;
```

**While the trigger and writer overlap**, the trigger inserts the pair first. Add the following to the same transaction as the title and history. Pass the post ID and the new revision.

```sql
INSERT INTO pending_titles (post_id, revision) VALUES ($1, $2)
ON CONFLICT (post_id, revision) DO NOTHING;
```

Name the pair. A second unique index on `post_id` let an untargeted insert skip every later correction to a post with an unread notice. On PostgreSQL, naming the [conflict target](https://www.postgresql.org/docs/18/sql-insert.html) needs `SELECT` on **both** keys too. Test the actual role before starting the new writer. This grant lets it read pending keys for other posts.

```sql
GRANT SELECT (post_id, revision) ON pending_titles TO editor;
```

**After the last trigger-dependent writer stops**, finish in-flight edits and remove the trigger and its PostgreSQL function. Switch the remaining writers to a plain insert. An unexpected duplicate must now roll back the correction. Stop every writer that targets the pair before removing any grant added for the overlap. If the editor cannot have read access to those keys, pause edits and switch straight from the trigger to this insert.

```sql
INSERT INTO pending_titles (post_id, revision) VALUES ($1, $2);
```

**Add a reason.** The [next writer](../../../../REFERENCE.md#record-why-a-title-changed) names a sixth column in its history insert. On PostgreSQL, after adding the column and before starting that writer, extend the fixture’s grants with `GRANT INSERT (reason) ON title_changes TO editor`. The previous Go writer can still omit the column. Check two unread changes to the same post and mark only the first one read.

**Going back.** Returning to the writer that targets the pair needs its read grant again. To restore a writer that relies on the trigger, pause edits, stop plain inserts, restore the trigger and verify a real edit before reopening. See [D216](../../../../DECISIONS.md#d216-keep-a-reason-for-a-title-correction).
