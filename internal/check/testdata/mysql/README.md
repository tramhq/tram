# Can the blog keep its guarantees on MySQL?

These optional tests exercise MySQL itself. Tram currently supports SQLite and PostgreSQL. [D147](../../../../DECISIONS.md#d147-keep-mysql-in-production) describes what the applications still need.

## Interrupt a migration and save a reply

Use Linux, including WSL2, as an ordinary user with Go 1.26+ and MySQL Community Server 8.4. Put `mysqld` on PATH. For a relocated distribution set `MYSQL_BASEDIR` to its absolute installation directory. From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run Native .
```

The [test server](server_test.go) creates a private data directory under the system temporary directory and listens only on its own Unix socket. Use a short `TMPDIR` if the socket path is too long. Leave application databases alone. The test takes no connection string and removes the server and data on normal exit. The driver belongs to [this module](go.mod) alone.

Look for both `TestNative/migration` and `TestNative/reply` to pass. [The test](native_test.go) deliberately checks the failures too.

* Disconnect after creating a table. Compare its definition and empty history with those of a table created separately. Retry and get a collision. Record a version first and the failed creation leaves that version committed. Compare an ordinary rollback with one after adding a column. Read the earlier row and a later write back too.
* Insert a reply to a missing post. The inline reference accepts it. A table constraint must reject it even if that ID exists in another table. Save a post and reply together and check both values, IDs and timestamps on a second connection. Block deletion of the parent. Fail a read after another insert, roll back and require exactly the first pair.

Changing the foreign key target from `posts` to `notes` should fail. So should changing the recorded version before `ALTER` without changing the number of versions. Both mistakes passed an earlier check.

This is handwritten SQL. A full trial still needs a [generated app](../../../../REFERENCE.md#start-from-an-empty-directory) to upgrade with its deployed binary. The test does not exercise Aurora MySQL.

## Recover the editor’s notes

With the [same disposable setup](#interrupt-a-migration-and-save-a-reply), run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run '^TestNotesUpgrade$' .
```

Expect a pass. [The test](notes_test.go) disconnects before or after creating a table. It checks the original connection in [MySQL’s thread list](https://dev.mysql.com/doc/refman/8.4/en/performance-schema-threads-table.html) before and after closing it. An editor changes a story on another connection. An earlier notice and the new one must survive. Point the second note at the first note’s story. The test should fail even though the count is right.

The test knows which statement ran and who else could change the schema. On a copy where the step never ran, retry it. When the entire step finished and the table stayed with its owner, reconcile the missing history after checking the result. If ownership is uncertain, stop. [`IF NOT EXISTS`](https://dev.mysql.com/doc/refman/8.4/en/create-table.html) can leave the wrong table in place and let a later edit overwrite somebody else’s note.

Compare two requests that reuse a number. Creating the table and then adding a unique index lets both requests through. The index fails. Putting the key in the table definition turns down the second request.

This is [a controlled exercise](../../../../DECISIONS.md#d225-recover-a-mysql-migration-after-a-disconnect) with handwritten SQL. A client disconnect after a successful reply differs from losing the connection during execution or a database crash. Tram cannot yet run this migration on MySQL.

## Regenerate a reply

Use the [same MySQL setup](#interrupt-a-migration-and-save-a-reply) and a local checkout with GNU `patch` on PATH. No Ruby needed. From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run '^TestGeneratedReply$' .
```

[Start a blog](generated_test.go) with Post and Comment on SQLite. In temporary builds, change the [SQL and insert helper](testdata/generated/mysql.patch) and give [each test app](testdata/generated/database.go) an empty MySQL database. Look for the same three scaffold tests and `TestIsolation` to pass twice, before and after adding `caption` and `rank`.

Try to save a reply in one test app using a post from another. Expect error 1452 and no reply. On a disposable copy, remove the `ALTER TABLE` line in `testdata/generated/database.go`. `TestIsolation` should now fail even though the test server’s original tables still enforce the foreign key.

The earlier reply must keep its ID, parent, body and microseconds. [Read the new reply](testdata/generated/after_test.go) after another writer has saved one on the same post. Try both a standalone save and one inside the caller’s transaction. Expect each to return its own reply. In the two `bad` cases the timestamp read should fail and leave just the other writer’s reply from that pair. On a disposable copy, find the added `INSERT` line in `mysql.patch`. In its `SELECT` change `WHERE id = ?` to `WHERE id >= ? ORDER BY id DESC LIMIT 1`. Both `good` cases should fail on the other writer’s reply.

The stock tool should report two stale models. Regenerate and the SQLite app should pass again. Only the test uses the [Go overlay](https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies) and alternate module file. It supplies MySQL tables and both new columns by hand. [D210](../../../../DECISIONS.md#d210-read-the-reply-that-this-writer-saved) explains the remaining gaps.

## Read a Rails post during two corrections

Use the [same prerequisites](#interrupt-a-migration-and-save-a-reply) and a local Ruby environment with `ruby` on PATH, the [editor’s Rails version](../rails/Gemfile) and `mysql2`. The trial used Ruby 3.3.8, Railties, Action Pack and Active Record 8.1.4.1, and mysql2 0.5.3. Only the Rails side needs the native MySQL client library. From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run Rails .
```

The [test](rails_test.go) starts its own MySQL server. The [Rails editor](../rails/editor/posts.rb) runs its own migrations and keeps writing. The test adds a synthetic post and a view of published posts under the owner’s account. A separate Go reader can select only from that view. It must still see changes at the original address.

1. Read `/posts/9007199254740993` in Rails and Go. Require the same title and a 404 for `/posts/2`. Compare the integer ID and UTC timestamps at microsecond precision.
2. Pause an edit. Submit `Cafe → Café → CAFÉ` through Rails. Require two changes in the right order, a stale result for the paused editor and no new revision on an unchanged retry. With this column’s collation a SQL lookup finds both spellings. An update requiring the old title to differ in SQL skips the correction.
3. Try 256 copies of `é`. The strict connection must reject the overlong value. In a separate control, turn strict mode off for the session. The post and history agree, both one character short. Roll back and discard the connection.
4. Return to Rails. Submit 255 copies of `é` followed by a space. Expect a **known loss** in revision 6. Rails reports success but [MySQL drops the extra space](https://dev.mysql.com/doc/refman/8.4/en/char.html). Check both copies against the submitted value. Inspect every history entry and the untouched records, including the hidden draft.

A pass reproduces these hazards. A future Tram writer must preserve what the app accepted or clearly refuse the edit. An app that intentionally trims input should do so explicitly. The test uses Rails through Rack and a small Go handler through `httptest`. It checks two paths. It does not run a Tram reader, route real traffic or transfer ownership of writes.

## Count open invoices

Use the [same Go and server setup](#interrupt-a-migration-and-save-a-reply). From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run OpenInvoices .
```

A maintainer extended the [account example](../../../../blog/README.md#add-a-feature). The page needed one row per account, including accounts with no open invoices. [Replay the query](invoices_test.go) against four accounts named Acme. Join with `i.status = 'open'` and count `i.id`. The first account starts with two open invoices. Add these four statuses one at a time, keeping the earlier ones.

| Comparison on the new status column | After `OPEN` | After `open` plus a space | After `ópen` | After `o` plus a combining acute accent and `pen` |
| --- | ---: | ---: | ---: | ---: |
| Server default `utf8mb4_0900_ai_ci` | 3 | 3 | 4 | 5 |
| `utf8mb4_bin` | 2 | 3 | 3 | 3 |
| `utf8mb4_0900_bin` | 2 | 2 | 2 | 2 |

Before the range checks, the second account has only a paid invoice, the third has one open invoice and the last has none. Check the IDs in order, every count and the final bytes and account of each invoice. Moving the paid invoice from the second account to the last keeps every count correct while losing the original case.

Only the last row matched the generated application on SQLite and PostgreSQL in this trial. MySQL’s two binary collations differ on [trailing spaces](https://dev.mysql.com/doc/refman/8.4/en/charset-binary-collations.html). The MySQL test uses hand-written tables and a `VARCHAR(255)` status. It does not prescribe how to compare titles, names or columns inherited from Rails.

Now total the open invoices in cents using a signed `BIGINT` column. Require zero for an empty or fully paid account and exactly `9007199254740993` for one large invoice. Add a cent to `9223372036854775807` in a separate invoice. Expect the exact sum from MySQL and a range error in Go. In a [generator trial](../../../../DECISIONS.md#d154-choose-what-tram-must-maintain), wrapping `COALESCE(SUM(i.amount_cents), 0)` in `CAST(… AS SIGNED)` silently returned the previous total on MySQL 8.4.13. Converting through floating point also lost a cent on the large invoice.

## Follow a Rails invoice link across the signed limit

Use the [Rails and MySQL setup](#read-a-rails-post-during-two-corrections). From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run '^TestInvoiceLinks$' .
```

[Rails](invoice_links.rb) creates two fixtures in turn. Each has the same first 41 invoices for one account, including the largest signed ID. Both read back as `int64`. Before any larger ID exists, [the Go check](invoice_links_test.go) sees `BIGINT` on the ordinary table and `UNSIGNED BIGINT` on the second. Rails explicitly set that second type. Both use a single positive invoice number as the primary key.

1. Let Rails add 21 larger IDs for that account. Starting the list at the largest signed ID silently leaves out all 21. Without the cap, scanning into `int64` must fail.
2. Parse the decimal path as `uint64`. Ask for 21 rows from this account. Display 20. The first page ends at `9223372036854775809`. Start the next page strictly below that. It should begin with `9223372036854775808` and `9223372036854775807`.
3. Follow the Rails links in Go, then again in Rails. Require the same account, ID, cents and status for every invoice, and 404 for the other account. The test supplies the current account separately. The database grants the Go reader only `SELECT`.

**Try a wrong result with HTTP 200.** In a disposable copy of `invoiceReader`, replace the final `id=?` with `id=CAST(? AS UNSIGNED)` and pass `strconv.FormatUint(id, 10)` as the last argument to `QueryRowContext`. On MySQL 8.4.13, asking for `18446744073709551615` returned invoice `9223372036854775807` for 1,040 cents instead of 1,061. With plain `id=?` the decimal string and the Go integer both worked.

See [D161](../../../../DECISIONS.md#d161-keep-the-original-invoice-number). This checks fixed data, a Go HTTP handler and Rails through Rack. It leaves the Rails schema and writes with Rails. It does not connect a generated Tram reader to MySQL or exercise Aurora.

## Save a Rails invoice and hand the next back

Use the [Rails and MySQL setup](#read-a-rails-post-during-two-corrections). From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run '^TestInvoiceWrite$' .
```

In a separate fixture [Rails](invoice_links.rb) loads the same starting invoices and enables automatic numbering on the unsigned key. On MySQL 8.4.13, follow [two pairs of overlapping Go transactions](invoice_write_test.go) and then let Rails save again.

1. Leave buyer 1’s insert open. Commit buyer 2’s invoice and notice. The signed Go result for buyer 1 is negative. Asking the pool for the last ID returns buyer 2’s number. Read the invoice back [in its own transaction](../../../../DECISIONS.md#have-mysql-number-the-next-invoice).
2. Before buyer 1 commits, both Rails and Go should see only buyer 2’s new invoice. The pending list should show only `9223372036854775809`. Commit. Expect both new links, including `/invoices/9223372036854775808` for 1,041 cents, and both notices. The other buyer gets a 404 at each link.
3. This time let buyer 2 make two purchases. Keep the 9,700-cent insert open until the 57-cent purchase commits. Looking up this buyer’s latest invoice would return the 57-cent one. The original transaction must still read its own 9,700-cent invoice.
4. Insert its notice twice. Expect neither the 9,700-cent row nor its notice to survive rollback. Keep the 57-cent purchase and notice. Rails should save invoice `9223372036854775812` for 1,042 cents with its notice. The missing number `9223372036854775810` is expected in this fixture.

**Try an early notice.** In a disposable copy insert only buyer 1’s first notice through `db` instead of `tx`. Checking after both commits passed even with that mistake. The check before commit finds two pending IDs when there should be one.

This exercises one handwritten writer and a pending ID table. It does not run a Tram worker or test delivery, automatic retries or Aurora MySQL.

## Publish while two jobs are running

Use the [same Go and server setup](#interrupt-a-migration-and-save-a-reply). From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run Jobs .
```

[Two workers](jobs_test.go) hold separate runs of `editor_digest` at InnoDB’s default repeatable read isolation. Each has started its own transaction. An editor publishes a post, clears the draft and adds a notification to the same queue. Look for both cases to pass.

* In `by_name`, the test forces a scan of the index that orders the queue by job name. Publishing with `reader_notice` succeeds. Publishing with `author_notice` reaches the one-second lock wait limit. The post is still visible inside the failed transaction. Roll it back. Check the draft, posts and pending work outside the publication transaction.
* In `by_id`, both workers know which existing row to take. Both publications must commit while the workers hold their rows.

In both cases finish the second job and roll back the first. Require the first to be ready again at attempt zero. Retry the blocked publication after releasing the workers. Require exactly one post for each author and one pending job for each notice name.

Releasing the second worker’s lock too early used to pass. The test now verifies that both job rows exist and remain locked before each publication that overlaps the claims. It does not choose candidate IDs, prove fair scheduling or test a running Tram worker.

## Retry a guest reply across the handoff

Use the [same Rails and MySQL setup](#read-a-rails-post-during-two-corrections). From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run '^TestReply$' .
```

A writer saves a comment and a pending notification. A second writer gets the same form after the first response is lost. [The Go test](reply_test.go) and [the Active Record script](reply.rb) run against a fresh MySQL database. First, try inserting a receipt and leaving the original unchanged on a duplicate key. Treat one affected row as permission to save. Each row shows what’s left for that form after the retry.

| First save | Retry | Affected rows on retry | Comments | Notifications |
| --- | --- | ---: | ---: | ---: |
| Go | Active Record | 1 | 2 | 2 |
| Active Record | Go defaults | 0 | 1 | 1 |
| Active Record | Go with `ClientFoundRows` | 1 | 2 | 2 |

A passing test reproduces both cases of duplication. Then try inserting a unique receipt and checking the original submission on reuse. Require one comment with its original ID and one notification in **both** directions. Changing just the post or just the spelling must conflict. Another form can deliberately say the same thing.

Now two Go transactions read before the original save. Once it commits, each tries to insert the same form number. Both get duplicate key error 1062. While both transactions stay open, expect `Café` to reuse the original and `Cafe` to conflict. Check that the comment ID and its pending notification survive.

To see [why the read matters](../../../../DECISIONS.md#d198-read-one-receipt-during-two-mysql-retries), change only `compareReceipt` on a disposable copy. Drop `FOR SHARE` and the older snapshot misses the receipt. Replace it with `FOR UPDATE` and the read times out waiting for the other transaction (1205).

The test uses synthetic form numbers, plain text in the receipts and two small writers. The [blog](../../../../REFERENCE.md#retry-a-guest-reply) uses random IDs and hashes. The Rails and Go handoffs run in sequence. Only the two Go retries overlap. The test does not use a Tram adapter, switch live HTTP traffic, send email or interrupt a commit.

## Move just the approved replies

Use the [disposable server](#interrupt-a-migration-and-save-a-reply) for the [correction](move_test.go). No Rails installation is needed.

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run '^TestMoveReplies$' .
```

Two imported replies belong on story 2. A guest on story 1 wrote the same text between them. Another editor changes the last import from `Cafe` to `CAFÉ` without changing either date. Watch two checks miss that edit in the same transaction.

* At repeatable read, a plain lookup of the second reply still sees the old body.
* An update matches every original field and moves the changed reply. The column’s [collation](https://dev.mysql.com/doc/refman/8.4/en/charset-collation-names.html) ignores case and accents.

After updating each imported ID on the original story, require one affected row and read the reply back in that transaction. [InnoDB sees its own writes](https://dev.mysql.com/doc/refman/8.4/en/innodb-consistent-read.html). Go sees the new spelling, so the move rolls back. Approve the edit, retry the move and replay the guest’s submission. Expect one move receipt and one notice for the guest, whose reply stayed on story 1. The move changes neither timestamp. If either date changes automatically, revisit the comparison.

**Make it fail.** In a disposable copy, remove the read after the update and its comparison. The first move can now commit the edited reply. Expect `unapproved edit was moved`.

Use the [blog check](../../../../REFERENCE.md#move-an-imported-discussion) for SQLite and PostgreSQL. This is a small InnoDB comparison. It does not run the blog or establish support for MySQL or Aurora MySQL.

## Read replies after a commenter leaves

Use the [MySQL and Ruby setup](#read-a-rails-post-during-two-corrections). Run from the repository root

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run '^TestPublicReplies$' .
```

[Active Record](public_replies.rb) owns two stories. One starts at revision 2 with replies `Tea` and `Cake`. The author of `Tea` leaves. The story stays. [Compare an earlier read with the current public view](public_replies_test.go). First roll the deletion back. Both stories, their replies and revisions should stay unchanged. Commit the deletion and check all four cases.

| What happens to the first reply | Revision | Fresh read on the primary |
| --- | ---: | --- |
| Foreign key deletes it | 2 | `Cake` |
| Foreign key clears its author | 2 | `[removed],Cake` |
| Rails deletes it first | 3 | `Cake` |
| Rails clears its author first | 3 | `[removed],Cake` |

A pass reproduces two cases where reusing the old text would be wrong. This application masks the text when the author is missing. In the second case even the count and latest ID stayed the same. The owner saw the delete rule from `comments` to `users` in all four cases. A reader allowed to see only posts and public replies saw no row for it in the database catalog.

The [handoff decision](../../../../DECISIONS.md#d178-read-replies-after-a-commenter-leaves) applies to fresh reads on the primary, outside an earlier transaction. The test compares results in order on one disposable MySQL server. It uses a small revision column and three triggers for comments that never move. It exercises neither a Tram adapter nor live updates.

## Read a saved title during a Rails correction

Use the [Rails prerequisites](#read-a-rails-post-during-two-corrections) with MySQL 8.4 and its default Performance Schema instrumentation. From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run '^TestSavedTitle$' .
```

Ada saves post 7 while [Rails](saved_title.rb) changes its title. Bea saved it earlier. Cal saved just post 8. The [test](saved_title_test.go) uses a real foreign key and waits until the editor’s `SELECT` for post 7 is blocked by the save. Both transactions use InnoDB repeatable read. Let the save commit. The editor can now update the post and advance each affected reader’s list revision. Read the lists before and after the edit commits.

| Active Record 8.1.4.1 | Ada before | Ada after |
| --- | --- | --- |
| Load the post schema during the transaction | Draft at 1 | Revised at 1 |
| Load the post schema before the transaction | Draft at 1 | Revised at 2 |
| Load during the transaction and use `FOR SHARE` to find the readers | Draft at 1 | Revised at 2 |

Bea goes from Draft at 1 to Revised at 2 in every case. Cal keeps Other at 1. A pass includes the missed revision in the first row. The trial checks when Rails read the primary key and columns and [which statements waited](https://dev.mysql.com/doc/refman/8.4/en/performance-schema-data-lock-waits-table.html). If that observation fails, check the Active Record version and MySQL instrumentation before interpreting the result.

During the handoff, [read each list from the primary](../../../../DECISIONS.md#d182-read-a-saved-title-during-a-rails-correction) in a fresh statement. The trial uses synthetic data and one ordering of two writers. It does not validate a Tram adapter or Aurora MySQL.
