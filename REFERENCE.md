# Tram Reference

[← Back to Tram README](README.md)

[Test from source](#test-the-blog-from-source) · [Empty directory](#start-from-an-empty-directory) · [Upgrades & backups](#upgrade-an-installed-app) · [Sign-in](#add-sign-in-to-your-app) · [Rails](#moving-one-rails-feature) · [Migrations](#choose-a-migration-target) · [Reference blog](#run-the-reference-blog) · [Mail & jobs](#preview-a-notification) · [Testing](#test-with-named-records) · [Regeneration & views](#regenerate-the-app) · [Deploy](#deploy-one-file) · [Checks](#checks)

## Test the blog from source

Use a current Go 1.26 or 1.27 patch on Linux, including WSL2. From the repository root, try the blog without installing a CLI, creating an account or running a database server. Go may download public dependencies on the first run.

```sh
(
  unset DATABASE_URL TRAM_TEST_POSTGRES_URL
  export GOWORK=off
  go -C blog tool tram generate --check &&
  go -C blog tool tram test
)
```

After any download messages, Tram’s [generation check](#check-a-change-before-testing-it) is silent on success. If it finds stale files, the snippet stops before tests can regenerate them. Look for `ok` beside `example.com/blog/app/controllers`. On isolated SQLite databases, [the comment tests](blog/app/controllers/comments_test.go) verify that a reply goes to the right post, appears as escaped HTML and queues a notification.

The framework and blog are separate Go modules. Running `go test ./...` at the repository root skips the blog. See [checks](#checks) for both modules, PostgreSQL and browser tests.

The [reference blog](blog/) uses typed HTML views, generated models and model validation. Sign in to [save a post for later](#save-a-post-for-later), [save a private draft](#resume-a-private-draft), [publish the reviewed copy](#publish-the-saved-draft) or [attach a file](#attach-a-file-to-a-post). Anyone can read it, download the file and [see new replies live](#watch-replies-arrive) on the post or discussion page. The [empty-directory benchmark](internal/check/benchmark.go) builds its own blog and exercises the same development loop.

Starting from Rails? [Build a reader without migrating](#start-a-reader), [try a reversible chapter read](#moving-one-rails-feature) on SQLite and PostgreSQL, or [follow a Writebook link](#follow-one-writebook-link) through a switch and back. Rails keeps writing to the original database.

## Start from an empty directory

Use a current Go 1.26 or 1.27 patch on Linux, including WSL2. Start in an empty directory outside a Go workspace. Leave `DATABASE_URL` and `TRAM_TEST_POSTGRES_URL` unset to use local SQLite. The `go run` command creates an app without a checkout or separate CLI installation.

**To keep the CLI**, run `go install github.com/tramhq/tram/cmd/tram@latest` once. With Go’s bin directory on `PATH`, try `tram new --help` to compare starters. Use `tram new blog` in place of the first command below.

```sh
go run github.com/tramhq/tram/cmd/tram@latest new blog
cd blog
go tool tram generate scaffold Post title:string body:text
go tool tram generate scaffold Comment post:references body:text
go tool tram db:migrate
go tool tram test
go tool tram dev
```

Open [the posts page](http://127.0.0.1:3000/posts) as soon as Tram prints the address. The [first visit](DECISIONS.md#d128-open-the-first-page-when-the-address-appears) waits up to 30 seconds for the initial build. If you see a waiting message, check the terminal, correct any errors and refresh after `tram dev: app ready`.

Add a post, then use the form below **Comments**. The reply appears in place. Refresh to confirm it was saved. Stop the server with Ctrl+C. The generated forms are public. Use sample data. Before changing the database path, [check where the schema dump goes](#choose-a-migration-target).

**Which version runs?** `tram new` and `tram --help` use the installed command. From the app folder, `tram test` asks Go to run the tool declared in the app’s `go.mod`. Run [`go tool tram --help`](#get-help-from-the-apps-version-of-tram) to see the selected tool’s commands. `go tool tram test` works even if you never installed `tram`.

**Joining an app?** Look for `tram uses Go's selected tool` in `tram --help`. Earlier installations can [silently remove a helper](DECISIONS.md#d196-run-the-apps-command-by-name). If in doubt, use `go tool tram` from the folder with the app’s `go.mod`. Check [which copy Go selected](#check-which-copy-go-selected) before [upgrading](#upgrade-an-installed-app).

* **Missing tool.** Look for `tool github.com/tramhq/tram/cmd/tram` in the app’s `go.mod`. Restore a missing declaration from version control. If only another module in the workspace supplies the tool, ask Go explicitly with `go tool github.com/tramhq/tram/cmd/tram generate --check`.
* **Unexpected version.** A parent `go.work` can hide the tool or override the app’s version. Check `go env GOWORK GOFLAGS` and `go list -m github.com/tramhq/tram`. To try the app outside the workspace, run `GOWORK=off go tool tram generate --check`. Inspect any differences before regenerating.
* **Running scripts.** Prefer `go tool tram`. A path like `./tram` runs that specific binary. Some launchers turn a command name into a path before running it.

Tram has no release tag yet. [Go selects a pseudo-version](https://go.dev/ref/mod#version-queries) for `@latest`. A module proxy can lag behind GitHub. To reproduce a particular commit, replace `latest` in `go run` or `go install` with its full public commit ID.

For framework development, run `go install ./cmd/tram` from the repo root. Reinstall after updating the checkout. Before `tram new`, use `command -v tram` to check that the shell finds the copy you installed. The executable contains the starter files. Apps created by that local build use a `replace` in `go.mod` pointing to the checkout, so their pinned commands can change before the installed starter does. Keep the replacement in place.

New apps include a [short README](blog/README.md) for the next maintainer. It points to the app’s own files, tests and the installed package guides. Regeneration leaves your edits to that README, `.gitignore` and `.gitattributes` alone. If you maintain an older app, add `/var/storage/` to `.gitignore` before saving local uploads there.

The starter [files](internal/project/starter/) and [scaffold templates](internal/generate/seed/) become yours to edit. Use singular names like `Article` and snake_case fields. Tram appends `s` to make collections. The scaffold supports required `string`, `text` and [`integer`](#store-a-whole-number) fields plus one `references` field to an existing top-level scaffold. It generates an index, a form, a create action and a show page for each top-level resource. A nested resource adds a discussion to its parent. Both resources can be scaffolded before the first migration. To [share one source between posts](#cite-one-source-from-two-posts), use two references in a handwritten migration.

Scaffolding builds and initializes `db/migrate` and its imports to [order the new migration](#check-merged-migrations). Use trusted code that only registers migrations at startup. No database connection is needed.

The CLI prints the files it changed. Review the added route, permitted fields, model validations and any edits to the parent show action and view. If a hand-written action or view no longer has its scaffold call or signature, Tram stops before writing. The project can be missing models after a scaffold. Run `go tool tram db:migrate` to generate them.

To update forms seeded by an older CLI, add `autocomplete="off"` to the form in its HTML and call `ctx.NoStore()` before rendering the page that contains it. Include parent pages, separate lists and validation responses. These two changes [address different ways Back can restore unsent text in Chrome](DECISIONS.md#when-back-restores-the-whole-page). Save your work before leaving a page and close other tabs on a shared browser. Regeneration never replaces your controllers or form templates.

### Check what the scaffold saved

Start a [fresh app](#start-from-an-empty-directory) with a post and a summary. With `tram` installed, run

```sh
tram new journal
cd journal
go tool tram generate scaffold Post title:string summary:string body:text reading_minutes:integer
go tool tram db:migrate
go tool tram test
```

In `app/controllers/posts.go`, try this before the call to `models.Posts().Create`.

```go
submitted.Summary, submitted.Body = submitted.Body, submitted.Summary
```

Run `go tool tram test` again. Expect `TestCreatePost` to stop at `wrong saved Summary`. The redirect and the page title can both be right when two values changed places. Remove the swap and check again.

For an existing app, add checks to its own controller test after `apptest.Last`. Compare each field with what the app should store. Keep a separate page assertion as in [the comment example](README.md#what-an-app-looks-like). The test sends a POST directly. To check the names on the inputs too, fill in the actual form with different values. [D180](DECISIONS.md#d180-read-back-what-the-scaffold-saved) covers the tradeoff.

### Scaffold an invoice

Start in another [empty directory](#start-from-an-empty-directory). A reference needs a parent with its own page. It can still be waiting for its first migration.

```sh
go run github.com/tramhq/tram/cmd/tram@latest new billing_app
cd billing_app
go tool tram generate scaffold Account name:string
go tool tram generate scaffold Invoice account:references amount_cents:integer status:string
go tool tram db:migrate
go tool tram test
go tool tram dev
```

Open [Accounts](http://127.0.0.1:3000/accounts), create an account and add an invoice on its page. Enter `1250` cents and type `draft` for the status. The amount is required and can be zero or negative. The status is required too. This scaffold does not supply a default or restrict the allowed statuses.

Try `+0009007199254740993` cents with only spaces for status. After **Status is required.** the form should still contain the exact digits and leading plus sign. Fix just the status. The invoice should appear once with the value `9007199254740993`. The same form works on the account page and its separate list of invoices.

The scaffold creates a Go struct beside the HTML for editable input. Required integer fields use the spelling sent by the browser when displaying a validation error. Review that list if you change which fields are allowed. Keep credentials and private values out of public scaffolds. Generate authentication separately.

The [workflow test](internal/project/invoice_test.go) creates the two resources and checks account isolation and exact amounts. See [D80](DECISIONS.md#d80-scaffold-an-invoice-with-an-amount-in-cents) for the upgrade and browser trial. This example has public actions. Before using real data, [add sign-in](#add-sign-in-to-your-app) and check the signed-in user's access to the requested account in each action.

### Wait for an invoice to appear

With Turbo running, add an invoice over a slow connection. The form shows **Waiting for confirmation.** You can still copy the amount and status. If the response never arrives, follow **Check invoices in a new tab**. This opens the account’s list without resubmitting or closing the first tab. A missing invoice can still be in flight. Check again before deciding whether to submit another.

A rejection supplies a fresh form for corrections. A success shows the saved invoice and clears the inputs. Try both the account and its invoices page. The [browser check](internal/check/pending_comment.go) tries to type and click again with only one byte of the redirected page in Chrome. From the repository root with Chrome available, run

```sh
go run ./internal/check benchmark
```

For an existing scaffold, [upgrade the app](#upgrade-an-installed-app) and compare the form in `app/views/invoices/list.html` with the [new scaffold](internal/generate/seed/form.tmpl). To opt in, put this paragraph **inside the form**, after the button. Keep its inputs inside the form too. Use your collection’s own GET path.

```html
<p data-tram-submitting role="status" tabindex="-1" hidden>Waiting for confirmation. <a data-turbo="false" href="{{ routes.AccountInvoicesPath(parent.ID) }}" target="_blank" rel="noopener">Check invoices in a new tab</a> before trying again.</p>
```

Run `go tool tram generate`, check the resulting changes and test both pages. Removing the paragraph and regenerating restores the old interaction. Without Turbo the browser still submits normally. For [retries after a lost response](DECISIONS.md#d150-keep-one-guest-reply-when-the-redirect-is-lost), identify the purchase on the server.

**Two invoices can look identical.** In the [paged shop](#add-payments-after-paging-invoices), lose the response after commit. Have a colleague enter the same amount and status, then add 20 more invoices. The newest page shows neither match. The older page shows both. A list cannot tell the clerk which one they saved.

In a trial the shop used one random ID per form, in a hidden input and in the link to check the result. In one transaction it reserved the ID, saved the invoice and recorded the original number and values. A retry compared the account and [each accepted field](#check-a-new-reply-field). A fresh form could intentionally save identical values.

The second tab showed the original receipt even after an edit or deletion. **No receipt yet** could mean the save was still in progress. The clerk could copy the values from the locked tab into a form with the **same ID**. The first commit won. On a mismatch the shop showed the accepted invoice and the proposed values. Check permission to see the account on both paths and decide how long to keep receipts. Scaffolds still use only the list.

### Check an index for one customer

In a [new shop](#start-from-an-empty-directory), try these two resources.

```sh
go tool tram generate scaffold Customer name:string
go tool tram generate scaffold Order customer:references description:string
go tool tram db:migrate
go tool tram test
```

Open the orders migration in `db/migrate`. After creating the table it calls `m.AddIndex("orders", "customer_id", "id")`. Follow `customer.Orders().Last(ctx)` and `All(ctx)` in `app/models/order_gen.go`. Both can use this index. [Compare plans for 50,000 orders](DECISIONS.md#try-a-customer-with-one-old-order). One customer can still have a long list.

For an existing shop, inspect the database first. An index with the same leading columns may already serve both queries. If needed, add a new version like [the blog’s reply index](blog/db/migrate/2026121302_index_comments_by_post.go). For a name collision or a name longer than 63 bytes see `go doc github.com/tramhq/tram/db.Migrator.AddIndexAs`. Keep earlier versions intact. [Rehearse on a backup](#upgrade-an-installed-app), allow space for the index and stop writers before building it. The previous app can use the new index. [An older migrator](#when-a-build-lacks-an-applied-migration) stops at an unknown version.

Run `go tool tram db:migrate`, `go tool tram generate --check` and `go tool tram test`. Regeneration alone cannot add an index. Check the actual keys in the database. In a framework checkout run [the generated shop test](internal/project/scaffold_test.go) with `go test -count=1 ./internal/project -run '^TestScaffoldWorkflow$'` on both [test databases](#checks).

### Look up an old order

In [the shop](#check-an-index-for-one-customer), run `go doc github.com/tramhq/tram/db.Collect`. Adapt the invoice method in `app/models/order_page.go`. Follow `All` in `app/models/order_gen.go` for the customer key, column list and scanner. Start with `customer.Orders().Page(ctx, 0)`. At 21 orders show 20 and pass the last number shown in the older link. Insert another order. The older link should still show just the first purchase. [Check the plan](DECISIONS.md#try-a-returning-customer) as other customers arrive.

Keep both forms usable on `/customers/1` and `/customers/1/orders`. Follow the list through the customer and order controllers, including the rejected order, to `app/views/orders/list.html`. Try a read-only history in a new tab, like the [confirmation link](#wait-for-an-invoice-to-appear). Label the tab with the customer number. Keep later links in that tab. For the earliest orders use `id > 0` and sort by ascending ID. Continue above the last ID shown.

Reject an order with a blank description. Start typing a correction. Find the first purchase and return to the draft. Try again with JavaScript off. Replacing the form while paging lost the draft in a trial. A separate tab kept the correction and error in place. Navigating away from the original page can still lose both.

From a framework checkout run `go test -count=1 ./internal/project -run '^TestInvoiceWorkflow$'` on [both databases](#checks). The [test](internal/project/invoice_test.go) reads the installed example, checks both owners and requires one query with `LIMIT 21` for each invoice page. The history UI belongs to the shop.

### Add payments after paging invoices

Start from [the billing app](#scaffold-an-invoice). On the account page show just the 20 invoices with the highest IDs. Leave the full list available at the **Invoices** link. Copy the `Page` example from `go doc github.com/tramhq/tram/db.Collect` to `app/models/invoice_page.go` and add

```go
type InvoicePage struct {
    Items []Invoice
}
```

In `app/controllers/accounts.go`, replace the `record.Invoices().All(ctx)` assignment and its error check with

```go
items, _, err := record.Invoices().Page(ctx, 0)
if err != nil {
    return err
}
invoices := models.InvoicePage{Items: items}
```

Keep `accounts.Show(record, invoices)`. In `app/views/accounts/show.html`, change the first line and the call that renders the form. Keep the rest of the file.

```html
{{ view Show(record models.Account, invoices models.InvoicePage) }}
```

```html
{{ render invoiceList(record, invoices.Items) }}
```

Now add another collection. Use sample data. Like the other scaffolds, the new form is public.

```sh
go tool tram generate scaffold Payment account:references amount_cents:integer
go tool tram db:migrate
go tool tram test
```

Expect `payments []models.Payment` after `invoices models.InvoicePage`. The scaffold can keep the original slice or an exported name like `models.InvoicePage` for each existing collection. Preserve the parent type, argument names, order and spacing. Keep the final call that passes those arguments to the view. Review the diff and update any other callers of `accounts.Show`. If an earlier tool still expects `invoices []models.Invoice`, [upgrade the app](#upgrade-an-installed-app) and keep the page type.

The [workflow test](internal/project/invoice_test.go) does this with an unfinished controller. It checks that the account shows the payment and the latest 20 invoices. The oldest invoice remains on the full list. [Paging the separate list and keeping a saved invoice in view](DECISIONS.md#d197-add-payments-after-paging-invoices) take additional app code.

### Find a scaffold that Go skipped

In a new app try `go tool tram generate scaffold BookingWindow title:string`. The URL is `/booking_windows`. The controller is `app/controllers/booking-windows.go`. Go treats a final `_windows.go` as a build constraint, so Tram uses a hyphen there. Ordinary names like `app/models/booking_window.go` stay the same. [The starter test](cmd/tram/main_test.go) adds a nested resource and checks both builds.

For an earlier scaffold, run these commands before applying migrations.

```sh
go tool tram routes
go list -f '{{.Dir}} {{.GoFiles}} {{.TestGoFiles}} {{.XTestGoFiles}} {{.IgnoredGoFiles}}' ./app/models ./app/controllers ./db/migrate
```

Check the declarations and your edits before renaming anything. For BookingWindow, change `booking_windows.go` and `booking_windows_test.go` in the controller directory to `booking-windows.go` and `booking-windows_test.go`. Change the migration’s file suffix from `_create_booking_windows.go` to `_create_booking-windows.go`. Leave the registered version inside untouched. For PracticeTest, look for editable validation in `practice_test.go` and carry it into `practice-test.go`. Keep actual tests in the test file. Check ownership before touching any `_gen.go` file.

Check `go tool tram db:status` on a development copy, run `go tool tram db:migrate` and `go tool tram test`, then open the collection. An old router can still build and give you a 404. [D120](DECISIONS.md#d120-keep-scaffold-files-in-the-go-build) covers the naming rules and their limits.

## Upgrade an installed app

Stop every `tram dev` process watching this checkout before upgrading or switching back. An old watcher can regenerate models with the wrong tool. After testing, restart with `go tool tram dev`.

Use this path for a versioned dependency. Check `go.mod` first. If it points to a local Tram checkout with `replace`, that checkout still controls the build.

[Back up the database and uploads together](#verify-a-backup). Work on a development copy. Set `TRAM_VERSION` to an available version or commit, then run these commands from the app.

```sh
go get "github.com/tramhq/tram@${TRAM_VERSION:?set TRAM_VERSION}"
go mod tidy
```

For PostgreSQL, [check the final URL](#choose-one-edition) for settings supplied more than once. An older build can change editions on reconnect.

**A separate module under the app.** Generation now stops at a nested `go.mod` on the way to an output, even for `--check`. For a new feature choose a destination in the app module. Keep independent libraries separate and [run their tests](DECISIONS.md#d224-add-a-calendar-without-moving-the-news) too.

For example, `example.com/flat` used a local replacement for `example.com/flat/app/models`. On a copy we moved `app/models/go.mod` aside, left the Go files in place and ran `go mod edit -droprequire=example.com/flat/app/models -dropreplace=example.com/flat/app/models` from the app root. Review the dependencies and any workspace references first. Check `go tool tram generate --check` and look for the model tests by name with `go test -v -count=1 ./app/models`.

If you already use `apptest/inherited_database.go` for something else, rename it before generation. This name now [selects the test setup for an inherited database](#test-an-inherited-database).

Choose the regeneration step by who owns the schema.

* **Tram owns the schema.** Check `DATABASE_URL` points at your development copy. On an existing database, [check the migration history](#inspect-migrations-before-applying-them) if the pinned version offers `db:status`. Review pending work before running `go tool tram db:migrate`.
* **This app only reads another app’s tables.** Leave `DATABASE_URL` and any source connection settings unset. Run `go tool tram generate`. It uses the checked-in schema and does not contact the source.

If your app already defines `NewBrowser` on its test session, rename that helper and its callers. The [generated method](#keep-two-people-signed-in) now has that name. Regeneration leaves both declarations intact. The compiler points to both files. See [the upgrade example](DECISIONS.md#d114-keep-two-people-signed-in-to-one-test-app).

In the app’s `apptest` package, also check for functions named `NewWithSQLCounts` or `withFixtures`. Rename your own if necessary. The [SQL count helper](#count-sql-calls-on-a-page) shares fixture setup with `New`.

Finish the upgrade and run the app tests.

```sh
go mod tidy
go tool tram test
```

The first `go mod tidy` records dependencies needed by the new version before the CLI builds. The second accounts for changed imports after regeneration. If a pinned command stops with a missing checksum right after an upgrade, run `go mod tidy` and retry. Review `go.mod`, `go.sum`, the schema and generated files. Check the old links and files on a copy before deploying. [Submit an old form](#keep-a-reservation-across-rollback) even if just the question changed. Verify that the previous binary can still read the upgraded data before relying on it for rollback. On Linux, [check how the server handles SIGTERM](#stop-a-linux-service).

### Upgrade the generated router

The [router](blog/internal/router/router_gen.go) now names controller types through [one more generated file](blog/internal/router/internal/controllers/aliases_gen.go). Keep editing actions in `app/controllers`. The directory `internal/router/internal/controllers` belongs to the router.

For an existing app, review this [starter attribute](internal/project/starter/.gitattributes) before checking out the new file on a system that converts line endings.

```gitattributes
internal/router/internal/controllers/aliases_gen.go text eol=lf
```

Stop old watchers. Follow the [upgrade steps](#upgrade-an-installed-app), then run `go tool tram generate --check`. For this change alone, expect one new file and one changed import in `internal/router/router_gen.go`. Check both in. If a handwritten file occupies the path, preserve it and move the helper and its callers before regenerating.

To roll back, restore the previous app and pinned tool together, including the absence of the new generated file. Changing only the tool can leave aliases behind. An older `generate --check` can then pass while `go tool tram test` fails after you retire a controller. See [the upgrade trial](DECISIONS.md#d142-keep-the-router-when-only-a-controller-body-changes).

### Recover a model after a partial restore

```sh
go tool tram generate --check
```

Suppose you tried Citation, then restored the app from before it had citations. The [check](DECISIONS.md#d173-find-a-model-left-behind-after-a-restore) can stop here.

```text
tram: app/models/citation_gen.go: Tram does not generate this file from db/schema.json. Restore the matching files or move this file outside the app if the model is gone. Rerun go tool tram generate
```

Stop old watchers. Compare the selected app revision, pinned tool, saved schema and generated files. If you still want Citation, restore them together. Otherwise preserve the leftover outside the module and check for related files such as `app/models/citation.go`. Review callers too. Run `go tool tram generate`, review the diff, then rerun the check and `go tool tram test`. Check your [database copy separately](#compare-two-installations).

The check recognizes Tram’s header and `package models` on regular `*_gen.go` files directly in `app/models`. Changing the suffix or editing the header can hide a leftover. Generated files alone do not trigger a development rebuild. Run the check explicitly after restoring files.

The check also recognizes the destination marker in named model outputs one level down, including a renamed `*_gen.go` file. Removing the last entry in [ModelPackages](#start-a-calendar-beside-the-news) does not retire those files automatically. Compare the declaration as well as the dump. An older tool can miss a whole folder. Build and test even if its drift check passed.

### Upgrade generated models

A guest should see the title they submitted whichever branch added a column first. After [regeneration](#upgrade-an-installed-app), a model lists `id` first, then columns by name. A database’s physical column order can differ. Review compiler errors in your own code.

A new nonempty `db/schema.json` includes `"$tram": 2`. If an older tool reports that it cannot read a number as a column list, keep the marker. Stop the watcher and regenerate with the app’s pinned tool. To switch back, restore the previous tool, schema dump and generated files together. Check any records written while versions were mixed.

* For a positional literal, look up the old field meanings before changing it. Write `models.PostParams{Title: "June issue", Body: "Plant now"}`. A blank field in the generated type makes the compiler flag old positional calls. Leave it out.
* In a hand-written query inside `app/models`, use the new pair together. For example, replace `scanDraft` and `draftColumns` with [`readDraftProjection` and `draftProjection`](blog/app/models/draft.go). Avoid `SELECT *` and `RETURNING *`. For a subset, name the columns and scan in exactly that order.
* Test with distinct values. Read them back by column name from the table. Compare the upgrade with an [empty install](#check-merged-migrations). If you compare JSON bytes or printed structs, review those too. Check earlier data independently. Neither generation nor migration can recognize two text values that were already swapped.

[The change](DECISIONS.md#d131-keep-field-meanings-across-branches) leaves stored rows in place. For rollback keep the previous app, pinned tool, dump and generated sources together. Check database compatibility separately.

### Check a generated create

For a single write the usual call is enough.

```go
reply, err := post.Comments().Create(ctx, params)
if err != nil {
	return err
}
```

[Generated code](blog/app/models/comment_gen.go) validates first, inserts and reads the record before committing. On error, ignore the result. **Do not retry blindly.** If the connection failed during commit the record may exist. [Keep a receipt](#retry-a-guest-reply) for a form someone can submit again.

For several writes, pass `tx` to each call inside [a transaction](blog/README.md#save-two-changes-together). Return any error from the callback. The generated method leaves the caller’s transaction open. Hand-written SQL remains your responsibility.

**Upgrading.** [Regenerate](#upgrade-generated-models) and run the app tests. The caller still supplies a `db.Context`. Its `DB()` normally returns a pool (`*sql.DB` or `*db.Database`) or the current `*sql.Tx`. For a reserved connection, start a transaction yourself and pass that transaction. An unfamiliar executor now fails before the insert. Look for a test recorder or production rule that wraps the pool. Have `DB()` return the current executor on each call. Test a generated `Create` through the wrapper.

For a wrapper, follow the [blog’s query recorder](blog/internal/testdb/read.go). Previously its `DB()` returned the recorder itself. Now it supplies the rule separately.

```go
func (r *Read) DB() db.Executor {
	return db.WrapExecutor(r.Executor, func(ex db.Executor) db.Executor {
		return recording{ex, r}
	})
}
```

The recorder watches list queries. The tests also use this context for setup writes. Always delegate to `ex`. Closing over the pool can write outside the transaction. Tram calls the function once for the original executor and again for a new transaction. Share any counters across those calls. To remove the rule, return `r.Executor`. Check each path that needs the rule. [Calls through a separate pool](#count-sql-calls-on-a-page) never reach it.

[Try two rules](db/insert_test.go) that record and refuse an insert through both a pool and a transaction. The check covers SQL calls through the supplied executor. It cannot count transaction boundaries.

**Interrupt the read.** From the repository root run this on SQLite and a [dedicated PostgreSQL database](#checks).

```sh
go -C blog test -count=1 -v ./app/models -run '^TestCreateReplyReadFailure$'
go test -count=1 ./db -run '^(TestWrapExecutor|TestInsertReturningRejectsUnknownExecutor|TestInsertReturningDiscardsPartialScan)$'
```

[The test](blog/app/models/create_test.go) withholds a reply after the database has produced its row. Expect no committed reply and exactly one on retry. A [conversion error](db/insert_test.go) on a later column must discard the fields already read. In a second case the driver loses the acknowledgment after a real commit. Expect an error and one saved reply. See [D209](DECISIONS.md#d209-read-the-new-record-before-committing).

### Keep a guest reply during maintenance

A guest may be typing when you take the journal down. Stop the [standalone blog](#deploy-one-file) and its other writers. Let accepted requests finish. Run the same binary on the old listener, using its usual address.

```sh
ADDR=127.0.0.1:3000 ./blog maintenance
```

This mode needs no database, uploads or workers. It returns 503. If you use a proxy, pass through the 503 body and content type. A guest who tries to reply from an open post or discussion sees **This attempt did not save your reply. Copy it before leaving this page.** With Turbo the original field stays editable. Without Turbo the normal guest form returns a read-only copy of the submitted text. The copy requires a URL-encoded form of at most 1 MiB. Send one valid body field and optionally the [reply ID](#retry-a-guest-reply) from the form. The copy omits that ID. Other forms get a plain notice. Copy long drafts and private edits before submitting. Going Back may lose the draft.

Stop maintenance before restarting the journal. Open a fresh tab, check the story and look for an already saved reply before posting once. A request accepted just before shutdown might already have committed. [Try the browser check](internal/check/browser_maintenance.go) on Linux with `go run ./internal/check browser` from the repository root. See [D129](DECISIONS.md#d129-keep-an-unsent-reply-during-maintenance) for the limits of the check.

### Verify a backup

For the local blog, stop the server, workers and any other writers. Close all database connections cleanly. Keep the SQLite database and any of its [journal files](https://sqlite.org/howtocorrupt.html) together. Save the local uploads from `var/storage` at the same time. If the app uses different paths, a bucket or PostgreSQL, take a matching backup of the configured stores.

Restore into a separate, empty location. Before connecting the app, isolate outgoing mail and background work from production. Verify a recent post and reply by URL and compare an attachment's bytes with the original. A database integrity check alone [missed 1,301 lost rows](DECISIONS.md#check-the-restore-before-changing-sqlite).

For a running SQLite database, use a [SQLite backup method](https://sqlite.org/backup.html) such as `VACUUM INTO` with a fresh destination. Copying only a live `.sqlite3` file can lose committed data. A database snapshot does not include uploaded files.

#### Retry an accepted reply after a restore

Run this [blog exercise](blog/testdata/pressure/restore_test.go) from the repository root. It creates disposable data, stops the first server and opens a second one without scheduled work or mail delivery. SQLite uses a `VACUUM INTO` copy. Set the [PostgreSQL test URL](#checks) to repeat with a reopened private schema. That exercises the restored state without transferring a PostgreSQL backup.

```sh
go run ./internal/check restoreguest
```

Expect the check to pass only after it demonstrates all three outcomes.

1. Every app migration is recorded. Without the unique index on the [reply key](blog/app/models/reply_receipt.go), both an old submission and a new one return HTTP 500. Neither saves anything.
2. With the index restored, the earlier form redirects without another reply. Sending the new form twice adds one reply, one receipt and one queued notification. The earlier mail, job and schedule stay in place.
3. Remove only the receipt for the new form. The index still works. The same form creates a second reply and a second notification.

For a recovery rehearsal, keep a known synthetic submission and its expected result outside the backup. Compare the restored records **before** writing. If a receipt is missing, stop and reconcile it with accepted replies and pending or delivered mail. Retrying can duplicate both. [A fresh submission alone passed](DECISIONS.md#d156-retry-a-form-accepted-before-the-backup) even with all earlier receipts missing.

Use a separate throwaway copy for writes. Rehearse the earlier submission and a new one. Check the page, saved rows and which messages the worker could claim. Discard that copy, including its new mail. This exercise cannot verify a live site, its entire backup or delivery.

#### Save a second story after a restore

From the repository root, run both rehearsals together or as part of `go run ./internal/check test`.

```sh
go run ./internal/check restoreguest restoreaccount
```

The [account check](blog/testdata/pressure/restore_account_test.go) uses fresh disposable data on the same engines as the guest exercise. Two readers each have a saved story and a private draft at revision 2. Expect three results.

1. Despite a complete migration history, an extra unique index on `bookmarks(reader_id)` blocks a second story. Both lists and drafts stay intact.
2. After removing just the test index, saving Busy twice leaves Busy then Quiet in one list and only Busy in the other. Each bookmark keeps its place.
3. One author resumes the draft, saves revision 3 and tries the older edit. The app refuses it. The other draft stays at revision 2.

When rehearsing on a disposable copy, compare both accounts with known records before writing and again after each change. [In a trial a successful save hid the loss of the earlier story](DECISIONS.md#d162-save-a-second-story-after-a-restore). If either account differs, keep the site offline and investigate the records and schema against a known good copy. This check exercises the models. Check [sign-in and open tabs](#keep-a-saved-list-open) separately.

#### When the backup is older than the live site

Rehearse on an isolated host with no public traffic or delivery. Keep the old address [in maintenance](#keep-a-guest-reply-during-maintenance) or offline. Do not redirect it to an earlier snapshot. Record numbers, discussion revisions, account state and pending jobs can go backwards. A new process alone cannot tell which operations were accepted after the backup.

On disposable data, take a stopped backup including a discussion. Restart, add a second story and leave a guest reply unsent. Stop writers again. Serve the checked backup on a different host. On Linux loopback try `127.0.0.1` for the original and `127.0.0.2` for the copy. Check an old tab and a fresh tab. No reply or notification should move automatically. Check the story before manually copying a reply.

Reconcile changes since the backup before resuming service at the original address. Include issued links and sequence values, access, sessions, uploads, accepted writes and work that may already have been delivered. If you cannot establish continuity, keep the sites separate. Changing the address alone cannot recover lost work.

#### Match each attachment to its post

The [reference blog binary](#deploy-one-file) can check every recorded upload while the server and workers are stopped. From the original deployment directory on Linux, capture a fingerprint of the known good data. This example uses the default SQLite filename and local storage. Keep the binary and the result somewhere safe outside the backup.

```sh
expected=$(env -i DATABASE_URL="$PWD/tram.sqlite3" BLOG_STORAGE_ROOT="$PWD/var/storage" \
  ./blog attachments:check --digest) && printf '%s\n' "$expected"
```

Stop on any error. Keep writers stopped until the backup finishes. Restore the database and files together in a separate directory. Set `RESTORE_DIR` to its absolute path. Check that **both paths point to the restore**. A check that still reads the original files can pass even if the copies are missing.

From the original directory, use the same binary and the trusted `expected` value. In a new shell, set `expected` to the 64-character fingerprint you saved from the original deployment. Never generate the expected value from the copy you are checking.

```sh
env -i DATABASE_URL="${RESTORE_DIR:?set RESTORE_DIR}/tram.sqlite3" \
  BLOG_STORAGE_ROOT="$RESTORE_DIR/var/storage" \
  ./blog attachments:check --expect "${expected:?use the original digest}"
```

Expect a count of verified files and zero failures. An empty set reports that no files were checked. Without the fingerprint, `attachments:check` still catches a missing or changed file and a missing post. A file attached to a different post, a changed name or a lost association can pass that check. [Comparing fingerprints](DECISIONS.md#d94-check-recorded-attachments-against-a-stopped-backup) catches those changes. Keep a failed restore offline. Recover a matching pair of backups and check again.

The command requires an explicit database and store. SQLite can create journal side files, so work in a writable directory. For PostgreSQL supply the reader URL in `DATABASE_URL`. For [a bucket](#use-a-private-s3-bucket) supply the storage settings for that copy instead of `BLOG_STORAGE_ROOT`. Each run reads every linked object. The command does not look for orphan files or check other data such as replies. Continue to verify links, access and post contents separately.

**In your own app.** The command belongs to the reference blog. If your app uses the [post attachment example](storage/doc.go), build a checker in a separate development copy. If the pinned version predates `storage.CheckAttachments`, use a version that includes it in that copy. With app writers stopped, open the database with `db.OpenReader`. Pass the directory containing the files as `root`.

```go
report, err := storage.CheckAttachments(ctx, database, storage.Local{Root: root}, models.Post{}.Attachment())
```

Stop on any error. Compare `report.Digest` from the original and restored copies using the same checker binary. This checks a table with one attachment field. Run `go doc github.com/tramhq/tram/storage.CheckAttachments` in the development copy for the full contract.

## Add sign-in to your app

From a `tram new` app, stop the development server and run the following once. You can add sign-in before or after scaffolding your first resource.

```sh
go tool tram generate auth
go get ./cmd/migrate
go tool tram db:migrate
go tool tram test
go run . account:add --dev
go tool tram dev
```

Review the files printed by the first command. The second command resolves new dependencies using the migration program alone, so the rest of the app can still be waiting for generated types. Enter an email address and a password of at least 15 characters at the prompts. Visit [the sign-in page](http://127.0.0.1:3000/sessions). Return there to sign out. Try [password recovery](#reset-a-forgotten-password). Customize the generated forms, mail and [tests](blog/app/controllers/sessions_test.go) in your app. For a deployed account use `account:add` without `--dev` and [configure mail](#deliver-queued-mail).

In the billing example, `account:add` creates a sign-in identity. **New account** creates a public billing record. Signing in takes you back to the public list. Open `/sessions` to check your identity or sign out. Your app decides which billing accounts a login may access.

**Existing actions stay public.** Only your app can decide what requires an account. From inside the app, run `go doc github.com/tramhq/tram/auth` to see how to protect a scaffolded form. A guest gets an empty session from `auth.Current(ctx)`. Pass `session.FormToken` to the view. Check `auth.Require(ctx)` at the start of the write, even when the view hides the form. [The blog](#who-can-publish) adds a sign-in link, checks the session in its create action and takes the author ID from the session. Its equivalent command is `author:add`.

If you have edited startup code, the generator stops before writing. Run `go tool tram generate auth --keep-custom-startup` to get the app files and examples for the startup files you own. Merge those examples by hand before running `go get ./cmd/migrate`. Keep your hooks and schedules. Check both migration paths, the test setup, account creation and the job server. Ordinary filename and route conflicts still stop generation.

## Moving one Rails feature

A reader bookmarked `/books/coast/chapters/ferry.html` years ago. An editor still changes the chapter in Rails. Can a Tram binary serve that link, respect a withdrawal and hand the route back without restoring a backup?

On Linux with Go, Python 3.9+ and local Docker, try the [optional comparison](internal/check/testdata/rails/). The first command uses SQLite. The second starts an isolated PostgreSQL server. The Rails comparisons run Ruby inside Docker. This one downloads a pinned image and public gems.

```sh
python3 internal/check/testdata/rails/replay.py
python3 internal/check/testdata/rails/replay.py --postgres
```

The [Rails controller](internal/check/testdata/rails/library.rb) defines the starting behavior. The [reader](internal/check/testdata/rails/reader/main.go) has [routes for chapters and books](internal/check/testdata/rails/reader/config/routes.go), a [chapter controller](internal/check/testdata/rails/reader/app/controllers/chapters.go), a [scoped read](internal/check/testdata/rails/reader/app/models/chapter.go) and [a typed HTML view](internal/check/testdata/rails/reader/app/views/chapters/show.html). The check visits the same 24 links before, during and after the switch. It follows links to books served by Rails during the switch. An editor changes, withdraws and republishes a chapter. The test switches back while both apps are live, stops Tram and checks the links again. It also proves it can detect one forgotten routing rule and a draft exposed by a faulty query.

Now the publisher keeps the chapter published but restricts it to members. The old reader still compiles. On disposable data it returns the private edition on all four bookmarks. [Follow the change in access](internal/check/testdata/rails/README.md#when-rails-changes-who-can-read-a-chapter) to see when to hand the route back. With the updated reader, a guest gets 404 and Rails still serves the page to a member. Requests with cookies or an Authorization header stay with Rails.

Now [remove the temporary switch](internal/check/testdata/rails/README.md#read-the-next-chapter-after-rails-stops). After Rails and the switch stop, guests open the same bookmarks and follow the book links at the original address. Try `/books/hills/chapters/ferry.html/`. Follow **Next chapter** to Summit. The link skips anything a guest cannot read. The reader still needs the publisher’s schema. Sign-in, editing and migrations stay with the publisher.

The local [reader](#keep-an-existing-link) opens SQLite read-only or uses a PostgreSQL role with permission to read only books and chapters. Rails owns every write. On invented data, [a request assigned before the switch](internal/check/testdata/rails/README.md#when-a-request-is-already-on-its-way) got a 502 even as new visits succeeded. Wait for assigned requests to finish before stopping the old reader. This chapter check uses synthetic requests. The separate title check below hands off one write.

[Build and test the reader before connecting to Rails](internal/check/testdata/rails/README.md#build-the-reader-without-access-to-rails). [Choose a separate migration target](#choose-a-migration-target) for new tables. [D61](DECISIONS.md#d61-compare-a-moved-read-with-the-old-rails-behavior) records the first trial. [D69](DECISIONS.md#d69-give-an-existing-bookmark-a-typed-route) covers the move to generated routing.

### Hand one correction back to Rails

On Linux with local Docker, [replay a title edit](internal/check/testdata/rails/README.md#give-a-title-correction-back-to-rails) on invented Rails data in both databases.

```sh
python3 internal/check/testdata/rails/edit.py
```

Rails corrects a title. A [small Go command](blog/testdata/rails_editor/main.go) makes the next correction using the same `lock_version`. Each edit must also appear in the [history Rails keeps](internal/check/testdata/rails/editor/posts.rb). Force that entry to fail and verify the old title and revision are intact. Retry the same correction. Rails rejects an old form, reloads the new title and accepts another edit. The blog’s [January archive](#read-an-existing-database) keeps linking to that post on Rails.

Pause one editor after reading the post. Let the other save, then finish the first request. Look for `Both writers rejected interrupted edits without changing history` on both databases. [Try the next revision too](DECISIONS.md#d140-keep-the-revision-that-supplied-the-old-title). A matching revision on the final write alone let one editor overwrite a title it had never seen.

The regular checks run [the Go side](blog/testdata/rails_editor/main_test.go) against another Go writer. Run this comparison when either editor changes to try the actual Rails callbacks too.

Finish outstanding writes before switching. The command trusts the local test harness and can write to its target. Keep it out of your app. See [D108](DECISIONS.md#d108-keep-the-title-and-its-history-together) for the failed write and a title that stays with Rails.

### Keep notices when the writer changes

An editor wants one shared inbox of title corrections. Even an immediate undo should show both edits. A writer can stop after committing and an earlier version can come back.

```sh
go -C blog test -count=1 -run '^TestPendingTitleNotices$' ./testdata/rails_editor
```

Run from the repository root on SQLite, then set `TRAM_TEST_POSTGRES_URL` to a dedicated test database and repeat. [The test](blog/testdata/rails_editor/main_test.go) uses the Go editor twice. It runs the SQL a Rails migration would install while one writer has read a post and has yet to save it. The [separate Rails replay](internal/check/testdata/rails/#give-a-title-correction-back-to-rails) checks the original writers without this change.

Look for two revisions of the first post and a late revision of another. Marking one notice read twice must leave the other two. Keep the author and both titles from history, even after a transfer. Make a history write fail. The post and its pending notice must roll back together. After retry, the notices survive removal of the trigger.

Then [change a default in Rails](internal/check/testdata/rails/#change-a-default-during-the-handoff). A title can still save after the inbox stops working.

See [the handoff and its limits](DECISIONS.md#d214-keep-a-notice-when-the-writer-changes) before trying it on a copy of an app. The example has one inbox, a known pair of writers and a permanent history. It sends no mail.

### Record why a title changed

The last Rails writer has stopped. The previous Go editor still writes five history fields. Add a reason without losing an unread correction.

```sh
go -C blog test -count=1 -run '^Test(PendingTitleNotices|TitleReasonAfterHandoff)$' ./testdata/rails_editor
```

Repeat on a [dedicated PostgreSQL test database](#checks). The [fixture](blog/testdata/rails_editor/reason_test.go) adds `reason TEXT NOT NULL DEFAULT ''`. Old rows and older writers get the empty string. The new writer saves the reason in the same transaction as the title, history and pending notice. Read back the reason after switching writers.

The post should say Rain at revision 14 and still belong to author 2. Revision 10 should stay read. Expect four unread changes, with a reason on revision 13 and an empty reason on 14. Try a unique index on `pending_titles(post_id)` while 11 is unread. Revision 12 must fail. A stray key for 13 without any history must also stop the new writer. Repair each test copy and retry. [Check the writer’s grants and rollback order](internal/check/testdata/rails/#change-a-default-during-the-handoff) too.

This test starts at the editor’s tables. We also tried the migration in [a native journal and an inherited archive](DECISIONS.md#d216-keep-a-reason-for-a-title-correction). The archive needed an explicit handoff. Keep ordinary migration commands off untracked databases.

### Start Tram history on an inherited database

Use this only for a planned transfer of schema ownership. [Keep using the reader](#start-a-reader) while Rails owns it. For a Tram app with missing history, [recover the original records](#choose-a-migration-target).

Try [the handoff test](db/adopt_test.go) on SQLite, then on a [dedicated PostgreSQL database](#checks).

```sh
go test -count=1 -v ./db -run '^TestAdopt'
```

The test keeps the post titled Rain. The app rejects the first attempt. A nullable field then makes the first migration roll back. Change the app’s answer to “archive changed” and try again. The empty history must stay empty. After approval, only version 01 commits. The next migration rejects a nullable label. Check the original post again, including its new empty reason.

For the [title archive](#record-why-a-title-changed), register the change in the app’s `db/migrate` package as usual.

```go
func init() {
    db.Migration("2026121501_reason", func(m *db.Migrator) error {
        return m.AddString("title_changes", "reason")
    })
}
```

Rehearse on a restored copy. Keep exclusive access. Use a separate app command importing **all** of `db/migrate`. Verify the target every time and open a dedicated pool with `db.Open`. The database must already contain an app table whose name starts with a character other than `_`.

```go
return d.Adopt(ctx, "2026121501_reason", checkArchive)
```

Write `checkArchive(ctx context.Context, d *db.Database) error` in the app. Read the original versions, required keys and starting data. Check that old triggers are gone. Return an error for an unexpected state. [Adopt](db/adopt.go) calls it before writing while the first version is pending. Keep the check read-only. Close its rows before returning. If the first version is already recorded, the history is valid and this build knows every recorded app version, `Adopt` skips the check and the migration. The same table also holds `tram:` framework versions. Only app versions need matching registrations. Verify the column, pending notices and previous writer separately before proceeding.

Close that pool. Run `go tool tram db:status` and inspect the remaining versions. Use [normal migration](#choose-a-migration-target) for them. A dump for generation needs a decision about [tables the app handles in SQL](DECISIONS.md#labels-on-inherited-posts). After an interruption, check the schema and records against the backup before retrying the same build. Never add a version by hand. Older binaries know only their own registrations.

In an [upgrade test](#test-a-migration-with-existing-rows), use `apptest.NewDatabaseBefore(t, "2026121501_reason")`. It gives you the empty tracker. Load the old tables and essential data from an app fixture for that engine. Insert a correction without a reason. Run the same handoff, then `d.Migrate(t.Context())`. Read the correction and check its pending key and empty reason. For a fresh installation, supply the same starting tables without user records. For [fresh app tests](#test-an-inherited-database), load that starting state for each session.

### Test an inherited database

After [taking over the schema](#start-tram-history-on-an-inherited-database), add a label to an old post. Run [the newspaper example](internal/project/inherited_test.go) from the repository root on SQLite and again on a [dedicated PostgreSQL database](#checks).

```sh
go test -count=1 -v ./internal/project -run '^TestInheritedSessions$'
```

Expect the Label scaffold test to pass as written. [The app’s test](internal/project/testdata/inherited/app/controllers/archive_test.go) checks a label on Harbour and a refused link to a missing story. The small posts table is for reading existing stories. The workflow changes Harbour to Station in the fixture after the one-time install. Each session must report `expected Harbour in the archive` before running the first migration.

In the app, add [`apptest/inherited_database.go`](internal/project/testdata/inherited/apptest/inherited_database.go).

```go
package apptest

import (
    "example.com/notice/db/fixture"
    "example.com/notice/db/migrate"
)

func inheritedDatabase() InheritedDatabase {
    return InheritedDatabase{
        Load:           fixture.Load,
        FirstMigration: migrate.First,
        Check:          migrate.Check,
    }
}
```

* [Load](internal/project/testdata/inherited/db/fixture/load.go) gets an empty test database. Use only that pool. Create the original tables and required data from trusted, synthetic fixtures. Keep the previous app’s versions. Leave Tram migrations to Tram.
* Share [the exact first version and read-only check](internal/project/testdata/inherited/db/migrate/archive.go) with the handoff command. Use the starting schema from **before** that step. A recorded first version skips the check and fails the test.
* Run `go tool tram generate` and `go tool tram test`. Both `apptest.New(t)` and `apptest.NewWithSQLCounts(t)` run the handoff, later migrations and system installers on each fresh database. Reader sessions and the framework’s [NewDatabase](apptest/database.go) keep their own setup.

Keep one test that reads an old story. Change its title in the fixture and check that the test fails. A scaffold test alone can pass without the old tables. Keep a separate [upgrade test](#start-tram-history-on-an-inherited-database) for rows that change during migration.

**After a tool change.** For `undefined: InheritedDatabase`, check the file name, [the selected tool](#check-which-copy-go-selected) and the generated adapter. Regenerate with the pinned tool. For `undefined: inheritedDatabase`, check the function name and build tags. Use a regular file that builds on every test run. A `_test.go` suffix can leave controller tests using the wrong database. Run the whole app’s tests.

**When adding sign-in.** Merge [custom startup files](#add-sign-in-to-your-app) by hand. Keep the approved target. In the larger [title archive](DECISIONS.md#labels-on-inherited-posts), `inheritedTables` lists the tables we query in SQL and omit from generation. Keep it alongside the new installers in `cmd/migrate`.

```go
systems := append([]db.SystemSchema{inheritedTables}, setup.Systems...)
return db.Migrate(ctx, "db/schema.json", systems...)
```

If the dump stops on a Rails metadata column, check [which versions committed](#inspect-migrations-before-applying-them) before correcting the list and retrying.

### Follow one Writebook link

The [Rails reference collection](https://rubyonrails.org/docs/reference-apps) includes Writebook. In this [second comparison](internal/check/testdata/writebook/), run the published Rails app with disposable books on SQLite. Move a guest’s Markdown link to a separate Tram reader. An editor changes the page, renames the book, withdraws it and brings it back in Rails. The original address has to keep working in both directions.

```sh
python3 internal/check/testdata/writebook/replay.py
```

Use Linux x86-64 with Go, Python 3.12 and a local Linux Docker engine running under your own account. See the [download list and limits](internal/check/testdata/writebook/). The [reader](internal/check/testdata/writebook/reader/config/routes.go) handles only the agreed public reads. Rails keeps the error page, all account handling and all writes. Rename a page to **Café** and Rails takes back its Markdown links too. A rename back to an ASCII title returns the same links to Tram. The check compares the exact Markdown and selected HTTP headers. It sends the last page tag back on a repeat visit. An unchanged page needs an empty 304, an edit needs new text, and a withdrawal needs a 404 even with a previously valid tag.

### Start a reader

Use this when the original application owns the database. From an empty directory outside a Go workspace, create a separate app and run its tests before connecting to any source.

```sh
go run github.com/tramhq/tram/cmd/tram@latest new --reader library
cd library
go tool tram routes
go tool tram generate --check
go tool tram test
```

If the usage line still says `tram new NAME`, the downloaded tool predates the reader. In the first command, replace `latest` with `a55f8844d89beb48c2dd82f460695e95a72912ea` to run [the version checked here](https://github.com/tramhq/tram/commit/a55f8844d89beb48c2dd82f460695e95a72912ea). A later commit with the same option also works.

The [generated guide](internal/project/starter/reader/README.md.tmpl) walks through a public title at `/posts/7`. Declare `{Name: "posts", Only: route.Show}`, write a test with `apptest.NewReader(t)` and query the old table in `PostsController.Show(ctx, id)`. The test changes a public post to a draft. The same request must now get 404. Inspect the old app’s actual publication rules first. The guide assumes a boolean column. This blog keeps [private drafts](blog/app/models/draft.go) in a separate table. For a copy of the blog, query public `posts` only.

Leave `db/schema.json` as `{}`. Neither the CLI nor the app needs a migration to read the source. The reader has no `cmd/migrate` and its binary rejects `migrate`. Scaffold and auth generation also check for the `cmd/migrate` directory. If a customized app owns its tables and dropped that directory, restore it before using those commands.

After checking a disposable copy, try `SOURCE_DATABASE_URL=/path/to/existing-copy.sqlite3 go tool tram dev`. The welcome page at `/pages` only proves startup. Check a known public row, a private one and a withdrawal. The binary also requires `SOURCE_DATABASE_URL` and ignores `DATABASE_URL`. [Inspect the starter](internal/project/starter/reader/main.go.tmpl) and [the choices behind it](DECISIONS.md#d101-start-a-reader-without-a-migration-program).

### Read an existing database

Use [`db.OpenReader`](db/reader.go) with a source chosen by your app. Keep the schema and writes with the app that owns the data. In the [chapter reader](internal/check/testdata/rails/reader/main.go) that means a separate `LIBRARY_DB`.

```go
library, err := db.OpenReader(ctx, os.Getenv("LIBRARY_DB"))
if err != nil {
    return err
}
defer library.Close()
```

A missing source fails. [Test the read on a disposable schema](#test-a-read-from-another-app). Supply a literal SQLite filename or a PostgreSQL URL naming the database. SQLite opens an existing file read-only. It may need [supporting files](https://www.sqlite.org/wal.html#read_only_databases) in the directory. On PostgreSQL, give the account only the reads it needs. Each new connection defaults to read-only transactions, but SQL can change that setting. Enforce visibility in the [query](internal/check/testdata/rails/reader/app/models/chapter.go). A database grant to read a table can include unpublished rows.

To try the [blog command](blog/internal/archive/export.go), pick a UTC month with a post in a local blog. From the repository root, adjust the date and filename as needed.

```sh
CGO_ENABLED=0 go -C blog build -o blog .
DATABASE_URL=blog/tram.sqlite3 ./blog/blog archive 2024-02
```

The command prints the whole month with links back to the site. For up to 20 valid posts its HTML matches `/archive/2024/02`. The [web page](#open-a-busy-monthly-archive) has an older link when there are more. It starts no server or workers and runs no migrations. It fails for an empty month. Use it only for a source where **every matching post is public** and `posts(id, title, created_at)` has the blog's meaning and types. It cannot infer another publication's rules. Use unique signed 64-bit IDs and check that the site serves `/posts/{id}` before using these links. The reference blog’s own detail routes require positive IDs. [D77](DECISIONS.md#d77-open-an-existing-database-for-one-read) explains the checks.

The archive accepts timestamps and the UTC text Rails writes to SQLite `datetime(6)`, such as `2018-01-06 00:00:00` or `2018-01-06 00:00:00.123456`. If it reports an invalid date, check the source format, including rows just outside the month. [The query](blog/app/models/monthly/month.go) reads nearby dates to handle offsets. A date, read or render error leaves standard output empty. A failed write can leave a partial file.

### Read in a transaction

From the Tram checkout, run the [reader test](db/reader_test.go) on SQLite and again on a [dedicated PostgreSQL test database](#checks).

```sh
go test -count=1 -run '^TestOpenReader$' ./db
```

Try reading a story through `Begin`, `BeginTx` and a reserved connection. An ordinary write to the source should fail in each transaction, even on a writable primary. This also covers libraries that use `reader.DB` as a `*sql.DB`. To hold one view across several reads in a controller, use [`ctx.Snapshot`](#read-before-a-write).

With earlier versions of Tram on PostgreSQL, `Begin()` could allow writes or fail on a standby before the first read. Use `reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})` until you rebuild. Upgrade before passing that pool to a library that starts its own transactions. Use `db.Open` for a writer. [Check driver-specific access before upgrading](DECISIONS.md#d217-start-a-transaction-on-a-reader).

### Open a busy monthly archive

Click a publication date in the post list. With 21 stories in that UTC month, expect 20 links in descending ID order and **Older posts**. Open the first page in a second tab. Publish another story and follow the older link from the original tab. It should still lead to the 21st story. An empty page gives 404. A repeated or malformed `before` gives 400. Reordering IDs, changing publication dates or removing posts can change what you find between visits.

Run the [page tests](blog/app/controllers/archives_test.go) and [compare two page reads](blog/app/models/monthly/month_test.go) on SQLite. Repeat with `TRAM_TEST_POSTGRES_URL` pointing to a [dedicated test database](#checks).

```sh
go -C blog test -count=1 ./app/controllers -run '^TestMonthlyArchive'
go -C blog test -count=1 ./app/models/monthly -run '^TestArchiveRead$' -v -archive-skew
```

The second command adds 25,000 stories on March 1 and 375,000 in April behind a 42-story February. PostgreSQL returns up to 21 summaries. SQLite checks dates one at a time, stops after finding a 21st match and reads up to 20 summaries. Replaying the first SQLite query in full shows how many candidate dates it can return. Check both plans. [A short page can still take a long scan](DECISIONS.md#d137-page-the-website-and-export-the-whole-month).

### Check a database URL

Tram accepts a SQLite filename or a PostgreSQL URL beginning with `postgres://` or `postgresql://`. A Rails URL beginning with `mysql2://` and a `mysql://` URL both stop with `MySQL is not yet supported`. Keep the database and its writes with the original app. The [MySQL exercises](internal/check/testdata/mysql/) run on disposable data.

To check this from the repository root with a made-up address, run

```sh
DATABASE_URL=mysql2://localhost/tram_demo go -C blog tool tram db:status
```

Expect a nonzero exit and the MySQL message without the address. Check with the version your app uses. An older build can report a SQLite path problem instead.

### Keep the same startup options on reconnect

Two editions can have different stories with the same ID. [`db.Open`](db/db.go) reads PostgreSQL connection settings such as `PGOPTIONS` when it opens a pool. Changing a default inside the running process used to affect the next connection added to that same pool. Name the intended schema explicitly in the database URL, for example `?search_path=morning`. Use [one value for each setting](#choose-one-edition). Confirm the schema and a known record before directing traffic there.

**Changing settings.** Open a new pool with the new settings. Check a real read through it, move the callers and close the old pool after outstanding work finishes. A restart with the new configuration also opens a new pool. Changing a variable in a separate shell leaves a running process alone. Server routing, later session changes and the freshness of a read still need [their own checks](#read-a-story-while-replies-wait).

From the repository root, with [a dedicated PostgreSQL test database](#checks) and direct sessions, run

```sh
go test -count=1 -v ./apptest -run '^TestPostgresPoolDestination$'
```

The [test](apptest/pool_test.go) opens an extra connection while the first is busy, then replaces both. Each read of story 1 should return “Morning”. Change the default and open a new pool to see “Evening”. The URL that explicitly selects the first schema still returns “Morning”. Without PostgreSQL the test skips. For SQLite, run `go test -count=1 ./apptest -run '^TestSQLitePoolReconnect$'` to check the app’s registered function and connection limit after reconnecting.

### Choose one edition

An editor checks story 1 in East, then the next connection changes story 1 in West. Both editions have the right tables and migration records. [This happened in a single PostgreSQL pool](DECISIONS.md#d222-keep-postgresql-options-unambiguous) with conflicting settings.

From the Tram checkout, try the [connection checks](db/db_test.go). No database server is needed.

```sh
go test -count=1 -v ./db -run '^Test(UnsupportedDatabaseURL|PostgresURLOptions)$'
```

Both `db.Open` and `db.OpenReader`, migration and migration status should refuse each conflict before connecting.

| PostgreSQL URL query | What to do |
| --- | --- |
| `?search_path=east&SEARCH_PATH=west` | Confirm which edition owns this process. Keep one value, such as `?search_path=east`. |
| `?lock_timeout=900ms&lock_timeout=500ms` | Replace the first value. Appending a second one used to keep the first. |
| `?search_path=east&%53EARCH_PATH=west` | Check the decoded names. The second starts with an uppercase S. |
| `?search_path=east&application_name=press` | Keep independent settings together. |

Use one spelling for each option. Identical decoded values can repeat. Option names must be nonempty and contain no whitespace or equals sign. Check for malformed query pairs. Encode a literal `#` as `%23`. PostgreSQL URLs cannot contain a fragment or NUL byte.

When assembling a URL in Go, use [`url.ParseQuery`](https://pkg.go.dev/net/url#ParseQuery) and check its error. [`Values.Set`](https://pkg.go.dev/net/url#Values.Set) replaces values of that exact name. A different capitalization leaves two names. Keep the full URL out of logs. A setting such as `search_path=east,shared` still lists two schemas. Check which schema supplies the table you actually use. For [migration](#choose-a-migration-target), select one application schema. Confirm the host and database separately. This check compares query option names. It does not compare the URL path with a `dbname` or `database` option.

**Check both applications.** We tried `?options=-c%20search_path%3Deast&options=-c%20search_path%3Dwest` on two disposable PostgreSQL schemas with a different story 1 in each. [Active Record 8.1.4.1](https://github.com/rails/rails/blob/v8.1.4.1/activerecord/lib/active_record/database_configurations/connection_url_resolver.rb#L60-L62) using the [PostgreSQL adapter](https://github.com/rails/rails/blob/v8.1.4.1/activerecord/lib/active_record/connection_adapters/postgresql_adapter.rb#L339-L347) and pg 1.7.1 read West. [The earlier Tram reader](https://github.com/tramhq/tram/blob/2ed0ea649a4a527a0bff38abf038d9ad2996c819/db/reader.go) read East. The updated reader refused the URL. Keeping just East or just West gave the same story in both applications. Use the actual readers to compare a familiar record before handing over traffic. A successful database connection alone never showed the difference.

**After an upgrade.** Rebuild the executables. If the new build reports a conflict, check the final configuration of every reader, writer, worker and migration process. If older builds already used the conflicting URL, pause writes and migrations. Check each possible target separately with a known schema and a [new connection](#keep-the-same-startup-options-on-reconnect). Compare actual columns, [migration records](#inspect-migrations-before-applying-them) and affected data with a trusted backup. Even a successful command could have checked one schema and changed another. Reconcile the records and verify the intended edition before restarting. A rollback to an older executable restores its earlier connection behavior.

### Select the right SQLite file

Use an ordinary filename in an existing directory. Check the resolved path and a known record on a disposable copy first. For a new database, only the final file can be missing. The [reader](db/reader.go) requires an existing regular file. The writer can create a file. Both reject a dangling final link and nonregular files.

On Linux, a directory link changes the meaning of `..`. For example, if `current` points to `releases/one`, `current/../news.sqlite3` names the file in `releases`. Reducing that path to `news.sqlite3` first could open an entirely different database. Prefer a simple absolute filename and keep it stable while the app is running. Restart a reader after switching a link. Older apps need a rebuild with [this path check](DECISIONS.md#d110-open-the-selected-sqlite-file).

### Choose a migration target

Use an empty SQLite file or a dedicated PostgreSQL schema for a new app. Check `DATABASE_URL` before running `go tool tram db:migrate` or the deployed binary’s `migrate` command. Both [check the target](DECISIONS.md#protect-the-existing-database-on-first-migration) before creating any tables. A database with existing application tables and no recorded Tram migrations stops the command. Even a table that would fit the generated models belongs to the old app until you decide how to move it.

* **Trying Tram on an existing Rails app?** [Open a separate reader](#read-an-existing-database) with read-only access. Keep Rails responsible for the schema. The [chapter trial](#moving-one-rails-feature) does this without running Tram migrations there.
* **Taking over the schema?** [Check the first Tram migration](#start-tram-history-on-an-inherited-database) on a copy.
* **Starting a new app?** Point `DATABASE_URL` at a fresh file or an empty schema. For PostgreSQL make sure the migration connection sees a single application schema, for example with `search_path=journal` in the URL. A second schema in the search path can supply tables missing from the first.
* **Upgrading an existing Tram app?** Back up the database and uploads. If the history is missing, verify the target and restore the matching migration history from a known backup. Never create a marker or invent version rows to get past the check.

**Only framework migrations remain.** A new app can install jobs and sign-in before its first scaffold. If `tram_migrations` contains only `tram:` versions and an ordinary table such as `books` already exists, `db:status` and both migration commands [stop before applying changes](DECISIONS.md#d215-check-the-first-app-migration-after-installing-jobs). Check the selected database and compare its tables and history with the same backup. Rebuild older binaries to get this check.

Start custom system table names with `_`. An existing installer that created an ordinary table before the first app migration can now block a retry. Before upgrading, verify who owns the table and rehearse changing its name and every reader and writer on a copy. With framework history alone, the check allows tables in that namespace, even unrelated ones. Without any migration records, even a private table stops the first migration.

Both commands [stop if the app lacks a recorded version](#when-a-build-lacks-an-applied-migration). A migration record cannot identify which app wrote it. Verify the target even when the check succeeds. This protects the framework’s migration commands. A custom script using a lower-level database connection is responsible for its own writes.

Keep `db/schema.json` for the generated schema. If you call [`db.Migrate`](db/migrate.go) from Go, its second argument names **the file to replace**. `DATABASE_URL` selects the database. See the [generation command](blog/cmd/migrate/main.go) and the [deployed command](blog/main.go).

```go
return db.Migrate(ctx, "db/schema.json", setup.Systems...) // refresh the dump
```

The deployed command passes `""` for the dump. For SQLite, use a plain filename and keep the database, its `-wal`, `-shm` and `-journal` files and the dump separate from other data. Stop writers and run migrations in their own process. Keep paths stable. [The check](DECISIONS.md#keep-the-schema-dump-separate-from-the-database) recognizes standard SQLite files. Other files at the dump path can still be replaced.

On a conflict, verify the database and restore any misplaced files from backup before continuing. Never delete a live journal. If only the dump is missing or stale, correct the paths and run `go tool tram db:migrate` again. The command can rebuild the dump after a version has committed.

### Add a column without rebuilding the app

In a development app with a scaffolded Post, suppose `db/schema.json` lists `posts` without `reading_minutes`. Use the exact table name.

```sh
go tool tram generate migration add posts reading_minutes:integer
```

Review the new Go file in `db/migrate/`. It calls `m.AddInteger("posts", "reading_minutes")`. You can edit it. Forms and permissions stay as they were. The command needs trusted code. It builds and initializes the migration package and its imports to find registered versions. These packages should only register migrations at startup. Tram needs no database connection and skips the rest of the app. Readers skip this command.

The field is non-null. Existing rows and inserts that omit the value get zero for `integer`, false for `boolean` or an empty string for `string` and `text`. If the old rows need a different value, plan the change by hand. [Check the form separately](blog/README.md#let-authors-enter-optional-minutes).

1. Review all pending migrations. On an existing database [inspect status](#inspect-migrations-before-applying-them) on a development copy. For a missing table, first check the spelling and whether the migration creating it has run.
2. Check `DATABASE_URL`, run `go tool tram db:migrate` and review the schema and model changes. Run `go tool tram test` for a fresh install too.
3. For a manual change, pick a version that sorts after all registered versions. The string in `db.Migration` determines order. Copying the [blog’s earlier version](blog/db/migrate/2026121105_add_reading_minutes.go) into a newer scaffold can pass an upgrade but fail on an empty database. See [the example and tradeoffs](DECISIONS.md#d119-add-a-column-after-the-migrations-the-app-registered).

### Check merged migrations

Use the app’s `go tool tram`. Both scaffold and column generation choose a version after every migration the app registers. The string in `db.Migration` controls that order even when a file moves.

Before sharing a branch, compare any migrations that use the same version or change the same table. On an upgraded development copy, run `go tool tram db:status` and inspect the named columns and saved values. Run `go tool tram test` to exercise the migrations. It generates from the saved dump. To compare [a fresh install with an upgrade](DECISIONS.md#d130-keep-a-fresh-install-in-step-with-an-upgrade), run `go tool tram db:migrate` separately on the upgraded copy and an empty database. Save each `db/schema.json` and compare the generated models before switching back.

An older `add_clicks_to_links_to_posts` version could mean adding `clicks` to `links_to_posts` or `clicks_to_links` to `posts`. Status only checks versions. If branches shared one, compare the actual tables in each environment before continuing. Keep both original files in version control and leave history rows untouched. Tram rejects two registrations with the same version. If databases disagree about which change ran, stop and reconcile each schema on a copy before choosing a shared forward migration. Adding a column unconditionally can fail where it already exists. Test each upgrade path and an empty install. [Try a second author using the same title](#compare-two-installations).

### Compare two installations

From the repository root, with `TRAM_TEST_POSTGRES_URL` unset, run

```sh
go test -count=1 -v ./db -run '^TestMigrationStatusReusedVersion$'
```

Expect a pass. [The exercise](db/status_test.go) compares two disposable databases. On one, an older version made each title unique. A later build used the same version to make titles unique *per author*. On the other, only the later build ran. Both show the same applied version and column dump.

| Attempt | Upgraded | Fresh |
| --- | --- | --- |
| Ben uses Ada’s title | Skipped | Saved |
| Ada repeats her title | Skipped | Skipped |
| Ada uses a different title | Saved | Saved |

For this exercise `ON CONFLICT DO NOTHING` lets the test count which inserts succeeded. Check the original row by ID and read back each expected author and title. Also try the [real form](DECISIONS.md#d171-try-the-next-write-on-each-installation) on a separate copy. The test on its own never touches your app database.

If two branches shared a version, keep both original sources. Before reopening the app, check the actual indexes and constraints on copies of each upgrade and a fresh install. Rehearse a correction on the affected copy, including interruption and retry. Check the records and pending work before and after. A new valid write can make going back impossible.

### Test a migration with existing rows

Run the [blog’s upgrade test](blog/app/models/replies_upgrade_test.go) from the repository root. Try SQLite first and repeat with a [dedicated PostgreSQL test database](#checks).

```sh
go -C blog test -count=1 ./app/models -run '^TestOldPostStillAcceptsReplies$'
```

Use [`github.com/tramhq/tram/apptest`](apptest/database.go). Import your app’s migrations for their registrations, for example `_ "example.com/blog/db/migrate"`. Name the exact version passed to `db.Migration`.

```go
d := apptest.NewDatabaseBefore(t, "2026121203_add_replies_closed")
```

Check that `posts` still lacks `replies_closed`. Insert an old story with SQL, keeping its returned ID. Run the remaining app migrations on that same database.

```go
if err := d.Migrate(t.Context()); err != nil {
    t.Fatal(err)
}
```

Expect the original story to accept a reply. Read it back after commit. Change the first line to `d := apptest.NewDatabase(t)`. The test should fail before inserting the story. Restore the line.

An ordinary `apptest.NewDatabase(t)` [checks pending migrations](DECISIONS.md#d206-test-the-migration-that-will-run-on-deployment) as on deployment. In a disposable blog, try adding `blog/db/migrate/create_notes.go` without applying it.

```go
package migrate

import "github.com/tramhq/tram/db"

func init() {
    db.Migration("create_notes", func(m *db.Migrator) error {
        return m.CreateTable("notes", func(t *db.Table) {
            t.String("title")
        })
    })
}
```

Run `go -C blog test -count=1 ./app/controllers -run '^TestCreatePost$'`. Even though the post never uses notes, expect a failure naming `create_notes` and `notes.title`. Add `.Null(false)` after `t.String("title")` in this pending migration and rerun the test. Discard the copy.

The upgrade test starts partway through this build’s migration sequence. The method checks only **pending** versions. Keep the fresh test as well. For a test with its own pool, call [`db.ApplyBefore`](db/migrate.go) on a dedicated new pool for an empty database or schema. Keep every connection on the same schema, free of temporary objects, attached databases and other writers. No framework tables are installed unless you pass their installers to `d.Migrate`.

For deployment, [try the actual older build](DECISIONS.md#d204-start-an-upgrade-test-before-one-migration) and the normal migration command on a disposable copy. The pool method leaves the pool open and writes no dump. The low-level `db.Apply` skips the deployment checks on the target, new model fields and final history.

### Time a fresh SQLite test database

From the repository root, compare short and long migration histories without building an app.

```sh
go test ./db -run '^Test(SQLiteCatalogBetweenVersions|MigrationChecksEarlierChildren)$' -bench '^BenchmarkSQLite(FreshMigrations|BatchMigration)$' -benchtime=3x -count=3 -benchmem
```

Expect both tests to pass. Compare [two histories](db/catalog_test.go) with 4, 48 and 192 tables. Create one table per migration, then try adding a whole batch in the migration after `stories`. Every iteration opens an empty database. The tests catch a conflicting table added between versions and a new field that collides with a child association. Neither failed version should be recorded.

Compare with the [full journal](#explain-a-rejected-story-on-one-desk). Its creation tests also exercise relationships, controllers and requests. [What changed in setup?](DECISIONS.md#d212-prepare-a-fresh-database-for-each-test)

### Inspect migrations before applying them

From an app that owns its schema, point the app’s pinned tool at an **existing** database copy. In a migrated blog with the default SQLite file, run this from the blog directory.

```sh
DATABASE_URL=tram.sqlite3 go tool tram db:status
```

On a copy from just before the [post ID upgrade](#keep-older-links-valid-after-deletes), look for these adjacent versions.

```text
applied "2026121302_index_comments_by_post"
pending "2026121303_keep_post_ids"
```

Pending versions are normal. The command lists the app’s registered migrations in order. If the app [lacks an applied version](#when-a-build-lacks-an-applied-migration), the history is invalid, or the database is missing, it stops with an error. Check the target and build before doing anything else. A successful check alone cannot tell you whether it is the right database.

Keep the original comparison rules on the migration history when restoring a database. The tool and the migration command both refuse a history that treats `v` and `V` as the same version under a built-in SQLite collation or a nondeterministic PostgreSQL collation. A restored history must preserve every distinct version. Check the backup before continuing.

Use trusted code. The command compiles and initializes [db/migrate](blog/db/migrate/) and its imports. It needs those packages to build, even when the controller is broken. It skips the app’s migration program, all migration steps, framework installers, schema dumps and code generation. Registrations made only by a custom `cmd/migrate` program will be absent. Readers with another app’s tables skip this command.

Use `go tool tram db:status --help` for connection and build details. [D111](DECISIONS.md#d111-inspect-migration-status-in-a-broken-app) covers the tradeoffs and the independent check.

Keep `tram_migrations` under Tram’s control. Run one migrator at a time and leave recorded versions in place. Tram refuses custom triggers and rules on that table, even an audit trigger or a disabled one. Triggers on application tables can stay.

[Tram checks the number of recorded versions](DECISIONS.md#d170-stop-before-the-next-migration) before running a pending app migration. If one disappears during an earlier step, that step can still commit. Replacing a version can leave the count unchanged. A second runner can write after the check.

If Tram rejects the history table or reports that history changed unexpectedly, pause deployment. Earlier migrations may have committed. Compare the actual tables, columns, indexes and recorded versions with a trusted backup and the app’s migrations. A past migration may have changed a table without leaving a record, or another change may have recorded work that never ran. Removing a trigger alone cannot repair that. Rehearse recovery on a copy, preserve later writes and verify the schema and history together before retrying. See [D126](DECISIONS.md#d126-use-the-checked-migration-history) for the failure and the cost on a long-lived app.

### When a build lacks an applied migration

If you see `this build lacks an applied migration`, first verify the selected database and the version of the app. Stop other migration processes. The database records an application migration that this build did not register. Find the app revision that includes it. Check the [migration package](blog/db/migrate/) and its import in [the migration program](blog/cmd/migrate/main.go). Restore missing migrations from version control and rebuild. Never delete the database’s version row to force a retry.

When switching back to an older binary, test it on a restored copy of the newer data first. If the two are compatible, start that binary without running its migration command. If an old CLI already regenerated from the newer database, save your edits and restore the old dump and generated files from their matching app revision. Check `go tool tram generate --check` and the app’s tests before starting it.

The check runs inside [`db.Migrate`](db/migrate.go). Upgrade the framework pinned by the app and rebuild to get it. Installing a newer global CLI alone cannot change an older app binary. [D107](DECISIONS.md#d107-stop-an-older-build-before-it-migrates) covers the limits.

### Keep older links valid after deletes

A visitor follows a link to a deleted story. Another visitor still has its reply form open. If a new story gets the same ID, both visitors can reach the wrong one. A new record can also enter an old list with `id < before`.

New [scaffolds](internal/generate/seed/migration.tmpl) use [`t.NoIDReuse()`](DECISIONS.md#d135-keep-a-saved-address-with-one-record). Use the same line on a new table you write by hand. In the repository, try `go test -count=1 ./internal/project -run '^TestScaffoldWorkflow$'`. The [generated shop](internal/project/scaffold_test.go) must return 404 for both a saved address and an old order form after the next customer is added.

Check each existing table separately. Adding replies with a new scaffold leaves the parent table unchanged. For an existing Tram table, add a migration with its own version like [comments](blog/db/migrate/2026121301_keep_comment_ids.go) or [posts](blog/db/migrate/2026121303_keep_post_ids.go).

```go
db.Migration("2026121303_keep_post_ids", func(m *db.Migrator) error {
    return m.NoIDReuse("posts")
})
```

**Earlier deletes matter.** SQLite starts from the largest surviving ID. In a trial, deleting post 2 before migrating meant the next author still published at `/posts/2`. Deleting it after migrating gave the next story ID 3. [Check previously issued addresses](#when-the-backup-is-older-than-the-live-site) before relying on them.

1. Stop writers. [Back up the database and stored files together](#verify-a-backup). Rehearse on a restored copy. [Inspect its status](#inspect-migrations-before-applying-them) before and after.
2. On SQLite allow space for a copy, new indexes and the journal. Leave foreign keys on. During the rebuild SQLite checks references at commit. For a parent like posts, each incoming key must name `id` explicitly, use one ordinary `INTEGER` or `BIGINT` column and have `NO ACTION` on update. Deletes can use `NO ACTION` or `RESTRICT`. A self-reference or a delete that can change other rows stops the upgrade. For a refused schema, leave the original intact and review that relationship before proceeding.
3. On PostgreSQL keep the default identity settings. If a larger sequence cache was intentional, review that choice before proceeding. After returning to `CACHE 1`, reconnect every writer to discard old reservations.
4. Verify the original rows, indexes, trigger effects and [file contents](#match-each-attachment-to-its-post). On the copy only, delete an unreferenced post with the highest ID and publish another. The saved link and a reply meant for the old story should both get a 404.

Try the [rollback and retry](db/parent_ids_test.go) with `go test -count=1 ./db -run 'Test(Upgrade|Unsafe)ParentIDs'` on SQLite. [Check a stale form](blog/app/controllers/posts_test.go) on both databases with `go -C blog test -count=1 ./app/controllers -run '^TestDeletedPostLink$'`. [Clear a discussion](blog/app/models/comment_test.go) with `go -C blog test -count=1 ./app/models -run '^TestClearDiscussion$'`.

Measure a rebuild on SQLite with `go test -run '^$' -bench '^BenchmarkUpgradeParentIDs$' -benchtime=1x ./db`. The timed part includes the migration and commit for 1,000 and 10,000 posts with two replies and one bookmark each. The fixture uses just keys and checks the joins and counter after each run. Measure with your own row sizes, indexes and files before scheduling downtime.

There are no new fields to regenerate. Explicit IDs, sequence resets and older backups can invalidate links. See [D121](DECISIONS.md#d121-keep-older-links-valid-on-an-existing-table) and [D136](DECISIONS.md#d136-upgrade-a-parent-with-replies-and-files) for evidence and limits.

### Restore a story while a migration waits

A report reads post 1 and leaves its transaction open. A migration tries to add a column to `posts`. Now a reader of post 2 can wait behind the migration even before it starts changing the table.

From the repository root with `TRAM_TEST_POSTGRES_URL` pointing directly at a [disposable PostgreSQL database](#checks), run

```sh
go test -count=1 -v ./db -run '^TestPostgresMigrationBehindReport$'
```

Expect a pass. A skip means this check did not run. [The test](db/migration_wait_test.go) follows the waits between three sessions. Use the default PostgreSQL timeouts. The test interrupts the migration and leaves both readers running. [A statement timeout could mask a missing cancellation](DECISIONS.md#d223-restore-a-story-while-a-migration-waits). The second reader must get “Evening” **before** the report closes. The new `desks.name` column must still exist. The two changes to `posts` must be pending. Retrying after the report ends must keep both stories.

**Rehearse on a restored copy.** Stop writers. Use one migrator. [Choose one schema](#choose-one-edition) and check a familiar row. If the blog migration stalls, inspect [the locks](https://www.postgresql.org/docs/18/view-pg-locks.html) from a separate PostgreSQL connection on the same database and schema while the read is waiting.

```sql
SELECT pid, mode, granted, pg_blocking_pids(pid) AS blocked_by
FROM pg_locks
WHERE locktype = 'relation'
  AND database = (SELECT oid FROM pg_database WHERE datname = current_database())
  AND relation = 'posts'::regclass;
```

Look for a granted `AccessShareLock` on the report, a waiting `AccessExclusiveLock` on the migration and a waiting `AccessShareLock` on the new read. Follow `blocked_by` from the new read to the migration and then to the report. Confirm which process is running each. [Waiting for a pool connection](#find-out-why-a-reply-is-waiting) can delay a page without showing a waiter here.

1. In this example interrupt the waiting `./blog migrate` with Ctrl+C. Wait for it to exit. Check both the queued request and a fresh request for post 2 while the report stays open.
2. Run [`./blog migrate --check`](#check-the-deployed-blogs-migration-records) with the **new** binary. Compare the actual columns, migration records, replies, receipts and queued mail with the backup. Check any work done outside the database too. The [old build](#when-a-build-lacks-an-applied-migration) can refuse migration even if its pages still work.
3. Let the report finish and close its transaction. Retry with the same new build after checking what can run again. Repeat the checks and test the pages before reopening writes.

**Limit a lock wait on PostgreSQL.** On a disposable copy, set `lock_timeout=1s` once in the migration command’s PostgreSQL URL. Keep the other required options. This can override `PGOPTIONS`. Supply that URL in `MIGRATION_DATABASE_URL` for this example.

```sh
(
  export DATABASE_URL="${MIGRATION_DATABASE_URL:?Choose the PostgreSQL copy}"
  ./blog migrate && ./blog migrate --check
)
```

Each lock acquisition gets up to a second. [Two waits took longer](DECISIONS.md#d223-restore-a-story-while-a-migration-waits). There is no overall deadline. After a timeout, check what committed before retrying.

**On SQLite** stop the reports too. In the blog with the default rollback journal even adding a column to another table waited on the reader. One check in the reporting process still looked healthy. A separate process waited five seconds to read the page. Run migrations in a separate process and [verify the backup](#verify-a-backup).

### Recover after a failed migration

Tram applies one version at a time. A failed command can leave earlier versions in place. Check the version in the error and the target database before retrying.

- **A new field was rejected.** For example, `t.String("title")` allows nulls. Use `t.String("title").Null(false)` for a required string. If the [field check](db/model_test.go) rejects a pending version, both migration commands roll back every statement in that version. Correct that migration and run `go tool tram db:migrate` again. For deployment, rebuild the binary before retrying `./server migrate`.
- **Two tables reserve the same name.** For example, a top-level `post_params` collection clashes with the `PostParams` type generated for `posts`. Choose another name such as `post_options` in the pending version and retry. For custom system tables, start new names with an underscore. An existing installer’s table can [reserve a name on upgrade](DECISIONS.md#d93-reserve-generated-package-names-before-recording-a-new-table) even if the installer later omits it from the dump.
- **A new reference failed.** Create the parent before the child, even inside one version. See [the blog migration](blog/db/migrate/2026121101_create_blog.go). Check that the parent has a single non-null integer primary key named `id`. A fresh SQLite install can now reject an order that an older version accepted. Rehearse the full sequence on an empty database as well as the upgrade on a copy.
- **The version is already recorded.** Editing it will have no effect on that database. If a table still needs its first writable field, add another migration with a new version and a field such as `m.AddString("comments", "body")`. If an older binary recorded an unsupported field, Tram cannot repair it automatically. Test a correction on a copy and account for every later write before restoring from a [backup](#verify-a-backup).
- **Saving the schema file failed.** [Check the migration program](#check-what-the-migration-program-saved), fix the destination and retry `go tool tram db:migrate`. It refreshes the dump even with no pending migrations.
- **The schema is correct but a route or view is broken.** Fix the source and run `go tool tram generate`. Review the diff and run `go tool tram test`.

[The decision](DECISIONS.md#d92-retry-a-rejected-migration) explains which checks run before commit. The deployed binary skips the schema file and generation.

### Check what the migration program saved

The [CLI test](cmd/tram/main_test.go) checks the recorded version and generated field. Run it on SQLite and again on a [dedicated PostgreSQL test database](#checks).

```sh
go test -count=1 -run '^TestMigrateRequiresNewDump$' ./cmd/tram
```

To check a saved row too, use a [disposable app](#start-from-an-empty-directory). Run `go tool tram generate scaffold Label name:string`, then `go tool tram db:migrate`. Run `go tool tram dev`, add `leaf` at `/labels` and stop the server.

In [the development command](blog/cmd/migrate/main.go), replace `"db/schema.json"` with the empty path used in [deployment](blog/main.go). Run `go tool tram generate migration add labels color:string`, then `go tool tram db:migrate`. Expect a complaint about the missing replacement. [Status](#inspect-migrations-before-applying-them) checks version records. `generate --check` compares generated Go with files in the checkout. Both can pass with a stale dump.

Confirm the target and run `go tool tram db:status`. The new version should already be recorded. With a SQL client on that copy, try

```sql
UPDATE labels SET color = 'jade' WHERE name = 'leaf';
SELECT name, color FROM labels;
```

Close the client. Restore `"db/schema.json"` in `cmd/migrate` and retry `go tool tram db:migrate`. Leave the recorded migration alone. Look for `color` in the dump and `Color` in `app/models/label_gen.go`. Repeat the SELECT. Expect `leaf` and `jade`.

Keep `db` as an ordinary directory in the app and the old dump readable. A link to the whole app works. Even with no pending versions, a custom program must [replace the dump](DECISIONS.md#d218-check-for-a-new-dump-before-generation). Write a new regular file beside it, close it and rename it over the old file. In-place writers need to change. Only the app can establish that the contents match the intended database.

## Run the reference blog

Start at the repository root after [testing the blog](#test-the-blog-from-source). The example above unsets variables only in a subshell. For local SQLite, check that `DATABASE_URL` and `TRAM_TEST_POSTGRES_URL` are unset here too. The blog uses a [local replacement](blog/go.mod) for `github.com/tramhq/tram`.

```sh
cd blog
go tool tram db:migrate
go run . author:add --dev
go tool tram test
go tool tram dev
```

The first build downloads the Go modules. These commands use the CLI in the same checkout. You can run the blog without installing a separate CLI. The generated files are checked in, so an unchanged checkout can run immediately after migration.

Run `author:add --dev` once for each development author. Enter an ASCII email address and a password of at least 15 characters at the prompts. The password stays hidden. Sign in on [the posts page](http://127.0.0.1:3000/posts), publish and sign out. Open the post and try a spaces-only comment, then a valid one. The form shows the error and the saved reply in place. Follow **Comments** to use the same discussion on its own page. Stop the server with Ctrl+C.

The default database is `blog/tram.sqlite3`. Set `DATABASE_URL` to a SQLite filename or PostgreSQL URL before migration, creating the author and serving to use another database. `ADDR` defaults to `127.0.0.1:3000`.

### Who can publish

A [session](blog/app/controllers/sessions.go) identifies the author. A byline is display text. A reader can copy a byline without gaining control of a post. Posts created before sign-in was added keep their original text and links. They have no owner. The starter app still allows anonymous publishing.

On a shared browser, sign out before switching authors. The blog asks the browser to discard unfinished posts and replies on a change of session. Back can lose your work. Close any other tabs where you were writing. If the page asks you to fix a title or the body, correct it there. The form keeps your other fields. See the [browser check](internal/check/post_history.go).

In [the posts controller](blog/app/controllers/posts.go), `auth.Current(ctx)` returns an empty session for a visitor. The create action checks the session and the submitted form token before writing.

```go
session, err := auth.Require(ctx)
if err != nil {
    return err
}
params.AuthorID = session.ID
```

The [form](blog/app/views/posts/index.html) includes a hidden `_csrf` value from `session.FormToken`. A signed-out write gets HTTP 401. A signed-in write with a missing or invalid token gets 403. [Signing out](blog/app/controllers/sign_outs.go) revokes the session on the server. A session expires after eight hours. Five unsuccessful attempts within a minute block further attempts on that account for the rest of the minute.

### Resume a private draft

Sign in on [the posts page](http://127.0.0.1:3000/posts) and follow **My draft**. Enter a title or a few lines, then choose **Save draft**. Stop the server and start it again with the same database. Each author can return to one saved draft. **Publish post** on the posts page still publishes immediately.

Open **My draft** in two tabs. Save in one, then try to save in the other. The [editor](blog/app/views/drafts/index.html) shows the saved copy above your attempted edit. Compare them before saving again. Only an explicit save keeps your work. On a shared computer, close the other tabs and sign out. An open tab can still display what it already received.

The [controller](blog/app/controllers/drafts.go) gets the author from the session. A [unique index](blog/db/migrate/2026121202_create_drafts.go) protects the first save. [Later saves](blog/app/models/draft.go) match both author and revision. See [D90](DECISIONS.md#d90-resume-a-private-draft) for the rollback tradeoff and [the two-binary check](#check-a-rollback-with-a-private-draft) to try it.

### Publish the saved draft

Save a title and body in **My draft**. Select **Review saved draft**. Keep the editor open. The new tab shows the saved copy. Choose **Publish saved draft** to make that text public and clear your saved draft. Readers can download the post as Markdown.

Try opening two reviews. Publish from one and try again from the other. Only one post appears. Saving a change in the editor also invalidates an old review, even if you change the words back. Open a fresh review to publish the new copy.

If you kept typing without saving, the original tab still has your edits. After publication, choose **Save draft** there, read the warning and save again to keep them as a new private draft. Close any other tabs before handing a shared computer to someone else.

The [review form](blog/app/views/publications/index.html) submits a session token, a draft ID and a revision. [The action](blog/app/controllers/publications.go) checks the signed-in owner and uses [one transaction](blog/README.md#save-two-changes-together) to clear that revision and create the post. If creating the post fails, the draft survives. See [D91](DECISIONS.md#d91-publish-the-reviewed-revision-once) and [the browser check](internal/check/publications.go).

### Find an older post

Open [All posts](http://127.0.0.1:3000/posts). Select a date for the month's archive, or sign in and follow **My posts** for work by that account. An author can share a byline with someone else. Only the account saved on a post determines whose list it appears on.

Search for part of a title, such as [50%](http://127.0.0.1:3000/posts?q=50%25). The search is case-sensitive. A plus sign, an underscore and a percent sign mean exactly what you type. You can share a search by copying the URL, even on a page of older results. **My posts** uses the account opening the link. Drafts stay out of both lists. Submitted terms remain in the browser’s history.

The [index](blog/app/views/posts/index.html) shows 20 matching titles at a time. **Older posts** starts below the last visible ID. A newer publication cannot push that post onto the next page. **Latest posts**, **All posts** and **My posts** keep the search and start over. **Clear search** removes it.

The [controller](blog/app/controllers/posts.go) reads the search and page boundary with `ctx.Query()`. It accepts at most one `q` and one positive `before`. The [author controller](blog/app/controllers/my_posts.go) takes the account from the session. Both use the same [filters and page boundary](blog/app/models/post_page.go).

```go
filter := models.PostFilter{TitleContains: "50%", Before: before}
page, err := models.Posts().AuthorPage(ctx, session.ID, filter)
```

Use `models.PostFilter{}` for the first page without a search. A nonzero `page.NextBefore` gives the next boundary. Both pages return IDs, titles and creation times. Only [the author’s list](#check-a-busy-discussion-on-my-posts) also reads replies. A [migration](blog/db/migrate/2026121104_index_posts_by_author.go) adds the index with `m.AddIndex("posts", "author_id", "id")`. Plan a migration window on a busy site. [D74](DECISIONS.md#d74-find-one-authors-posts-by-account-and-position) records the read and write costs. A [title fragment](DECISIONS.md#d96-find-a-post-by-part-of-its-title) can still require scanning many titles.

### Check a busy discussion on My posts

On **My posts** each story shows a count and the [last reply](#check-the-work-behind-25-replies) by ID, even if its date is earlier. At 1,000 the count is exact. At 1,001 expect **Over 1,000 replies**. Choose **View total replies** for the [exact total](#count-a-quiet-story-after-five-busy-reads). Add a distinctive reply and reload. The preview should change even if the count label stays the same. It uses the first 80 Unicode code points, folding whitespace. Open the story if that whole stretch is blank.

Run on SQLite and again with a [dedicated PostgreSQL test database](#checks).

```sh
go -C blog test -count=1 ./app/controllers -run '^Test(MyDiscussions|ReplyCountBoundary)$'
go -C blog test -count=1 -v ./app/models -run '^TestAuthorDiscussionsRead$' -reply-skew
```

Expect two SQL calls including the session. [One statement](blog/app/models/discussions.go) considers 21 stories for the link. For at most 20 stories it counts up to 1,001 matches and reads the last reply separately.

[The second command](blog/app/models/discussions_test.go) starts with 100,000 replies on one story. Expect at most 512 PostgreSQL shared block accesses per page here. With [statistics](https://www.postgresql.org/docs/18/monitoring-stats.html) on, look for zero reply entries on pages that omit the busy story and up to 1,002 on the older page. Then 20 stories get 10,000 replies each, in turn. Expect at most 20,040 entries across those stories. They can span [many more blocks](DECISIONS.md#d231-choose-a-discussion-on-my-posts).

The test counts rows in sequential scans and entries in the paired index. It misses other indexes. SQLite shows the plan. Remove just the count limit in a disposable copy. The labels should stay the same and the PostgreSQL test should fail.

### Save a post for later

Sign in as a reader and open any published post. Choose **Reading list**, then **Save for later**. Find it again under [Saved posts](http://127.0.0.1:3000/bookmarks). Save it in two tabs. It should still appear once. Someone else can save the same post independently. Choose **Remove…** and confirm **Remove from saved posts**. The other reader keeps their copy of the link.

The list shows up to 20 titles, most recently saved first. Dates are publication dates. [Search](#find-an-older-post) works on the current titles. A correction shows up on the next read. **Older posts** uses a save position. Removing the last item on the first page will not move the boundary of a link you already opened. The search and position stay in browser history.

Choose [Show only posts open for replies](http://127.0.0.1:3000/bookmarks?replies=open). Search for part of a title or follow **Older posts**. Both keep the filter. **Clear search** removes just the title. **Show all saved posts** keeps the title and brings closed discussions back. Saving or removing a post returns to the full list.

Try [closing replies](#close-replies-on-an-older-post) after saving a post. Refresh the filtered list and the post disappears. Reopen replies and it returns in its original place. A list can go out of date while you read. If replies close after you start writing, the form still gives you a copy of your text.

The [form](blog/app/views/saves/index.html) submits the desired state. The [action](blog/app/controllers/saves.go) gets the account from the session. The same [query](blog/app/models/post_page.go) handles search and paging for the public, author and saved lists.

```go
page, err := models.Posts().SavedPage(ctx, session.ID, filter)
```

For an existing blog, use the matching framework and [apply the migration](blog/db/migrate/2026121204_create_bookmarks.go) before starting the new binary. [Test rollback with saves and queued replies](#check-a-rollback-with-saved-posts-and-queued-replies) on a copy. Switch binaries without running the older migration commands. An older CLI can overwrite its schema dump with a newer table it cannot use. Updated tools [check for missing versions](#when-a-build-lacks-an-applied-migration). See [D104](DECISIONS.md#d104-keep-a-private-reading-list) and [D105](DECISIONS.md#d105-keep-older-links-stable-after-a-list-is-cleared).

#### Give a reader a way back

A reader leaves **Save for later** open. By the time they click, the story has disappeared. The blog shows [a page with an All posts link](blog/app/views/errors/missing_post.html) and keeps HTTP 404. [The test](blog/app/controllers/saves_test.go) removes a story between loading and submitting the form. It checks the link and makes sure nothing was saved.

In [config/routes.go](blog/config/routes.go) add `NotFound: "MissingPost"` to each resource that should use this page. The blog selects `posts` and `saves`. The value names a view with no parameters in `app/views/errors`. Use your own layout and links.

```html
{{ view MissingPost() }}
{{ layout layouts.Page("Post unavailable") }}
<div class="story">
  <h1>This post is unavailable.</h1>
  <p>The link may be out of date or the post may have been removed.</p>
  <a href="{{ routes.PostsPath() }}">All posts</a>
</div>
```

From the blog folder run

```sh
go tool tram generate
go test -count=1 -run '^TestSaveWithdrawnPost$' ./app/controllers
```

The choice covers every action of that resource when Tram would send a 404 for an invalid path value or a returned `sql.ErrNoRows`. Try `/posts/old-slug`. The route matches and the ID fails before the action runs. A URL with no matching route still gets Go’s usual response. Leave the selection off downloads to keep missing files in plain text.

For a specific response in one action, use `ctx.HTMLStatus` as [corrections](blog/app/controllers/corrections.go) does for a draft. Tram leaves responses the action has started alone. To remove the page, clear its selections and regenerate. A [plain Go build](#regenerate-the-app) can still use the old page until then.

If a running `tram dev` rejects `NotFound`, it can keep serving the previous app. Stop it. Check the app’s [pinned tool](#check-which-copy-go-selected), regenerate and restart with `go tool tram dev`.

#### Keep a saved list open

In one tab [show only posts open for replies](http://127.0.0.1:3000/bookmarks?replies=open) and search for a title. Type something else without submitting it. In another tab in the same browser, save a matching post, then remove it. Let each form finish. Watch the first tab update the results for the **submitted** search. The URL, unsent text, focus and selection should stay in place.

With both tabs already open on the same origin, the [blog](blog/app/views/partials/saved_updates.html) uses the browser’s BroadcastChannel. Only a change notice goes across. Each open list rereads its own URL once per notice. No timer reads the list while you wait. On a temporary error choose **Try again**. An account change starts by clearing the previous list and unsent search, even if the sign-in attempt fails.

**Return after a change elsewhere.** In the second tab, save a story that is open for replies but does not match the search. Return to the search tab, then switch away again. In a separate browser, sign in as the author and [correct a saved title](#correct-a-published-title) so it matches the original search. Switch back. The same search should now include the story. This costs a GET even if nothing changed or another tab already sent a notice. You can see the previous results until the response arrives.

**Keep the search on screen.** Search your saved posts for `edition`. Type `weekend` in the box and leave it there. On another device change the title of a saved story with replies open to “Evening edition”. Choose **Refresh results** on the first device. Look for “Evening edition” and check that you can keep typing `weekend`. Choose **Search** when you want the new words to take effect.

**When to check.** A visible page can miss a save from another device or a change to a title or reply setting. A page already on its way can even arrive after sign-out and show the previous list. Without BroadcastChannel there are no notices between tabs. You can still use **Refresh results** or switch away and back. Each read checks the current login. If an older server sends its version of the page after an account change, **Refresh results** can disappear. Reload from the updated server. Without JavaScript use the same forms and reload for changes. Reloading can lose an unfinished search.

Run `go run ./internal/check authors` from the repository root with [Chrome](#checks) to [hold a response across sign-out or a return to the list](internal/check/saved_tabs.go). Two copies share one database behind one origin. No private result goes over a public stream. See [D157](DECISIONS.md#d157-refresh-a-private-list-in-another-tab), [D183](DECISIONS.md#d183-return-to-a-saved-search) and [D233](DECISIONS.md#d233-check-a-saved-search-while-typing).

##### Notice a save from another device

Suppose a second device saves a story and the author corrects the title. How can a page left open on the first device know to read again? Try [two possible signals](blog/testdata/pressure/saved_test.go) from the repository root.

```sh
go -C blog test -count=1 -v ./testdata/pressure -run '^TestSavedNotice$'
```

With `TRAM_TEST_POSTGRES_URL` unset, SQLite runs the steps in sequence. Expect both saves and a new match for `edition` after the title changes. Repeat with [a dedicated PostgreSQL database](#checks). Here a pass reproduces two misses.

* A process checks for saves above the highest bookmark ID it has seen. It sees bookmark 2 first. After bookmark 1 commits, nothing follows 2, even though the first reader now has a saved story.
* Each save advances a counter for its reader. The author advances each affected reader’s counter in the transaction that changes the title. A third reader saves the post before that transaction commits. The filtered page goes from zero matches to one at revision 1. The first reader reaches revision 2 and the unrelated list stays at 1.

These are transactions and [fresh page queries](blog/app/models/post_page.go) in one test process. The blog still uses the browser for its [two-tab example](#keep-a-saved-list-open). Neither proposed signal ships. See [D181](DECISIONS.md#d181-notice-a-save-from-another-device).

### Correct a published title

Sign in as the author. Open the post in two tabs and follow **Correct title** in each one. Save a new title in the first tab. In the second, try to save a different title. The [correction page](blog/app/views/corrections/index.html) shows the published title and keeps your proposal. Compare them before saving again. Both tabs still refer to the same post.

The [controller](blog/app/controllers/corrections.go) checks the account on both the read and the write. [The update](blog/app/models/post.go) matches the post ID, author ID and submitted revision in one statement. Another save advances the revision even if the title later returns to its previous text. A stale save gets HTTP 409. An invalid title gets 422 and keeps the submitted revision. [D81](DECISIONS.md#d81-correct-a-published-title-without-losing-a-newer-edit) covers rollback and the browser check.

#### Check a title at the moment of the write

Someone can save a correction after the controller reads the post. Run both checks from the repository root.

```sh
go -C blog test -count=1 -v ./app/controllers ./app/models -run '^TestCorrectTitle(DuringAnotherSave)?$'
```

The [controller test](blog/app/controllers/corrections_test.go) checks that the losing form keeps the proposal and shows the winner. In the [model test](blog/app/models/correction_test.go), both edits start with revision 0. Just before the second edit reaches the database, the test saves **Trail**. The second edit must fail without replacing **Trail** or advancing revision 1.

In a disposable copy, try moving the revision check in [`CorrectTitle`](blog/app/models/post.go) to just before the update. Return `false, nil` if `revision != p.TitleRevision`. Remove `AND title_revision = $4` and the final `revision` argument from the update. Run both tests again. Only the model test should fail. It [chooses the order](DECISIONS.md#d184-check-the-revision-when-the-title-changes) in one session without sleeps or a race between goroutines.

### Close replies on an older post

1. As the author, open a post. In a second browser, type a reply without submitting it.
2. Choose **Manage replies**. Check the [total for this post](#count-a-quiet-story-after-five-busy-reads), then choose **Close replies**. Existing comments stay public. A new visitor sees “Replies are closed.”
3. Submit the open form in the second browser. The server returns HTTP 409 with the unsent reply ready to copy. If the reader typed something new while waiting, that text appears separately. Copy it before leaving. The page does not save a private draft for the reader.
4. As the author, reopen replies. Reload the reader’s page and submit a new comment. Only a saved comment queues mail.

The [owner’s form](blog/app/views/reply_settings/index.html) sends an explicit choice. In two author tabs, the last successful change wins. The setting applies when a reply reaches the [transaction](blog/app/controllers/comments.go). A reply that finished first still appears and can send mail. A live update changes the comment list. Reload to see a new form after reopening.

**Upgrading the blog.** Back up first. Run the [migration](blog/db/migrate/2026121203_add_replies_closed.go) with the new version. Existing posts start open. Drain and stop all older writers before allowing authors to close replies. Older binaries can still accept a reply and enqueue mail on a closed post.

**Rolling back.** Pause reply submissions and let in-flight requests finish before switching back. Keep submissions away from older servers, even if they show a form. Resume after the new writers are back and the saved setting is visible. Keep the new schema and use the newer migration tools. [Rehearse the switch](#check-a-rollback-with-a-private-draft) with disposable data.

### Keep the post history accurate

A guest reply should create one comment and one notification without editing the post. Closing replies twice should record a single change. Try this at the repository root with SQLite, then with `TRAM_TEST_POSTGRES_URL` set to [a dedicated PostgreSQL test database](#checks).

```sh
go -C blog test -count=1 ./app/controllers ./app/models \
  -run 'TestReplyDoesNotEditPost|TestReplyHoldsPostUntilCommit|TestSetRepliesClosedRechecksPost'
```

[The tests](blog/app/controllers/comments_test.go) add triggers in a disposable database. The author and guest use [the same locking read](blog/app/models/reply_settings.go) as the first operation in a transaction. Repeating the same setting leaves the post alone. Changing it requires a successful write. See [why the second guest waits](DECISIONS.md#d133-keep-guest-replies-out-of-the-post-history).

### Read before a write

Keep a decision and the write it controls in [one transaction](blog/app/controllers/comments.go). Pass `tx` to every query and queued action. Keep network calls outside it. On SQLite, [`db.Open`](db/db.go) now reserves the single writer before the callback. A second writer may have to wait. If it cannot start, the callback never runs. Tram does not replay it. On PostgreSQL choose the row lock or conditional write that protects your rule.

For several reads that need to agree, use [a snapshot](app/transaction.go). The [archive](blog/app/controllers/history/archives.go) needs the titles for just the posts selected by date.

```go
var page monthly.Page
err := ctx.Snapshot(func(tx *app.Snapshot) error {
    var err error
    page, err = monthly.ReadPage(tx, date, before)
    return err
})
```

Check the error before rendering. The snapshot rejects writes to application tables. It takes a consistent view of them without reserving the SQLite writer. A single query already has a consistent view. Use the request itself for that.

**When upgrading.** A callback that only reads but uses `Transaction` now waits for other writers on SQLite. Change it to `Snapshot` if its queries must agree. Test with another process writing the same file. A waiting writer can still occupy the only connection. [The tests and tradeoffs](DECISIONS.md#d145-start-a-sqlite-write-before-the-first-read) cover cancellation, rollback and switching back.

### Download the post source

On a post, choose **Download Markdown**. Open the saved `post-<id>.md` in a text editor. It contains the original body, including spaces, line breaks and markup. The page still escapes the text for HTML. The download has no title, replies, account details or attachment. Correcting the title leaves the download’s address and contents unchanged.

The [action](blog/app/controllers/post_exports.go) checks the post ID and its UTC publication month. It returns `ctx.Markdown(post.Body)` to serve the source as `text/markdown` in UTF-8. Tram does not interpret Markdown or sanitize it for rendering in another program. When displaying someone else’s markup, treat it as untrusted content.

### Attach a file to a post

As the author, open the post. Select [notes.txt](blog/app/controllers/testdata/notes.txt) and choose **Attach public file**. Restart the blog and open that post in a private browser window. Follow **Download notes.txt**. A visitor can download the file. Only the author can upload it, once. Older posts with no owner remain readable.

[The model](blog/app/models/post.go) accepts plain UTF-8 text, PDF, JPEG and PNG up to 5 MiB. [The controller](blog/app/controllers/attachments.go) checks the signed-in author against the stored owner, then calls the model.

```go
if err := post.Attachment().Attach(ctx, ctx.File("attachment")); err != nil {
    return err
}
```

If you’re adding a file to your own app, run `go doc github.com/tramhq/tram/storage` for the route, model, controller, form and tests. In an app with generated sign-in, add `storage.Schema("posts")` to `Systems` in `db/setup/setup.go`. In `main.go`, pass `app.WithStorage(router.New(database), storage.Local{Root: "var/storage"})` in place of `router.New(database)` when serving. Run `go tool tram db:migrate` and `go tool tram test`.

The [post page](blog/app/views/posts/show.html) submits a multipart form with the session token. The entire form must fit in 6 MiB. The app checks file signatures and extensions. Treat the contents as untrusted. The app sends files as downloads and disables browser content sniffing. See [deployment storage](#keep-uploads-across-restarts) before changing directories.

### Reset a forgotten password

Choose **Sign in → Forgot password?** and enter your development author’s email. Select **Send code**. In another tab, open the development inbox printed by `tram dev`. Refresh after a second. Copy the code from **Your password reset code** into the original browser, set a new password and confirm it. Sign in with the new password. Return to **All posts** to sign out. The inbox also shows **Your password has changed**.

The [request](blog/app/controllers/passwords.go) gives the same instructions for every address. The code lasts ten minutes from the request and works once in that browser. You can request another after a minute. Use the code from the most recent request. If the form expires first, submit the same unexpired code on the refreshed form. A successful change signs the account out everywhere.

For deployment, set up [mail delivery](#deliver-queued-mail) first and replace the example sender in [the mailer](blog/app/mailers/passwords.go). Delayed mail can arrive after a code expires. The development inbox serves only development accounts. The [test](blog/app/controllers/passwords_test.go) uses `s.Emails()` to read the messages in order with no mail service.

## Preview a notification

In the reference blog, submit a reply and follow the mail preview link printed by `tram dev`. At the default address, open the [development inbox](http://127.0.0.1:3000/_tram/mail). Give the worker a second, then refresh. Look for the post title and your reply in **New comment on Tram Journal**. An invalid reply leaves the inbox unchanged.

`tram dev` ignores SMTP settings. The inbox is available only on a loopback listener. It shows the latest 50 delivered previews in memory. Restarting the app, including a successful code edit, clears the displayed messages. Development mail and deployment mail are queued separately. On a reload the retiring server stops taking new work and live readers reconnect to the replacement. A preview already delivered to the old process stays there. The development server reserves the app process’s standard input for shutdown signalling. Run commands that prompt for input separately.

The [controller](blog/app/controllers/comments.go) saves the comment and queues its [notification](blog/app/mailers/comments.go) together.

```go
err = ctx.Transaction(func(tx *app.Tx) error {
    comment, err := post.Comments().Create(tx, params)
    if err != nil {
        return err
    }
    return mailers.CommentNotification(post, comment).DeliverLater(tx)
})
```

Pass `tx` to each operation in the callback. Return an error to undo both writes. Send the HTTP response after the transaction finishes. For a single independent email use `message.DeliverLater(ctx)`. Each [test session](blog/app/controllers/comments_test.go) has its own fake queue. Check the exact message with `s.AssertEmailEnqueued(message)`, check for none with `s.AssertNoEmailEnqueued()` or simulate failure with `s.FailMailEnqueues()`.

## Schedule an editor's digest

The blog sends the editor [an activity summary](blog/app/mailers/digest.go) at 08:00 UTC each day when there is at least one post. To see it in the local inbox, leave a post in the journal, stop the server and run the following in `blog/`.

```sh
BLOG_DIGEST_CRON='@every 10s' go tool tram dev
```

Open the preview link, wait for the first interval and refresh. Look for the post and reply counts and the latest title. Stop the server and start it normally to return to the daily schedule.

The [job](blog/app/jobs/digest.go) is a short transaction. [The server](blog/main.go) starts the [app’s schedules](blog/app/jobs/digest.go), including `jobs.Cron(expression, EditorDigest)` in daily mode. Use a five-field UTC cron expression or a descriptor such as `@every 10s`. Choose a stable job name and keep handlers with the same name compatible. The latest app to start with a changed schedule sets the next deadline. [Run migrations before starting an upgraded binary](#upgrade-a-worker-with-pending-jobs).

Two workers process jobs in the same application. Each action must honor its context, use the supplied transaction and queue external work such as mail. Keep one scheduled run pending per name. Missed intervals during downtime collapse into one run. Calling `job.PerformLater(ctx)` explicitly adds a separate run. Removing a registration leaves its queued work pending.

The [job test](blog/app/jobs/digest_test.go) can change a post after enqueueing and before running the job. It needs neither a clock delay nor a worker.

```go
s := testdb.New(t)
s.Enqueue(jobs.EditorDigest)
s.AssertJobEnqueued(jobs.EditorDigest)
s.PerformEnqueued(jobs.EditorDigest)
s.AssertNoJobEnqueued()
```

### Publish while the editor digest runs

Set `TRAM_TEST_POSTGRES_URL` to a [dedicated PostgreSQL test database](#checks) at its default Read Committed isolation. From the repository root run

```sh
go -C blog test -count=1 -v ./app/jobs ./app/models -run '^Test(EditorDigest|JournalActivityDuringPublication)$'
```

The job test checks the queued email. The [model test](blog/app/models/activity_test.go) commits a second post and a reply after the first read starts. Expect one post, no replies and **Yesterday** during publication, then two posts, one reply and **Today**. On SQLite the job test runs and the overlap skips.

In a disposable copy, change [the query](blog/app/models/activity.go) to scan only the two counts. On success with at least one post, get the title with `Posts().Last(ctx)`. Run both tests again. The email test still passes. The model test should catch [one post with the second title](DECISIONS.md#d185-read-one-edition-of-the-journal).

### Queue a digest when a draft is published

Leave `BLOG_DIGEST_CRON` unset for the daily 08:00 UTC digest. To send one after each [reviewed publication](blog/app/controllers/publications.go) instead, set `BLOG_DIGEST_CRON=publication` when starting the new blog. A direct post, a draft save and a second submission of the same review add no digest. The worker reads activity when it runs. A later post can appear in that digest. Two publications can produce the same summary.

[Register](blog/app/jobs/digest.go) `jobs.OnDemand(EditorDigest)` with [jobs.Serve](blog/main.go) to accept explicit requests without a clock. In the transaction that publishes the post, call `jobs.EditorDigest.PerformLater(tx)` and return its error. If the queue refuses, the author still has the draft. [Test this](blog/app/controllers/publications_test.go) with `s.FailJobEnqueues()` before submitting the review.

**Switch all writers together.** Stop serving writes and let in-flight requests finish. Stop the old workers and keep them from restarting. Use the same job name, deployment database and mail settings. Start every instance with the same trigger before resuming writes. A running daily instance can still publish without requesting a digest. A restart with the old setting can take the registration back and cause new publishing requests to fail. Jobs already accepted, including retries from the daily schedule, still run.

To switch back, repeat the stop and restart with the variable unset. An earlier binary rejects `publication`. Restoring the daily clock keeps accepted work. To stop new requests and finish pending work, [drain](#retire-the-daily-digest) instead.

Run `go run ./internal/check authors scheduled` from the repository root with [Chrome and the test databases](#checks). Look for one summary after the two reviews, then the separate checks for recurring and draining work. See [D148](DECISIONS.md#d148-accept-a-job-without-a-recurring-schedule).

### Check which worker will run

From the repository root run

```sh
go -C blog test -count=1 -run '^TestPublicationDigest$/^publication$' ./app/controllers
go test -count=1 -run '^TestRegisteredWorker' ./jobs ./apptest
```

The [blog test](blog/app/controllers/publications_test.go) publishes a draft and checks the email, including a later story. Here `jobs` is the blog’s `app/jobs` package. It supplies [the list](blog/app/jobs/digest.go) passed to [the server](blog/main.go). In a disposable copy, change `jobs.OnDemand(EditorDigest)` in that list to `jobs.Drain(EditorDigest)`. The first test should fail with `publication must accept new digest jobs`. Restore the line.

```go
worker, acceptsNew, err := jobs.EditorDigest.RegisteredWorker(jobs.Schedules()...)
if err != nil {
    t.Fatal(err)
}
if !acceptsNew {
    t.Fatal("publication must accept new digest jobs")
}
s.PerformEnqueued(worker)
```

For a job with an ID, start with `run := Confirm.For(booking.ID)` and use `run.RegisteredWorker(schedules...)`. Keep the [original question and answer](#keep-a-reservation-across-rollback) in the test. A booking for two people should confirm two seats. Two guests should confirm three. Check the stored result for that booking even when the queue is empty.

[RegisteredWorker](jobs/job.go) checks the whole list and finds the handler by durable name, keeping the ID. A drain can finish [an earlier run](apptest/jobs_test.go) with `acceptsNew` false. Both a clock and an on-demand worker accept new runs. If the handler queues another job, check that job’s registration and `acceptsNew` too. The test queue accepts work even for missing or draining workers. Still [start the server](#queue-a-digest-when-a-draft-is-published) to check the actual registration and timing, and [switch builds with work pending](#check-a-job-left-by-the-previous-version).

### Queue work for one post

From the repository root run the [two-story example](blog/app/jobs/discussion_digest_test.go).

```sh
go -C blog test -count=1 -run '^TestDiscussionDigest' ./app/jobs
go test -count=1 -run '^TestJobID' ./jobs
```

The example runs only in tests. The live blog still sends its usual digest. To add a summary of one discussion, define a job with `jobs.DefineWithID("discussion_digest", func(tx *app.Tx, postID int64) error { ... })`. Pass `DiscussionDigest.OnDemand()` to `jobs.Serve` alongside the other registrations. In the transaction accepting a reply, add this after saving the comment.

```go
if err := DiscussionDigest.PerformLater(tx, post.ID); err != nil {
    return err
}
```

Use the job's transaction to read the current post and count its replies. The example skips mail if the post has disappeared. Decide which permissions still apply when the job runs. Each call requests another run. Two workers can even run jobs for the same post together. If saving a summary, guard it against stale writes. In the blog you can [lock the post](blog/app/models/reply_settings.go) before counting its replies in a separate query on the same transaction. Title edits and guest replies then wait for that transaction. Queue another refresh for each relevant change.

```go
s.AssertJobEnqueued(DiscussionDigest.For(post.ID))
s.PerformEnqueued(DiscussionDigest.For(post.ID))
```

The assertion expects exactly one job in the session. The second line can pick a specific post out of several. Look for the second story to finish first and the first story's summary to include its corrected title and both replies. The test queue runs the handler you supply. [Check the app’s choice of worker](#check-which-worker-will-run) separately. For real work, pass the queue from the request or job. A separate `app.BeginTx` with a nil queue cannot enqueue work. [The worker tests](jobs/id_test.go) cover failed attempts and upgrades.

### Test a job without building the web pages

From the repository root run `go -C blog test -count=1 ./app/jobs ./app/models ./app/mailers`. These tests can run while a controller or page is half written. They still need the models and migrations to compile. For a schema change, [regenerate](#check-a-change-before-testing-it) first.

[The digest test](blog/app/jobs/digest_test.go) uses `s := testdb.New(t)`. This [small blog helper](blog/internal/testdb/session.go) runs Tram’s usual isolated migrations and supplies the test queue, mail and storage. Copy it into your app only when the distinction helps. Adjust the module paths and omit `setup.Systems...` and its import if the app has no system schemas. Use [the app’s `apptest.New(t)`](#test-with-named-records) to submit a form, sign in through the site or share named fixtures between browsers. See [D123](DECISIONS.md#d123-test-a-job-while-a-page-is-broken).

### Test the export during an unrelated edit

From the repository root run the command tests against a small SQLite snapshot with the old public columns.

```sh
go -C blog test -count=1 ./internal/archive
```

[These tests](blog/internal/archive/export_test.go) read actual rows and render the archive layout. They can still run with a broken bookmark model, controller and migration. In the other direction `go -C blog test ./app/jobs ./app/models ./app/mailers` still works with the [monthly query](blog/app/models/monthly/month.go) unfinished. [Both paths](DECISIONS.md#d134-test-the-monthly-export-in-isolation) use the same post summary. A broken summary still affects both.

After repairing the edits, run `go -C blog test -count=1 ./app/controllers -run '^TestMonthlyArchive$'` to compare a small month’s HTML on the web with the export. Run `go run ./internal/check cgo` to check the actual command in the deployed binary. Keep [the generation checks](#checks) too.

### Test the archive page while another controller is broken

From the repository root, try the archive on a copy of the three columns an older app still owns.

```sh
go -C blog tool tram routes | grep /archive/
go -C blog tool tram generate --check
go -C blog test -count=1 ./app/controllers/history
```

The [test](blog/app/controllers/history/archives_test.go) reads February at `/archive/2024/02`, changes a title and checks the next page. Removing the last story must give 404. On a disposable copy, misspell `auth.Require` in [drafts.go](blog/app/controllers/drafts.go). Repeat the test. It should pass while `go -C blog test ./app/controllers` reports the draft error. Swap the year and month in the [archive action](blog/app/controllers/history/archives.go) too. Expect the focused test to fail.

**When to split a controller.** Start with `app/controllers` and your app’s `apptest.NewReader(t)` for a read from an existing database. When you need a set of actions to build on its own, pick a package one level below `app/controllers` in [config/routes.go](blog/config/routes.go). Use lowercase letters, digits and underscores, starting each word with a letter. Omit `ControllerPackage` to keep the default.

```go
{Name: "archives", ControllerPackage: "history", Only: route.Show, Path: "/archive/{year}/{month}"},
```

Move the controller to `app/controllers/history`, use `package history` and run `go tool tram generate` in the app. The URL, path helper, models and views stay where they were. Tram rejects names such as `node_modules` that the development server skips. The [full router](blog/internal/router/router_gen.go) and the [smaller one](blog/internal/router/history/group_gen.go) call the same registration. The smaller router serves only the assigned resources and Tram’s built-in handlers.

In `package history_test`, import `github.com/tramhq/tram/apptest` and your app’s `internal/router/history`. Pass that router to the framework helper.

```go
reader, source := apptest.NewReader(t, history.New)
```

Importing the app’s `apptest` brings back the full router. Any model, view or other controller in this package’s imports still needs to build. Run `go tool tram generate --check` before trusting a focused test after a declaration change. After repairing drafts, run `go tool tram test` in the app to check [the route in the whole site](blog/app/controllers/archives_test.go).

**Move back.** Restore the controller and tests in their original packages, remove `ControllerPackage` and regenerate with the tool that understood the setting. Run the full tests before changing the pinned tool. [A leftover router](DECISIONS.md#d201-test-one-controller-package) could otherwise keep testing an old page.

### Start a calendar beside the news

A new app can keep using `Post` and `models.Posts()`. Choose a package when the new feature needs one. In a [disposable app](#start-from-an-empty-directory) with a Post scaffold, try a calendar. The scaffold forms are public. Use sample data.

```sh
go tool tram generate scaffold calendar.Event title:string starts_on:string
go tool tram generate scaffold Reservation event:references seats:integer
go tool tram db:migrate
go tool tram generate --check
go tool tram routes
go tool tram test
```

Expect `/events` and `/events/{event_id}/reservations`. Look in `app/models/calendar`, `app/controllers/calendar` and `app/views/events`. In the Show action, `calendar.Events().Find(ctx, id)` loads the event. `record.Reservations().All(ctx)` reads its reservations. The editable creation tests in `app/controllers` check the whole app.

**Make one change.** Try `go tool tram generate scaffold Speaker event:references name:string topic:string`. Inspect the event’s Show action and its HTML before migrating again. Expect an additional collection alongside the reservations. [Check the new test](internal/project/calendar_test.go) with `go test -count=1 -v ./internal/project -run '^TestCalendarWorkflow$'` from the framework root. It checks a child while a news model has an unfinished edit. For an isolated app test, start with [the imports and setup](blog/README.md#grow-a-feature-in-its-own-go-packages). A package with no tests can still compile. Look for your test by name with `go test -count=1 -v ./app/controllers/calendar`.

**Who owns a table?** In `config/routes.go`, `ModelPackages` names the destination for each table outside `app/models`. If you write a migration by hand, put a model with a single reference in the same package as its parent. A [record with several references](DECISIONS.md#d207-link-two-records-without-choosing-a-parent) can live separately. Dropping a public route or moving a [controller](#test-the-archive-page-while-another-controller-is-broken) leaves the model in place. Keep the table entry as long as that package owns it. A package name does not change a table or an address. Keep the new packages in the app’s Go module. Use the directory name as the Go package name for grouped models. A controller directory can have a different package declaration. Use IDs in `routes`. A named model imports that package to [catch an incomplete restore](DECISIONS.md#d224-add-a-calendar-without-moving-the-news). A typed helper there that imports the model back will cause a cycle.

**What still needs the application?** A text column accepts “2027-02-29” and an integer column accepts negative seats. Check dates and seat limits in the models’ `Validate` methods. Change the samples in `apptest/event_fixtures.go` and the creation tests to match. Test both direct creates and form submissions. If you change who the count includes, [keep the original choice](#keep-a-reservation-across-rollback).

**Existing apps.** Before using Git line ending conversion with model or controller packages, check these [starter rules](internal/project/starter/.gitattributes) in `.gitattributes`. Tram compares generated files byte for byte.

```gitattributes
app/models/*/*_gen.go text eol=lf
internal/router/*/group_gen.go text eol=lf
internal/router/*/internal/controllers/aliases_gen.go text eol=lf
```

**Switching versions.** Stop running watchers first. With an older tool, `expected only var Routes` can mean the current source uses model packages. Check [which tool is running](#check-which-copy-go-selected). Restore the full source, generated files and pin together, then [check for leftovers](#recover-a-model-after-a-partial-restore) and run the app tests. If migration succeeded and generation failed, check `go tool tram db:status`, correct the source and run `go tool tram generate`. Reverting the source does not remove a table.

### Add citations while another controller is broken

In a disposable [new blog](#start-from-an-empty-directory), run `go tool tram generate scaffold Post title:string body:text`. Keep sample data only. The forms are public. Move just `app/controllers/posts.go` to `app/controllers/publishing/posts.go`. Change its package to `publishing` and add `ControllerPackage: "publishing"` to the posts entry in `config/routes.go`. Leave the creation test where it is.

Try an incomplete edit in `app/controllers/pages.go`, such as a final line of `func unfinished(`. Run the usual commands.

```sh
go tool tram generate scaffold Citation post:references caption:string url:string
go tool tram db:migrate
go tool tram generate --check
go tool tram routes
```

Expect `app/controllers/publishing.CitationsController.Create` for `POST /posts/{post_id}/citations`. The new controller starts beside its parent. Its route names the package explicitly. Moving just the parent later can leave the desk’s router without the post page the form redirects to.

Copy [the citation test](internal/project/testdata/publishing/citation_test.go) to `app/controllers/publishing/citation_test.go`. It imports `github.com/tramhq/tram/apptest` and the app’s migrations, then uses the publishing router with its own posts.

```go
s := apptest.New(t, publishing.New)
f := apptest.NewFixtureSet[models.Post, models.PostParams](s)
```

Run `go test -count=1 ./app/controllers/publishing`. A blank caption should leave the URL in the form. With invalid UTF-8 or NUL, the [scaffold clears all fields](DECISIONS.md#correct-the-invoice-in-its-frame). A saved citation should appear only under the right post. The [workflow test](internal/project/publishing_test.go) checks the blank caption and the saved citation before repairing the other controller.

Keep `app/controllers/citations_test.go` too. It uses the whole app and its fixtures. Repair `pages.go` and run `go tool tram test`. Check that both `TestCreateCitation` and `TestCitation` run with `go test -count=1 -v ./app/controllers/...`. If the child is already in another package, [move it explicitly](#test-the-archive-page-while-another-controller-is-broken). Regeneration never moves editable code.

### Cite one source from two posts

Keep a source’s title and address in one place. Give each post its own caption. Run [the journal](internal/project/journal_test.go) from the repository root on SQLite and again with a [disposable PostgreSQL database](#checks).

```sh
go test -count=1 -v ./internal/project -run '^TestSharedSourceWorkflow$'
```

To try it yourself, start a fresh `tram new journal` with [this version of Tram](#start-from-an-empty-directory). Run `cd journal` and `go tool tram generate scaffold Post title:string`. Use sample data. This example accepts public submissions.

Copy the four Go files from [the journal](internal/project/testdata/journal/) into the same directories in your app. In [the migration](internal/project/testdata/journal/db/migrate/create_citations.go) replace `20060102150405` with a UTC timestamp one second after the Post migration. Put that same prefix and an underscore before the filename. [Tram orders versions by their registered names](#check-merged-migrations). In `config/routes.go` add an entry to `route.Map`.

```go
{Name: "citations", Under: "posts", Only: route.Create, Form: true, Permit: []string{"choice", "caption"}},
```

```sh
go tool tram db:migrate
go tool tram generate --check
go test -count=1 -v ./app/controllers -run '^TestSharedSource$'
```

The [action](internal/project/testdata/journal/app/controllers/citations.go) takes the post ID from the URL. `Form: true` lets the controller define its own input. There’s no public route to edit sources. In [app/models/citation.go](internal/project/testdata/journal/app/models/citation.go) follow the two calls.

```go
citation, err := post.Cite(ctx, sourceID, caption)
// After checking err, read the current titles and addresses.
lines, err := post.Citations(ctx)
```

For this table with two references, Tram generates the record, a column list and a scanner in `app/models/citation_gen.go`. Write the queries beside it. `Cite` checks the caption and inserts only if the source is approved. The unique index allows the same source on another post. Missing, unapproved and duplicate choices return `sql.ErrNoRows`. The [test](internal/project/testdata/journal/app/controllers/citations_test.go) checks both foreign keys, the text response and both captions after one correction. Then one post cites a second source. Withdrawing approval hides the citations on the next read. The app supplies the rule. Other SQL writers must observe it too.

Try `go tool tram generate migration add citations page:integer`, then repeat the checks above. The generated scanner picks up the new field. [Keep the same pinned tool](#check-which-copy-go-selected) while you finish the change. Earlier generators reject the second reference.

### Upgrade a worker with pending jobs

For an app using `jobs.Cron`, `jobs.OnDemand` or `jobs.Drain`, [back up](#verify-a-backup) and stop writers, including workers. Run the new app’s migration with [`jobs.Schema`](jobs/schema.go) before serving. For the deployed blog run `./blog migrate` with the deployment database. Building the index can block writes. A mail-only app can still start with the previous queue schema.

The migration records `tram:jobs:cron:v2` and builds `_tram_jobs_by_name` in one transaction. If interrupted, let it roll back and retry. If the record and the index disagree, keep scheduled workers stopped. Compare the database to a trusted backup and the [index definition](jobs/schema.go). Restore the correct index and history together before retrying. An index with different text comparison rules can be as expensive as a missing one. Keep the data and the earlier index when switching back to a compatible worker. Check whether that version would [restart a retired schedule](#retire-the-daily-digest).

**Jobs for one record.** The same migration command adds a nullable text column `_tram_jobs.record_id` and records `tram:jobs:id:v1`. Run it before registering these jobs. If a restore loses the column or changes its type, stop and recover the definition, values and migration history together. A worker with only the previous kinds of job can still use the previous schema.

Use a new name when the meaning of a job changes. Stop old producers and [drain their runs](#retire-the-daily-digest). Keep only one definition per name in a server. An earlier build can handle its old runs but leaves new record jobs pending. Before switching back, stop new producers and use `DiscussionDigest.Drain()` and `DiscussionDigest.Remaining(ctx, database)` to finish them. Keep the column. A malformed ID will keep retrying and can prevent a drain from finishing.

From the repository root run the following with `TRAM_TEST_POSTGRES_URL` unset for SQLite, then set to a [disposable PostgreSQL database](#checks).

```sh
go test -count=1 -v ./jobs -run '^TestJobsAcrossVersions$' -job-backlog
```

The [exercise](jobs/backlog_test.go) leaves 25,000 runs for a removed job and 25,000 for a changed schedule. Look for a lookup by job name on both the first claim and the idle poll. The current worker must finish four eligible runs and leave the older work untouched. The previous worker must resume with IDs 1 and 2. [D125](DECISIONS.md#d125-leave-another-versions-jobs-in-place) compares the plans and the cost on a small queue.

### Check a job left by the previous version

From the repository root run on SQLite and again with a [disposable PostgreSQL database](#checks).

```sh
go test -count=1 -v ./jobs -run '^TestPendingPrintLabel$'
```

[The old app](jobs/id_upgrade_test.go) queues a label for print 7. The replacement renames the Go type, drains the print job and accepts folios under a different name. The test steps through the workers one poll at a time. In an app the registrations would change like this.

```go
// Before
return jobs.Serve(ctx, addr, database, handler, original.OnDemand())

// Stop print producers and let their transactions finish before switching.
return jobs.Serve(ctx, addr, database, handler, printLabel.Drain(), folioLabel.OnDemand())
```

Expect *Moon* for the print. The test switches back too early. The old worker leaves one folio pending. Keep the folio handler until it finishes *Tides* and the drain counts zero.

**Try a change that should fail.** In a disposable checkout, edit only the `printLabel` definition. Keep `"make_label"`. Change `id ImpressionID` to `id FolioID` and `FROM prints` to `FROM folios`. Run the test again. Expect `printed labels = ["Tides"], want ["Moon"]`, even though the drain counted zero. Change the type back and leave the lookup wrong. It still fails.

In your app, keep a test with the earlier name, a colliding ID and the expected effect. [PerformEnqueued](apptest/jobs.go) runs the handler you pass in. [Select it from the app’s schedules](#check-which-worker-will-run) and check the resulting record or email. Also leave a real run for the new build. [D192](DECISIONS.md#d192-keep-the-promise-made-to-a-queued-job) shows what an empty queue can hide.

### Start another copy during a job

Run from the repo root once on SQLite and once with [a disposable PostgreSQL database](#checks).

```sh
go test -count=1 -v -run '^TestInstall' ./jobs
```

[Hold a digest open](jobs/install_test.go) after it changes a story. A second copy can register the same jobs and read the earlier revision while the first finishes. Look for one committed change, no pending digest and the same deadline. On PostgreSQL the second copy also [adds a weekly report](DECISIONS.md#d191-add-a-weekly-report-during-the-digest) without waiting for the running digest. SQLite needs its writer for additions. Changing the active job’s schedule or switching it to drain can still wait for the first transaction. Keep [changes coordinated](#retire-the-daily-digest).

**Check a real page too.** A listening socket can precede registration. After registration a worker and a web request can still need the same database connection. In a test deployment, read a known story twice during the job and again after commit. Check both the response time and the actual text.

For an app using an ordinary SQLite file, try this after [opening the database](blog/main.go) and before starting the router and workers.

```go
database.SetMaxOpenConns(5)
```

Tram defaults to one connection on SQLite. In [the blog trial](DECISIONS.md#d166-start-another-copy-during-a-job), five left room to read with one reply waiting to save. Four waiting replies blocked both reads. Each extra connection costs resources and SQLite still allows only one writer. Test the actual workload before choosing a limit. Keep one connection for `:memory:` because each connection would get a separate database.

Use a writable database for `jobs.Serve`. A scheduled worker refuses a connection reporting read-only mode. Passing that check cannot prove future writes will succeed.

### Read a story while replies wait

```sh
go run ./internal/check queued
```

Run from the repository root on SQLite and [optionally PostgreSQL](#checks). The [check](blog/testdata/pressure/queued_test.go) holds a title correction open. Four replies need the same story. One occupies the server’s only writable connection and three wait for it. Look for two full story pages and the list within two seconds each, all with the previous title. After commit, look for the new title and exactly four replies, receipts and queued notifications even after four retries. No mail leaves the app.

**Give known reads a connection.** For a blog with a memory cache and an explicit SQLite filename, try this in [main.go](blog/main.go) after opening the database and storage. Import the app’s `routes` package. Replace the router and cache setup. Keep `jobs.Serve` on `database`.

```go
reader, err := db.OpenReader(ctx, os.Getenv("DATABASE_URL"))
if err != nil {
    return err
}
defer reader.Close()
reader.SetMaxOpenConns(1)

pages := cache.WithStore(router.New(reader), cache.Memory())
mux := http.NewServeMux()
mux.Handle("GET "+routes.PostPattern, pages)
mux.Handle("GET "+routes.PostsPattern, pages)
mux.Handle("/", cache.WithStore(router.New(database), cache.Memory()))
handler := app.WithStorage(mux, store)
```

Use the same existing regular file throughout. Skip this for `:memory:` and URI names. The [test server](blog/testdata/pressure/service_test.go) also caps the writable pool at one on PostgreSQL to expose the wait.

**On PostgreSQL, keep the reader on the same primary.** Use `db.OpenReader(ctx, os.Getenv("READER_URL"))` with a URL for the writer’s database, a role with just the required SELECT grants and `target_session_attrs=primary` in the query string. The [driver checks the server role](https://www.postgresql.org/docs/18/libpq-connect.html#LIBPQ-CONNECT-TARGET-SESSION-ATTRS) on each new direct connection. The pool stays read-only by default. `read-only` also accepts a lagging standby. `read-write` rejects this reader. The app still uses the primary for the reads and needs room for both pools.

On disposable databases, use a distinctive record to check which database actually served a cold page. Try an update with the reader role on the primary. In our trial the default stopped it with [SQLSTATE `25006`](https://www.postgresql.org/docs/18/errcodes-appendix.html). With read-only mode turned off for that session, the grants still stopped it with `42501`. [Follow a saved reply](#start-a-fourth-copy-while-replies-wait) to another server. A different primary can pass the role check and [serve the wrong data](DECISIONS.md#d200-see-the-reply-on-the-first-page).

**Check both routes as a guest and an author.** A [Go GET pattern](https://pkg.go.dev/net/http#ServeMux) also matches HEAD. Recheck any new matching route or change that could write. Keep the sign-in page on the writer because it can start a session. Keep the live comments connection and submissions on the same router for local updates. Each router has its own cache. A [database cache](DECISIONS.md#d167-keep-two-pages-readable-while-replies-wait) can need a write even on a GET. To revert, go back to one router and remove the reader. No migration.

### Find out why a reply is waiting

From the repository root, run

```sh
go run ./internal/check jobwait
```

Try SQLite first, then [a dedicated PostgreSQL database](#checks) with direct connections. A [job in the test blog](blog/testdata/pressure/job_wait_test.go) updates a story, pauses and makes a second change. A guest tries to reply. Another transaction started earlier and stays open until the reply is saved.

* **SQLite** gives the worker and HTTP just one connection. While the job holds it, look for an active submission and a growing wait count. Other workers can wait too. The counters cannot tell you whether the reply has even asked for a connection. In a separate trial an unrelated ping accounted for the wait while the POST was still outside the router.
* **PostgreSQL** gives the worker and HTTP one connection each. Only the submission uses the tagged HTTP connection during the check. Expect the job’s session among its blockers and the older session absent. Compare the age of the transaction with time in the handler. Check the [recent transaction status](https://www.postgresql.org/docs/18/functions-info.html) after release. Missing status means unknown.

Both runs take a sample with the job still paused and the submission in flight. Expect a redirect, both story changes, a visible reply, its receipt and one pending notification. The handler reports the time for two updates. The handler starts after the worker claims the job and ends before commit. Its return value cannot tell you how the transaction ended.

**Try to fool the check.** In the job, make the second update directly through `tx.DB().ExecContext` using the same SQL and argument, bypassing `update`. The stored changes should pass inspection. The missing observation should fail the check. Restore the call and run again. This tests those two operations. An extra query outside that rule would need its own evidence. See [what a driver can observe](DECISIONS.md#d194-find-out-why-a-reply-is-waiting).

**Check a statement the app prepares at startup.** Run these [tests](apptest/sql_test.go) on each database.

```sh
go test -count=1 ./apptest -run '^Test(CountWarmStatementAcrossTransactions|SQLCallsInTransactions|SQLCallsByRequest)$'
```

Expect two update attempts on commit and two on rollback. Check both fields inside the transaction and again on the pool. Only the first pair should remain. Keep the other two tests in the run. Counting a direct update twice can [hide a missed prepared update](DECISIONS.md#observe-a-transaction-in-progress).

### Start a fourth copy while replies wait

From the repository root with `TRAM_TEST_POSTGRES_URL` set to a [dedicated PostgreSQL test database](#checks), run

```sh
go run ./internal/check overlap
```

A title correction holds up eight replies to Busy across three copies of the blog. Only then does a fourth copy join. Expect each copy to serve Quiet, Busy and the list within two seconds per page. Busy still shows the old title.

A reader opens Quiet on the first copy and sends the form to the fourth. Expect a redirect within two seconds. Follow it straight back to the first copy. Then try the third copy, which has never served Quiet. Both writers are still waiting on Busy. Within two seconds each page must show the reply exactly once and offer a writable form with a different ID. In a separate trial, serving the earlier page on that copy passed every check on the replacement.

Before the editor commits, check the reply on the fourth copy too, with one matching receipt and one pending notification. All eight Busy replies must still be waiting. After they finish, the check stops the three original copies and retries all nine submissions on the fourth. The same nine replies, receipts and pending notifications must remain, with their original IDs.

The [check](blog/testdata/pressure/queued_test.go) uses the separate page reader above. Both pools use the same test credentials on one primary. [The delayed standby trial](DECISIONS.md#d200-see-the-reply-on-the-first-page) used a separate reader role. Each process has one writer and one reader connection. Before releasing the edit it counts eight live app connections by name in [`pg_stat_activity`](https://www.postgresql.org/docs/18/monitoring-stats.html#MONITORING-PG-STAT-ACTIVITY-VIEW). This needs direct connections. The sample excludes the editor and test harness and misses connections already closed. The test runs without schedules or SMTP. [Count the replacement too](DECISIONS.md#d189-leave-room-for-the-replacement) before choosing pool sizes.

**If the first submission is still waiting.** In a separate PostgreSQL trial we sent Quiet’s form to the first copy and waited for one more request at its writer’s pool. Then we submitted it on the fourth copy before releasing the editor. With the same ID and words, both requests redirected and only one reply, receipt and pending notification remained. When we changed the words on the fourth copy, those words were saved. The earlier caller got a 409 with its own draft. The first transaction to [reserve the form](DECISIONS.md#d150-keep-one-guest-reply-when-the-redirect-is-lost) and commit wins. This trial kept both requests open. It did not simulate a lost connection.

### Keep unrelated schedules moving

From the repository root, try the same two databases as above.

```sh
go test -count=1 -v ./jobs -run '^Test(Tick|IdleClockPoll|RejectedOccurrence)'
```

Look for ten idle polls and then one due job among 128 registrations. On PostgreSQL, [hold one handler open](jobs/tick_test.go). Another schedule should enqueue once before the handler finishes. The held schedule catches up once afterward. On SQLite, [hold a write transaction open](jobs/cron_test.go). The scheduler should return after one busy wait. The other writes have to wait too. See [D127](DECISIONS.md#d127-keep-unrelated-schedules-moving) for what happens when the poll itself takes longer than the interval.

**Check a worker as well as the clock.** Export `TRAM_TEST_POSTGRES_URL` for the [dedicated PostgreSQL database](#checks) and run

```sh
go test -count=1 -v ./jobs -run '^TestSkipLocked(Batches|Schedule)$'
```

Expect both tests to run. One holds 35 [job rows](jobs/worker_test.go). The other changes an archive schedule to drain and leaves the edit uncommitted. A spare worker should queue the reply email on its first poll, ahead of both reports. With every schedule locked it should leave all three remaining jobs untouched. Roll back the edit and the archive should run next. [A deployment can cause this wait](DECISIONS.md#d190-take-a-ready-job-past-a-busy-schedule) even when the new job has never run.

### Retire the daily digest

An editor wants the existing deliveries to finish without any more daily runs. Deleting the schedule from the app leaves pending jobs behind. Keep the [handler](blog/app/jobs/digest.go) and replace the clock registration with `jobs.Drain(EditorDigest)`. The [blog](blog/app/jobs/digest.go) has that choice built in.

1. Keep the same database, job name and handler. Stop every old scheduler and producer, including background workers. Wait for their open transactions to commit or roll back. Disable automatic restarts of the old build. An uncommitted PostgreSQL enqueue can still arrive after a zero count.
2. Start the new deployment with `BLOG_DIGEST_CRON=drain ./blog`. Use the usual deployment environment, including the database and mail settings. Leave this setting on through restarts. The worker finishes accepted runs and retries failures. It rejects calls to enqueue another digest. Reply notifications continue.
3. In another shell set `DATABASE_URL` explicitly to the same primary database and run `./blog digest:remaining`. A delayed retry counts even while no job is ready. The command succeeds whenever it can read the count. Wait for `editor_digest deployment jobs remaining: 0` before removing the handler.
4. With producers still stopped and the count at zero, the next app version can remove the registration, handler and temporary check. Keep the mail worker running. A committed digest can still be waiting for delivery.

The command reads the saved deployment state. It cannot tell you if a worker is running. It excludes the development preview and the mail queue. It fails if the job has no stored drain registration. If the count stays above zero, check the worker and fix any failing handler or dependency. Preserve the queued work and retry with the same name.

Starting a version with `jobs.Cron` for that name resumes recurrence. In the blog, leave `BLOG_DIGEST_CRON` unset to restore the daily schedule. The [publication setting](#queue-a-digest-when-a-draft-is-published) accepts new requests without starting a clock. Plan for this before switching binaries. Run `go run ./internal/check scheduled` from the repository root to [rehearse retirement](internal/check/scheduled.go) with synthetic work on both [configured databases](#checks). See [D124](DECISIONS.md#d124-retire-a-schedule-after-the-last-accepted-run).

## Save and refresh

Leave `go tool tram dev` running. Change “New post” in [the index view](blog/app/views/posts/index.html), save and refresh the posts page. Change “Posts” in [the controller](blog/app/controllers/posts.go) to change the page title. The address stays the same.

Try a typo in a field name. The terminal shows the error and the last working page remains available. Save the correction and refresh. If the first build fails, the server returns HTTP 503. The server watches Go sources, HTML views, the schema dump and Go module files. After a successful build, test edits alone leave the app running. The watcher skips generated Go and the app’s default upload directory, `var/storage/`. Custom storage paths inside the app may still be scanned. Run migrations explicitly.

On Linux, `tram dev` uses [directory notifications](DECISIONS.md#d169-leave-a-large-app-open) to check sooner after an edit. It keeps checking file contents even on a filesystem that drops notifications. Replacing a view with one of the same length and timestamp should still refresh the page.

If Go reports an empty `_test.go` file during a build, finish saving the file and refresh. For example, put `package main` in an empty `noise_test.go` in the app root. [Tram checks for test repairs](DECISIONS.md#recover-after-saving-a-test) while the build is broken. An unrelated test edit can also cause another attempt. If the old page persists, check the terminal and restart `go tool tram dev`.

Save another change while Go is compiling. If [the watcher](DECISIONS.md#keep-overlapping-saves-out-of-a-running-app) sees that a build is already out of date, it keeps the last working app and builds again. On the first visit the page can wait up to 30 seconds. If you supply your own `-overlay` in `GOFLAGS`, Go uses it in place of Tram’s private source copies. Finish the build before saving again in that case.

On WSL2, keep your app on the Linux filesystem. When Go cannot find the optional `gccgo` compiler, `tram dev` can [avoid repeated Windows drive searches](DECISIONS.md#d29-linux-is-the-reference-environment) during rebuilds. It keeps your shell and the running app’s environment intact. Restart `tram dev` after changing toolchain settings.

## Test with named records

The [comment tests](blog/app/controllers/comments_test.go) use ordinary models with their own methods.

```go
s := apptest.New(t)
post := s.Fixtures().Post("first")
s.Get(routes.PostPath(post.ID)).AssertContains(post.Published())
```

Each `apptest.New(t)` starts with an empty app. The first lookup creates a validated record in that app. The next lookup returns the same record. Edit the names and values in [the post fixtures](blog/apptest/post_fixtures.go) and the parent in [the comment fixtures](blog/apptest/comment_fixtures.go). Scaffolds seed those files once. A child uses the parent's `"first"` fixture by default. If an older app lacks that method, add it using the post example. A typo in a fixture name fails the test at the call site.

In the [post tests](blog/app/controllers/posts_test.go), `s.As` signs in through the app's form. It keeps the cookie in this test session and supplies the form token for later posts. Providing `_csrf` explicitly, even as an empty string, tests the submitted value.

```go
author := s.LoginAccount("first")
s.As(author).Post(routes.PostsPath(), apptest.Form{"title": "Day one", "body": "Hello"})
```

In an app with a billing model, `s.Fixtures().Account("first")` gives you a billing account. The [sign-in helper](blog/apptest/auth.go) returns an `auth.Account`. A login ID is a string. A billing account ID is an integer. Use an explicit relationship for access checks.

**Upgrading an app with sign-in.** Existing test helpers keep working. If your app has an older `apptest/account_fixtures.go` for logins and you now want to scaffold `Account`, move that file to an unused name such as `apptest/auth.go`. Change the login helper to `func (s *Session) LoginAccount(name string) auth.Account`. In that method, replace `f.t` with `s.fixtures.t` and `f.session` with `s.Session`. Keep your custom email map and `As`. Update login calls in your tests to use `s.LoginAccount`. Run `go tool tram test` before adding the scaffold. Leave your authentication tables and migration history in place. Generating auth again would collide with the app files you own.

[Check a response header](blog/app/controllers/pages_test.go) using the value sent with the response. `AssertHeader` expects one value and HTTP 200 unless you call `AssertStatus` first.

```go
apptest.New(t).Get("/my_posts").AssertStatus(401).AssertHeader("Cache-Control", "no-store")
```

[Reuse a returned header](blog/app/controllers/pages_test.go) in a second request. `Header` expects a single nonempty value on a successful response or after `AssertStatus`. `GetWithHeader` sets one field for one GET in a session or a reader test. It cannot change the request host.

```go
path := "/_tram/turbo.js"
tag := s.Get(path).Header("ETag")
s.GetWithHeader(path, "If-None-Match", tag).AssertStatus(304).AssertBody("")
```

Test a file upload with the same form helper. For a post owned by the test account, use the [controller test](blog/app/controllers/attachments_test.go) as a guide.

```go
s.As(author).Post(routes.PostAttachmentsPath(post.ID), apptest.Form{
    "attachment": apptest.File("testdata/notes.txt"),
}).AssertRedirect(routes.PostPath(post.ID))
s.AssertStored(post.Attachment())
```

Each test session gets its own in-memory store. `AssertStored` reads the object and checks its length and digest. `s.FailStorageWrites()` simulates a failed upload. The form accepts strings, repeated values such as `"revision": []string{"0", "0"}` and `apptest.File` values. The [correction tests](blog/app/controllers/corrections_test.go) reject the same revision sent twice, including when the form contains a file. When upgrading a test using a bare `map[string]string`, construct an `apptest.Form` instead. Reading the map directly now returns `any`.

### Keep two people signed in

To test a discussion from both sides, use two browsers in one test app. In the blog, try [the reader’s late reply](blog/app/controllers/browsers_test.go).

```go
author := apptest.New(t)
author.As(author.LoginAccount("first"))
reader := author.NewBrowser()
reader.As(reader.LoginAccount("other"))
```

`NewBrowser()` starts signed out. It shares the data, named fixtures, cache and test fakes. Make requests in turn. Each browser keeps its own cookies and form tokens. Calling `As` twice on one browser switches that browser’s account. Calling `apptest.New(t)` twice gives you two separate apps. To use one database from separate processes, [test two copies](#finish-a-reply-on-another-server).

### Count SQL calls on a page

Does a page with 20 saved posts cost 19 more queries than a page with one? The [controller test](blog/app/controllers/saves_test.go) checks both sizes and repeats with closed discussions filtered out. It creates data and signs in using the same helpers as any other controller test.

```go
s := apptest.NewWithSQLCounts(t)
reader := s.LoginAccount("first")
browser := s.NewBrowser().As(reader)
post := s.Fixtures().Post("first")
if err := post.SetSaved(s, reader.ID, true); err != nil {
	t.Fatal(err)
}
page := browser.Get(routes.BookmarksPath())
page.AssertContains(post.Title)
if calls := page.SQLCalls(); calls != 2 {
	t.Fatalf("got %d SQL calls, want 2", calls)
}
```

From the repository root run `go -C blog test -count=1 ./app/controllers -run '^TestSavedPostsSQLCalls$'`. Expect one session lookup and one list query. Add a `models.Posts().Find(ctx, post.ID)` for each result after [the page query](blog/app/controllers/bookmarks.go) and the full-page count should rise to 22. Check the actual titles and links too. An empty page could be cheap for the wrong reason.

**What counts?** [`SQLCalls`](apptest/sql.go) counts attempts to query or execute SQL through this test app’s pool while the handler runs. That includes failed calls, transaction work, prepared statement executions and cache lookups. The form helper’s separate token request, setup and work on other pools are outside the count. For a redirect or error, call `AssertStatus` first.

Use the same database and cache settings when comparing sizes. Keep other work off the test pool and make requests in turn. A driver can try an operation twice. Several statements can also run in one call. A constant count says nothing about the rows read. Check how much work it takes to read [one person’s list](#check-a-private-list-as-other-accounts-grow) or [25 replies](#check-the-work-behind-25-replies).

Use `apptest.New(t)` unless you need the counter. Only the counted session wraps the driver connection, which changes what `sql.Conn.Raw` receives. After upgrading [regenerate](#upgrade-an-installed-app) to get the new helper. See [D149](DECISIONS.md#d149-count-sql-calls-for-the-whole-request).

### Count calls in a model transaction

A reader wants to change tonight’s reading order while **Saved posts** still lists the newest saves first. [Move one story](blog/testdata/readingorder/order.go) and check the work before wiring a button. Import `github.com/tramhq/tram/apptest` and the app’s migrations as in [the model test](blog/testdata/readingorder/order_test.go).

```go
d, count := apptest.NewDatabaseWithSQLCounts(t)
```

Use `d` as you would [an ordinary test database](#test-a-migration-with-existing-rows). After setting up the saves, count just the move.

```go
tr, err := app.BeginTx(t.Context(), d, nil)
if err != nil {
	t.Fatal(err)
}
defer tr.Rollback()
var changed int64
calls := count(func() {
	changed, err = MoveBefore(tr.Tx(), reader, moving, target)
})
```

Check the error, the calls and the changed rows. Commit and read back the list. Try rollback too. The counter covers driver calls on that pool, even from other goroutines. Keep other work off it. As with [a page](#count-sql-calls-on-a-page), it omits transaction setup, commit and rollback.

```sh
go -C blog test -count=1 -v ./testdata/readingorder
```

On SQLite and PostgreSQL expect three calls to move up one place and two saves changed. Moving the last story to the front of 200 still takes three calls. **All 200 saves change.** An immediate repeat changes none. Add a query inside the measured block and expect the call check to fail. The upgrade test keeps the original page boundary after a move, removal and re-save and refuses a stale move. The extra column lives only in this test. [D229](DECISIONS.md#d229-count-the-calls-in-a-model-transaction) explains the cost and limits.

### Check a private list as other accounts grow

With `TRAM_TEST_POSTGRES_URL` unset, run this from the repo root for SQLite. Then set it to a [dedicated PostgreSQL test database](#checks) and run it again.

```sh
go -C blog test -count=1 -v ./app/models -run '^TestPrivateListRead$' -list-skew
```

The [test](blog/app/models/list_page_test.go) creates 12,100 stories and saves them in a different order. After 80,000 other posts and 130,000 other saves, the same writer and reader must still get the same stories, publication dates and older links. The reader then saves 20 more stories. Following the new older link must bring back the previous first page. The writes roll back.

**Check how much work it took.** On PostgreSQL the unfiltered first page should cost at most 512 shared block accesses for either list. Look for `Rows Removed by Filter` on the older link across the gap. Compare the number of post lookups (`loops`) for the common and rare titles. SQLite shows the access path only. Look for a search by reader **and** position on older pages.

[Two calls](#count-sql-calls-on-a-page) can still hide an expensive search. In [the PostgreSQL trial](DECISIONS.md#d158-count-the-work-behind-one-readers-page) the older link skipped all 130,000 intervening saves. Searching for `oldest` checked 12,100 posts to find one.

### Count SQL through delivery

What if the post redirected before the guests saw the reply? Use your app’s `apptest.NewWithSQLCounts(t)` and [open the public discussion](apptest/stream.go) on its normal path. Once you have the form, check both messages.

```go
next := s.OpenPublicStream(path)
if !strings.Contains(next(), "No comments yet.") {
	t.Fatal("expected an empty discussion")
}
calls := s.CountSQLCalls(func() {
	s.Post(path, form).AssertRedirect(routes.PostPath(post.ID))
	if !strings.Contains(next(), "Walk &amp; talk") {
		t.Fatal("missing reply")
	}
})
```

Run `go -C blog test -count=1 -v ./app/controllers -run '^TestGuestReplyDelivery$'`. The [test](blog/app/controllers/live_guest_test.go) compares no guests, one guest and 96 guests. After everyone has seen the opening message, upload the first file and save a reply. Require the same download link and escaped reply at each connection. With the test app’s memory cache and no competing changes, delivery adds at most two SQL calls for the upload and four for the reply, even with 96 readers. An extra post lookup during the refresh should break the test. Remove the [broadcast](blog/app/controllers/comments.go) and the guest should time out waiting for the update.

The guest connects over loopback with no cookies, even when the writer has signed in. Read one message at a time. Allow five seconds and 1 MiB per message. Cleanup closes the stream. This checks the HTML sent to the guest. Use [the browser check](#watch-replies-arrive) for what happens to the form.

[`CountSQLCalls`](apptest/sql.go) counts attempts on the same pool throughout the function. It includes any setup, form helper requests and unrelated work in that interval. An ordinary [request count](#count-sql-calls-on-a-page) can end before the first update query.

### Test a read from another app

A [test of the archive](blog/app/controllers/archives_test.go) can use the old three-column table even though today's blog stores more fields. Import your app's own `apptest` package. Use the first handle to visit the page and the second to act as the editor.

```go
reader, source := apptest.NewReader(t)
source.Exec("CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at TIMESTAMP)")
source.Exec("INSERT INTO posts VALUES (83, $1, '2024-02-29 12:00:00')", "Leap day")
page := reader.Get("/archive/2024/02")
page.AssertContains("Leap day")
source.Exec("DELETE FROM posts WHERE id = 83")
reader.Get("/archive/2024/02").AssertStatus(404).AssertNotContains("Leap day")
```

Each test gets an empty temporary SQLite file or an isolated schema on the [dedicated PostgreSQL test database](#checks). `source.Exec` writes there. The app's generated router reads through [`db.OpenReader`](#read-an-existing-database). The test ignores `DATABASE_URL` and runs no migrations, queue or storage setup. Use `apptest.New(t)` when the test needs your app’s tables, accounts and fixtures.

Use `page.Body()` to read the whole response from before the deletion. The [blog test](blog/app/controllers/archives_test.go) checks each title and its address in order. A content check expects HTTP 200. For other statuses use the response returned by `AssertStatus`. Avoid printing private pages on failure.

The [chapter tests](internal/check/testdata/rails/reader/main_test.go) use `reader.Request("POST", path).AssertStatus(405)` to check the method and `AssertBody("Not found")` to compare a whole response. No TCP listener is involved. Test the deployed command separately for startup, permissions and links through the original site.

## Check a change before testing it

Start in a clean copy of the app, in the directory with its `go.mod`. Run this **before** `go tool tram test`, `dev` or any regeneration.

```sh
go tool tram generate --check
```

Success is silent. A stale [publishing form](blog/app/views/posts/index.html), for example, produces

```text
tram: generated files are out of date
update app/views/posts/index_gen.go
run go tool tram generate
```

Stop there. A plain build can still serve the old page. The test command regenerates before running, so it can pass even when the submitted page is stale. Regenerate in the working copy, review the changes and commit the named files, including additions and deletions. Recheck the new commit, run the tests, then try the page in the built app.

This checks the files plain generation would create, update or remove. It reads the saved schema and works with a broken controller, without Git or a database. It leaves the app alone. It cannot verify that every migration has run or that a build will succeed.

For a Linux build runner use the [app’s build steps](blog/README.md#run-the-compiled-app). In a clean copy you can test the submitted files immediately after the comparison.

```sh
go tool tram generate --check && go test -count=1 ./...
```

Try removing `"byline"` from `Permit` on the blog’s [`posts` route](blog/config/routes.go) on a disposable copy. The check should stop at `update internal/router/router_gen.go`. The [list of routes](#find-the-action-behind-a-url) reflects the edit immediately. The older compiled action still accepts the field. After regenerating, [the post test](blog/app/controllers/posts_test.go) should fail because it expects to save a byline. Restore the route and regenerate to finish the exercise.

## Regenerate the app

Outside `tram dev`, run these commands from the app module root.

| After editing | Run |
| --- | --- |
| A [migration](blog/db/migrate/) | `go tool tram db:migrate` |
| [Routes](blog/config/routes.go) or [HTML views](blog/app/views/) | `go tool tram generate` |
| Controller or model methods | Just rebuild |

`go tool tram db:migrate` runs the independent [migration command](blog/cmd/migrate/main.go) then regenerates the app. Migration refreshes [db/schema.json](blog/db/schema.json) even with no pending versions. Generation reads files only. Neither command needs working controllers. If a command fails, [check whether the version was recorded](#recover-after-a-failed-migration) before choosing a repair. Use `go tool tram test` to regenerate and run the app tests without touching its development database. Commit the dump and generated files with the change. Never edit a generated file.

**If a clean checkout appears stale.** Git can convert line endings in HTML and generated Go. A changed header can even make a generated file appear hand-written. New apps [keep these files on LF](internal/project/starter/.gitattributes). For an older app, review the patterns alongside your own Git attributes. Compare a fresh LF checkout before deciding how to recover. Never remove a file just to bypass an ownership error.

### Get help from the app’s version of Tram

Try these from the repository root, even with a broken blog controller.

```sh
go -C blog tool tram --help
go -C blog tool tram new --help
go -C blog tool tram generate --check --help
```

The second command explains when to start a [reader](#start-a-reader). The third explains the drift check. Drop `-C blog` inside your own app. For the installed CLI’s own help, use `tram --help`. Add `--help` or `-h` immediately after a command or generator name, before any app name or fields. These requests run the tool without building, serving, migrating or regenerating the app. [D102](DECISIONS.md#d102-find-the-right-command-in-a-broken-app) covers the matching rules.

### Run a command from a subdirectory

From the repository root, try both commands below.

```sh
go -C blog/app/controllers tool tram db:status
go -C blog tool tram routes
```

Expect the first to stop with `go.mod: file does not exist`. Go found the tool, but the current folder is missing the app’s `go.mod`. The second lists routes from the app root.

In your app, check `go env GOMOD GOWORK`. From `app/controllers`, use `go -C ../.. tool tram routes` if that is the root you intended. Check `DATABASE_URL` before running a database command. A relative SQLite path starts in the folder where the command runs. If an [older tool](DECISIONS.md#d163-run-app-commands-from-the-module-root) already ran a migration in another folder, check both databases before retrying. A failed command can still have applied a migration.

### Check which copy Go selected

Two checkouts can have the same module name. From the app folder, before generating code or inspecting a database, run

```sh
go env -changed=false -json=false GOMOD GOWORK GOFLAGS
go list -m -json=false -f '{{printf "%q" .Dir}} {{.Path}}'
```

Look for your app’s directory and module name on the same line. Go can show the right `GOMOD` here and still [load code from another checkout](DECISIONS.md#d188-check-the-app-in-the-go-workspace). Check `GOFLAGS` for overlays too. `GOWORK=off` leaves those active. If you meant to work in the app alone, try `GOWORK=off go tool tram generate --check`. Inspect any differences before regenerating. Confirm the app folder and `DATABASE_URL` before running a database command. In a shared workspace, check the selected version and replacements with `go list -m github.com/tramhq/tram`.

From a clean Tram checkout run `go test -count=1 -v ./cmd/tram -run '^TestAppOutsideWorkspace$'`. Expect the [test](cmd/tram/main_test.go) to refuse the excluded copy before writing a Dockerfile. A workspace that includes the app and a second module should allow the write.

### Find the action behind a URL

From the repository root, run `go -C blog tool tram routes`. In your own app, run `go tool tram routes` from the directory with `go.mod`. Try it right after a scaffold, before the first migration. Look for these entries in the blog.

```text
METHOD  URL                            ACTION                           HELPER                           PERMIT
GET     /                              Redirect to /posts               PostsPath()                      -
GET     /{year}/{month}/posts/{id}.md  PostExportsController.Show       PostExportPath(year, month, id)  -
POST    /posts/{post_id}/comments      CommentsController.Create        PostCommentsPath(postID)         body
```

A reply to post 7 goes to `routes.PostCommentsPath(7)`. Read [the controller](blog/app/controllers/comments.go) to see the transaction and notification. The path supplies the ID. The declaration permits only `body` from the form. On a redirect the helper gives the destination. A chapter route with [HTML aliases](#keep-an-existing-link) lists each spelling and gives one helper for the canonical URL.

Tram reads [config/routes.go](blog/config/routes.go) even with broken controllers or stale output. For a [controller in its own package](#test-the-archive-page-while-another-controller-is-broken), look for the package in the action column. The list describes declarations. It cannot confirm the database schema, compiled code, access policy or what a deployed binary serves. `PERMIT` lists keys bound to Create parameters. A dash means no generated fields. For example, [reply settings](blog/app/controllers/reply_settings.go) reads the required `closed` field after checking ownership. Check the action for other inputs, including uploads. Framework endpoints and custom handlers outside the declaration are omitted.

When the server reports `controller error on "POST /posts/{post_id}/comments": HTTP 500`, look up the pattern above and reproduce the failure with test data. An error **after response started** means the client may already have received a successful status. The [router](app/http.go) leaves that response alone. It omits the actual URL and returned error text from its controller logs. Check your own logs and messages shown to users separately. [D103](DECISIONS.md#d103-diagnose-an-action-without-logging-its-inputs) explains the tradeoff.

To [check generated files](#check-a-change-before-testing-it), run `go tool tram generate --check`. Run `go tool tram generate` in your working copy after editing routes. Then run `go tool tram test` to verify your actions. See [D97](DECISIONS.md#d97-read-the-routes-of-a-broken-app).

### Read a cancellation in the server log

These [router tests](app/http_test.go) distinguish three outcomes for one action.

```sh
go test -count=1 -run '^Test(Action|Stream)' ./app
```

| Log line | What to check |
| --- | --- |
| `request canceled on "POST /posts/{slug}": HTTP 500` | The request context was canceled and the action returned `context.Canceled` directly or through single-error wrappers. Check the saved result before retrying. |
| `controller error on "POST /posts/{slug}": HTTP 500 (request canceled)` | Investigate the failure even though the request ended. An interrupted query can return a driver error. |
| `controller error on "POST /posts/{slug}": HTTP 500` | Check the action, including any deadline or shorter-lived context it created. |

After the response starts, look for `after response started` in place of the status. A `stream canceled` line records a socket closure during an individual read that returned cancellation. A failed shared refresh stays a controller error. [Neither cancellation tells you who stopped the work](DECISIONS.md#d164-distinguish-a-canceled-request-from-a-controller-failure).

### Declare routes and accepted fields

```go
var Routes = route.Map{
    {Name: "posts", Root: true, Only: route.Index | route.Show | route.Create, Permit: []string{"title", "body", "byline", "reading_minutes"}},
    {Name: "comments", Under: "posts", Only: route.Index | route.Create, Permit: []string{"body"}},
}
```

The declaration is a literal map in `config/routes.go`. The generator reads this file without executing application code. The root redirects to `GET /posts`. The other endpoints are `POST /posts`, `GET /posts/{id}`, and both GET and POST on `/posts/{post_id}/comments`. The resource and action determine the controller call. Go checks the signature at build time.

`Permit` explicitly selects fields from the form body for Create. A new column alone never expands this list. The URL supplies the parent ID. The database supplies primary keys and timestamps. Tram rejects unsafe cross-origin browser requests by default using [Go's origin checks](https://pkg.go.dev/net/http#CrossOriginProtection). Clients sending neither Origin nor Sec-Fetch-Site are allowed. For actions that use an author's identity, call `auth.Require(ctx)` and submit the session token as in [the blog](#who-can-publish).

If the fields on a `Create` belong to the controller, set `Form: true` in the route. A table with the same name can still supply the model. A nonempty `Permit` list binds a typed parameter struct declared by the controller, such as [SessionParams](blog/app/controllers/sessions.go). An empty list omits the parameter struct. A nested form also passes its parent ID as in [AttachmentsController](blog/app/controllers/attachments.go). Each named parameter is a string. For a required whole number, [the correction action](blog/app/controllers/corrections.go) checks the owner, reuses the parsed body from `ctx.Form()` and calls `ctx.FormInt64(form, "revision", false)`. This rejects duplicates and file parts. The app also rejects a leading sign.

The login handler verifies the token from `auth.LoginToken(ctx)` through `auth.SignIn`.

The generator covers the reference app’s conventions. Use regular plurals ending in `s`, one level of nesting, integer IDs, non-null text and [integer fields](#store-a-whole-number) and optional timestamps. With zero or one parent, generated queries cover Create, Last, All and top-level Find. Add [custom reads](#find-an-older-post) in ordinary Go beside the generated model. For [multiple references](#cite-one-source-from-two-posts), write a migration and your own queries.

#### Give a form its own fields

Suppose the [saved list](blog/app/controllers/bookmarks.go) should also take a post link. The existing table holds a reader and a post. The form asks for an address. In `config/routes.go` the same declaration can handle both requests.

```go
{Name: "bookmarks", Only: route.Index | route.Create, Form: true, Permit: []string{"address"}},
```

In `app/controllers` declare `type BookmarkParams struct { Address string }`. The new method is `func (c *BookmarksController) Create(ctx *app.Context, p BookmarkParams) error`. The existing `Index` method and `routes.BookmarksPath()` stay the same. Get the reader from the session and look up the post before calling [`post.SetSaved`](blog/app/models/bookmark.go). The blog itself still saves from the post page.

Choose a distinct controller type so Go can catch a call that still passes model parameters. Run `go tool tram generate` after changing the declaration. [Check for drift](#check-a-change-before-testing-it) on a clean copy. The list from `go tool tram routes` comes from the declaration and can differ from what an older router serves. [Check both modes](internal/generate/forms_test.go) with `go test ./internal/generate -run '^TestFormKeepsControllerParamsWhenTableAppears$'` from the repository root.

### Store a whole number

An author can give a post a reading time. Leave it blank to hide the estimate. For an existing table, [add a column](#add-a-column-without-rebuilding-the-app) with `return m.AddInteger("posts", "reading_minutes")`. It stores a signed 64-bit integer with a zero default. Old rows and writers that omit the column get zero. For a required value in a new table, use `t.Integer("amount_cents").Null(false)` without a default. Use `t.References("account")` for a parent.

1. Add the field to `Permit` only if the user should supply it. Run `go tool tram db:migrate`. The generated model and parameters use `int64`.
2. Set the business rule in [the model](blog/app/models/post.go). A negative reading time is a valid integer but gets a 422 response. An invalid decimal gets 400 before the action runs.
3. Set a decimal `pattern` on the text input and add `data-tram-integer` as in [the form](blog/app/views/posts/index.html). The embedded module reports overflow while preserving the draft. It checks marked inputs on input and reset. Code that sets a value without an event still relies on the server.
4. Use the field directly in [the view](blog/app/views/posts/show.html). For a function argument that needs a string, use `view.Text(post.ReadingMinutes)`.

```html
{{ if post.ReadingMinutes > 0 }}
  · {{ post.ReadingMinutes }} min read
{{ end }}
```

The server reads a single signed decimal from the form body, including an optional leading `+` or `-`. It rejects fractions, exponents, spaces, repeated values and numbers outside −9223372036854775808 to 9223372036854775807. Only a field with a zero default accepts missing or empty input as zero. [D79](DECISIONS.md#d79-let-an-editor-supply-a-reading-time) describes migration retries, older forms and the browser check.

### Check a form across a deployment

An earlier app accepted cues by label. A musician can now confirm the exact shift in beats. Zero means play on the beat. Run from the repository root on SQLite and again with a [disposable PostgreSQL database](#checks).

```sh
go test -count=1 -v ./db -run '^TestIntegerMigration$'
go test -count=1 -v ./internal/project -run '^TestOpenForm$'
```

The [first test](db/integer_test.go) uses the same old insert before and after adding a column. The [second](internal/project/open_form_test.go) generates a fresh app and simulates an older writer. Compare the [stored values](internal/project/testdata/cues/timed_cues_test.go) after posting a label with each of these inputs.

| POST | Missing or blank beats | `0` | Signed number |
| --- | --- | --- | --- |
| `/shifts`, required in a new table | 400 | Save 0 | Save the number |
| `/cues`, added with `AddInteger` | Save 0 | Save 0 | Save an estimate |
| `/timed_cues`, explicit choice | 400 | Confirm 0 | Confirm the number |

For the first two, the model route reads permitted fields before calling the scaffold’s `Create`. The third [action](internal/project/testdata/cues/timed_cues.go) uses `Form: true` and reads the body itself.

```go
beats, err := ctx.FormInt64(form, "beats", false)
if err != nil {
    return err
}
```

In a disposable checkout change `false` to `true` there. Rerun the second command. The app still builds. Expect the test to get 303 instead of 400 for a missing answer. Change it back. A controller reading `ctx.Form()` sees the full body regardless of `Permit`. Set `Confirmed` on the server only after checking the answer.

The test runs one version. Also try [both builds](DECISIONS.md#d193-keep-an-open-form-from-deciding-for-the-user) with the same upgraded database. An old server can ignore a new field and report success. When a form queues a job, check what each submission did even after the queue empties. Before exposing the new form, check every server that might accept it, including the rollback version.

### Keep a reservation across rollback

A guest count of two needs three seats. An old tab still asks for the **total**, including the person making the reservation. Both versions post to `/reservations` with the same field, `seats`. Keep the submitted value in total seats.

| Question | Choice | Submitted | Expected after either version receives it |
| --- | --- | --- | --- |
| How many people, including you? | 2 | `seats=2` | 2 seats |
| How many guests are you bringing? | 2 | `seats=3` | 3 seats |
| How many guests are you bringing? | 0 | `seats=1` | 1 seat |

Run [the app exercise](internal/project/reservations_test.go) from the Tram checkout on SQLite and again on [dedicated PostgreSQL](#checks). The test uses [goquery](https://pkg.go.dev/github.com/PuerkitoBio/goquery@v1.14.0) in the disposable app’s tests. Run this check once while connected to warm the module cache for offline tests.

```sh
go test -count=1 ./internal/project -run '^TestReservationWorkflow$'
```

[One test](internal/project/testdata/rsvp/app/controllers/choices_test.go) checks the displayed choices and their values. [Another](internal/project/testdata/rsvp/app/controllers/reservations_test.go) posts totals directly and checks the row and confirmation. Sending guests and adding one on receipt can pass a round trip with the new build. Both tests should fail that change.

For a button with a hidden value, [check both intact controls](blog/app/controllers/reply_settings_test.go), then post the value independently. Add `disabled` to the [hidden input](blog/app/views/reply_settings/index.html) on a disposable copy, regenerate and run `go -C blog test -count=1 -run '^TestCloseAndReopenReplies$' ./app/controllers`. Expect a missing text failure. Restore the input and regenerate. [Try the click too](#close-replies-on-an-older-post). A disabled fieldset around the form can stop it even when both controls look right.

Before a release, [keep the real forms open across an upgrade and rollback](internal/project/testdata/rsvp/). Check each reservation as it is made. In [the trial](DECISIONS.md#d219-keep-the-number-of-seats-in-an-open-reservation) the correct and incorrect reservations both added up to five.

### Store a true or false value

For a setting on existing records, add a [migration](blog/db/migrate/2026121203_add_replies_closed.go).

```go
return m.AddBoolean("posts", "replies_closed")
```

Older rows and inserts that omit the field get `false`. For a new table, use `t.Boolean("featured").Null(false)` for a required value without a default. Check for a method of the same name first. For example, a scaffold already has `Published()`. Run `go tool tram db:migrate` and `go tool tram test`. The generated model and parameters use Go’s `bool`. Add the migration and form by hand. There is no boolean scaffold option.

* For a permitted Create field with a false default, a checkbox can omit the field when unchecked. Give it `value="true"`. Without a default, send an explicit value for either choice. Use one control per key.
* For a private setting, leave it out of the public route’s `Permit`. The [blog action](blog/app/controllers/reply_settings.go) checks ownership, then calls `ctx.Form()` and `ctx.FormBool(form, "closed", false)`. The last argument requires a value. Use `true` there only when absence should mean false.

Both paths accept a single literal `true` or `false` in the POST body. Empty, repeated or file values and spellings such as `on` return 400. A query string cannot supply the field. See [D98](DECISIONS.md#d98-close-replies-without-losing-a-draft).

### Choose a public URL for a collection

Suppose readers already use `/stories/7/replies`. In a **copy** of the blog, add `Segment` to the two existing declarations in [config/routes.go](blog/config/routes.go). Keep the names and permitted fields.

```go
{Name: "posts", Segment: "stories", Root: true, Only: route.Index | route.Show | route.Create, Permit: []string{"title", "body", "byline", "reading_minutes"}},
{Name: "comments", Under: "posts", Segment: "replies", Only: route.Index | route.Create, Permit: []string{"body"}},
```

From that app directory, run

```sh
go tool tram routes
go tool tram generate
go tool tram generate --check
```

The [discussion form](blog/app/views/comments/discussion.html) keeps calling `routes.PostCommentsPath(post.ID)`. For post 7 it submits to `/stories/7/replies`. The post page is `/stories/7`. No table, field or helper needs renaming. No migration is needed.

This moves the collection, its member pages and its nested paths. It leaves custom `Path` declarations alone. Previously shared addresses get no automatic redirect. Check incoming links, forms, redirects and tests that name a path before you switch traffic. The reference blog’s tests deliberately pin its original public addresses.

Use one literal segment starting with an ASCII letter or digit. Later characters can also be `-` or `_`. Use `Name` in `Under`, even when the parent has its own `Segment`. On the same resource, choose either a segment or a [custom Show path](#keep-an-existing-link) with any HTML aliases. [D109](DECISIONS.md#d109-choose-a-public-path-without-renaming-the-model) explains how overlapping routes are checked.

### Keep an existing link

A resource can use a literal `Path` for its only action, `Show`. The blog links each date to a [monthly archive](blog/app/controllers/history/archives.go). The [chapter reader](internal/check/testdata/rails/reader/) keeps links from an older app. These declarations belong in the respective apps’ `config/routes.go`.

```go
// Blog
{Name: "archives", Only: route.Show, Path: "/archive/{year}/{month}"},
{Name: "post_exports", Only: route.Show, Path: "/{year}/{month}/posts/{id}.md"},

// Reader
{Name: "books", Only: route.Show, Path: "/books/{book}"},
{Name: "chapters", Only: route.Show, Path: "/books/{book}/chapters/{chapter}", HTMLAliases: true},
```

Run `go tool tram generate` after changing a route. A plain Go build can still use the old routes until you regenerate. `Name` determines the controller and helper. The arguments are strings in path order. This controller can read a database that another app owns. The chapter action needs no Tram table for chapters. A separate [book action](internal/check/testdata/rails/reader/app/controllers/books.go) serves the linked title after the handoff.

```go
func (*ChaptersController) Show(ctx *app.Context, book, chapter string) error
// routes.ChapterPath("coast", "ferry") returns /books/coast/chapters/ferry
```

Use distinct names in braces, like `{book_slug}`. A path with two or more segments may start with a parameter. The first value cannot be `_tram`. A helper escapes each value and returns an empty string if a segment is unusable, including an empty value, `.`, `..`, a slash or a backslash. Check the result before linking.

The last parameter can have one required extension made of ASCII letters or digits. For example, `routes.PostExportPath("2024", "02", "7")` returns `/2024/02/posts/7.md`. The [post export](#download-the-post-source) receives `"7"`. A missing or different extension gives 404. The route reserves the entire final segment in the HTTP matcher. The generator rejects overlapping reads, even ones with different extensions. For example, `/posts/{id}.md` would conflict with the regular post page at `/posts/{id}`.

For an optional HTML suffix instead, set `HTMLAliases: true` and end the path in a parameter. The canonical path, `.html`, `/` and `.html/` serve the same action directly. The generator reserves `.html` for these aliases.

If a compile error points into the generated router, check the action’s name and arguments in your controller. Two strings in the wrong order still compile. Test the exact old URL as well as the helper. See [the chapter tests](internal/check/testdata/rails/reader/main_test.go) and [the archive tests](blog/app/controllers/archives_test.go).

### Validate every create

Keep the rules in a hand-written model file such as [comment.go](blog/app/models/comment.go).

```go
func (c CommentParams) Validate() error {
    if strings.TrimSpace(c.Body) == "" {
        return db.Invalid("A comment cannot be empty.")
    }
    return nil
}
```

Generated `Create` methods call `Validate` before writing, including `post.Comments().Create`. Each text field must also be valid UTF-8 without a NUL character on either database. Supply a method returning nil for a model without rules. A controller can return the error directly. Tram shows the message in `db.Invalid` with HTTP 422. Keep private error details out of that message.

### Write views as HTML

The [post view](blog/app/views/posts/show.html) and [comments page](blog/app/views/comments/index.html) share a [layout](blog/app/views/layouts/page.html). Edit the [discussion form](blog/app/views/comments/discussion.html) once to change both pages. Here’s a shorter post view with the same arguments.

```html
{{ view Show(post models.Post, replies models.Discussion, filename string, signedIn bool, owner bool, uploadToken string) }}
{{ layout layouts.Page(post.Title) }}
<h1>{{ post.Title }}</h1>
<a href="{{ routes.PostCommentsPath(post.ID) }}">Comments</a>
{{ render discussion(post, replies) }}
```

[The helper next to the post view](blog/app/views/posts/discussion.go) is ordinary Go. It supplies a fresh form with no message or draft. The comments page calls the same form with its own arguments.

```go
func discussion(post models.Post, replies models.Discussion) view.HTML {
    return comments.Discussion(post, replies, comments.ReplyForm{})
}
```

With a new Comment scaffold, edit `app/views/comments/list.html` and look in `app/views/posts/comment_list.go` for the values the post supplies. The input lives in `app/views/comments/input.go`. Existing apps can keep their files in `app/views/partials`. [Add another collection](DECISIONS.md#d143-keep-a-child-form-with-its-own-page) without moving the earlier ones. Regeneration leaves your sources alone.

Place each file in `app/views/<package>/<name>.html`. The first line declares the typed function. An optional second line selects the layout, which receives the rendered body as its last argument. Use one-line Go expressions returning `string`, `int` or `int64`, `{{ if condition }}` or `{{ for _, item := range items }}` blocks closed with `{{ end }}`. The compiler resolves the conventional names `models`, `routes`, `layouts`, `partials` and `view`. Pass the result to `ctx.HTML`.

The [posts index](blog/app/views/posts/index.html) uses one condition for sign-in and publishing. Here is the short version without the forms. An `if` can have one `{{ else }}`. Both branches compile. Only the selected one runs.

```html
{{ if data.Email == "" }}
  <p><a href="{{ routes.SessionsPath() }}">Sign in</a> to publish a post.</p>
{{ else }}
  <span>Signed in as {{ data.Email }}</span>
{{ end }}
```

Nest another `if` for a third outcome. A loop has no `else`. Keep a complete URL expression in each branch. A conditional URL prefix followed by a shared value can give the escaper an ambiguous context and stop generation. [D76](DECISIONS.md#d76-give-a-view-one-condition-for-two-outcomes) explains the checks.

Values are escaped in context. Only `{{ render ... }}` accepts rendered HTML. The explicit `view.TrustedHTML` escape hatch is for trusted markup only. Go checks field names, argument types and helper calls against the original HTML lines after generation.

To rename a view, move its lowercase `.html` source and leave the generated sibling in place. Regeneration creates the new sibling and retires the old one. To move a package, move the HTML files only, then update imports and callers. Deleting a source exposes any remaining calls at compile time. During `tram dev`, the last good app keeps serving while you fix them.

#### Show how many comments are on this page

In a new Post and Comment app, add an `else` branch in `app/views/comments/list.html` before the loop. Keep the original message when the list is empty.

```html
{{ if len(items) == 0 }}
  <p>No comments yet.</p>
{{ else }}
  <p>{{ len(items) }} comment{{ if len(items) != 1 }}s{{ end }}</p>
{{ end }}
```

Save in `go tool tram dev` and open the post and its comments page. Submit two comments, reloading both pages after each submission. Look for “1 comment”, then “2 comments”. `len` counts the items you passed in. In the [reference blog](blog/app/views/comments/replies.html) `Showing the latest {{ len(replies.Items) }} comments.` appears only on the first page when more replies precede it.

### Inline comments

The [layout](blog/app/views/layouts/page.html) loads [Turbo](app/assets/README.md) from `/_tram/turbo.js` on the same server. The standalone binary includes that module. The [discussion](blog/app/views/comments/discussion.html) opts into a named Turbo Frame. On success the normal redirect returns a page containing the updated frame. For invalid input the [controller](blog/app/controllers/comments.go) renders the form and message with HTTP 422. With JavaScript off the same form loads a full page.

### Retry a guest reply

From the repository root run

```sh
go -C blog test -count=1 ./app/controllers -run 'TestRetry|TestCloseAndReopenReplies|TestCommentRollsBackWhenNotificationFails'
go run ./internal/check live
```

The [controller test](blog/app/controllers/reply_receipt_test.go) submits the same form twice. Expect one reply and one queued notification. The [browser check](internal/check/live_retry.go) keeps the first form on screen after a successful save, then tries it again. Two readers should see one copy. Type the same words in the fresh form to add a second. Changing the words on a form that already succeeded shows a warning and a copy of the rejected text. Later edits stay separate. If replies are still open, start a new reply in another tab.

The [blog](blog/app/controllers/comments.go) reads a hidden `reply_id` from the submitted fields. Each newly rendered form gets its own ID. Keep forms out of shared caches and broadcasts. An exact retry can still succeed after replies close or a moderator removes the comment. It leaves the discussion as it is. The post must still exist. This [receipt](DECISIONS.md#d150-keep-one-guest-reply-when-the-redirect-is-lost) protects one database transaction. A process can stop before it broadcasts, and a worker can still deliver twice after a crash.

**Upgrade the blog.** Rehearse on a [backup](#verify-a-backup). Stop old writers and let requests finish. Use the new [maintenance page](#keep-a-guest-reply-during-maintenance). The old page cannot return a native draft with the extra field. Run `./blog migrate` with the new binary, then start only the new writers. In development run `go tool tram db:migrate` in the blog to refresh the dump and generated files. A stale dump can leave `ReplyReceiptParams` undefined. Restart watchers after checking the diff.

Earlier forms with just a body still work. They can post twice. A retry can also post twice if it reaches an older writer or a restored database without the receipt. [Check compatibility before switching back](#when-a-build-lacks-an-applied-migration). Keep the table and history, use the earlier server without its migration command and check uncertain submissions against saved replies and queued work before resending.

### Finish a reply on another server

Use [two browsers](#keep-two-people-signed-in) to check two people. To check a handoff between processes run this from the repository root, first on SQLite, then with a [dedicated PostgreSQL test database](#checks).

```sh
go -C blog test -count=1 -v ./testdata/retry
```

The [test](blog/testdata/retry/) builds the blog and starts two copies with separate working directories and one database. A signed-in reader has a draft open when the author closes replies. Expect a 409 with the draft and no saved reply or mail. Reopen replies, save once and ignore the first redirect. Retry through the other server. Expect both requests to redirect to the story, with the same reply and pending notification after each. Changing the words on a used form must give a conflict.

**In your own app**, import `github.com/tramhq/tram/apptest`. Give each trusted test process the same `DATABASE_URL` from `apptest.SharedDatabaseURL(t)`. Keep it out of logs. Run your own migration and keep outbound delivery off. With a reader opened by `db.OpenReader`, compare the committed mail before and after an exact retry.

```go
before := apptest.PendingEmails(t, database)
if len(before) != 1 || before[0].Message != want {
	t.Fatal("expected the reply notification")
}
// Repeat the request on the other copy and check its response.
if after := apptest.PendingEmails(t, database); !slices.Equal(before, after) {
	t.Fatal("retry changed pending mail")
}
```

Use this on a small, isolated database with the jobs schema. A preview message or a previous delivery attempt fails the check. [A retry can still send mail twice](#lose-a-sender-after-the-relay-accepts-mail) if a worker stops after the relay accepts it.

**Rehearse the upgrade.** Try a second trusted binary with the same route. In a clean checkout with the history of [the last blog before receipts](https://github.com/tramhq/tram/commit/66078f0f41913f84fa3109ad52ae29d35a852d7c), this Bash example should **fail**.

```sh
(
  set -eu -o pipefail
  export CGO_ENABLED=0 GOWORK=off
  lab=$(mktemp -d)
  trap 'rm -r -- "$lab"' EXIT
  git archive 66078f0f41913f84fa3109ad52ae29d35a852d7c | tar -xf - -C "$lab"
  go -C "$lab/blog" tool tram generate --check
  go -C blog tool tram generate --check
  go -C "$lab/blog" build -o "$lab/older" .
  go -C blog test -count=1 -v ./testdata/retry -args -second-blog "$lab/older"
)
```

Only the current binary migrates. With the old writer handling either submission, look for two replies and two messages even though both requests redirected correctly. [Drain older writers](#retry-a-guest-reply) before enabling retries. Passing with two identical builds cannot establish that an older one can safely take over.

### Check a new reply field

On a **disposable checkout** with database settings unset, try adding a signature. From the repository root run

```sh
go -C blog tool tram generate --check
go -C blog tool tram generate migration add comments signature:string
go -C blog tool tram db:migrate
go -C blog test -count=1 ./app/controllers -run '^TestRetryComment$'
```

Expect a pass. The column exists. Guests cannot submit it yet. Add `"signature"` next to `"body"` in the comments `Permit` list in [config/routes.go](blog/config/routes.go). Run `go -C blog tool tram generate` and repeat the test. It should name the missing case.

Give the [test](blog/app/controllers/reply_receipt_test.go) two valid signatures by adding `"signature": {"Lark", "Finch"},` to `values`. Run it again. Expect **want HTTP 409, got 303**. Changing one nonempty signature to another must conflict even when the words stay the same.

The test also checks the exact receipt hash. Keep the case for old receipts and work out the expected result for a signed reply separately. Retry a signed reply without changing it and try [switching back](#check-a-form-across-a-deployment). Check the values saved and displayed as well.

### Watch replies arrive

Open a post in one window and its **Comments** link in a second. Start typing in the second window. Submit a reply in the first. The second window shows the reply and keeps the draft, focus and cursor. A different post stays quiet. When the connection drops, the form can still submit through its frame. Each reconnect fetches the latest saved replies. An author can also attach a file in another tab. Open post pages replace the upload area with the public download link. The form and its private token stay out of the stream.

Each open connection gets a fresh list. If it keeps dropping, even right after showing that list, the [stream source](app/assets/streams.js) spaces out the retries. The first wait is about a quarter to half a second. It grows to four to eight seconds. After eight seconds connected, the next wait is short again. [Test the retry sequence](DECISIONS.md#d144-slow-down-after-a-short-lived-connection) with `go run ./internal/check live`. The form still works while updates are paused.

The blog embeds the stream source alongside Turbo. The [discussion](blog/app/views/comments/discussion.html) names the ordinary comments path. The [GET action](blog/app/controllers/comments.go) checks the post before opening a stream. Each update renders the same [public reply list](blog/app/views/comments/replies.html) as the first page. If a file is present, the update also renders its [public link](blog/app/views/partials/attachment.html). The [reply form](#inline-comments) stays outside that list. After the transaction commits, one line signals subscribers.

```go
ctx.Broadcast(routes.PostCommentsPath(post.ID))
```

Use `data-tram-append-only` only on a list that can grow but never shrink. Mark each entry with `data-tram-item`. A late response with fewer entries cannot replace a longer list. Mark a public textarea with `data-tram-draft` to keep edits made while a submission is in flight. Never put credentials or private controls in a shared stream.

The blog broadcasts within one process. Preserve the browser’s Host, including its port, and support WebSocket upgrades through your reverse proxy. The browser origin must match the host over HTTPS, with HTTP allowed for local loopback. Each new subscriber gets the latest page. A second server sharing the same database will see a committed change on the next read. It does not receive the first server’s broadcast. [Follow changes on each reader](#keep-a-discussion-current-on-two-servers) to bring open pages up to date.

The post and its live **Comments** page show the latest 25 replies, oldest first. With 26 replies, follow **Earlier comments** to read the first in a new tab. Keep a draft in the original tab. Another live reply should move the window forward without moving focus or losing the draft. Further history links stay in the new tab. **Latest comments** opens a live page there. A saved link selects replies by ID, so a new reply doesn’t shift the starting position.

Try this on an open post in a disposable blog with no replies. Adjust the URL for the post you created.

```sh
post=http://127.0.0.1:3000/posts/1
for i in $(seq 1 26); do
  curl -fsS --data-urlencode "body=Reply $i" "$post/comments" -o /dev/null || break
done
```

### Share a public refresh

In [the comments controller](blog/app/controllers/comments.go), check the request and load the post as usual. For the live request the controller returns

```go
return app.WatchPublic(ctx, routes.PostCommentsPath(post.ID), publicDiscussion(post.ID))
```

`publicDiscussion` is an integer with a [method](blog/app/controllers/comments.go) that takes a [`live.Context`](live/live.go). Use a distinct named `int64` type for each public view. Start with just the ID. Read the [latest replies](#reuse-public-replies) with `live.FetchVersioned` and the [first attachment](storage/watch.go) with `ctx.Attachment`. The method must honor cancellation and give the same result to everyone. Keep forms and private data out of it.

A new reader gets a fresh snapshot. After a broadcast, established readers on that router with the same topic, type, ID, built-in cache and polling setup share a refresh. Install [cache middleware](cache/store.go) once. A wrapped store is left out of the refresh. Slow readers can skip intermediate changes. Every connection still needs its own write.

For public views with arbitrary database reads, [`app.StreamPublic`](app/public_stream.go) takes a `PublicUpdates(db.Context)` method and shares local refreshes. Keep `ctx.StreamUpdates` for individual readers. Neither follows writes on another server. See [D152](DECISIONS.md#d152-share-a-public-refresh-on-one-router).

### Keep a discussion current on two servers

From the repository root with [Chrome](#checks), run

```sh
go run ./internal/check cache
```

The [check](internal/check/live_copies.go) starts two copies of the deployed blog with one database and [shared files](#read-an-upload-through-a-second-copy). A guest opens an existing discussion on one copy and starts typing. Another guest replies through the other copy. The first page must show both replies, stay quiet during a rolled-back save and show the first upload. Check the downloaded bytes. The same connection, draft, focus and selection must survive. Try both cache modes on SQLite and again with the [PostgreSQL test URL](#checks).

Leave `BLOG_LIVE` unset if one server broadcasts every change. If another writer can change the discussion, set `BLOG_LIVE=database` on each copy serving live pages. That includes a single server alongside an [import tool](#move-an-imported-discussion). This enables [`app.PollPublic`](app/watch.go) on that reader. Writers can stay as they are. The blog can still use an in-memory cache on each copy. No new migration is needed. Restart without the setting to return to local broadcasts.

While guests watch, each router checks the active stories once a second. It reads revisions and file presence separately in batches of up to 128 IDs, one batch at a time with a 200 ms deadline each. Allow for time waiting on the database and for a render slot. Four watched renders can run at a time per router. Each has five seconds once admitted. The interval is no guarantee of delivery time.

If a check fails, look for `public stream check or read failed` and then `public stream checks recovered` in the log. An incomplete check leaves the page where it was. The reader retries a failed input or conflicting revisions on the same connection. Repeated render failures on those inputs can space retries up to 32 seconds apart. With polling off, conflicting or unknown revisions close the stream for a fresh connection. An application or template error can also close the stream.

Keep tracking triggers enabled. The repeatable cache loader must read only public data covered by that group and ID. Only the first immutable upload is tracked. A view with several inputs can read them at different times. Expect it to catch up after writes settle. [D153](DECISIONS.md#d153-follow-the-public-reads-on-each-server) explains the limits.

### Count SQL across reading servers

From the repository root run this [exercise](blog/testdata/pressure/readers_test.go) on SQLite and again with the [PostgreSQL test URL](#checks).

```sh
go -C blog test -count=1 -v ./testdata/pressure -run '^TestLiveReaders$'
```

Keep the same 258 guests in pairs on 129 stories. First give one router every guest. Then give each of two routers one guest per story. Finally keep pairs together and split the stories across the two routers. A separate writer on the same database saves a reply on story 129 while story 1 is busy, then one on every story. Expect both guests to see each story’s replies in order through the last save. Intermediate snapshots can coalesce. After everyone leaves, expect zero SQL calls for 1.25 seconds.

Compare idle SQL and the extra work during the burst. In a trial the two routers watching every story used about twice as many calls as either other layout. The [estimate](DECISIONS.md#d155-count-the-stories-on-each-reader) subtracts a burst with no guests. The test uses real loopback sockets in one process with one database pool. Use [two deployed copies](#keep-a-discussion-current-on-two-servers) to check the browser experience.

### Count a quiet story after five busy reads

Before closing replies, check the title and **Total replies**. This is the total when the [settings page](blog/app/views/reply_settings/index.html) was read. Reload to see later changes. Changing the title alone should update the heading without changing the number. The [guest page](#check-the-work-behind-25-replies) still shows at most 25.

From the repository root, run the [form check](blog/app/controllers/reply_settings_test.go) and the [optional query exercise](blog/app/models/reply_settings_read_test.go) on SQLite and again with the [PostgreSQL test URL](#checks).

```sh
go -C blog test ./app/controllers -run '^TestManageRepliesTotal$' -count=1 -v
go -C blog test ./app/models -run '^TestReplySettingsRead$' -count=1 -v -reply-skew
```

Expect two SQL calls including the session. The author sees 0, 26 and then 27 after a guest replies. The second command loads two stories and 100,026 synthetic replies without optional systems. After five reads of Busy, Quiet must still show 26. The other account gets no settings.

On PostgreSQL, compare the app’s normal read with a [prepared statement](https://go.dev/doc/database/prepared-statements) in the same transaction. Look for the Quiet lines. With [statistics](https://www.postgresql.org/docs/18/monitoring-stats.html) on, compare sequential rows in comments and entries in the paired index. The [sixth call](DECISIONS.md#ask-for-the-quiet-story-sixth) can visit 100,026 rows. The last run starts with Quiet. The test checks the results and statement use. It rejects observed comment work for a denied request. An expensive read for the owner can still pass. Plans vary. The two counters cannot see work through a different index. SQLite checks values and query capture only.

### Check the work behind 25 replies

From the repository root run the same [query check](blog/app/models/reply_page_test.go) on SQLite and again with the [PostgreSQL test URL](#checks).

```sh
go -C blog test ./app/models -run '^TestReplyPageRead$' -count=1 -v -reply-skew
```

It creates 60,027 synthetic replies in an isolated test database. A quiet post returns two. The busiest post returns 26 from SQL to show 25 and offer an earlier page. Look at the plans for work on unrelated rows. A backward scan of the primary key can discard thousands. On SQLite look for a table scan or a row ID search. [D122](DECISIONS.md#d122-keep-a-long-discussion-readable) records the data and limits.

A page can still be large. In the same disposable blog, send a reply larger than the 128 KiB cache entry limit. It should appear on the page even though the public list no longer fits in the cache.

```sh
head -c 131073 /dev/zero | tr '\0' x | curl -fsS --data-urlencode body@- "$post/comments" -o /dev/null
curl -fsS "$post" | wc -c
```

### Upgrade a long discussion

Rehearse on a restored copy. Stop writers and migrate before serving a single page with older links. [Keep existing IDs](#keep-older-links-valid-after-deletes) first. The next version creates an index on `comments(post_id, id)`. On PostgreSQL even waiting for a writer can make a new reply to a different post wait behind the index build. Inspect [migration status](#inspect-migrations-before-applying-them) after a timeout. An earlier version can already be applied. Clear the cause and retry the same binary.

Do not prebuild the index under the migration’s name. Tram refuses a name collision. PostgreSQL [concurrent builds](https://www.postgresql.org/docs/18/sql-createindex.html#SQL-CREATEINDEX-CONCURRENTLY) run outside a migration transaction and can leave an invalid index behind. Rehearse [switching binaries](#when-a-build-lacks-an-applied-migration) separately. The old blog shows all replies even for an earlier link. Keep the upgraded schema. Returning to the new version restores paging.

### Reuse public replies

The blog caches the [latest 25 public replies](blog/app/models/reply.go) for up to ten minutes. It stores only their text, display dates and one boundary for the next page. Earlier pages bypass the cache. The owner’s upload form and token, current session and [file details](blog/app/controllers/posts.go) are computed separately on every request. A reply committed by the app updates open discussions. A database write outside the app changes the next read. [Readers checking the database](#keep-a-discussion-current-on-two-servers) can follow it on an open page.

From `blog/`, run `go tool tram db:migrate` to install the [tracking triggers](blog/db/setup/cache.go). Run `go tool tram dev` for the default in-memory store or `BLOG_CACHE=database go tool tram dev` to reuse replies across restarts. Each app test starts with an empty memory store. Run `go run ./internal/check cache` from the repository root to verify both stores. Its temporary database deliberately makes uncached reads fail.

```go
func (p Post) PublicReplies(ctx db.Context) (Discussion, error) {
    return p.LiveReplies(live.From(ctx))
}

func (p Post) LiveReplies(ctx live.Context) (Discussion, error) {
    page, revision, err := live.FetchVersioned(ctx, setup.Discussion.Key(p.ID, "public-replies-v2"), 10*time.Minute, func(ctx db.Context) (ReplyPage, error) {
        return p.replyPage(ctx, 0)
    })
    return Discussion{ReplyPage: page, Revision: revision}, err
}
```

For a live list that can shrink, mark the [target](blog/app/views/comments/discussion.html) with `data-tram-versioned` and put its decimal `data-tram-revision` on the first child in the [rendered list](blog/app/views/comments/replies.html). A newer revision wins even if it has fewer replies. A response without a verified revision leaves an already verified list in place until the next update. A miss may call the loader twice if a writer changed the data. Concurrent readers may each run the loader. The database store [keeps the first expiry](DECISIONS.md#avoid-rewriting-a-live-cache-entry) when they supply the same key and bytes while that entry is live. For reads that need no ordering, `cache.Fetch` returns just the value and error.

Use a [fresh memory store per router](#switch-editions-with-a-warm-discussion). Cache only data that every reader of that key may see and that survives a JSON round trip. Change the version in the key whenever the fields, display format, visibility or freshness requirement changes. The original expiry still applies to older entries. Expiry prevents reuse. It does not erase the text. Keep private data out.

Use ordinary inserts, updates, deletes or `INSERT … ON CONFLICT … DO UPDATE` for maintenance. Avoid [SQLite’s `REPLACE`](https://sqlite.org/lang_conflict.html) on tracked tables. Its implicit deletion can leave stale entries. Leave tracking triggers enabled. On PostgreSQL, [check the table](#check-the-table-before-caching-replies) and run `TRUNCATE` at read committed with full row visibility. See [D67](DECISIONS.md#d67-share-public-replies-across-readers) for tradeoffs and checks.

### Check the table before caching replies

[Track changes](blog/db/setup/cache.go) only on tables the app can migrate. In PostgreSQL, use one ordinary logged table without inheritance children. Keep `_tram_cache_revisions` logged too. A group on a leaf can serve a query on that leaf alone. Avoid using that key for queries across partitions.

From the repository root with the [PostgreSQL test URL](#checks), run

```sh
go test ./cache -count=1 -v -run '^TestGroupPostgres(Parents|Persistence)$'
```

Expect both tests to pass. They check that setup refuses a partitioned parent, a table with children or unlogged storage for the tracked rows or revisions. Both skip on SQLite. If migration stops, first check which app steps committed. The failed cache installation rolls back its own changes. It leaves previous installations in place.

**Already using an affected table?** Stop readers and writers before changing the layout. Keep a [verified backup](#verify-a-backup). Crash recovery may already have emptied an unlogged table. Verify and restore missing source rows before relying on a cache. A query across a parent and its children should read the source directly until you have a reliable way to track it. Bypass the versioned fetch and any live updates that rely on its revision as well. Omitting a group from setup leaves its earlier marker in place.

Once the layout is supported, rerun migration and check the rows. If a write or layout change could have escaped tracking, clear cached entries in `_tram_cache_entries` with traffic still stopped. Never reset the revisions or migration history to clear entries. Restart all copies with fresh memory stores and reload open pages. Check a known changed discussion on each reader. [Why this matters](DECISIONS.md#d175-check-what-a-cache-group-can-track).

### Alternate between two discussions

From the repository root, run

```sh
go -C blog test -count=1 -v ./app/controllers -run '^TestAlternatingDiscussions$'
go test -count=1 -v ./cache -run '^Test(MemoryCapacity|DatabaseFillReplacement)$'
```

On a [guest visit](blog/app/controllers/comments_test.go) the first read of each discussion makes four SQL calls. On the next visit expect two, one for the post and one to check the revision. The blog’s default memory cache can hold [256 distinct entries](cache/fetch_test.go) before it starts to evict the ones used least recently. New revisions use new entries. Repeatedly walking through 257 stories in order can [miss every time](DECISIONS.md#d177-keep-two-discussions-in-memory).

Each server warms its own memory cache. With `BLOG_CACHE=database`, two stories can compete for [one of the 256 slots](cache/store_test.go) and evict each other even when the rest are empty. Both stores compare the whole key before reusing an entry.

### Switch editions with a warm discussion

Start a [new pool](#keep-the-same-startup-options-on-reconnect) and a [fresh memory store](cache/store.go) for the new router. Check the title, replies and first live message against the destination before moving traffic. Keep the same checks for the return trip. Starting a fresh store leaves pages already open in browsers unchanged.

From the repository root, run on SQLite and again with [PostgreSQL](#checks).

```sh
go -C blog test -count=1 ./internal/router -run '^TestDiscussionAcrossEditions$'
go test -count=1 ./cache -run '^TestMemorySeparatesPools$'
```

The [blog test](blog/internal/router/edition_test.go) deliberately shares one memory store. Both editions have the same story number and reply revision. Each page and stream should show only its edition’s reply, including when the test edits both replies and visits in the opposite order. [Separate pools](DECISIONS.md#d203-keep-stories-and-replies-in-the-same-edition) get separate entries even when reading the same database.

### Import replies while two readers are watching

Run this at the repository root with `TRAM_TEST_POSTGRES_URL` unset for SQLite. Set it to a [dedicated PostgreSQL test database](#checks) and repeat.

```sh
go -C blog test -count=1 -v ./testdata/pressure -run '^TestReplyImport$'
```

The [exercise](blog/testdata/pressure/import_test.go) starts two discussions. One reader uses memory and one uses the database cache. They call the blog model in turn on one database pool after each commit or rollback. After a direct insert of ten replies both should see eleven. Roll back another fifteen, then commit fifteen different replies. Expect revisions 1, 11, 11 and 26. The other story should stay at 1. Each reader checks both pages after the last commit.

**Check which replies are visible.** The last 25 have dates in 2001. They have the newest IDs, so the original live reply moved to the earlier page. Decide whether to keep history separate before loading real data. The exercise uses synthetic data and direct SQL. It skips the app’s validations, receipts, mail and broadcasts.

Compare the four lines for 10,000 replies. Each uses a fresh database or schema. `app_only` omits tracking. `tracked` adds the blog’s revision triggers. `ten_statements` splits the same insert inside one transaction. `ten_commits` commits each part separately. The check verifies all 10,000 bodies in order after measuring the writes. A shorter run with more commits can leave a [partial import](DECISIONS.md#d176-import-a-discussion-in-batches).

### Move an imported discussion

An editor discovers that replies imported onto **Busy** belong on **Quiet**. One guest on Busy wrote exactly the same thing as an imported reply. Keep the rows returned by the original import. A range of IDs, the words and even the two totals can all point to the wrong conversation.

Run this from the repository root on SQLite and again on [dedicated PostgreSQL](#checks).

```sh
go -C blog tool tram generate --check
go -C blog test -count=1 -v ./testdata/pressure -run '^TestMoveImportedReplies$'
```

The [exercise](blog/testdata/pressure/move_test.go) moves 26 replies, then tries 10,000 on fresh data. Someone edits the last of the 10,000 after approval. Expect the first 9,500 checked updates and the correction receipt to roll back too. Approve the edit and retry. One guest stays on Busy. Quiet has one original reply and all 10,000 imported replies. Check [My posts](#check-a-busy-discussion-on-my-posts), both public pages and the exact rows. The guest retries a lost redirect, then uses a fresh form to say the same thing. Only the fresh submission adds a second reply and notification.

**Make it fail.** In a disposable copy insert `plan.Imported = slices.Clone(before[:size])` just before `saved, err := json.Marshal(plan)`. Run the check again. Expect `Busy has the wrong replies` on the small case. The total on each story still looks right.

**For a real correction** the team must authorize both stories, preserve the approved rows in order and have a stable way to recognize an earlier success. The test reloads its own JSON and records a digest in a test table. Keep the format fixed for that retry. It cannot tell whether a row changed and changed back. Have [every writer lock the stories](#reply-during-a-rails-import) in the same order. [Measure the wait](DECISIONS.md#d232-move-only-the-imported-replies) before scheduling the correction. A separate tool cannot send the web process’s local broadcast. For an open discussion to catch up, [enable polling](#keep-a-discussion-current-on-two-servers) even on one server.

### Reply during a Rails import

Set `TRAM_TEST_POSTGRES_URL` to a [dedicated PostgreSQL test database](#checks). From the repository root run

```sh
TRAM_TEST_POSTGRES_URL="${TRAM_TEST_POSTGRES_URL:?set a dedicated PostgreSQL test URL}" \
  go -C blog test -count=1 -v ./testdata/pressure -run '^TestReplyOrder$'
```

A guest replies while a second writer imports 26 comments. The importer pauses after its first insert. The [check](blog/testdata/pressure/reply_order_test.go) waits for PostgreSQL to confirm the guest is waiting on the importer, then lets the import finish. The guest commits last. Both cases reach discussion revision 27.

| Importer’s first operation | Guest has a comment ID while waiting | Importer can lock the post to update its timestamp | Where to find Guest |
| --- | --- | --- | --- |
| Insert a comment | Yes | No | Last on the earlier page |
| Lock the post | No | Yes | Last on the current page |

This uses SQL for the import, a pool limited to two connections, the blog’s default PostgreSQL sequence and the real discussion triggers. It tries the lock a [Rails touch](DECISIONS.md#d186-lock-the-post-before-a-rails-import) would need without making both connections wait. It skips Rails callbacks, receipts, HTTP and mail. The command requires a nonempty URL and passes it to Go. Without that guard, Go skips both cases on SQLite and can still report success.

## Deploy one file

From the repo root, run `go -C blog tool tram generate --check` [before testing](#check-a-change-before-testing-it). After a clean check and passing tests, run `CGO_ENABLED=0 go -C blog build -o blog .`. Copy just `blog/blog` to the deployment directory. [Check the migration target](#choose-a-migration-target) and run `./blog migrate` then `./blog author:add` for each new deployment author. Start `./blog` there with the same database settings. Supply credentials at the prompts. A non-interactive invocation reads an email address and password on successive lines from stdin. Keep credentials out of shell arguments and logs. Development and deployed accounts are separate even at the same email address. Use HTTPS outside local loopback. Deployment migration does not write a source dump.

**Upgrading an older blog.** Stop the old binary before enabling author-only publishing. If a rollback needs the old pages, block all writes to the older version before routing any requests back. Its forms still offer guest publishing and it can still run scheduled work. The [upgrade trial](DECISIONS.md#d59-let-an-author-sign-in-and-publish) checked reads through a proxy with writes blocked. It did not downgrade the schema.

**Upgrading a discussion.** [Migrate before enabling older links](#upgrade-a-long-discussion). Use a Linux shell for these builds, including on WSL2.

### Check the deployed blog’s migration records

After `./blog migrate` succeeds, use the same blog executable, directory and database settings to check the recorded app versions before taking traffic.

```sh
./blog migrate --check
```

Expect `App migration records match this build.` followed by the limits of the check. A pending version, an extra app version or a history the command cannot read stops it with a nonzero exit. For example, with [reply receipts](blog/db/migrate/2026121401_reply_receipts.go) still pending, a post can open normally and a guest’s reply can fail. The check names `2026121401_reply_receipts` before a guest needs that table.

* If you expected the pending step, verify the target, build and backup. Follow the [migration procedure](#choose-a-migration-target) and check again. For an unexpected gap, [compare the history with your backup](#inspect-migrations-before-applying-them) before retrying.
* If the build [lacks a recorded migration](#when-a-build-lacks-an-applied-migration), stop the upgrade. Rehearse rollback separately with reads and writes on a restored copy. The previous server can still start.
* A match checks records alone. It can follow a [failed framework installer](DECISIONS.md#d187-check-app-migrations-in-the-deployed-blog). Resolve any failed migration and exercise the upgraded app before serving.

The [deployed check](blog/main.go) requires no Go installation, applies no migrations and skips the installers. SQLite can create WAL side files. Run in a separate process and keep the target stable during inspection. In a source checkout, [`go tool tram db:status`](#inspect-migrations-before-applying-them) lists pending steps as a normal result.

### Stop a Linux service

Route new traffic away first. If a gateway already [assigned requests to the old server](internal/check/testdata/rails/README.md#when-a-request-is-already-on-its-way), let those requests reach it before sending SIGTERM. Wait for the server process to exit. The server closes its listener and [connections still waiting for their first headers](DECISIONS.md#d106-stop-with-an-unused-connection-open). It gives active HTTP requests up to five seconds to finish. Allow time for the rest of shutdown before forcing a stop. Check the exit status. Stop all writers before [taking a backup](#verify-a-backup). A long upload can outlast the deadline. If the response is interrupted, check what was saved before retrying.

**Existing apps.** Updating the Tram dependency leaves your `main.go` unchanged. Check whether the server already handles SIGTERM. If your app still uses the original generated startup, keep the existing Ctrl+C handler in `main`. Import `"syscall"` alongside `"os/signal"`. Add these lines in `run` immediately before the call to `app.Serve` or `jobs.Serve`, after command handling.

```go
ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM)
defer stop()
```

Run `gofmt -w main.go`, test and rebuild. See the [blog](blog/main.go) and the [shutdown check](internal/check/shutdown.go). Installing auth again would collide with existing session routes. The generated [Dockerfile](blog/Dockerfile) continues to use SIGINT.

### Package the app with Docker

For an app created with `tram new`, run `go tool tram generate dockerfile` from the app root. This adds one editable file. Existing `Dockerfile` and `dockerfile` paths are left alone, even if they contain a previous version of the recipe. The [blog already has its copy](blog/Dockerfile). Start in `blog/` to try it.

The following commands use a Linux shell, a local Linux Docker engine and the same CPU architecture for Go and Docker. Run them in order. Each build uses a fresh [Docker context](https://docs.docker.com/build/concepts/context/) containing just the new executable. This works with both the blog’s local module replacement and a pinned app. The first build can download the pinned image that supplies trusted TLS certificates.

```sh
go tool tram generate --check &&
ctx=$(mktemp -d) &&
CGO_ENABLED=0 GOOS=linux go build -trimpath -o "$ctx/tram-server" . &&
docker build -f Dockerfile -t myapp "$ctx" &&
rm "$ctx/tram-server" && rmdir "$ctx"
```

After a successful build, use the same [named volume](https://docs.docker.com/engine/storage/volumes/) for every command. Pick an unused name for a new installation.

```sh
docker run --rm -v myapp-data:/data myapp migrate
docker run --rm -d --name myapp -p 127.0.0.1:3000:3000 -v myapp-data:/data myapp
```

Visit [the blog’s posts](http://127.0.0.1:3000/posts). Stop with `docker stop myapp`. To replace the container, rebuild, migrate and run again with `myapp-data`. Verify a known post and download by URL. A fresh volume starts a fresh SQLite database. The image runs as UID and GID 65532. Keep `/data` writable by that user. The default database is `/data/tram.sqlite3` and blog uploads live under `/data/var/storage`. A deployment backed by PostgreSQL still needs persistent files. Supply the same database settings at migration and startup.

The example [publishes the port to the host](https://docs.docker.com/engine/network/port-publishing/). Use this plain HTTP example for browsing. Through a Docker gateway even a local request can appear remote. A WebSocket upgrade can then return 403. For sign-in and live replies, use HTTPS with the browser’s original Host and WebSocket upgrades, or direct loopback for local testing. With a native Linux [host network](https://docs.docker.com/engine/network/drivers/host/), replace the port mapping with `--network host -e ADDR=127.0.0.1:3000` to bind only on the host’s loopback interface. The blog accepts `docker run --rm -it -v myapp-data:/data myapp author:add` to add a deployment author through the terminal. Keep authentication details out of the image.

To move an existing SQLite deployment, stop all writers, back up the database consistently and copy its matching object directory. Restore both into fresh storage with the ownership above before migrating. Keep the old backup until readback succeeds. See [the container check](internal/check/container.go) for the controls that detect lost storage.

### Keep uploads across restarts

The blog stores objects in `var/storage` relative to its working directory. For deployment, set `BLOG_STORAGE_ROOT` to a durable, private directory outside the web root. Give the app control of the directory and its parents. Keep temporary space available for multipart parsing. Run `migrate` before serving an upgraded blog.

The database holds the original name, object key, size and digest. **Back up and restore the directory and database together** with writes stopped. [Check every recorded file](#match-each-attachment-to-its-post) against the original. A new binary pointed at the same database and an empty directory will have links to missing files. [Setup](blog/db/setup/setup.go) installs `storage.Schema("posts")` with a foreign key to `posts`. Tram refuses to delete an attached post. The blog has no file removal action. Keep foreign key checks enabled in maintenance tools too. Otherwise [SQLite can reuse a deleted ID](https://www.sqlite.org/autoinc.html) and a new post could inherit the file.

The object is saved first. A failed database commit or an interrupted request can leave a file without a row. With all writers stopped, compare the private directory with `_tram_attachments_posts.object_key` and investigate unmatched entries against your backups. An empty attachment returns 404. If a linked file is missing or its contents differ, the download fails before any file bytes are sent.

### Read an upload through a second copy

**Share the database and the uploaded files.** Point both copies at the same durable directory with `BLOG_STORAGE_ROOT` or the same [private bucket](#use-a-private-s3-bucket). The same directory name on separate local disks leaves each copy with different files. A page can show the right link while the download returns 500.

Run `go run ./internal/check attachments` from the repository root with Chrome. To include PostgreSQL, set `TRAM_TEST_POSTGRES_URL` to a [dedicated test database](#checks). Two copies of the same executable start in separate working directories on one host. The second opens the post before upload, then checks the link and downloads the original bytes while the uploader is running and again after it stops. Both stop before the restore check. A fresh process serves the file after restart.

Check a deployment the same way. Start a fresh guest visit through the second copy. Follow the link and compare the file with the original. [Check an open page](#keep-a-discussion-current-on-two-servers) as well.

### Use a private S3 bucket

For a local rehearsal, run `python3 internal/check/testdata/s3/check.py` from the repository root with [these prerequisites](internal/check/testdata/s3/). It starts a disposable RustFS server with temporary credentials, exercises the same browser upload and verifies private access, one object per database and the original bytes. It never uses your storage settings.

The blog also supports an existing private bucket with [conditional writes](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html). Its [only provider choice](blog/storage.go) happens when the app starts. Leave `BLOG_STORAGE_ROOT` unset. Supply all five settings in the deployment environment.

| Setting | Value |
| --- | --- |
| `BLOG_S3_ENDPOINT` | HTTPS origin for the service, without a bucket or path. HTTP is accepted only for a loopback IP. |
| `BLOG_S3_REGION` | Bucket region |
| `BLOG_S3_BUCKET` | Private bucket name |
| `BLOG_S3_ACCESS_KEY`, `BLOG_S3_SECRET_KEY` | Credentials for creating, reading and deleting the blog's objects |
| `BLOG_S3_SESSION_TOKEN` | Optional token for temporary credentials |

Keep credentials out of source and logs. Mixed settings and incomplete S3 configuration stop startup. The client uses the credentials supplied at startup. Replace temporary credentials before expiry. The app does not create the bucket or check its policy. An endpoint must honor conditional creation. Keep anonymous reads disabled. The public download goes through the blog.

**Switching stores does not copy files.** Pause uploads. Take a coordinated backup, copy every referenced object under its original key, verify sizes and SHA-256 digests against the database, then try the new store and check old links. Keep the old store until you verify the switch. After accepting new writes, reconcile them before switching back. A local trial cannot validate a provider’s permissions or retention policy.

### Deliver queued mail

The reference binary keeps mail in its database until you configure delivery. The [example addresses](blog/app/mailers/comments.go) use `.test`. Use a local test receiver while trying the example. Set `TRAM_SMTP_ADDR` to a host and numeric port. For authentication provide both `TRAM_SMTP_USERNAME` and `TRAM_SMTP_PASSWORD` through the deployment environment. The client requires STARTTLS with a verified certificate except for anonymous delivery to a loopback IP. The deployed app has no preview endpoint.

Before sending, a worker reads the message and reserves it for 60 seconds. If the read fails and the transaction rolls back, another worker can try on its next poll. A worker that stops after committing the reservation can leave the message waiting for the lease to expire. The worker retries delivery failures with increasing delays up to about 17 minutes. If the receiver accepts the message and the worker cannot record success, it may send the same message again. See [what the worker commits](DECISIONS.md#retry-mail-after-an-interrupted-read).

Pending messages include the recipient and full text. Protect the database accordingly. Apps opting in use `jobs.Schema` in the [CLI migration](blog/cmd/migrate/main.go) and the [deployment binary](blog/main.go) and serve their router with `jobs.Serve`. Migration versions starting with `tram:` belong to the framework.

### Change the mail service

If your service accepts a key to recognize a retry, the blog can send through its Go client. Keep the [comment](blog/app/mailers/comments.go), the digest and their transactions as they are. The usual SMTP setup needs no changes.

1. In [db/setup/setup.go](blog/db/setup/setup.go) insert `jobs.DeliveryKeys` just after `jobs.Schema` in `Systems`. Run the updated binary’s `migrate` command before serving. This adds a nullable text column. Allow for the table lock. It leaves waiting messages in place. The app’s `migrate --check` covers app versions. The server checks the extra column and its migration record at startup.
2. In [main.go](blog/main.go) pass your sender to [jobs.ServeWithDelivery](jobs/serve.go) and unset the SMTP settings.

```go
schedules := blogjobs.Schedules()
return jobs.ServeWithDelivery(ctx, os.Getenv("ADDR"), database, withIcons(handler), send, schedules...)
```

Write `send(ctx context.Context, key string, m mail.Message) error` using [Tram’s message](mail/). Send the key and the same payload on every attempt. Return nil only when the service confirms acceptance. Honor cancellation. The worker releases its database connection and gives the call up to 30 seconds. Shutdown waits for the call to return. After 60 seconds another worker can try again. Errors and panics leave the message pending, even for a permanent rejection. Record enough to investigate failures without logging message contents, credentials or raw service errors. Development keeps its usual preview behavior.

**Switching or going back to SMTP.** All deployed copies share one queue. An old SMTP worker can take a message intended for your new sender. Stop new work, including scheduled producers, and let transactions finish. Drain or reconcile outstanding deliveries through their original service and account. Stop all old senders and check the queue again before switching. Going back, restore `jobs.Serve` and your SMTP settings. You can remove the adapter, its dependency and the extra installer. Leave the column and migration record in the database.

**Restoring a backup.** Each new message gets a key in the transaction that saves it. A message from an older writer gets one when a worker using the new sender first claims it. A backup from before that claim can lose the link to an earlier attempt. Reconcile uncertain deliveries before replay, including any outside the service’s retry window. A key alone cannot promise exactly one email.

From the repository root, check [requests, jobs, upgrades and retries](jobs/delivery_test.go) on SQLite, then with `TRAM_TEST_POSTGRES_URL` set to a disposable PostgreSQL database.

```sh
go test -count=1 -run '^TestDeliveryKeys' ./jobs
```

Compare [a lost SMTP acknowledgement](#lose-a-sender-after-the-relay-accepts-mail) and [a local service that remembers the key](DECISIONS.md#d213-keep-a-delivery-key-with-queued-mail).

## Check the whole blog

From the repo root, set `TRAM_TEST_POSTGRES_URL` to a dedicated test database and make Chrome available. Run `go run ./internal/check phase2`. Set `CHROME_BIN` to the executable if needed. This [section 11 check](internal/check/phase2.go) requires both databases. For a focused check with SQLite alone, leave the setting unset and run `go run ./internal/check attachments`.

An author publishes, recovers their account and attaches a file to the earlier post. A guest replies while delivery is off. After a restart the queued reply reaches a local mail receiver, scheduled summaries arrive without visits and an anonymous reader downloads the original bytes. A final start in development mode checks the local preview. The check compares the binary’s SHA-256 before each start. Ordinary app tests exercise the job, mail and storage fakes without a service. The [optional S3 check](internal/check/testdata/s3/) uses its own disposable server.

### Verify live updates and container replacement

Run `go run ./internal/check phase3` at the repository root with Chrome, the dedicated PostgreSQL test database and a local Linux Docker engine. First run **[the Phase 2 check](#check-the-whole-blog)** if you also need to verify account recovery and delivery. The [Phase 3 check](internal/check/phase3.go) uses separate disposable copies to exercise the default memory cache, the database cache, authorization, fresh content and a generated container. It fails without the PostgreSQL setting.

For just the image, run `go run ./internal/check container`. The Docker check uses an isolated PostgreSQL container for its own tests and publishes no ports. It requires a local Unix socket and the local builder. The pinned Go and PostgreSQL images may need downloading. On each database the test publishes a post and a file larger than the in-memory upload threshold. It compares the executable, scripts and file bytes, replaces the container using the same volume, then repeats with an empty volume to prove what depends on storage. The check removes its temporary image, containers and volumes. Docker caches can remain.

## Checks

Run from the repository root.

```sh
go run ./internal/check test d3 cgo devloop viewloop watchloop
```

Run `go run ./internal/check browser authors recovery attachments live cache consumer` with Chrome or Chromium available. Set `CHROME_BIN` to its executable if needed. Use the full browser for `authors` and `consumer`. Chrome Headless Shell missed a case where Back restored an entire page with another reader’s unsent reply. The browser is only for checking Tram itself. With the checkout’s CLI on PATH, `go run ./internal/check` also runs this browser check and the section 10 benchmark. Checks continue after a failure and report failures at the end.

| Name | What it checks |
| --- | --- |
| `test` | Checks the submitted blog with `generate --check`, then runs both modules, including [controller tests](blog/app/controllers/), [reading order](#count-calls-in-a-model-transaction), migration rollback and upgrades, generation from deleted outputs, view compiler diagnostics and package boundaries. Rehearses both restores and runs `queued` below. |
| `d3` | Confirms a stale field breaks compilation, then introduces a syntax error. Detects a stale view without touching it. Checks failed migration, deleted outputs, byte-for-byte regeneration, recovery from a broken view, a no-op migration, a working build and a failing app test through the CLI. [Both migration commands](internal/check/refusal.go) must leave an untracked app table, its row and the generated files untouched. |
| `cgo` | Builds with cgo disabled, checks the executable metadata and exercises migration, forms and both discussion views from the standalone binary. On Linux it [stops the server during a reply](internal/check/shutdown.go) and checks the saved reply after restart. |
| `devloop` | Times five controller saves through the changed HTTP response. Every Linux sample must be under one second. For a slow controller or view edit, [read the build breakdown](DECISIONS.md#account-for-time-after-linking). |
| `viewloop` | Edits the index HTML and times the full generation command, rebuild, restart and HTTP check. See [timing history](DEV_LOOP.md). |
| `watchloop` | Starts `tram dev`, times five controller and five view saves through HTTP, and verifies a broken edit, the last good page and recovery. Includes editor saves by rename. Then renames, deletes and restores the view itself. |
| `watchtrace` | Run separately to [break down a live build](DECISIONS.md#trace-a-running-build) on each save. Recording Go’s action graph adds work. Regular checks and app builds leave it off. |
| `growth` | [Time a growing app](#time-the-same-edit-as-an-app-grows) with 1 to 128 resources on SQLite. Run separately from other builds. |
| `related` | [Edit a post with three child collections](#edit-a-post-with-three-child-collections) at 4 to 128 resources on SQLite. Run separately from other builds. |
| `modelgrowth` | [Change a model](#change-a-date-and-a-validation-rule) at the same sizes. Expect missed deadlines in the larger apps. |
| `editions` | [Share a rule with an import preview](#share-a-rule-with-an-import-preview) in the 128-resource app. Run separately from other builds. |
| `deskform` | [Change a form on one desk](#explain-a-rejected-story-on-one-desk) at 192 resources. Run separately from other builds. |
| `browser` | Launches a fresh browser against the standalone deployment. Rejects a blank reply, submits a valid one and checks the same page and frame survive on both discussion pages. A fresh GET must show the new reply exactly once. [Keep a draft](#keep-a-guest-reply-during-maintenance) through two rejected submissions and confirm one save and one notification after restart. |
| `authors` | [Resume a private draft](internal/check/drafts.go) after a restart, try two tabs and switch authors in Chrome. [Publish a reviewed revision once](internal/check/publications.go) and [check its digest](internal/check/scheduled.go). [Check publishing](internal/check/authors.go), ownership, tokens, replies, validation and sign-out. [Search across pages and go Back](internal/check/post_history.go) after switching authors. [Keep a saved list open](#keep-a-saved-list-open) through a change and sign-out on a second copy. Check that submitted searches follow the URL and unsent text stays cleared. |
| `recovery` | [Request a code in Chrome](internal/check/recovery.go), read it from a local mail receiver and change the password. Confirm delivery of the second email and rejection of both the old password and the old session. |
| `restoreguest` | [Retry a reply on a disposable copy](#retry-an-accepted-reply-after-a-restore). Check a missing index and a lost receipt. |
| `restoreaccount` | [Save a second story after a restore](#save-a-second-story-after-a-restore) and resume a private draft. |
| `attachments` | [Upload as the owner](internal/check/attachments.go) in Chrome. Test access and duplicate submissions. [Download on a second copy](#read-an-upload-through-a-second-copy) before and after the uploader stops. [Check a restored copy](internal/check/attachment_restore.go) with missing, damaged, moved and unlinked uploads. Restart, open the public link and verify the name, headers and exact bytes. |
| `live` | [Three browser sessions](internal/check/live.go) check one copy per reply, unrelated traffic, drafting, reconnects after maintenance, a delayed form response, a live public download and a development reload. |
| `cache` | Compare [memory and SQL](internal/check/cache.go) with warm and cold reads. Verify live snapshots, rollback, privacy, fresh uploads, restart and [delivery across two copies](#keep-a-discussion-current-on-two-servers). |
| `container` | [Build and replace](internal/check/container.go) the app on `scratch` with both databases. Run explicitly or as part of `phase3`. |
| `phase3` | [Check both caches and the generated container](#verify-live-updates-and-container-replacement). Run explicitly or in the reference CI job. |
| `phase2` | [Check the whole blog](#check-the-whole-blog) with both engines. Run explicitly or in the reference CI job. |
| `notifications` | [The delivery check](internal/check/notifications.go) saves a reply, stops the binary, starts a local mail receiver and checks delivery from the restarted binary. Tests the development preview on the same database. |
| `queued` | [Read a story and the list while four replies wait](#read-a-story-while-replies-wait). Check both connection limits and retry every form after commit. |
| `jobwait` | [Find out why a reply is waiting](#find-out-why-a-reply-is-waiting). Check the job’s two updates while another transaction stays open. |
| `overlap` | [Save a new reply on the replacement](#start-a-fourth-copy-while-replies-wait) while eight wait. Requires a dedicated PostgreSQL test database. |
| `backfill` | [Serve guests during an interrupted backfill](#keep-serving-guests-during-a-backfill). Compare no work, batches of 50 and a pause after each commit. |
| `burst` | [Time one reply behind a burst](#time-one-reply-behind-a-burst). Run separately to compare guest requests, delivery and drain times. |
| `copies` | [Compare one to eight mail senders](#compare-mail-senders-on-postgresql) and the cost to the app and database. Requires a dedicated PostgreSQL test database. |
| `takeover` | [Lose a sender after the relay accepts mail](#lose-a-sender-after-the-relay-accepts-mail). Check what the guest saves and how often the relay accepts it. |
| `pressure` | [Keep replying while mail is stuck](#keep-replying-while-mail-is-stuck). Run separately to wait for a real reservation to expire. |
| `scheduled` | [The digest check](internal/check/scheduled.go) publishes two posts and a reply, restarts the same binary and receives the pending notification and two spaced summaries without HTTP requests. It also drains a retry and restores the daily schedule. |
| `consumer` | [Outside the checkout](internal/check/consumer.go), installs the CLI at a pseudo-version, scaffolds a journal, saves a post and reply, upgrades to a CLI with a new dependency, scaffolds Note and adds a reading time to existing posts. Verifies the original data after restart, exact module versions and absence of a local replacement. [Add sign-in](internal/check/consumer_auth.go), [switch readers in Chrome](internal/check/consumer_history.go), check all three public forms after Back, then reset a password through local mail. The original posts stay public. |
| `benchmark` | [Section 10](internal/check/benchmark.go) installs a temporary CLI from this checkout and checks which `tram` the command will run. Timing starts in an empty directory [after installation](DECISIONS.md#d228-test-the-starter-from-this-checkout). Scaffolds two resources, migrates, tests isolation with named fixtures, deploys one executable, submits a reply in Chrome, [holds a confirmation in flight](#wait-for-an-invoice-to-appear) after timing the first save and exercises the live edit loop. |

Tests ignore `DATABASE_URL`. Set `TRAM_TEST_POSTGRES_URL` to a **dedicated PostgreSQL test database** whose user can create schemas. The runner starts with SQLite and repeats the selected `test`, `d3`, `cgo`, `browser`, `authors`, `recovery`, `attachments`, `live`, `cache`, `notifications`, `queued`, `pressure`, `takeover`, `burst`, `backfill`, `scheduled` and `consumer` checks on PostgreSQL when configured. The `copies` check runs on PostgreSQL alone. Each PostgreSQL session creates and drops a separate schema. Timing and section 10 use SQLite. Root `go test ./...` alone skips the blog.

`go run ./internal/check consumer` uses a temporary file proxy and an isolated module cache. Public dependencies may need downloading. Both test versions use this framework revision. Only the second CLI imports an extra package. The test checks the app acquires the new dependency before using that CLI. Before a public release, [section 4](VISION.md#4-the-reference-app-the-golden-path-executable) still requires a separate app to exercise real versions.

[Reference CI](.github/workflows/reference.yml) runs three jobs in parallel. The blog job checks both databases and Linux timings. [Race detector and Phase 3](DECISIONS.md#check-live-replies-after-the-race-detector) runs the race detector with cgo, then checks live replies, cache privacy and container replacement with cgo off. The third checks formatting, vet and vulnerabilities. A missed Linux timing still fails the job. In the blog job, once both modules and the standalone binary pass, [independent checks continue](https://docs.github.com/en/actions/reference/workflows-and-actions/expressions#status-check-functions) after a failure unless the run is canceled. [Section 10](.github/workflows/gaps.yml) starts from an empty directory.

Open a pull request to `main` for all four Linux jobs. A new revision can cancel earlier checks on the same PR. A push to a feature branch alone runs none. A push to `main` runs the four Linux jobs. See [which checks to expect](AGENTS.md#which-checks-to-expect) for manual runs.

### Time the same edit as an app grows

From the repository root, run `go run ./internal/check growth` separately from other builds. The [exercise](internal/check/growth.go) uses this checkout, temporary SQLite apps and the normal development server. It needs neither a browser nor a PostgreSQL service.

Each app starts with Post, then adds unrelated scaffolds to reach 1, 8, 32, 64 or 128 resources. The check waits for changed headings over HTTP, including recovery after a broken edit. After the timed saves, the same page must show both final headings together. The check fails if a Linux save takes one second or longer. A slow edit stays in the result while the check tries the larger apps.

The second change adds an integer reading time. After adding the migration, only the schema dump and the generated Post model should change. The check compares the complete schema and reads back a value above the 32-bit range. It times a focused controller test after migration and again with unchanged sources. Those times describe a different cost from a warm HTTP edit. See [the measurements](DEV_LOOP.md#growing-one-generated-app) and [the decision](DECISIONS.md#d115-reuse-unchanged-work-on-a-live-save).

The temporary app’s last migration uses `add_reading_minutes`, which sorts after all its numbered scaffolds. For a real app, add a new migration in `db/migrate` with a version that sorts after the table it changes. In a scaffolded app, use a later 14-digit UTC timestamp and match the version to the filename without `.go`. Reuse the [call to AddInteger](blog/db/migrate/2026121105_add_reading_minutes.go) with your own version. Copying that example’s old version worked on an existing database and failed on fresh SQLite and PostgreSQL databases. The posts table did not exist yet. Verify the fresh path with `go test -count=1 -run '^TestCreatePost$' ./app/controllers`.

### Edit a post with three child collections

```sh
go run ./internal/check related
```

Run this separately from other builds. The [check](internal/check/related.go) starts with Post, Comment, Review and Bookmark. It repeats that group to reach 4, 32, 64 and 128 resources in fresh SQLite apps. It uses the same controller and index saves as [growth](#time-the-same-edit-as-an-app-grows), including a repair. Each app also takes a comment, a rating with feedback and a bookmark through HTTP.

Change “Add comment” five times in `app/views/comments/list.html`. The timer starts before writing the file and ends when the parent page serves the new label. The child page must catch up too. Look for two changed files, the source and its generated view. For a sixth button label, leave an empty test in the comments package. [Time just the test repair](DEV_LOOP.md#fixing-one-test-in-a-large-app) until the parent shows that label, then check both pages again. Compare the time to test a bookmark on another post before and after the edits and again without changes. The four-resource app has only one parent.

Expect a nonzero exit if **any** Linux save takes a second or longer, even when all 228 creation tests pass. The [first run](DEV_LOOP.md#editing-related-resources) missed 20 of 60 saves. After [reusing the router](DEV_LOOP.md#saving-with-controller-aliases) and [keeping each form with its page](DEV_LOOP.md#editing-the-form-in-its-own-package), all 60 passed. [Including the test repair](DEV_LOOP.md#fixing-one-test-in-a-large-app), all 64 passed. Focused test times are separate. This exercise measures development on one machine. It says nothing about how many readers the deployed app can serve.

### Change a date and a validation rule

```sh
go run ./internal/check modelgrowth
```

Run this optional Linux check separately from other builds. It grows the [same four SQLite apps](#edit-a-post-with-three-child-collections). Expect a failure today. [Both edits took over a second](DEV_LOOP.md#timing-two-model-edits) at 64 and 128 resources. The command continues through all sizes and fails on any slow save.

At each size [the check](internal/check/modelgrowth.go) starts the app and saves “Go” with the body “First walk”. It makes two changes in the temporary app’s `app/models/post.go`.

1. In `Post.Published` it changes the format to `"Published at 2006-01-02 15:04:05 UTC"`. The timer runs from the write until `GET /posts` shows the saved timestamp to the second. The detail page must match.
2. In `PostParams.Validate` it adds a rule before the body check.

```go
if len([]rune(strings.TrimSpace(p.Title))) < 3 {
	return db.Invalid("Use at least three characters for the title.")
}
```

The check posts “Go” and an empty body directly to `/posts` over HTTP. Both versions reject it with 422, so that request is safe to repeat. The timer runs from the write until the form shows the new title error. With a filled body the old server would save another post. The check sends that request only once after the new message appears. It expects the same title error, then saves “Run” and verifies that the table holds just the two accepted posts.

### Make the same edits in a separate package

Run this optional SQLite check by itself on Linux.

```sh
go run ./internal/check deskmodel
```

Repeat [both model edits](#change-a-date-and-a-validation-rule) at the same four sizes. Change only the first scaffold’s name from `Post` to `publishing.Post`. The three child scaffolds should follow it. Expect only the editable file `app/models/publishing/post.go` to change while timing. Check the response, saved values and all 228 creation tests. [See timings and an example that still misses](DEV_LOOP.md#adding-a-calendar-to-the-journal) when the news desk reads a calendar event.

### Explain a rejected story on one desk

The publishing desk wants its form to say “Story not published. Body is required.” The regional desk should still say “Body is required.” Leave the [validation rule](DECISIONS.md#d40-validate-create-parameters-in-the-model-package) alone. Run this SQLite exercise by itself on Linux. Allow several minutes for the disposable app.

```sh
go run ./internal/check deskform
```

[Move PostsController](internal/check/deskform.go) to the publishing package before adding its three children. Grow the app to 48 such families, leaving the other 47 in the original package. Just before `PostsController.Create` add

```go
func (c *PostsController) publishError(invalid app.Invalid) string {
	return "Story not published. " + invalid.Error()
}
```

In `Create`, pass `c.publishError(invalid)` to `c.index` in place of `invalid.Error()`. The check times that one save until a POST to `/posts` returns the new message with 422. Both versions reject an empty body, so the check can repeat the request safely. Expect the new message in under a second, the original one on `/post01s` and both the earlier and new stories on each desk.

All 192 creation tests must pass. Their separate time includes building and running the tests. Compare [the two registrations](DEV_LOOP.md#changing-one-form-in-a-large-journal). If the generated router is out of date, run `go tool tram generate` with the app’s pinned tool and then `go tool tram generate --check`. Switching the pin back and regenerating restores the older calls and their build cost.

### Share a rule with an import preview

Both editions of a journal allow “Go” as a headline. So does a separate program that previews an import. Now require at least three Unicode code points after trimming whitespace. From the repository root, run this SQLite exercise by itself.

```sh
go run ./internal/check editions
```

The [check](internal/check/editions.go) creates the same 128 resources as [the model exercise](#change-a-date-and-a-validation-rule). Follow the rule from [one desk](internal/check/testdata/editions/blog/app/models/post.go) and [the other](internal/check/testdata/editions/blog/app/models/post01.go) to the [web adapter](internal/check/testdata/editions/blog/app/models/internal/editorial/story.go). Only the website needs to turn a problem into a validation error. The [preview](internal/check/testdata/editions/importer/main.go) imports [the same rule](internal/check/testdata/editions/blog/app/models/press/validation.go) and the Go standard library.

Compare [the original check](internal/check/testdata/editions/blog/app/models/press/title.go) and [the edit](internal/check/testdata/editions/edited/title.go). Expect the new title error in under a second on the first desk. Both forms must reject “Go”, save “Run” and preserve the earlier stories. The rebuilt preview must also reject “ 雨🌲 ”. Only two Unicode code points remain after trimming. A previously built preview can still accept the old title. Rebuild both consumers before relying on the new rule.

To try a failure, change only the preview on a disposable copy. Let it keep accepting every nonempty title. Both desks can pass while the [preview check fails](DECISIONS.md#d195-share-one-title-rule-with-an-importer). Compare [the cost of editing the model directly](DEV_LOOP.md#editing-a-shared-title-rule).

### Keep serving guests during a backfill

Run `go run ./internal/check backfill` from the repository root. Allow about two minutes per database after building. [Add a disposable PostgreSQL database](#checks) to compare it with SQLite. The receiver uses loopback. Nothing goes to a real inbox.

Schedule one read every 40 ms across different stories and five replies a second on one story. The [exercise](blog/testdata/pressure/backfill_test.go) repeats 30 seconds of this traffic on three fresh copies of 32,000 posts. Try serving the site alone, then fill missing reading times in [groups of 50](blog/testdata/pressure/estimates_test.go), then wait 20 ms after each commit.

In both maintenance runs the first 100 changes must survive an interrupted batch. A separate edit overrides a late estimate before the work resumes. Look for 28,609 remaining updates, 900 successful requests, 150 saved replies, 150 deliveries and no pending mail. The check rereads every post and repeats the job to find any missed work.

Compare `whole` with `resume overlap` for each kind of request. A fast job can still stall everyone who visits during it. The clock starts at the planned arrival, including any wait for a client slot. `MISS` flags a 95th percentile above 250 ms for reads or 500 ms for replies. These are [trial targets](DECISIONS.md#d146-leave-room-for-readers-between-batches). Missing a reply, losing an editor’s change or seeing no traffic during the resume fails the check.

### Keep replying while mail is stuck

Run `go run ./internal/check pressure` from the repository root. It takes a little over a minute per database. SQLite runs first. Set `TRAM_TEST_POSTGRES_URL` to include a dedicated PostgreSQL test database where the test user can create schemas. The [exercise](blog/testdata/pressure/pressure_test.go) uses disposable data, real HTTP requests and a loopback mail receiver. It never needs a mailbox.

Two authors each have a post. While one notification is waiting for the receiver’s answer, six more replies go to the busy post and one to the other post. The server and mail worker share one database connection. The quiet guest’s visit must overlap at least one of the others. The test checks what a guest sees on both pages and which messages are waiting. Then it kills the test process before the receiver accepts the first message.

After restart, the seven ready notifications should arrive while that first message is still reserved. The test waits for the original minute to expire and checks the retry. The queue must empty and all 13 replies from the full run must still be on the right posts. [A crash after acceptance](#lose-a-sender-after-the-relay-accepts-mail) can cause duplicate mail. See [the workload and limits](DECISIONS.md#d117-keep-replies-and-ready-mail-moving).

### Lose a sender after the relay accepts mail

Run `go run ./internal/check takeover` from the repository root. Allow just over a minute per database. Use [a dedicated PostgreSQL database](#checks) to repeat the SQLite trial. Two copies of the [blog test server](blog/testdata/pressure/service_test.go) share the database. Each runs the router, one mail sender and a single database connection. Only a local relay receives mail.

Open Busy’s reply form on one copy, save on the other and follow the redirect back. Retry the original form on the first copy. The [check](blog/testdata/pressure/takeover_test.go) stops the sender just after the relay accepts Busy’s notification. The survivor handles another retry and must deliver a new reply’s notification for Quiet within five seconds of submitting it. It must reclaim the interrupted message within five seconds of the original 60-second reservation expiring.

Look for `verified Busy/Quiet replies=1/1 DATA=2/1 accepted=2/1 pending=0`. Each story has one saved reply. The relay accepted Busy’s notification twice and Quiet’s once. The repeated email comes from [retrying delivery after a crash](DECISIONS.md#when-the-sender-stops-after-acceptance). Reusing the [original form](#retry-a-guest-reply) prevented another reply and another queued message. This measures acceptance by the relay. Delivery to a mailbox is outside the check.

### Time a quiet editor’s mail

Two workers can pick different ready notifications while a [PostgreSQL claim](DECISIONS.md#d132-keep-a-second-mail-worker-busy) is still open. A long line of earlier mail can still make another editor wait. Try these checks from the repository root, first on SQLite, then with `TRAM_TEST_POSTGRES_URL` set to [a dedicated PostgreSQL test database](#checks).

```sh
go test -count=1 -v ./jobs -run '^TestMailClaimSkipsLockedMessage$'
go test -count=1 -v ./jobs -run '^TestMailBacklog$' -mail-backlog
```

The first uses PostgreSQL row locks. Look for `PASS` on PostgreSQL and `SKIP` on SQLite. The second holds one worker in a fake sender and reports when a second editor’s message reaches the other sender. It checks for missing, misdirected or repeated mail, then checks that the queue emptied. It sends no external mail and sets no time limit on delivery.

### Time one reply behind a burst

From the repository root, run `go run ./internal/check burst`. It takes about 16 seconds per database after the build. For PostgreSQL set `TRAM_TEST_POSTGRES_URL` to a [dedicated test database](#checks). No mailbox is needed.

One guest posts on a quiet story behind 80 notifications from a busy one. Both go to the same editor. The [trial](blog/testdata/pressure/burst_test.go) uses one mail worker and one database connection. A local receiver waits 25 ms before accepting each Busy message once delivery resumes.

Look for `verified 102 messages and 306 guest requests` on each engine. `PASS` checks the replies, guest pages, delivery and empty queue. Read any `MISS` lines separately. The [experimental targets](DECISIONS.md#d139-measure-a-reply-and-its-mail-separately) are 500 ms per guest request, 1.5 seconds until the receiver reads Quiet’s message and six seconds to empty the queue. Both delivery times start at release. Expect Quiet to miss with 80 earlier delays in series. Try [an interrupted delivery](#keep-replying-while-mail-is-stuck) separately.

### Compare mail senders on PostgreSQL

Set `TRAM_TEST_POSTGRES_URL` to a [dedicated test database](#checks) with table statistics enabled. From the repository root run

```sh
go run ./internal/check copies
```

Allow about a minute and a half. The [five trials](blog/testdata/pressure/copies_test.go) share a single build. Each starts with a fresh schema and a local mail relay. Each copy runs the blog router, one mail sender, one database connection and its own memory cache. With two copies a guest opens the form on A, submits it on B and returns to A. With four or eight the three requests visit three different copies.

Look for `verified 102 messages and 306 guest requests` five times. Compare the [burst targets](#time-one-reply-behind-a-burst) separately from `PASS`. The relay holds one Busy notification per sender before release. All 81 burst notifications still need acceptance. Compare the rate after release with the rate including the time to build up the queue.

With four and eight copies, the relay admits two Busy messages at a time. Each occupies a slot for the 25 ms delay and acknowledgement. The last trial removes that limit. Check [where more copies stopped helping](DECISIONS.md#when-another-sender-helps) and [what happens if a sender stops](#lose-a-sender-after-the-relay-accepts-mail).

### Check a rollback with a private draft

From a clean clone with [the initial commit](https://github.com/tramhq/tram/commit/bd089bed84c58f7926116f703c0e403312ff4b28) and a [dedicated PostgreSQL test database](#checks), run this in Bash. It builds two trusted versions locally and prints the directory where it leaves both binaries.

```sh
(
  set -eu -o pipefail
  lab=$(mktemp -d)
  printf 'Working in %s\n' "$lab"
  git archive bd089bed84c58f7926116f703c0e403312ff4b28 | tar -xf - -C "$lab"
  go -C "$lab/blog" tool tram generate --check
  go -C blog tool tram generate --check
  CGO_ENABLED=0 go -C "$lab/blog" build -o "$lab/older" .
  CGO_ENABLED=0 go -C blog build -o "$lab/current" .
  go test -count=1 -v -run '^TestDraftHandoff$' ./internal/check -args \
    -previous-blog="$lab/older" -draft-blog="$lab/current"
)
```

[The check](internal/check/draft_handoff_test.go) upgrades the blog, saves a private draft and switches back to the earlier server with the same data. The old server rejects the open draft form and can still publish a different post. Returning to the new server recovers the draft, both posts, a reply and the original attachment. It also checks the editor’s mail. For a second rollback the author closes replies first. Only public reads go to the older version. Once the new server is back, a late submission must show a conflict and the unsent text must stay off the public page. This tests these two versions on SQLite and PostgreSQL, one running at a time. The test chooses which requests to make. Check your own routing separately.

### Check a rollback with saved posts and queued replies

Start in a clean clone with [the last revision before saved posts](https://github.com/tramhq/tram/commit/06dae55138e2b3be5b33bd708c0b0802952d64ae) and a [dedicated PostgreSQL test database](#checks). This Bash example uses two trusted local builds, temporary data and a local mail receiver.

```sh
(
  set -eu -o pipefail
  : "${TRAM_TEST_POSTGRES_URL:?set a dedicated PostgreSQL test URL}"
  export CGO_ENABLED=0 GOWORK=off
  lab=$(mktemp -d)
  trap 'rm -r -- "$lab"' EXIT
  git archive 06dae55138e2b3be5b33bd708c0b0802952d64ae | tar -xf - -C "$lab"
  go -C "$lab/blog" tool tram generate --check
  go -C blog tool tram generate --check
  go -C "$lab/blog" build -o "$lab/older" .
  go -C blog build -o "$lab/current" .
  go test -count=1 -v -run '^TestSavedPostHandoff$' ./internal/check -args \
    -before-saves-blog="$lab/older" -saves-blog="$lab/current"
)
```

Look for both SQLite and PostgreSQL to pass. [The check](internal/check/saved_post_handoff_test.go) keeps the same two signed-in readers across restarts. One publishes a post. The other saves it privately after the upgrade. With mail delivery off, the blog accepts one reply before the upgrade, one after the save and one while the older binary is back in service.

Switch back **only the server**. Leave the new table in place. The old app has no saved list. Keep its migration tools away from the upgraded database. When the newer app returns, only the reader who saved the post should see it in their list. The mail receiver should see one message for each reply. On the next restart, submit a fourth reply and expect just that message.

This covers switching one server at a time after requests finish. An interruption after the receiver accepts mail and before the worker records success can still cause a second delivery. See [the rollback decision](DECISIONS.md#d113-keep-saves-and-pending-replies-across-a-rollback).

## Round 2

| Generator input | Regenerable output |
| --- | --- |
| [Schema](blog/db/schema.json) including its foreign key | [Post and queries](blog/app/models/post_gen.go), [Comment and association](blog/app/models/comment_gen.go) |
| [Routes](blog/config/routes.go) and resource conventions | [Path helpers and patterns](blog/routes/paths_gen.go) |
| Routes, permitted fields, schema and module path | [Router and parameter binding](blog/internal/router/router_gen.go) |
| App module path, schema and boot conventions | [App test adapter and typed fixture sets](blog/apptest/app_gen.go) |
| HTML, typed view signatures and module path | One sibling `*_gen.go` per [view, layout or partial](blog/app/views/) |

[Back to top](#tram-reference)
