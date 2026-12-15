# Tram Decisions

> Earlier Tram revisions, module versions, PR numbers and CI runs refer to private development. Use the checkout to try Tram. The earlier IDs are historical only. See [current checks](REFERENCE.md#checks) to test it locally.

`VISION.md` says why, and how to decide. This log says what was decided, and which part of the vision each decision follows from. Read the vision first.

When picking up existing work, read [the roadmap](NEXT.md) first. It shows what a person can try on main and what remains local. Look up the decisions for the area you are changing and check for later updates using `grep -n '^## D' DECISIONS.md`.

| Question | Read first |
| --- | --- |
| Build or wrap a library? | [Cost over the life of the app](#d154-choose-what-tram-must-maintain) · [River](#d53-commit-a-comment-and-its-notification-together) · [Object storage](#d64-change-the-object-store-at-startup) |
| Can I change the views? | [Required feel](#d30-views-are-written-as-html-escaped-by-default) · [compiler choice](#d36-compiled-html-views) · [counts and templ](#d168-show-the-size-of-a-list) · [conditions](#d76-give-a-view-one-condition-for-two-outcomes) · [parent and child views](#d143-keep-a-child-form-with-its-own-page) · [waiting for a save](#d159-wait-for-a-saved-order-to-appear) |
| What does the app own? | [Regeneration](#d34-regeneration-inputs-and-ownership) · [stale builds](#d42-migrate-regenerate-and-test-from-the-app-root) · [scaffolds](#d45-seed-editable-resources-before-migration) · [adding payments](#d197-add-payments-after-paging-invoices) · [nested indexes](#d138-index-the-orders-belonging-to-one-customer) · [saved addresses](#d135-keep-a-saved-address-with-one-record) · [Go filenames](#d120-keep-scaffold-files-in-the-go-build) |
| Which action handles a request? | [A missing record](#d227-give-a-reader-a-way-back) · [One controller package](#d201-test-one-controller-package) · [New child](#d205-scaffold-a-child-beside-its-parent-controller) · [Which tool runs?](#d196-run-the-apps-command-by-name) · [CLI help](#d102-find-the-right-command-in-a-broken-app) · [app root](#d163-run-app-commands-from-the-module-root) · [Go workspace](#d188-check-the-app-in-the-go-workspace) · [generated registrations](#d116-register-each-resource-in-its-own-function) · [controller aliases](#d142-keep-the-router-when-only-a-controller-body-changes) · [error logs](#d103-diagnose-an-action-without-logging-its-inputs) · [cancellation](#d164-distinguish-a-canceled-request-from-a-controller-failure) · [pending routes](#d97-read-the-routes-of-a-broken-app) · [path helpers](#d2-path-helpers-and-router-wiring-are-separate-packages) · [public URLs](#d109-choose-a-public-path-without-renaming-the-model) · [bookmarks](#d69-give-an-existing-bookmark-a-typed-route) |
| Where does data access live? | [Generated inserts](#d209-read-the-new-record-before-committing) · [Two references](#d207-link-two-records-without-choosing-a-parent) · [One value per setting](#d222-keep-postgresql-options-unambiguous) · [One configuration per pool](#d202-keep-one-connection-configuration-per-pool) · [The first page after a reply](#d200-see-the-reply-on-the-first-page) · [A reply waiting on a job](#d194-find-out-why-a-reply-is-waiting) · [Keeping MySQL](#d147-keep-mysql-in-production) · [two retries](#d198-read-one-receipt-during-two-mysql-retries) · [invoice IDs](#d161-keep-the-original-invoice-number) · [automatic numbering](#have-mysql-number-the-next-invoice) · [Model field order](#d131-keep-field-meanings-across-branches) · [Queries](#d31-the-query-surface) · [page one account](#d160-read-one-page-of-invoices) · [validation](#d40-validate-create-parameters-in-the-model-package) · [transactions](#d54-pass-the-transaction-to-the-same-model-methods) · [SQLite writes and snapshots](#d145-start-a-sqlite-write-before-the-first-read) · [row locks](#d133-keep-guest-replies-out-of-the-post-history) · [amounts](#d80-scaffold-an-invoice-with-an-amount-in-cents) |
| How do I change a table or recover a migration? | [MySQL disconnect](#d225-recover-a-mysql-migration-after-a-disconnect) · [A waiting migration](#d223-restore-a-story-while-a-migration-waits) · [Test inherited tables](#d221-test-a-new-feature-on-inherited-tables) · [Take over inherited tables](#d220-run-one-migration-on-inherited-tables) · [Setup cost](#d212-prepare-a-fresh-database-for-each-test) · [Checks in tests](#d206-test-the-migration-that-will-run-on-deployment) · [Start with old rows](#d204-start-an-upgrade-test-before-one-migration) · [Deployment check](#d187-check-app-migrations-in-the-deployed-blog) · [Merged migrations](#d130-keep-a-fresh-install-in-step-with-an-upgrade) · [Add a column](#d119-add-a-column-after-the-migrations-the-app-registered) · [Keep IDs](#d121-keep-older-links-valid-on-an-existing-table) · [Upgrade a parent](#d136-upgrade-a-parent-with-replies-and-files) · [Status](#d111-inspect-migration-status-in-a-broken-app) · [History checks](#d126-use-the-checked-migration-history) · [SQLite path](#d110-open-the-selected-sqlite-file) · [older build](#d107-stop-an-older-build-before-it-migrates) · [rollback with queued replies](#d113-keep-saves-and-pending-replies-across-a-rollback) · [existing data](#protect-the-existing-database-on-first-migration) · [first app migration](#d215-check-the-first-app-migration-after-installing-jobs) · [rejected fields](#d92-retry-a-rejected-migration) · [model names](#d93-reserve-generated-package-names-before-recording-a-new-table) |
| How do I keep a list private? | [Refresh a search](#d233-check-a-saved-search-while-typing) · [A busy discussion](#d231-choose-a-discussion-on-my-posts) · [Reading order](#d229-count-the-calls-in-a-model-transaction) · [Saved posts](#d104-keep-a-private-reading-list) · [stable older links](#d105-keep-older-links-stable-after-a-list-is-cleared) · [work per page](#d158-count-the-work-behind-one-readers-page) · [long discussions](#d122-keep-a-long-discussion-readable) · [open discussions](#d112-filter-saved-posts-before-paging) |
| How does an author edit safely? | [Public title](#d81-correct-a-published-title-without-losing-a-newer-edit) · [competing edits](#d184-check-the-revision-when-the-title-changes) · [private draft](#d90-resume-a-private-draft) · [publication](#d91-publish-the-reviewed-revision-once) · [replies](#d98-close-replies-without-losing-a-draft) · [retries](#d150-keep-one-guest-reply-when-the-redirect-is-lost) · [a new reply field](#d199-retry-each-field-the-form-accepts) |
| How do I move a read and switch back? | [Old addresses](#d69-give-an-existing-bookmark-a-typed-route) · [rollback](#d71-check-the-old-address-through-the-switch-back) · [changed access](#change-who-may-follow-a-rails-bookmark) · [reader](#d77-open-an-existing-database-for-one-read) · [test schema](#d78-test-a-reader-against-the-old-schema) · [Rails dates](#d99-read-rails-timestamps-in-the-monthly-archive) · [reader starter](#d101-start-a-reader-without-a-migration-program) · [after the switch](#d118-follow-the-next-chapter-after-the-handoff) |
| Can Rails resume writing after Tram? | [A reason for the correction](#d216-keep-a-reason-for-a-title-correction) · [Pending notices](#d214-keep-a-notice-when-the-writer-changes) · [One title](#d100-hand-one-title-correction-back-to-rails) · [change history](#d108-keep-the-title-and-its-history-together) · [interrupted edit](#d140-keep-the-revision-that-supplied-the-old-title) · [reply during an import](#d186-lock-the-post-before-a-rails-import) |
| What survives an upgrade? | [The registered worker](#d230-test-the-worker-the-app-registers) · [Button values](#d226-test-what-the-button-sends) · [A changed question](#d219-keep-the-number-of-seats-in-an-open-reservation) · [A mail delivery](#d213-keep-a-delivery-key-with-queued-mail) · [An open form](#d193-keep-an-open-form-from-deciding-for-the-user) · [A queued label](#d192-keep-the-promise-made-to-a-queued-job) · [Accepted replies](#d113-keep-saves-and-pending-replies-across-a-rollback) |
| What should an installed app prove? | [The starter under test](#d228-test-the-starter-from-this-checkout) · [Independent app](#d57-exercise-tram-from-a-separate-app) · [install](#start-without-a-checkout) · [first visit](#d128-open-the-first-page-when-the-address-appears) · [Linux shutdown](#d95-finish-a-reply-when-a-linux-service-stops) · [unused connections](#d106-stop-with-an-unused-connection-open) · [restore](#d94-check-recorded-attachments-against-a-stopped-backup) · [guide](#d70-leave-the-next-maintainer-a-starting-point-in-the-app) · [author access](#d62-generate-account-access-without-choosing-the-apps-policy) · [browser privacy](#d79-let-an-editor-supply-a-reading-time) |
| How do I check the promises? | [Move an import](#d232-move-only-the-imported-replies) · [Two servers](#d208-finish-a-reply-on-another-server) · [Add a calendar](#d224-add-a-calendar-without-moving-the-news) · [Change a model](#d172-change-one-model-in-a-large-app) · [Share a title rule](#d195-share-one-title-rule-with-an-importer) · [Retry a reply](#d156-retry-a-form-accepted-before-the-backup) · [Check a restored account](#d162-save-a-second-story-after-a-restore) · [Check a whole page](#d141-read-a-whole-page-in-a-controller-test) · [Count SQL calls](#d149-count-sql-calls-for-the-whole-request) · [Check live delivery](#d151-count-the-work-until-a-guest-sees-the-change) · [Share a refresh](#d152-share-a-public-refresh-on-one-router) · [Follow another server](#d153-follow-the-public-reads-on-each-server) · [Test a job](#d123-test-a-job-while-a-page-is-broken) · [Read one edition](#d185-read-one-edition-of-the-journal) · [Test the export](#d134-test-the-monthly-export-in-isolation) · [Test two people](#d114-keep-two-people-signed-in-to-one-test-app) · [Blocked mail](#d117-keep-replies-and-ready-mail-moving) · [Two workers](#d132-keep-a-second-mail-worker-busy) · [Mail delay](#d139-measure-a-reply-and-its-mail-separately) · [Backfill](#d146-leave-room-for-readers-between-batches) · [Waiting replies](#d167-keep-two-pages-readable-while-replies-wait) · [A fourth copy](#d189-leave-room-for-the-replacement) · [Maintenance](#d129-keep-an-unsent-reply-during-maintenance) · [Retire a schedule](#d124-retire-a-schedule-after-the-last-accepted-run) · [Jobs across versions](#d125-leave-another-versions-jobs-in-place) · [start another copy](#d166-start-another-copy-during-a-job) · [add a report](#d191-add-a-weekly-report-during-the-digest) · [Busy schedules](#d127-keep-unrelated-schedules-moving) · [A ready job](#d190-take-a-ready-job-past-a-busy-schedule) · [Jobs without a clock](#d148-accept-a-job-without-a-recurring-schedule) · [one record](#d165-queue-work-for-one-record) · [Growing app](#d115-reuse-unchanged-work-on-a-live-save) · [Overlapping saves](#keep-overlapping-saves-out-of-a-running-app) · [Idle cost](#d169-leave-a-large-app-open) · [development speed](DEV_LOOP.md) · [new app](#d48-exercise-the-rest-of-phase-1-in-the-benchmark) · [author journey](#d65-check-a-whole-day-at-the-blog) · [container](#d68-put-a-single-binary-in-a-container) |

**Rules for this log**

* One entry per decision, newest at the bottom. Never rewrite an old entry. Add a new one that supersedes it, and link both ways.
* Every entry names the part of the vision it follows from. If nothing in the vision justifies it, write `Vision gap` so Drew sees it.
* Status is one of:
  * `Confirmed`: proved in the reference app or by a check in the repo.
  * `Proposed`: reasoned, not yet proved.
  * `Open`: question raised, not yet decided.
  * `Superseded by D#`.

The first entries were found by reading the vision's golden-path snippets as if they had to compile, and walking the CLI workflow step by step. They are here as decisions and also as examples of the method in `VISION.md` section 9.

The **Round 1 status** lines link to the new evidence. The original proposal status lines below them are retained as history.

---

## D1. Generated model code lives in the user's package

* **Round 1 status:** Confirmed in [D15](#d15-model-output-and-associations).
* **Status:** Proposed. A toy compile (Go 1.24) confirms both the problem and the fix. Confirm for real while hand-writing the reference app.
* **Question:** Where do generated model types and queries live, so that `account.Invoices().Last(ctx)` returns a type that the user's own methods are on?
* **In Rails:** the model class is reopened at runtime. ActiveRecord adds column accessors and association methods to the user's own class.
* **In Go:** methods must be declared in the type's own package, and packages cannot import in a cycle. If generated code in `internal/gen` returns `models.Invoice`, and `models.Invoice` embeds a `gen` type, the compiler stops with `import cycle not allowed`.
* **Options:**
  * (a) Generate `*_gen.go` files into `app/models/`. The generated file declares the struct, relations, and queries. The user's file adds methods.
  * (b) Keep `internal/gen` and make everything generic over the user's type.
  * (c) Generated types only; user logic goes in wrapper types or free functions.
* **Decision:** (a).
* **Why:** (c) breaks invariant 2, because user methods disappear whenever the framework hands the model back. (b) works, but it puts type parameters into signatures that users read (tie-breaker 1) and into every compile (tie-breaker 5). (a) is an existing Go habit: a generated file beside hand-written files in one package, as `stringer` does (tie-breaker 4).
* **Consequences:** generated files carry the standard `// Code generated ... DO NOT EDIT.` header, and regeneration only ever writes `*_gen.go`. The struct's fields come from the schema, so users add methods, not fields. If users need fields that are not columns, that is a new decision.
* **Follows from:** Vision section 2, question 2; invariant 2; tie-breakers 1, 4, 5.

## D2. Path helpers and router wiring are separate packages

* **Round 1 status:** Superseded by [D16](#d16-router-entry-points). Tests also need the wiring.
* **Status:** Proposed. Toy compile confirms the cycle and the fix.
* **Question:** Controllers call path helpers (`routes.InvoicePath(id)`). The generated router must refer to controllers to dispatch requests. Where does each live?
* **In Rails:** route helpers are mixed into controllers and views at runtime, and the router finds a controller from a string.
* **In Go:** if helpers and wiring share one package, controllers import it and it imports controllers. That is a cycle.
* **Decision:** two generated packages. `routes` holds path helpers only and imports nothing from the app. A second package holds the wiring, imports the controllers, and is imported only by `main`.
* **General rule from this:** a generated package is either a *leaf* (app code imports it; it imports no app code) or a *root* (it imports app code; only `main` imports it). Never both. Check this for every new generated artifact.
* **Follows from:** Vision section 2, question 2; invariant 1.

## D3. Migrations build on their own; codegen reads a schema file

* **Round 2 update:** [D34](#d34-regeneration-inputs-and-ownership) confirms generation with an unparseable controller.
* **Round 1 status:** Confirmed for migration and the schema handoff in [D17](#d17-migration-and-schema-handoff). The generator half is still untested.
* **Status:** Proposed.
* **Question:** `db:migrate` runs migrations, which are Go code, and then regenerates the models. What must compile for it to run?
* **In Rails:** nothing compiles. Migrate boots the app, runs, and dumps `schema.rb`.
* **In Go:** after `generate scaffold`, controllers refer to model code that will not exist until migrate runs. After a dropped column, app code refers to a field that is gone. In both cases the app does not build at exactly the moment migrate is needed.
* **Decision:**
  1. The migrations package imports only the framework's `db` package, never app code, so the CLI can build and run it alone.
  2. Migrate writes a schema dump file into the repo. Code generation reads that file, not the live database.
  3. After regeneration, anything still broken is a compile error in the user's own code.
* **Why point 2:** generation is then repeatable from the repo alone (CI, a fresh clone, an agent with no database), and schema changes show up in a diff, the way `schema.rb` does.
* **Check to add:** a test that breaks the reference app's build on purpose, then runs migrate and generate successfully.
* **Follows from:** Vision section 2, questions 3 and 4; invariant 3.

## D4. Test isolation is a guarantee, not a transaction

* **Round 1 status:** Confirmed in [D18](#d18-test-isolation) for migrated empty databases.
* **Status:** Proposed for the guarantee. Open for the mechanism on each database.
* **Question:** What does `apptest.New(t)` promise?
* **In Rails:** each test runs inside a transaction that is rolled back, and parallel workers each get their own database.
* **Constraints:** SQLite allows one writer at a time, so many tests each holding a write transaction on one shared database cannot run in parallel. PostgreSQL sequences are not rolled back, so record IDs differ from run to run.
* **Decision:** the promise is the behaviour. Each test sees its own database state, starting from fixtures. Tests run in parallel. Nothing leaks between them. The mechanism may differ per database and is chosen while building `apptest`. Tests never hard-code record IDs.
* **Follows from:** invariant 6 and its boundary; Vision section 9, step 4.

## D5. Pure-Go SQLite driver, no cgo in the default build

* **Round 1 status:** Confirmed in [D19](#d19-single-binary).
* **Status:** Proposed.
* **Question:** Which SQLite driver?
* **Constraint:** the best-known driver (`mattn/go-sqlite3`) needs cgo. cgo means a C toolchain on the build machine, harder static linking for a `scratch` image, harder cross-compiling, and slower builds. Pure-Go drivers exist (for example `modernc.org/sqlite`).
* **Decision:** a pure-Go driver, wrapped so app code never sees it. No cgo anywhere in the default build.
* **Check to add:** CI builds with `CGO_ENABLED=0`.
* **Follows from:** invariants 4, 7, 8; Vision section 6.

## D6. Build or wrap, for each Phase 1 row

* **Round 1 status:** Confirmed for the portions used by the blog. See [D10](#d10-d6-cli-and-server) through [D14](#d14-d6-tests-and-fixtures).
* **Status:** Open.
* **Question:** For each Phase 1 row of the parity map, which option from Vision section 6 applies: standard library, wrapped library, or our own?
* **Notes:** classify each row before starting it and log the result as its own entry. Templates need the most care. Wrapping an existing compiled-template tool buys type safety for little work, but check whether its types would show up in app code (invariant 7) and what it does to the dev loop (invariant 8). The model and query generator is the seam itself, so expect to own it.
* **Follows from:** Vision section 6.

## D7. Is the sub-second dev loop reachable?

* **Round 1 status:** Measured in [D23](#d23-controller-edit-to-http). Confirmed on Linux, open on Windows.
* **Status:** Open.
* **Question:** Can edit, save, refresh stay under one second with compiled templates and generated code?
* **Notes:** measure on the hand-written reference app as soon as it serves a page: time from saving a controller file to the new response. Go's link step takes a share of that budget no matter how small the change is. If the number is over, report it with a breakdown (codegen, compile, link, restart) before designing around it.
* **Follows from:** invariants 8 and 9.

## D8. Name and module path

* **Status:** Superseded by [D28](#d28-organization-module-path) for the module path. The framework and CLI names remain confirmed.
* **Original decision:** the framework is **Tram** and the CLI command is `tram`. The module originally used the lowercase path of the maintainer's personal repository.
* **Why lowercase:** the module path is written into every import in the framework and in every generated app, so it must be settled before any code exists. Go escapes capital letters in module paths inside its module cache and proxy, which works but confuses people. GitHub treats the two spellings as the same repo.
* **Check to add:** the acceptance benchmark runs `tram new blog` and builds the result, which fails if the path in `go.mod` and the imports disagree.
* **Follows from:** Vision section 9 (settle structural decisions before work fans out).

## D9. Where does the reference app live?

* **Status:** Confirmed. Both modules pass `go test ./...` independently.
* **Decision:** `blog/` is a separate module, `example.com/blog`, requiring the lowercase framework module (originally [D8](#d8-name-and-module-path), now [D28](#d28-organization-module-path)) with a local `replace`. Work from that directory with ordinary Go commands.
* **Why:** a package of the framework itself could import its internals. This exercises the same public boundary as a new app, with no workspace or published release required. Root `go test ./...` stops at the module boundary, so the checks must enter both modules.
* **Follows from:** sections 2, 4 and 9, invariant 7.

## D10. D6, CLI and server

* **Status:** Confirmed by the `d3` and `cgo` checks.
* **Decision:** standard library and Go commands. Keep a small standalone migration main and the app main. Use the standard HTTP server. Defer the CLI and file watcher.
* **Why:** making migration a mode of only the app binary would block [D3](#d3-migrations-build-on-their-own-codegen-reads-a-schema-file). Separate entry points let the compiler check the boundary today.
* **Follows from:** sections 3, 6 and 8, invariants 3 and 4.

## D11. D6, migrations, schema and queries

* **Status:** Confirmed on both databases by the migration and controller tests.
* **Decision:** build the DSL, schema representation and typed model/query files. Use standard `database/sql` with wrapped `modernc.org/sqlite` and `github.com/lib/pq`.
* **Why:** the mapping from database columns to Go is Tram's contract. An ORM that discovers it at runtime breaks invariant 1. Both drivers stay behind the same SQL boundary and require no C compiler.
* **Follows from:** sections 5 and 6, invariants 1, 2, 5, 6 and 7.

## D12. D6, controllers and routing

* **Status:** Confirmed by `TestCreateComment`, `TestInvalidInput` and the HTTP smoke test.
* **Decision:** standard `net/http` method patterns and path values, with Tram's error mapping and typed, explicit adapters. Avoid a reflective form binder and a second router.
* **Why:** the Go compiler can check action signatures and parameter types. Each adapter names the allowed fields.
* **Follows from:** sections 3 and 6, invariants 1, 5 and 7.

## D13. D6, views

* **Update:** [D30](#d30-views-are-written-as-html-escaped-by-default) rejects this as the everyday experience. The Go-function views stay only as a placeholder until the view layer lands.
* **Status:** Confirmed for HTML by both controller tests and standalone HTTP. Turbo is still pending.
* **Decision:** compile views as typed Go functions. Use the standard library for escaping and string construction.
* **Why:** `html/template` checks model field references at execution. A separate template compiler adds a tool to the edit loop and may expose its component types. For this small HTML surface, plain Go checks fields and paths directly. Restrict interpolation to escaped text and typed local paths.
* **Follows from:** sections 5 and 6, invariants 1, 7 and 8.

## D14. D6, tests and fixtures

* **Status:** Confirmed for controller tests by `TestOverlappingSessions`. Named fixtures are still pending.
* **Decision:** wrap standard `testing` and `httptest` in first-party helpers. Use real migrated databases and construct records through typed queries.
* **Why:** raw HTTP recorders, database setup and mock wiring would burden every test. The harness can fail a test on an unexpected error and own the lifetime of each database.
* **Follows from:** sections 3, 6 and 7, invariants 5, 6 and 7.

## D15. Model output and associations

* **Update.** [D207](#d207-link-two-records-without-choosing-a-parent) covers tables with more than one reference.

* **Status:** Confirmed. This proves [D1](#d1-generated-model-code-lives-in-the-users-package).
* **Question:** can queries, associations and test helpers all return the user's model?
* **Decision:** one `app/models/<singular>_gen.go` per table contains its struct, write parameters, scanner and typed queries. The child file owns the association method on its parent. `Post.Comments()` captures the parent ID. `CommentParams` contains only the body. Both engines support the same parameterized statements and `RETURNING`. `Last` means highest ID in scope. Lists order by ID, newest post first and oldest comment first.
* **Why:** splitting methods across packages fails Go's receiver rule. A separate wrapper would have to travel through every finder. The two ordinary `Published()` methods in `post.go` and `comment.go` work on records returned by the UI queries and `apptest.Last`. The compiler checks both calls.
* **Follows from:** section 2, questions 1–3, section 4, invariants 1 and 2.

## D16. Router entry points

* **Update.** [D116](#d116-register-each-resource-in-its-own-function) keeps both entry points and splits registration by resource.

* **Status:** Confirmed. Supersedes [D2](#d2-path-helpers-and-router-wiring-are-separate-packages).
* **Question:** how does `apptest.New(t)` reach the real app with no setup?
* **Decision:** keep `routes` a leaf. Allow two callers of `internal/router.New`, the server main and the app's `apptest` package. That small adapter imports the migrations and passes the router to Tram's harness. Controller tests use the external `controllers_test` package.
* **Why:** a main-only router forces duplicate wiring or global registration for tests. An in-package test importing its own router creates a cycle. External tests and a second boot entry point use the actual routes, without either problem. `TestReferenceBoundaries` checks the imports.
* **Follows from:** section 2, question 2, section 3 testing, invariants 1 and 7.

## D17. Migration and schema handoff

* **Status:** Confirmed for the runnable parts of [D3](#d3-migrations-build-on-their-own-codegen-reads-a-schema-file). [D131](#d131-keep-field-meanings-across-branches) replaces the column order.
* **Question:** which state survives a stale build, failed migration or missing dump?
* **Decision:** `go run ./cmd/migrate` imports the app's registration package and Tram's `db`. Versions sort lexically. A version's DDL and ledger insert commit together. After success, including a no-op, introspect the current database and replace `db/schema.json` via a same-directory temporary file. A failed dump can be retried without replaying successful steps.
* **Why:** replaying DSL callbacks to infer columns could describe a different database. A native SQL dump would require two generator inputs. Instead, sort the JSON table keys, keep declaration order within tables, normalize engine-specific types and omit the ledger. Within this DSL, `integer` means signed 64-bit, `String` and `Text` both mean unbounded text, and timestamps default to the current time on insert. A reference targets the singular name plus `s`, column `id`. This round covers simple foreign keys and creation only.
* **Evidence:** the `d3` check adds a nonexistent field reference in a disposable controller, demands that specific build failure, migrates twice with the dump removed each time, compares each dump byte for byte to the tracked one, removes the bad reference and rebuilds. The same test passes on both engines. `TestMigrationRollbackAndRetry` exercises failure after DDL. Generation from the dump must be added to this check next round.
* **Follows from:** section 2, questions 3 and 4, invariants 3, 6 and 9.

## D18. Test isolation

* **Update:** [D114](#d114-keep-two-people-signed-in-to-one-test-app) keeps each test app isolated and lets multiple browsers share it.

* **Status:** Confirmed for [D4](#d4-test-isolation-is-a-guarantee-not-a-transaction) with an empty starting state.
* **Question:** what owns test data when sessions overlap?
* **Decision:** each session migrates a fresh SQLite in-memory database with one pooled connection, or a randomly named schema in the database specified by `TRAM_TEST_POSTGRES_URL`. PostgreSQL sets `search_path` in the connection URL for every connection. Close the test pool before dropping its schema. Ignore the app's `DATABASE_URL`.
* **Why:** shared write transactions would serialize SQLite tests. Setting a search path once on a pool would affect only one physical connection. No assertion depends on an assigned ID. `TestOverlappingSessions` holds two sessions open while other controller tests run in parallel.
* **Follows from:** sections 3 and 4, invariants 5 and 6.

## D19. Single binary

* **Status:** Confirmed for [D5](#d5-pure-go-sqlite-driver-no-cgo-in-the-default-build).
* **Question:** can an operator migrate and serve from just one executable?
* **Decision:** the blog links both wrapped drivers, views, router and migrations. Running the binary with `migrate` applies versions without writing a source artifact. Running it with no arguments serves HTTP. The independent source migration entry point remains necessary for D3. `DATABASE_URL` selects a PostgreSQL URL or a SQLite filename and defaults to `tram.sqlite3` in the working directory.
* **Why:** operators should need neither a Go installation nor template and migration directories. `cgo` builds with cgo disabled, reads the setting back from the executable, migrates and exercises both forms over TCP from a directory containing just the binary. The reference workflow runs the check on both databases.
* **Follows from:** sections 1 and 6, invariants 3, 4, 6 and 7.

## D20. Query context

* **Status:** Extended in [D54](#d54-pass-the-transaction-to-the-same-model-methods) for transactions.
* **Question:** how does `post.Comments().Create(ctx, params)` get the right pool?
* **Decision:** `db.Context` embeds `context.Context` and exposes `DB() *sql.DB`. Both the request context and test session implement it. Generated queries call the context-aware standard SQL methods. The migration callback uses the transaction and context bound by its runner.
* **Why:** no process-wide current database, untyped context key, or connection field copied into every model. A bare `context.Context` cannot supply the pool, and the compiler says so. The two-session test would catch global state leaking between requests.
* **Follows from:** section 3, invariants 2, 5 and 6, tie-breakers 1 and 2.

## D21. Route and form conventions

* **Update:** [D25](#d25-public-route-declarations) supersedes the route input and nesting rule. The form and error conventions still apply.
* **Status:** Confirmed for the blog actions.
* **Question:** where are the allowed inputs and nested paths decided?
* **Decision:** the exported controller actions define the route surface. `Index` and `Create` use the collection, `Show` a member. A parent ID argument such as `postID` nests the collection under the parent. The root redirects to the posts index. Adapters parse positive IDs from path segments and build typed parameters from the submitted body. The database supplies IDs and timestamps. The URL supplies the association.
* **Why:** binding all request values to a model would let a form override its parent. `TestCreateComment` submits another post's ID and checks the actual parent. Missing records and bad IDs yield 404, malformed forms 400, validation failures 422 and successful writes 303. Unexpected errors yield a generic 500. The controllers return errors directly.
* **Follows from:** sections 2 and 3, invariants 1 and 5, tie-breaker 3.

## D22. Generator ownership

* **Round 2 update:** [D34](#d34-regeneration-inputs-and-ownership) proves reproduction. [D36](#d36-compiled-html-views) extends ownership to generated view siblings.
* **Status:** Confirmed for file boundaries. Reproduction by a generator is pending.
* **Question:** which files may a regeneration replace?
* **Decision:** only the five `*_gen.go` targets listed in the [README](REFERENCE.md#round-2). All carry the standard generated header, although written by hand. Keep ordinary model methods, controller actions, tests, migrations, views and entry points user-owned, even if a future scaffold seeds them once. Migrate owns the schema dump.
* **Why:** a scaffold must leave room for business logic. `TestReferenceBoundaries` checks names against Go's generated-file detection and checks the app's import boundaries. The next proof is byte-for-byte reproduction from a clean copy, including recovery with stale app code.
* **Follows from:** sections 4 and 9, invariants 1, 2, 3 and 9.

## D23. Controller edit to HTTP

* **Update:** [D26](#d26-platform-scope-of-the-dev-loop) records the platform question. See the [timing history](DEV_LOOP.md) for subsequent runs and view edits.
* **Status:** Confirmed measurement for [D7](#d7-is-the-sub-second-dev-loop-reachable). The budget passes on Linux and remains open on native Windows.
* **Question:** can a warm controller edit reach a verified response in under one second?
* **Method:** `go run ./internal/check devloop` migrates SQLite, starts a warm app and checks the old heading. For each of five unique controller edits, start timing just before the write, rebuild with `CGO_ENABLED=0 go build -ldflags="-s -w"`, stop the old process, start the new one and require the new heading in the HTTP response. No watcher or generator runs. A single edit at or above 1 s fails the check.
* **Breakdown:** Go's `-debug-actiongraph` gives elapsed link time. Compile includes saving, package loading, cache work, compilation and other build overhead outside that link action. Restart includes shutdown and the verified GET. The breakdown is for the median sample, rounded to milliseconds. A missing link action is an error.

| 2026-12-11, Go 1.27.5, amd64, i7-10700K | Generation | Compile | Link | Restart | Median | Worst |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Linux, Docker Desktop, RAM-backed work directory | 0 | 215 | 309 | 9 | **532** | 568 |
| Windows, native, D: NTFS | 0 | 406 | 491 | 167 | **1,064** | 1,199 |

* **Evidence:** Linux samples were 503, 532, 568, 520 and 539 ms. Windows samples were 1,199, 1,064, 1,081, 1,052 and 1,037 ms. These are different host and storage conditions. They establish reachability on one setup and a real miss on the other. A second Linux run after a cleanup-only change measured 444 ms median (0 + 182 + 253 + 9 ms), 459 ms worst.
* **Other runs:** the first index-only Windows measurement was 1,332 ms median. Experiments omitting the build ID, changing parallelism and inlining, or adjusting garbage collection also missed the budget. None of those changes were adopted. Go 1.26.12 on Windows passed the correctness checks and measured 1,328 ms median.
* **Why:** timing only `go build` would hide the cost of making the change visible. Keep the threshold and report the native miss. Measure again with real generation and file watching before claiming the full dev loop.
* **Follows from:** section 9, invariants 8 and 9.

## D24. Which checks run together?

* **Update:** [D27](#d27-hosted-checks-and-view-timing) records the first hosted run and adds view timing and the two separate CI jobs.
* **Status:** Confirmed locally. The hosted workflow has not run yet.
* **Decision:** `go run ./internal/check` runs the two-module tests, stale-build migration, standalone binary, dev timing and section 10 in sequence. Run later checks even after a failure and return nonzero for any failure. The CI workflow selects `test d3 cgo devloop` with a PostgreSQL service. The full local command also attempts the unfinished benchmark.
* **Why:** a root-only Go test command misses the nested module. A benchmark that copies the blog would miss a broken CLI. The acceptance run starts in a new empty directory with `tram` on PATH, writes its own controller test and requires a reply in the original Turbo Frame. It currently stops at `tram new blog`. The embedded test itself passed against the reference app on both databases.
* **Follows from:** sections 4 and 10, invariant 9.

## D25. Public route declarations

* **Round 2 update:** [D34](#d34-regeneration-inputs-and-ownership) confirms the convention and adds explicit permitted fields.
* **Status:** Confirmed in the blog. Supersedes the route input and nesting rule in [D21](#d21-route-and-form-conventions).
* **Question:** which one file decides what can be reached over HTTP, even while the controllers do not compile?
* **Decision:** the user owns [`blog/config/routes.go`](blog/config/routes.go). Its `route.Map` is plain Go data. Each plural resource selects an explicit set of actions with `Only`. `Root` redirects to its collection's index. `Under` places a resource below a parent member. The declaration imports only Tram's small `route` package. It can be compiled independently of the controller, its models and both routing outputs.
* **Resolution:** the resource selects the controller by convention, such as `posts` → `PostsController`. `Index` is GET on the collection, `Create` is POST on it, and `Show` is GET on a member with `{id}`. For this blog, `comments` under `posts` means `/posts/{post_id}/comments`. The controller signature checks the call. Its argument names cannot expose or move an endpoint. The schema and typed parameter struct determine the submitted fields.
* **Where it lands:** the [path file](blog/routes/paths_gen.go) holds the URL patterns and typed helpers. The [wiring file](blog/internal/router/router_gen.go) uses those patterns and directly calls the selected actions. Both are hand-written targets. No code runs at boot to discover or interpret declarations.
* **Alternatives:** inferring exposure from exported methods makes a refactor a public routing change. Inferring nesting from foreign keys confuses data relationships with URL design. A table of method, pattern, action and helper strings would repeat the resource conventions. Passing controller method values into the declaration creates a dependency on the very code the tools must be able to repair.
* **Staleness:** [`TestDeclaredRoutes`](blog/internal/router/routes_test.go) compares the complete set of registrations with the declaration, follows the root rule and checks the helpers. Removing `Show` in an overlay reported the extra `GET /posts/{id}`. The D3 check also compiles `./config` with a broken controller. Until generation exists, a declaration edit requires a matching update to the hand-written targets. No general inflector or arbitrary routing language is implied.
* **Follows from:** section 2, questions 1–4, sections 4 and 9, invariants 1, 3 and 9.

## D26. Platform scope of the dev loop

* **Update:** resolved by [D29](#d29-linux-is-the-reference-environment).
* **Status:** Open. **Vision gap** for Drew.
* **Question:** does invariant 8 promise sub-second edits on every supported native host, or on a specified reference environment? The vision names the app and the threshold but no platform or hardware.
* **Evidence:** in [D23](#d23-controller-edit-to-http), link plus restart through HTTP took 658 ms on Windows and 318 ms on Linux for the median samples. The Go action graph measures elapsed linker time. The restart interval includes stopping the old process, starting its replacement and reading the changed page. Those timings locate the extra time but do not isolate a cause. OS, storage and virtualization differ. There is no evidence here attributing the difference to antivirus.
* **Cross-check:** the first hosted Windows run passed with 842 ms controller and 844 ms view medians. The same checks still failed on the maintainer's Windows desktop at 1,014 ms and 1,047 ms. A single hosted result cannot establish a platform-wide guarantee.
* **Interim choice:** keep the one-second threshold and surface each platform independently. No system or antivirus changes. The Linux result is a baseline floor for this small binary, with no generation or watcher cost yet. Future rounds need to measure those costs and the growing build graph.
* **Follows from:** invariants 8 and 9, section 9.

## D27. Hosted checks and view timing

* **Round 2 update:** [D38](#d38-public-ci-and-platform-checks) changes the Windows budget check under D29.
* **Status:** Confirmed. Extends [D24](#d24-which-checks-run-together).
* **Question:** how can we compare a view edit with a controller edit and keep known failures visible?
* **Decision:** use the same timer and HTTP assertion for both files. `viewloop` changes real markup in a disposable copy. The full local command runs both timings. [Reference CI](.github/workflows/reference.yml) tests both databases, migrated schema, standalone deployment and both Linux timings. Separate jobs expose the [section 10](.github/workflows/gaps.yml) and [Windows](https://github.com/tramhq/tram/blob/c865fb0549c22c9ee9982c28b9220b355f2853c2/.github/workflows/windows.yml) results without accepting failures as successes.
* **Why:** a controller-only build does not establish the cost of editing a view. A single failing step can also prevent later checks from running. The first hosted suite passed, followed by the paired timing run. Retain the [history](DEV_LOOP.md) by round instead of replacing prior measurements.
* **Follows from:** sections 4 and 10, invariants 8 and 9.

## D28. Organization module path

* **Status:** Confirmed. Supersedes [D8](#d8-name-and-module-path) for the repository and Go module path.
* **Question:** which import path should applications depend on after the repository transfer?
* **Decision:** use `github.com/tramhq/tram` throughout the framework, reference app, hand-written generator targets and checks. The blog still replaces that module with `..` for local builds.
* **Why:** the organization path is lowercase and independent of a personal account. Keeping the personal path would rely on a redirect and carry the old identity into every generated application. Today this is a mechanical substitution. Once applications depend on Tram, changing the Go module path would break their imports.
* **Check:** CI verifies the root module identity and that the blog resolves the same module to this checkout. The stale-build check also rewrites the replacement in its disposable blog and compares the resulting dump byte for byte.
* **Follows from:** section 2, questions 2 and 3, sections 4 and 9, invariant 9.

## D29. Linux is the reference environment

> [Current Linux scope](#verify-four-linux-jobs) supersedes the native Windows requirements below.

* **Status:** Confirmed by Drew, 2026-12-11. Resolves [D26](#d26-platform-scope-of-the-dev-loop). `VISION.md` invariant 8 was changed to match.
* **Question:** which platforms does the sub-second promise cover?
* **Decision:** Linux, including WSL2. Native Windows and other platforms are measured and reported every round, not promised. Development of Tram itself moves into WSL2, with the repo cloned inside the Linux filesystem, not under `/mnt/c` or `/mnt/d`.
* **Why:** on the same machine, Linux measured 532 ms and native Windows 1,064 ms. Hosted Windows runs ranged from 842 ms to 1,198 ms, so part of the gap is noise and none of it has a known cause. Rails gives Windows developers the same advice: use WSL. Building where CI runs also removes a class of platform-only detours.
* **Consequences:** the Windows job stays in CI for correctness (paths, line endings, executables). Its timing is reported and does not gate. Record the first WSL2 measurement in [DEV_LOOP.md](DEV_LOOP.md).
* **Follows from:** invariant 8 and its boundary; invariant 9.

**Update after Phase 2.** Inside WSL2 the repository can be on Linux while [Windows directories remain on the search path](https://learn.microsoft.com/en-us/windows/wsl/wsl-config#interop-settings). On Go 1.26 and 1.27 the Go command [looks up the optional gccgo compiler](https://go.dev/src/cmd/go/internal/work/gccgo.go) during startup, even for the standard Go compiler with cgo off. A missing tool can cause dozens of cross-filesystem requests on every save. The [measurements](DEV_LOOP.md#wsl2-tool-lookup-during-a-save) separate that delay from time spent waiting on Linux files or linking.

Keep the full search path for tools, Git and credential helpers. On WSL2 with mounted drive entries, absolute search paths and `/usr/bin`, ask the selected toolchain for `GCCGO` and `GOFLAGS` once in the app directory. If Go reports the unresolved default `gccgo` and no flags, restrict that lookup in the dev build subprocess to the already searched `/usr/bin/gccgo`. An explicit environment setting, a resolved compiler, nonempty flags or an unsuccessful query leaves the normal behavior in place. This costs one cold Go command on eligible hosts. Restart `tram dev` if the toolchain configuration changes.

The app process and machine settings stay unchanged. The direct rebuild checks share the dev build setup. They print extra detail from the existing Go action graph when a measured edit reaches one second. Keep the original HTTP checks and deadlines. Revisit this workaround when the Go toolchain no longer does the lookup. Follows from invariants 4, 8 and 9.

**A missed live save.** Keep the check's single monotonic clock from the start of the write through receipt of the changed HTTP response. The check still requires a diagnostic for a broken edit, the last good page and a successful repair with the expected heading. Use the existing opt-in development log for the start of generation and end of the process swap. On a missed edit only, match exactly one successful reload inside the save and report how much time went to writing the file, waiting for generation and fetching the new page. If the timestamps cannot be matched, say so. The build and check run in separate processes. Their wall clocks can only help diagnose a result. Reading the log happens after timing stops.

The first live HTML miss in the integrated trial took 1,102 ms. The write alone took 474 ms. Another 24 ms elapsed before the successful generation began. Previously we could only account for roughly 600 ms. [The comparison](DEV_LOOP.md#locate-delays-in-a-live-edit) also found a slow build before Go's first recorded action. Keep the full save cost, even when some of it is outside the watcher. No change to normal CLI output or machine settings. Follows from invariants 8 and 9.

## D30. Views are written as HTML, escaped by default

* **Round 2 update:** [D36](#d36-compiled-html-views) confirms the mechanism and measurements.
* **Status:** Confirmed by Drew as requirements, 2026-12-11. Open for the mechanism. Supersedes [D13](#d13-d6-views) as the intended experience. `VISION.md` gained a views passage in section 3 and invariant 10, to close the gap that allowed D13.
* **Question:** D13 asked whether writing markup in Go strings and escaping by hand is the right everyday experience for a Rails developer.
* **Decision:** no. Whatever the view layer becomes, it must meet three requirements:
  1. A view file is mostly HTML, not Go string literals.
  2. Inserted values are escaped unless the author marks them as trusted.
  3. A misspelled field, a wrong argument or a missing path helper is a compile error.
* **Why:** D13 followed from the vision as it was written; the vision was missing the reasons. Rails escapes by default, so one forgotten `html.EscapeString` is a security hole that a Rails developer would not expect to be possible. Markup inside string concatenation cannot be read or edited as HTML, which fails tie-breaker 1.
* **Not decided here:** build or wrap (Vision section 6), the template syntax, and the cost in the dev loop. Those belong to the view-layer work, with measurements.
* **Consequences:** the current Go-function views are a placeholder. They do not block the generators, because views are user-owned files ([D22](#d22-generator-ownership)). They do block scaffolds and Turbo.
* **Follows from:** Vision section 3 (views); invariant 10; tie-breakers 1 and 2.

## D31. The query surface

* **Status:** Keep app-specific reads on the model package’s query types. [D58](#d58-run-the-editors-digest-on-a-schedule) exercises an aggregate. [D69](#d69-give-an-existing-bookmark-a-typed-route) and [D73](#d73-let-an-author-find-older-posts) use a shared summary for a month and two ordered lists. [D96](#d96-find-a-post-by-part-of-its-title) shares one typed filter across the two lists. Revisit reusable scopes when independent queries need the same filters.
* **Question:** what does querying look like beyond `All`, `Find`, `Create` and `Last`? Filtering, ordering, limits and reusable scopes are what a Rails developer uses ActiveRecord for most.
* **Notes:** this is as user-visible as views, so settle it app-code-first in the reference app (Vision section 9) with one mind, not inside a generator workstream. Until then, generators reproduce only what the blog uses.
* **Follows from:** Vision section 9; invariants 1 and 10; tie-breakers 1 and 2.

## D32. Where validations live

* **Update** [D40](#d40-validate-create-parameters-in-the-model-package) resolves this for model creation.
* **Status:** Open. Raised in Claude's review of round 1.
* **Question:** the blog validates input inside controller actions. Rails developers expect a model to say what makes it valid, once, for every caller. Where does that live in Tram?
* **Notes:** decide before scaffolds exist, because scaffolded controllers will copy whatever pattern is there. Keep the anti-goal in mind: no hidden callback chains.
* **Follows from:** Vision section 7 (no implicit callbacks); tie-breakers 1 and 3.

## D33. Forgery protection for forms

* **Round 2 update:** [D37](#d37-browser-forgery-protection) adds browser origin protection. Session tokens remain open.
* **Status:** [D59](#d59-let-an-author-sign-in-and-publish) resolves the authenticated form policy.
* **Question:** the blog's forms post without a forgery token. Invariant 10 says forms that change data carry protection by default. What is the mechanism?
* **Notes:** it needs sessions or signed cookies, which arrive with auth in Phase 2. Decide it when the view layer and sessions exist. Until then this entry keeps the gap visible.
* **Follows from:** invariant 10.

## D34. Regeneration inputs and ownership

* **Status:** Confirmed by `TestRegenerate` and `d3`. Extends [D22](#d22-generator-ownership) and [D25](#d25-public-route-declarations).
* **Question:** what must work while the application cannot even be parsed?
* **Decision:** run `tram generate` from the app module root. One Go entry point in `cmd/tram` calls internal generators with the same module path, normalized JSON schema and literal route map. Use Go's `x/mod/modfile.ModulePath` for the module path, the standard Go parser for the declaration, and gofmt for outputs. Controllers are never inputs. Conventions select the direct Go calls and the compiler checks their signatures later. Reject unsupported declarations instead of guessing or running app code.
* **Alternatives:** compiling a helper that imports config would run application initialization. Reading action signatures would block repairs during an unfinished edit. A `go mod edit -json` subprocess worked but took most of the generation budget. Reading the file in-process reduced [generation](DEV_LOOP.md#round-2-december-11-2026) from 64–74 ms to 4–5 ms. The dependency stays inside the CLI. The blog declares the tool in go.mod for `go tool tram generate` without a global install.
* **Safety:** a migration can add a private column. Inferring the HTTP allowlist from every writable column would silently make it public. `Permit` on a Create resource names submitted fields explicitly. Validate against the schema and exclude keys, associations and timestamps. Other body and query fields cannot assign those values.
* **Check:** delete all outputs in a temporary copy and compare every regenerated byte with the tracked targets. Preflight ownership and formatting before writing, skip unchanged files and replace only Tram-marked targets. No database, controller or compiled server is needed.
* **Follows from:** sections 2, 4, 6 and 9, invariants 1–3, 8–10.

## D35. A schema and route change in the reference app

* **Status:** Confirmed on SQLite and PostgreSQL. Extends [D15](#d15-model-output-and-associations), [D17](#d17-migration-and-schema-handoff) and [D25](#d25-public-route-declarations).
* **Question:** can an existing app gain a field and a public page without hand changes to generated Go?
* **Decision:** [add a byline](blog/db/migrate/2026121102_add_byline.go) with `AddString`. This adds a non-null text field with an empty default. Existing posts keep their data and get the Go zero value. Normalize PostgreSQL's cast on that default in the dump. Editing the original create migration would leave deployed databases unchanged. A nullable string would introduce a second representation of an absent byline.
* **Route:** permit the new field for posts and select Index on nested comments. The new GET reuses the path of the existing POST. The generated adapter parses the parent ID and calls [CommentsController.Index](blog/app/controllers/comments.go). The [discussion page](blog/app/views/comments/index.html) shows the post's byline and replies. The controller uses the existing association. [D31](#d31-the-query-surface) and [D32](#d32-where-validations-live) remain open.
* **Evidence:** the first golden run reproduced all five original targets after naming the existing form fields in config. After the change only the post model and router changed among those five. `TestAddStringPreservesRows`, `TestDiscussion`, `TestNewColumnIsPrivate`, `d3` and the standalone HTTP check exercise the upgrade, explicit binding, generation and rendered page. Both databases produce the same dump and Go bytes.
* **Follows from:** sections 2, 4 and 9, invariants 1–3, 6, 9 and 10.

## D36. Compiled HTML views

**Update.** [D154](#d154-choose-what-tram-must-maintain) reopens the import question and measures a working alternative behind the same view.

[See D143](#d143-keep-a-child-form-with-its-own-page) for where a new scaffold puts the shared form.

* **Status:** Confirmed. Implements [D30](#d30-views-are-written-as-html-escaped-by-default) and extends [D22](#d22-generator-ownership).
* **Question:** can we keep HTML editable, get compile-time errors at the HTML line, and delegate contextual escaping?
* **Options:** [html/template](https://pkg.go.dev/html/template) alone would look up fields at execution. [templ](https://templ.guide/core-concepts/components/) offers compiled components and [context-specific safety](https://templ.guide/security/injection-attacks/). A wrapper at the controller boundary would still leave generated functions returning `templ.Component` and third-party imports inside the blog. That fails `TestReferenceBoundaries`. Hiding those imports would require transforming its generated Go or maintaining a separate bridge. This ruled out a thin wrapper before timing it.
* **Decision:** own the small typed compiler and use the standard library for HTML contexts. A view starts with a typed signature and an optional layout call. The compiler emits ordinary Go calls, loops, conditions and line directives in a sibling `*_gen.go`. The app owns every HTML source. The [layout](blog/app/views/layouts/page.html) is shared across packages. The [discussion partial](blog/app/views/comments/discussion.html) appears on both pages.
* **Boundary:** the generated function evaluates expressions as Go. Only positional strings, rendered fragments and groups enter the standard template. No model or helper is discovered at runtime. Generation checks HTML contexts. The fixed markup is parsed on initialization and rendered into a buffer before writing the response. Ordinary expressions accept strings. `render` requires first-party `view.HTML`. Raw markup requires an explicit `view.TrustedHTML` call. Template authors, like Go authors, must be trusted.
* **Evidence:** `TestViewDiagnostics` builds an invalid view and requires diagnostics on four HTML lines. Tests cover hostile text, attributes, URL schemes, failed partials, and escaping through real forms and layouts. The [WSL2 view edit](DEV_LOOP.md#round-2-december-11-2026) measured 514 ms median and 525 ms worst, including 5 ms generation for the median edit. The earlier Go view took 442 ms median with no generation. Controller edits measured 498 ms median and 509 ms worst.
* **Follows from:** sections 3, 4 and 6, invariants 1, 3, 4 and 7–10, tie-breakers 1 and 2.

## D37. Browser forgery protection

* **Status:** Confirmed for the current forms. Extends [D33](#d33-forgery-protection-for-forms).
* **Question:** what protection can the app provide before sessions exist?
* **Decision:** wrap the router in [net/http.CrossOriginProtection](https://pkg.go.dev/net/http#CrossOriginProtection) by default. It checks browser fetch metadata or Origin against Host before dispatching unsafe requests. No app middleware setup or session secret is needed. `TestBrowserForgeryProtection` verifies rejections before controller invocation and accepted same-origin submissions.
* **Limit:** requests with neither header are allowed, including non-browser clients. This is origin-based protection. See [D59](#d59-let-an-author-sign-in-and-publish) for session-bound tokens. A GET may establish a login session. It must never change app data.
* **Follows from:** section 6, invariants 9 and 10.

## D38. Public CI and platform checks

> [Current Linux scope](#verify-four-linux-jobs) supersedes the native Windows requirements below.

* **Hosted follow-up** [D39](#d39-ci-toolchain-patches) records the first failure and the toolchain fix.
* **Status:** Confirmed locally for Linux. Hosted runs and native Windows measurements are pending. Updates [D27](#d27-hosted-checks-and-view-timing) under [D29](#d29-linux-is-the-reference-environment).
* **Decision:** pin [checkout](https://github.com/actions/checkout/commit/3d3c42e5aac5ba805825da76410c181273ba90b1) and [setup-go](https://github.com/actions/setup-go/commit/d8cbb8045d7f43706b9177cceb36c1f91a6644d5) to commits, disable persisted checkout credentials and retain read-only permissions. Dependabot covers Actions and both Go modules. Check gofmt, vet and govulncheck across both modules. Enable cgo only for the race detector on both databases. The default build and standalone proof stay cgo-free.
* **Check change:** previously a native Windows save at or above one second failed the job. Now only Linux gates on elapsed time. Windows still runs tests, stale regeneration, standalone deployment and both timing checks. A build, instrumentation or HTTP failure still fails that job. Ignoring the whole job would hide regressions. The independent section 10 job installs this checkout's CLI and deliberately fails at `tram new blog`.
* **Follows from:** sections 4 and 10, invariants 4, 6, 8 and 9.

### Run Windows on the proposed merge

**Decision.** Use [pull requests](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#pull_request) to test the proposed merge with the base branch. Keep the commands, permissions and time limits from D38. The table includes the [independent race job](#run-race-tests-alongside-the-blog).

| Event | [Reference, race and quality](.github/workflows/reference.yml) | [Section 10](.github/workflows/gaps.yml) | [Windows](https://github.com/tramhq/tram/blob/c865fb0549c22c9ee9982c28b9220b355f2853c2/.github/workflows/windows.yml) |
| --- | --- | --- | --- |
| PR to main | All three | Yes | Yes |
| Push to main | All three | Yes | Manual if needed |
| Other branch push | Manual | No | Manual |
| Tag push or PR to another branch | All three | No | No |

For PRs 36 through 42, each final branch head had the same file tree as the resulting merge. The two Linux jobs on the seven branch pushes used 86 min 31 s in total. Windows ran again on six merges, adding 20 min 48 s. The seventh merge got no runner. These are summed job durations, excluding earlier attempts. They cannot establish a bill or elapsed review time.

**Tradeoff.** A branch naming convention would leave duplicate work on other PRs. Canceling older runs could still start both events. [Filtering by event](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#onpushbranchestagsbranches-ignoretags-ignore) also leaves a branch without automatic results before a PR. Open a draft or dispatch the reference workflow on a trusted ref. Manual runs require the workflow on the default branch. If a PR cannot merge cleanly, GitHub may never run its checks. Follow the [merge checks](AGENTS.md#which-checks-to-expect) before counting a result.

Linux remains the reference environment. Its four jobs repeat on main to verify the integrated app, including both databases and the one-second requirement. Windows gets a separate workflow so a maintainer can check a different merge result without repeating the benchmark. Follows sections 4 and 10–12 and invariants 8 and 9.

### Run race tests alongside the blog

Updated by [the Phase 3 move](#check-live-replies-after-the-race-detector).

**Decision.** Run the same four race commands in a separate Linux job with its own PostgreSQL service. The reference job keeps browser journeys, container checks and timing measurements. A second process on the timing runner would compete with the build being measured. A separate runner costs another checkout, Go setup and database startup. It can start even if another job fails early. Keep the existing timeouts, read-only permissions and pinned actions. Require all five results on the proposed merge, including `race`.

**Why split here?** The reference job took [560](https://github.com/tramhq/tram/actions/runs/48994350897), [556](https://github.com/tramhq/tram/actions/runs/48995516323) and [386](https://github.com/tramhq/tram/actions/runs/48996604201) seconds on three proposed merges. The last 165, 160 and 101 seconds respectively went to race detection. Those tests use their own databases and need no files produced by the other checks. Total time saved depends on runner availability and cache state.

**Which results count?** For each workflow, group the first attempt by PR number so a [new run can cancel an obsolete one](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency). Group [retries](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs) and other events by the [original workflow run ID](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts#github-context). Retrying an older failure must leave current work alone. A canceled run supplies no evidence for merge. Compare the tested revision with the PR again before merging. See [the review steps](AGENTS.md#how-i-review-a-change).

**Evidence.** An independent comparison matched the old race commands, database setup, tooling and permissions. A deliberate edit to a view without regeneration failed at the first generation check. A separate trial of group names covered two PRs, an update, an old retry and pushes to main. This checks how groups are chosen. GitHub controls scheduling.

### Check live replies after the race detector

This revises the [earlier split](#run-race-tests-alongside-the-blog). Keep five PR jobs. Run Phase 3 in the existing Linux job with the race detector. Its check name is now **Race detector and Phase 3**. Both use a dedicated PostgreSQL service. Only the four race commands use cgo. The plain Go live, cache and container check runs afterward even if a race test failed, provided checkout and Go setup succeeded and the job was not canceled. Either failure blocks merge.

The blog job still checks submitted generated files, tests both modules and measures edits on its own runner. Running another process alongside those edits would affect the measurements. A new job would repeat runner and database setup. [Recent job timings](DEV_LOOP.md#moving-the-live-check) suggest that moving just Phase 3 can shorten the wait. The second runner may pay for a cold Go build. Judge the result by the full wait and summed runner time over several changes.

On a disposable copy a malformed blog module made the real Phase 3 command fail at its first live check. Simulating a failure in each race command stopped that shell step. The following step retained the non-race environment. A stale blog view still failed the separate generation check. Verify both parts of the combined job on [the proposed merge](AGENTS.md#which-checks-to-expect). Follows sections 4, 5 and 12.

### Verify four Linux jobs

[Section 5, invariant 8](VISION.md#5-architectural-invariants) names Linux, including WSL2, as the reference environment and excludes native Windows from support and testing. This supersedes native Windows checks in D27, D29 and the earlier D38 decisions. Keep their measurements as history. A separate native runner would test a platform outside that scope.

Require the same four Linux jobs on each proposed merge and on `main`. The [reference workflow](.github/workflows/reference.yml) runs the blog, the combined race and Phase 3 job, and formatting and analysis. The [section 10 benchmark](.github/workflows/gaps.yml) starts from an empty directory. Keep both databases and the one-second limit for each Linux save. Hosted runners exercise Linux. Record local WSL2 measurements separately.

## D39. CI toolchain patches

**Hosted result** Both scans passed with Go 1.27.5 on the final head of PR 2. See [the timing history](DEV_LOOP.md) for both platforms.

The first hosted scan reported five standard library findings on Go 1.27.4. The identical checkout passed both scans locally on [Go 1.27.5](https://go.dev/doc/devel/release#go1.27.5). The runner's cached patch satisfied the version range.

**Confirmed locally.** Keep the 1.27 series and ask [setup-go to check for the latest patch](https://github.com/actions/setup-go#usage) in every job. A fixed patch would need a manual change at each security update. Letting a runner choose a cached patch makes the scan depend on its image. Keep both scans and every finding visible. This extends [D38](#d38-public-ci-and-platform-checks) under invariants 9 and 10.

## D40. Validate create parameters in the model package

**Confirmed.** This resolves [D32](#d32-where-validations-live) for creation. Both engines accepted blank posts and replies through direct model calls while the HTTP controllers rejected them. [TestValidateBeforeCreate](blog/app/models/validation_test.go) failed on both before this change.

Write one ordinary `Validate() error` method on [PostParams](blog/app/models/post.go) and one on [CommentParams](blog/app/models/comment.go). Every [generated Create](internal/generate/model.go.tmpl) calls it directly before issuing SQL, including through associations. A `db.Invalid` carries a safe message. `app.Invalid` aliases that type so models need no HTTP dependency and the existing 422 handling still works. Other errors retain their original meaning. The route allowlist controls what reaches the model.

Controller checks missed non-HTTP writers. A runtime search for optional validators could silently skip a misspelled method. Validating a full record before insert would include values the database has yet to assign. Required, typed input methods cost one small function per model, seeded once by scaffolds. With no rules it can return nil. Generation never reads those files, so even a missing method allows migration and regeneration. The compiler then names the absent method. The [controller tests](blog/app/controllers/comments_test.go) and the direct test check rejection and absence of writes. Follows from sections 3, 7 and 9 and invariants 1–3, 5, 6, 9 and 10.

## D41. Inline means the page stays in place

**Confirmed by Drew, 2026-12-11.** Section 10 now requires a real browser submission and self-contained assets. This closes a vision gap in [D24](#d24-which-checks-run-together). The HTTP helper accepted an empty form with a matching frame identifier and no JavaScript or submit button. It manufactured its own request and checked the server's answer. That evidence could pass while a reader could never post inline.

Keep the HTTP test for protocol failures. Also submit the rendered form from a browser against the deployed executable, verify the same document and frame survive, and check the saved reply. A CDN would make the interaction depend on a second service. This follows from sections 1, 4 and 10 and invariants 4 and 9. The requirement takes effect now. The benchmark stays incomplete until it proves the interaction.

## D42. Migrate, regenerate and test from the app root

[D218](#d218-check-for-a-new-dump-before-generation) checks whether the migration program replaced the dump before generation.

**Confirmed.** Extend [D10](#d10-d6-cli-and-server), [D17](#d17-migration-and-schema-handoff) and [D34](#d34-regeneration-inputs-and-ownership) with two standard Go commands behind the CLI. The [migration main](blog/cmd/migrate/main.go) remains independently buildable. An app binary alone cannot fix its own missing models. A second implementation of the migration plan in the CLI could disagree with deployment.

* `tram db:migrate` runs `go run ./cmd/migrate` first. A failed migration or dump stops there, preserving the previous Go files. Fix the failure and retry. Only on success does the CLI regenerate from the new dump, even if every migration was already applied. A generation error says the database and dump are up to date. Repair the input and run `tram generate`.
* `tram test` regenerates from the checked-in inputs before running `go test -count=1 ./...` so a changed view cannot pass on stale Go. The test harness owns isolated migrations and never needs the application's database. Test failures retain their diagnostics and produce a failing exit code.
* The [stale-build check](internal/check/migrate.go) tries an invalid database with an old dump, migrates both engines with missing files, recovers from broken markup and exercises the separate commands. It also tests missing view output and a deliberately failing app test. The standalone binary's migration mode stays independent of source generation.

Follows from sections 2, 3, 4 and 6 and invariants 2–6 and 9.

## D43. Serve Turbo Frames from the binary

**Confirmed in the reference blog.** Extend [D36](#d36-compiled-html-views) and [D41](#d41-inline-means-the-page-stays-in-place) using the [upstream Turbo module](https://turbo.hotwired.dev/handbook/installing) wrapped as a local asset. Use Go embedding and the standard HTTP mux for a fixed framework path under `/_tram/`. No Node installation, CDN or second process belongs in the deployed app. Reimplementing frame navigation would replace maintained browser code with a second protocol. A CDN could break a standalone deployment.

The app owns a normal script tag, one [named frame](https://turbo.hotwired.dev/handbook/frames) around the discussion and ordinary HTML responses. Opt in that frame alone. The existing 303 points at a page with the same frame. A failed write returns a 422 page containing both the form and its validation message. A browser without scripting can read either response. The server never trusts a submitted frame name.

Use [chromedp](https://github.com/chromedp/chromedp) only in the repository checker. Go's HTTP client cannot run a browser, and a hand-written automation protocol would add maintenance. Chrome drives real input in the deployed app. Its integration stays outside the CLI, generated modules and app tests. Follows from sections 3, 4, 6, 7, 8 and 10 and invariants 4, 6, 7, 9 and 10.


The [browser check](internal/check/browser.go) failed against two disposable copies, one missing the module and one forcing a page load. Both real pages passed on SQLite and PostgreSQL, including invalid input and a fresh read of a uniquely named comment. [Timing history](DEV_LOOP.md#round-4-inline-comments) includes the WSL2 misses and paired measurements. The same browser assertion now follows the HTTP check in the empty-directory benchmark.

## D44. Start an independent app from the CLI

**Confirmed by [TestStarter](internal/project/new_test.go).** Extend [D9](#d9-where-does-the-reference-app-live), [D25](#d25-public-route-declarations) and [D34](#d34-regeneration-inputs-and-ownership). Start with a real page in `config/routes.go` and an isolated controller test. A hidden fallback handler would bypass the route declaration. A hard-coded blog would fail every other app. An empty schema can describe an app with only index pages. A resource that writes data still requires its table. Keep the negative tests for missing tables, missing routes and empty schemas with writable resources.

The CLI owns the starter and composes Go's module tools and the existing generators. Seed ordinary files once in a private sibling directory. Publish the complete directory only after generation and module resolution succeed. A retry must never replace an existing destination. The app owns its module and pins its CLI through the Go tool directive. For a local pre-release checkout, use a relative module replacement as in the reference blog. A cross-drive Windows path has to be absolute. A remote-only dependency would require a release or private module credentials before users could try the checkout. Follows from sections 2–4, 6, 9 and 10 and invariants 1–4, 7 and 9.

## D45. Seed editable resources before migration

**Confirmed.** Extend [D22](#d22-generator-ownership), [D25](#d25-public-route-declarations), [D34](#d34-regeneration-inputs-and-ownership) and [D40](#d40-validate-create-parameters-in-the-model-package). Use a first-party scaffold with standard Go templates and file operations. A blueprint that copies the blog would hard-code its resource names. A runtime association registry would hide the query and when it runs. Instead, write the same direct calls a developer writes by hand.

A scaffold runs once. Seed the model methods, migration, controller, controller test and HTML as editable source. Add an explicit resource and form allowlist to the literal route map. Move the initial root to the first collection only when the starter declaration is unchanged. Never expand an existing allowlist because the database changed.

A nested resource additionally needs its typed list in the parent action and view. Make those two edits only at the recognized scaffold call and signature. Preserve unrelated edits, report changed paths and reject collisions or ambiguous input before writing. Ordinary regeneration never performs these edits. No controller or app package has to compile to add a child. The two scaffolds deliberately leave a stale app until `tram db:migrate` can generate against the actual schema. A later migration cannot change the meaning of earlier versions. Sort the child after the parent even when the CLI runs twice in one second.

Follows from sections 2–4, 6, 9 and 10 and invariants 1–3, 5–7, 9 and 10.

[The tests](internal/generate/scaffold_test.go) cover a quoted example that looks like a controller call, multiple nested resources, duplicate files, cancellation, concurrent edits and migration ordering across a year boundary. The scaffold uses Go syntax to identify the exact return statement in the parent file being edited. Generation and migration never parse controller files. [A second app](internal/project/scaffold_test.go) builds after both scaffolds, retaining hand edits and migrating despite a broken controller.

## D46. Keep ordinary names usable in SQL and Go

**Confirmed.** An `order` column passed the migration and failed the first write. The SQL generator now quotes validated identifiers the same way as the migration DSL and still binds every value separately. A keyword blacklist would need to track both engines. `Item` also collided with the local `items` slice in a nested controller. The scaffold aliases only conflicting view imports. Restricting the model name would make the user work around a generator detail. [TestScaffoldWorkflow](internal/project/scaffold_test.go) builds and runs both cases on each database. Follows from sections 4 and 9, invariants 1, 6 and 10 and tie-breaker 1.

## D47. Check the generated deployment from an empty directory

**Confirmed locally.** Extend [D24](#d24-which-checks-run-together) and [D41](#d41-inline-means-the-page-stays-in-place). Keep every original command, the independent controller test, the real HTTP request and the browser test. Verify the executable's cgo setting just as for the reference binary. Start it in a deployment directory containing only that file, using the SQLite database created by the CLI. Running from the source tree could conceal a dependency on templates or scripts. See [the complete check](internal/check/benchmark.go). Follows from sections 4 and 10 and invariants 4 and 9.

## D48. Exercise the rest of Phase 1 in the benchmark

**Confirmed by Drew, 2026-12-11.** The original [section 10 workflow](#d47-check-the-generated-deployment-from-an-empty-directory) passed without a watcher or a named fixture. Section 8 includes both in Phase 1. Drew approved the additional sentence in section 10 to close this vision gap. Keep the existing isolated controller test, deployment, HTTP and browser assertions. Require an isolated named fixture and measure a running `tram dev` through a broken edit and recovery. The earlier pass is a milestone. The expanded test decides when this phase is complete.

## D49. Keep the development address open through a bad save

**Update.** [D115](#d115-reuse-unchanged-work-on-a-live-save) reuses compilation and formatting between saves. The watcher still reads inputs and checks current outputs. [D128](#d128-open-the-first-page-when-the-address-appears) lets the first page wait for the initial build.

**Confirmed locally.** Extend [D10](#d10-d6-cli-and-server) and [D23](#d23-controller-edit-to-http). In the blog, `go tool tram dev` stopped at the usage message. A developer should be able to start the command once, save and refresh the same URL. If an edit fails, show the error in the terminal and keep the last successful app available. Before the first successful build, explain the wait with HTTP 503. A corrected save must recover automatically.

Use Go's standard library and Go commands. Watch source contents in the small app, regenerate from the same inputs as `tram generate`, build in a temporary directory and switch the HTTP proxy after the new app listens. Keep the request host for browser origin checks. Stopping the app before a build would take the working page down on a syntax error. A file notification dependency could reduce idle reads on a large tree. First measure polling on the reference app, including editor saves that replace a file. Exclude generated output from the watch to avoid triggering another build. Migrations stay explicit.

Retain the build and link measurements. Separately measure actual controller and HTML edits through the running CLI in both the blog and a freshly scaffolded app. Every Linux sample must pass. Verify a deliberate compiler error, the previous page and the repaired page. Follows from sections 3, 4, 6, 8 and 10 and invariants 2–5 and 8–10.

[The watcher](internal/dev/watch.go) checks every 25 ms. It snapshots inputs before compilation to catch a second save during the build. Independent review found a 5.47 s stall during a slow upload. Switch to the new app immediately and give old requests up to five seconds to finish in the background. On shutdown, stop and reap all remaining children and release the temporary executables. Windows may keep a file locked briefly after a process exits. Retry cleanup outside the save loop. See [the measurements](DEV_LOOP.md#round-6-live-saves).

An app may log a message without a newline or announce a different listener. Use a fresh marker per child so only the matching loopback announcement from the shared server switches the proxy. The development CLI and app need a matching readiness convention. `go tool tram dev` uses the version pinned in the app module. The standalone server's public output stays unchanged.

## D50. Name records in the test session

**Update.** Browsers in the same test app [share named records](#d114-keep-two-people-signed-in-to-one-test-app).

**Confirmed on SQLite and PostgreSQL.** Extend [D14](#d14-d6-tests-and-fixtures) and [D18](#d18-test-isolation). The blog and an independently written controller test both failed to compile at `s.Fixtures()`. The intended call is `post := s.Fixtures().Post("first")`. Its result is a normal `models.Post`, including the app's methods and associations.

Use a first-party helper built on Go generics and the existing test session. Derive the typed fixture sets from the schema in the app's test adapter. Seed editable, named values as ordinary Go in the app's `apptest` package. Create a record on first use through the same typed query and validation as a controller. A second lookup in the same session returns the original record. A different session starts empty. A misspelled name or a rejected value must fail the test at its caller.

An untyped fixture file would require another schema mapper. Eagerly populating every test would hide assumptions about empty tables. A process-wide cache could leak records across tests. Typed fixture definitions cost a small Go method per model. Generation and migration never need to load them, so stale definitions can be repaired after regeneration at the line the Go compiler reports. Follows from sections 2–4, 6, 8 and 10 and invariants 1–3, 5–7 and 9.

The [adapter](blog/apptest/app_gen.go) embeds the framework session. Code needing the underlying pointer can use `s.Session`. [The blog](blog/app/controllers/comments_test.go) loads a comment before or after its parent in parallel sessions. [The scaffold test](internal/project/scaffold_test.go) exercises an edited fixture, a broken definition during migration and a helpful failure for an unknown name or invalid value. Each nested fixture uses the parent's `"first"` entry by default. Its [editable method](blog/apptest/comment_fixtures.go) names that relationship directly.

## D51. Retire the compiled view with its HTML source

**Confirmed in a disposable blog.** Extend [D22](#d22-generator-ownership), [D34](#d34-regeneration-inputs-and-ownership) and [D49](#d49-keep-the-development-address-open-through-a-bad-save). A file rename from `show.html` to `article.html` left two implementations of `Show` in the same package. Deleting the source entirely left a working page in the executable. A successful regeneration must reflect the views that exist now.

Read the view directories explicitly so a read error cannot look like an absent source. Only retire a regular sibling in its original package with Tram's exact generated header and the matching source line marker. A filename suffix alone could match user code or a different tool. A manifest would add a second source of truth. Recheck the candidate's contents and the source's absence immediately before removing it, after successful generation. Refuse ambiguous replacements and linked paths. A full package move needs only the HTML sources. Keep existing generated files in their original package until regeneration.

[The tests](internal/generate/stale_test.go) cover deletion, rename, cancellation, invalid input, mixed-case extensions, moved outputs, unrelated files, links and concurrent changes. A generation pass spans multiple filesystem operations. Another save or a retry can still be necessary if the tree changes during that pass. Follows from sections 2, 4 and 9 and invariants 2, 3, 8 and 9.

The independent [live check](internal/check/watchloop.go) reproduced the original duplicate `Index` declaration. It renames the source and edits a heading, verifies the result, then deletes the file. The controller must report `undefined: posts.Index` while the previous page remains usable. Restoring the file with another heading must update the same address.

## D52. Give Phase 2 an executable finish line

**Confirmed by Drew, 2026-12-11.** Section 8 requires an acceptance benchmark to move between phases. Section 10 described only Phase 1. Drew approved [section 11](VISION.md#11-phase-2-acceptance-in-the-blog) to exercise identity, attachments, durable notifications, scheduled work, previews and test isolation together in the same blog. Keep the existing Phase 1 checks. Passing the individual subsystem tests alone would miss failures at their boundaries. Phase 3 waits for the complete workflow on both databases.

## D53. Commit a comment and its notification together

**Confirmed on both databases for the first slice of [section 11](VISION.md#11-phase-2-acceptance-in-the-blog).** Show a new reply in the blog and a notification in a local development inbox. A failed write must leave neither a comment nor a job. A saved reply can survive stopping the server before delivery. The deployed binary must be able to process that same work after a restart. Keep the controller's enqueue explicit and test the actual message in an isolated session.

Start with the standard library for SQL transactions, the HTTP preview and the app test fake. Use a first-party message type and method for delivery. For a persistent worker pool, first try wrapping [River](https://riverqueue.com/docs/transactional-enqueueing). The library has [database/sql adapters](https://riverqueue.com/docs/database-drivers) and documents [experimental SQLite support](https://riverqueue.com/docs/sqlite). Verify both engines, transaction rollback, migrations, driver compatibility, cgo-free builds and live edit budgets before depending on it. A channel alone loses pending work on restart. Building a worker ourselves makes us responsible for concurrency, retry and crash recovery. Choose that only if a wrapped implementation breaks a Tram guarantee. Keep any service-specific types behind the framework. Follows from sections 3, 4, 6, 8 and 11 and invariants 1 and 3–10.

**Result.** Both alternatives delivered a reply after a process restart on SQLite and PostgreSQL. The River version missed the Linux budget during the trial. A repeat passed. In a later [matched comparison](DEV_LOOP.md#choosing-the-notification-queue) the SQL version stayed close to the original app. River added 89 packages and 8.8 MB over SQL and used more of the one-second budget on every comparison. Keep the existing drivers and use a narrow [SQL queue](jobs/queue.go). We own the retry policy, concurrency tests and schema upgrades. Reconsider a wrapped worker if it meets the edit budget as the app grows.

## D54. Pass the transaction to the same model methods

See [D209](#d209-read-the-new-record-before-committing) for a generated insert with or without a caller’s transaction.

See [D145](#d145-start-a-sqlite-write-before-the-first-read) for a read-only snapshot and when a SQLite transaction reserves the writer.

See [starting a transaction outside a request](#keep-the-transaction-and-its-database-together) for the later worker and test changes.

**Extends [D20](#d20-query-context).** The [comments controller](blog/app/controllers/comments.go) calls `post.Comments().Create(tx, params)` followed by `mailers.CommentNotification(post, comment).DeliverLater(tx)` in one callback. The handler sends the HTTP response after commit. A background enqueue after commit could lose a notification. Mail sent inside a database transaction can escape a rollback and holds a connection across the network.

Use [database/sql](https://pkg.go.dev/database/sql#DB.BeginTx) for transaction lifetime. The original `DB() *sql.DB` contract excluded transactions. Use the three query methods common to a pool and a transaction in [db.Executor](db/db.go). Code implementing its own `db.Context` needs the new return type. Existing generated query calls stay the same. Passing a request to a nested enqueue used to block SQLite and could commit separately on PostgreSQL. [app.Context](app/transaction.go) rejects nested transactions and enqueues with guidance to use `tx`. A fresh query on the request joins its active transaction. Keep the callback sequential, and never reuse a connection captured before it.

Use a private table in each test's isolated database to record messages and exercise real rollback without workers or SMTP. Removing the transaction from the blog still returned HTTP 500 when enqueue failed. [The controller test](blog/app/controllers/comments_test.go) caught the extra reply on both engines. Follows from sections 3, 4 and 11 and invariants 1, 5–7 and 9.

## D55. Separate preview and delivery

**Confirmed locally.** The [app mailer](blog/app/mailers/comments.go) returns a [plain text message](mail/message.go). Queue its validated values so a later edit to the post cannot change a pending email. Choose the destination at enqueue time. Development work can only go to the preview. A later deployment sharing that database cannot send it. The reverse would expose deployed mail to a development browser. An in-memory switch at delivery time alone would allow both mistakes.

[The worker](jobs/serve.go) enables the escaped, in-memory preview only when the development CLI has bound a loopback listener. Check the request host as well. Discard the oldest message after 50. Rebuilding clears the displayed inbox. All development modes ignore SMTP configuration. Deployment leaves mail pending without configuration and rejects partial configuration at startup.

Use the standard [SMTP client](https://pkg.go.dev/net/smtp#Client.StartTLS) behind a first-party sender. Support STARTTLS with server verification and optional credentials, with a cleartext exception only for anonymous loopback IPs. Keep credentials and message contents out of errors. The [SMTP tests](mail/smtp_test.go) use a private test certificate and local connections. The [independent process check](internal/check/notifications.go) starts a loopback receiver only after the first binary has exited. It also checks the preview while the receiver is listening. Follows from sections 4, 6 and 11 and invariants 4–7, 9 and 10.

## D56. Give pending deliveries a recoverable claim

**Confirmed on both engines.** Install [the private queue](jobs/schema.go) explicitly in the app's deployment and development migration entry points. Reserve `tram:` migration versions. Record ownership in the migration transaction, reject a pre-existing table and omit the exact owned table from model generation. Filtering tables by a general name prefix would hide valid models. The leading underscore lies outside the app migration DSL. Rerun `tram db:migrate` or the deployed binary's `migrate` command before booting an upgraded app. Both entry points can install the table without importing controllers.

One in-process worker claims a due message with a conditional update using database time. It releases the connection before sending. A 60-second lease exceeds the 30-second send limit. A stale completion cannot change a newer attempt. Failures retry with exponential delays capped at 1,024 seconds. The guarantee is at least once when a worker and responsive receiver are available. A process exit after SMTP accepts the message but before the database records success can produce a duplicate. The [queue tests](jobs/queue_test.go) exercise claims, expiry, retries and rollback. Scheduled app jobs and a wider worker pool remain separate work. Follows from sections 4, 8 and 11 and invariants 3–6 and 9.

**Text and mail.** A post title containing NUL went through on SQLite and failed at the database on PostgreSQL. A later valid reply to that SQLite post failed because the title could not go in the email. A text field should be portable across both databases. Keep [D40](#d40-validate-create-parameters-in-the-model-package) for domain rules. [Generated writes](internal/generate/model.go.tmpl) then validate each text value for valid UTF-8 and absence of NUL. Return HTTP 422 on either database before insertion. Run `tram generate` to update older generated models. Preserve previous rows byte for byte and use replacement characters for unreadable bytes only in the [outgoing title](blog/app/mailers/comments.go). [Regression tests](blog/app/mailers/comments_test.go) exercise an actual reply to a legacy post. Follows from invariants 6, 7 and 9.

[D117](#d117-keep-replies-and-ready-mail-moving) stops the worker after it sends a message body, before the mail server accepts it. It checks whether other mail and replies can continue.

### When the sender stops after acceptance

For services that can recognize retries, see [D213](#d213-keep-a-delivery-key-with-queued-mail).

**Confirmed in the blog.** A guest can retry a [saved reply](#d150-keep-one-guest-reply-when-the-redirect-is-lost) without creating a second notification. A relay can still accept that one notification twice. Deleting the queue entry before sending could lose it instead. Keep [the recoverable claim](#d56-give-pending-deliveries-a-recoverable-claim). Check saved replies, mail accepted by the relay and the surviving queue separately.

[Stop the sender](REFERENCE.md#lose-a-sender-after-the-relay-accepts-mail) after the relay answers `250` and receives `QUIT`. That proves the sender heard the answer. Withhold `221` to stop the process before [the call returns](mail/smtp.go). The surviving process delivered Quiet’s notification while Busy’s reservation was still active. It reclaimed the same row on attempt two. In a separate trial, dropping the connection at the same point with the sender still running left no pending mail. See [D117](#d117-keep-replies-and-ready-mail-moving) for a stop before acceptance. Follows from sections 5, 11 and 13.

### Retry mail after an interrupted read

**Decision.** Keep the [SMTP reservation](jobs/queue.go) provisional until the worker has read the whole message. Commit the 60-second lease before contacting the receiver. A failed read rolls the update back. When rollback succeeds, another worker can try on its next poll. Before this change, a worker could reserve a message, time out reading the result and leave it unavailable for a minute without attempting delivery.

**Cost.** Both engines check whether the queue has work before opening a transaction. An idle poll needs one read. On an active SMTP delivery, PostgreSQL gains a read and both engines gain an explicit begin and commit. [Preview](#d85-avoid-a-second-commit-for-a-local-mail-preview) keeps its own transaction. No database connection stays open for network delivery. Selecting an ID in the first read would let two workers pursue the same message and overlook a second due one. The conditional update chooses the earliest eligible message again.

**Recovery.** [Tests](jobs/claim_test.go) stop a read, reject a commit and interleave two workers. A separate test with a local mail receiver interrupted the read of the blog’s queued reply notification on each database. The old worker advanced the attempt and deferred delivery. The updated code left the attempt and due time unchanged. A replacement reached the receiver within two seconds. A second worker did not send another copy. After stopping a worker with an open SMTP connection, recovery took about a minute on both engines.

**Limits.** A commit with an uncertain outcome may leave the lease in place. An acknowledgement timeout after the receiver accepts the message can still result in a duplicate. [D56](#d56-give-pending-deliveries-a-recoverable-claim) still promises at least one delivery under its stated conditions. There is no schema change. Switching back restores the earlier delay on an interrupted read. Follows sections 4, 8 and 11.

## D57. Exercise Tram from a separate app

**Confirmed by Drew, 2026-12-11.** [Section 4](VISION.md#4-the-reference-app-the-golden-path-executable) now keeps the reference blog beside the framework and requires an independent installation, deployment and upgrade before a public release. The blog can change in the same commit as its generator. A separate app can tell us what happens to someone still using yesterday's generated code.

A disposable outside app installed the CLI from a local Go module proxy, saved a post using `24302d0`, then updated its module to `81760e2`. The post survived the restart. Both versions had local test labels. Installing the same second commit by its [Go pseudo-version](https://go.dev/ref/mod#pseudo-versions) succeeded, but `tram new journal` then required a checkout. The blog and the section 10 benchmark had both passed because they use a local replacement. Keep those checks. Exercise the installed CLI separately.

The test used local copies of real revisions on SQLite. It did not publish a module, create an outside repository, test access to a private Git server or authorize a release. The release check still needs a real app and a candidate that developers can install. Follows from sections 3, 4 and 10 and invariants 2–4 and 9.

**Direction approved by Drew.** [Section 1](VISION.md#1-north-star) adds two things the installed CLI cannot demonstrate. An agent arriving without project history should be able to make and explain a verified change. An existing Rails team should be able to move one feature and reverse that decision. A new app alone has no old links, historical data or existing access rules to preserve. Start the [proposed experiment](NEXT.md#which-app-goes-where) with an existing workflow and recorded behavior. Keep the choice of migration tools open.

**[Installed CLI](internal/project/new.go).** A local VCS build can also carry a pseudo-version. Trust a downloaded module's build metadata with its checksum, keep checkout builds on their local replacement and reject a VCS-only pseudo-version when no checkout is available. Inferring a dependency from a module cache path makes an app depend on one machine. Test both the source path and the recorded module in [TestFramework](internal/project/new_test.go).

**[Consumer check](internal/check/consumer.go).** Package this revision twice under synthetic versions in a temporary file proxy. Install the first into an isolated cache, generate the app and verify the module recorded in each built executable. Update the module, scaffold a new resource, migrate and check the original post and reply at the same URL. The new resource exercises an actual migration. Building from the current checkout keeps this test runnable from a shallow source archive. They cannot establish compatibility between real releases. Run it on both databases alongside the blog.

**Upgrade with a new dependency.** A separate journal installed the private CLI at `5d6616f`. A maintainer generated the app, protected publishing and left its first notice public. A second maintainer upgraded to `692f08f`, added one public text attachment per post and saved a file on the second notice. A third maintainer received only this app, the previous deployment, the guide and a new private commit. The app had its own Git history and no local replacement for Tram.

The documented upgrade to `c7b4135` failed. `go get` succeeded but `db:migrate` stopped before changing SQLite. The new app package needed a checksum for `github.com/coder/websocket`. Updating just `cmd/tram` failed the same way. Targeting `app` worked for that dependency. Use [`go mod tidy` before starting the upgraded tool](REFERENCE.md#upgrade-an-installed-app) so the maintainer can follow one recipe without knowing which package changed. Run it again after generation.

The two original test archives had identical imports. Give the second CLI in the [consumer check](internal/check/consumer.go) an extra import from the existing browser test dependencies. Check for the new module checksum in the upgraded app and its absence in the first version. Without the first tidy the upgraded tool failed at the first scaffold. Keep the real CLI free of the test dependency.

**Local deployment and reversal.** The repaired journal pinned `v0.0.0-20261212041319-c7b4135dd10b`. Only `go.mod`, `go.sum` and the generated Dockerfile changed. Back up the stopped SQLite database and `var/storage` together. Restore them to a fresh volume for the unprivileged image user. Migrate the copy with the new binary. Serve the old links, check the file byte for byte and check both guest denial and the original login. That login published a third notice. A replacement container and the previous binary on a separate copy still read all three. Restoring the backup to another volume recovered the two original notices, session and file. An empty volume had no notices or active session. The data passed SQLite integrity and foreign key checks.

The local HTTP probe ran inside the container’s network namespace. This shows a return to a previous binary on compatible data. It tests neither a schema downgrade nor a public endpoint. Actual releases, a hosted restore and a separately maintained application are still open. Follows from sections 1 and 4 and invariants 3, 4 and 9.

**A fourth installed version.** A new maintainer received a copy of that three-post journal, its stopped data and the candidate with first-migration checks (`b915edd`). A private fetch resolved to `v0.0.0-20261212045529-b915edd6828f` with no framework checkout. Only `go.mod` and `go.sum` changed. On an unrelated SQLite file the upgraded CLI and new binary each exited with a missing-history error. The file bytes and app tree stayed identical.

On a copy of the right database the pinned CLI succeeded. The app tests passed. Migrating and replacing the local container preserved the three original posts and links, guest restrictions, saved login and file contents. The earlier executable could read the resulting data. This exercised an already tracked database with no new app migrations. [D61](#protect-the-existing-database-on-first-migration) covers the separate upgrade test with a pending migration on both engines. All four installed versions were private commits. None was a release.

### Start without a checkout

**Confirmed on Linux.** A fresh maintainer could follow the generated app guide but had to work out how to get Tram in the first place. The [quick start](REFERENCE.md#start-from-an-empty-directory) runs the CLI with a version the first time. Tram records the selected dependency in the new app. The next command uses `go tool tram` from that app. An installed CLI is still useful for creating several apps. A checkout build deliberately follows local edits through a module replacement. Keep all three paths, with one runnable example first.

The trial covered Go 1.26.12 and 1.27.5. With no `tram` executable on the path, a new maintainer created a blog, scaffolded posts and comments and ran its tests on SQLite. In Chrome a reply appeared once in the same frame without a reload. Refreshing confirmed it had been saved. In another directory a parent `go.work` hid the generated app’s tool. Setting `GOWORK=off` for that shell let the same app continue without regeneration or changes to the workspace.

On one public proxy, the query for the latest version returned [an earlier merge](https://github.com/tramhq/tram/commit/0b3aca23ecbd2ae43ebc41b73f96910032c588cc) and the query for main returned [an older one](https://github.com/tramhq/tram/commit/733db4d6b40585d2474d45d0dd108c93e64952ea). The [full commit ID](https://github.com/tramhq/tram/commit/fa01230f1a6ef9f96193171fe6d2bf37b1ec5fbf) resolved to the intended dependency with both `go run` and `go install`. Check the version in the app before attributing a result to a particular change.

**Which command will a new maintainer find?** With the install instructions folded away, the first reader chose the long command despite wanting `tram new`. Show both on the [landing page](README.md#quick-start). A fresh reader chose `tram new readinglist` before opening any links. The app then passed its tests and saved a book in Chrome with no installed CLI on the next maintainer’s path.

**Can `tram` follow the app?** [Rails looks for the app’s own command](https://github.com/rails/rails/blob/main/railties/lib/rails/app_loader.rb). Start an app with [a newer Tram](https://github.com/tramhq/tram/commit/2e1068e14aad26b5dee1f8030b589a84601d62c6). In the new app run `go tool tram generate scaffold Book title:string` and `go tool tram db:migrate`. Put [an older executable](https://github.com/tramhq/tram/commit/192534807cd032d300a20fa7d26330c1c4726b90) on `PATH` and run `tram generate --check`. The old command rejected the schema. A parent workspace selecting the older checkout reproduced the failure even with `go tool tram`. [Using the app’s module](REFERENCE.md#start-from-an-empty-directory) restored the check.

In a Linux prototype the installed command found the app tool even with a broken controller. Resolving the tool again inside the app raised the median time for `go tool tram routes` from 155 to 359 ms over five warm runs in the blog with Go 1.27.5. A separate launcher avoided that extra lookup but added another install path. Keep the [app’s pin](#d44-start-an-independent-app-from-the-cli) and the no-install path. A future `tram` command should honor both, explain which version runs and avoid silently switching databases from a subdirectory.

**Can the next maintainer upgrade it?** A separate Field Notes app pinned [an untagged commit](https://github.com/tramhq/tram/commit/edb4a1b7c673f51d2c43f00a7b4e310c74ac01b5) and stored two posts with different text files. A second maintainer upgraded a copy to [the attachment checker](https://github.com/tramhq/tram/commit/34d69c61ca1eac493b0b67523a6117fbc57fcfa0). The app diff was `go.mod`, `go.sum` and a small `cmd/check/main.go`. [Its own check](REFERENCE.md#match-each-attachment-to-its-post) used the same local storage and model method as the app. On a separate SQLite restore, trading the associations left both files valid but changed the fingerprint.

On SQLite and PostgreSQL the newer binary published a third post and file. The earlier binary read all three and published a fourth. The new binary then read all four titles, bodies, links, filenames and original bytes. The fingerprint changed with each addition and stayed the same across switches. These local deployments used clean restores, sequential requests, public forms and stopped writers during replacement. They did not cover a schema downgrade, mixed versions serving at once, a hosted service or a release candidate. This extends D57 under sections 1, 3 and 4.

### Rehearse an upgrade and restore

On Linux, anonymous installs of [the opening public revision](https://github.com/tramhq/tram/commit/bd089bed84c58f7926116f703c0e403312ff4b28) and [a later merge](https://github.com/tramhq/tram/commit/733db4d6b40585d2474d45d0dd108c93e64952ea) worked without a framework checkout. On both databases the earlier binary wrote a fourth post after the newer one wrote a third. Backups taken before and after the upgrade restored the expected posts, sessions, links and file bytes. Follow the [tested order](REFERENCE.md#upgrade-an-installed-app).

In a separate rehearsal, Field Notes used [one public commit](https://github.com/tramhq/tram/commit/edb4a1b7c673f51d2c43f00a7b4e310c74ac01b5) and [a later one](https://github.com/tramhq/tram/commit/b329696b782899ec2a3f202bb36031b8274ff1a2) on two clean Linux VMs. Two signed-in authors published one post each with a private file. After a restart we transferred a stopped SQLite backup and both objects to a fresh disk. The client kept its cookies separately. The destination ran the old binary, upgraded, rolled back and upgraded again. Both links, sessions, assets and downloads survived. Guests got 401 on the files and the wrong signed-in user got 403. Removing one file or changing one byte broke only that download.

The app ran unprivileged on loopback without a checkout in either VM. Field Notes chose private attachments. The reference blog has public downloads. PostgreSQL passed a separate local restore using a database dump. These were untagged commits. The exercises did not cover a public endpoint or a release candidate. The [release requirement](VISION.md#4-the-reference-app-the-golden-path-executable) remains open.

## D58. Run the editor's digest on a schedule

See [D148](#d148-accept-a-job-without-a-recurring-schedule) for the same digest triggered by publishing.

**Update.** [D123](#d123-test-a-job-while-a-page-is-broken) isolates the digest tests from web edits. [D124](#d124-retire-a-schedule-after-the-last-accepted-run) finishes pending work before removing the handler. [D125](#d125-leave-another-versions-jobs-in-place) changes how a worker finds eligible jobs. [D127](#d127-keep-unrelated-schedules-moving) keeps unrelated schedules moving.

**Confirmed locally on both databases.** Schedule a short job that queues an editor's activity summary in the same application as replies. Use the local preview to try the schedule before configuring SMTP. Tests queue, inspect and run this job without a clock, worker or real delivery. The deployed binary runs without HTTP requests and coordinates with a second copy using the same database.

Extend the first-party SQL worker from D53 and D56. Use standard Go time and wrap the [cron schedule parser](https://pkg.go.dev/github.com/robfig/cron/v3#ParseStandard) to get the next occurrence. The standard library has no calendar expression parser. Implementing one in Tram would own a second language. A separate scheduler process would break single-binary deployment. An independent timer in each process could run the same digest twice. Keep occurrence ownership and committed work together in the database and let a small pool handle durable tasks. Verify cancellation, restart, contention, rollback and the edit budget on the real app. Keep calendar and third-party types out of app code. Follows from sections 3, 4, 6, 8 and 11 and invariants 1–9.

The [app job](blog/app/jobs/digest.go) names the transaction. Its [boot call](blog/main.go) binds that name to one schedule. Parse five UTC fields or a descriptor at boot. Reject ambiguous wildcard ranges, empty list items and fractional or subsecond intervals. The last app instance to install a changed expression sets the new deadline. Two versions using the same name must have compatible handlers. Keep unknown jobs pending so an older app cannot discard work it does not recognize.

The [scheduler](jobs/cron.go) advances the database deadline and enqueues the occurrence together. Give a name at most one outstanding scheduled job. Coalesce missed ticks after downtime. An explicit `PerformLater` creates its own row. [Two workers](jobs/worker.go) claim short database jobs, run the action and remove the row in one transaction. A callback must respect its context and keep external effects in a queue. SMTP runs separately under D56. The isolated [test helper](apptest/jobs.go) runs the supplied handler and checks counts and rollback. Only [the process check](internal/check/scheduled.go) verifies registration, clock and delivery together. It required two spaced summaries after restarting the same binary with no web requests. Before this change only the reply arrived.

A stale worker could select a job before a schedule edit, wait for the writer and run an obsolete handler. Check the schedule again under the lock. A failed commit can undo retry bookkeeping along with the action. After rollback record a delay only if the same row and attempt still exist. Otherwise one bad job can starve unrelated work, or a delayed retry can overwrite a later completion. See [the failure tests](jobs/worker_test.go) and [the competing scheduler tests](jobs/cron_test.go). Upgrade previously installed mail queues with the usual migration command.

[JournalActivity](blog/app/models/activity.go) returns the two counts and newest title with one fixed SQL statement. Loading every comment to count it scales with the journal. Generating a general query language around one aggregate would settle [D31](#d31-the-query-surface) prematurely. Keep the query in an ordinary typed model helper and test it through the [digest](blog/app/jobs/digest_test.go) on both engines. Its SQL is checked at execution. A schema rename will require updating the helper.

## D59. Let an author sign in and publish

**Confirmed on both databases for [section 11](VISION.md#11-phase-2-acceptance-in-the-blog).** Keep reading and replies public in the blog. Require an author to publish. The visible byline remains editable. Ownership comes only from a valid session. An existing post without an owner stays readable. A stranger must never be able to claim it by copying the byline or posting an author ID. Keep the freshly generated Phase 1 blog usable without authentication.

Write the sign-in and sign-out forms and the protected post controller in the app first. Use explicit permitted fields for forms that have no backing table. A password is an input to verification. It has no place in a generated database model or fixture. Keep the role of the [router declaration](blog/config/routes.go) and the independent migration command. An additive string column can store a stable opaque account ID without exposing the accounts table in model generation. Check access before rendering protected controls and again on the write. The database cannot enforce an ownership foreign key on this column. The first version has no account deletion.

Use standard Go for random tokens, hashing session identifiers, comparing verifiers, SQL transactions and HTTP cookies. Wrap [Argon2id](https://pkg.go.dev/golang.org/x/crypto/argon2#IDKey) for password storage and [terminal password input](https://pkg.go.dev/golang.org/x/term#ReadPassword) for creating the first account. Keep login throttling, session expiry, distinct deployment and development credentials, sign-out, browser form protection and the test helpers behind first-party contracts. An external identity provider or a second session service would compromise local setup. Browser-held identity claims complicate immediate revocation. Verify both engines, the static binary, upgrade from existing data, race tests and the live edit budget before accepting the design.

Use the [OWASP password storage guidance](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), [session guidance](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html), [form protection guidance](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html) and [NIST password guidance](https://pages.nist.gov/800-63-4/sp800-63b.html) as design inputs. Keep [D37](#d37-browser-forgery-protection) on all routes. Require a form token for login and for writes that depend on the signed-in session. Use a fresh session after login. Keep authentication material out of URLs, logs and command arguments. Password recovery and generator parity need their own executable checks. Follows from sections 2–6, 8 and 11 and invariants 1–10.

**Forms.** `Form: true` in the route lets a controller accept its own parameter type without adding an app table. [D179](#d179-give-a-form-its-own-fields) also allows a form to share a name with a table. Keep the explicit permitted fields. When the list is empty, [sign-out](blog/app/controllers/sign_outs.go) takes only the context. An early version required an empty struct and an unused argument. Generate the router from the route declaration even with stale controllers. Keep [system schemas](blog/db/setup/setup.go) in a package shared by both migration commands and the app test adapter. This avoids importing the whole app in order to repair it.

**Credentials.** Store an Argon2id verifier with an independent salt for each password. Limit hashing to two operations at once. An account and its attempt count belong to one mode. Sign-in locks the account and checks that the salt is still the one just verified. Otherwise a password changed during hashing could still create a session using the old password. [The auth tests](auth/auth_test.go) reproduced the stale sign-in on both engines. Rotate sessions under that lock. Cookies are HTTP-only and SameSite Lax. Use a Secure host cookie except for local loopback HTTP. Login and write form tokens are separate. Check the login token before signing in and use `auth.Require` on a protected write. Anonymous comments carry no account authority and use D37. The posting controller copies only the server's account ID into the model.

**Proof.** Before this change a guest could publish with a supplied byline and author ID. [The deployed check](internal/check/authors.go) saw a 303. It now requires 401, publishes through Chrome, verifies ownership, signs out and proves a saved cookie no longer grants access. [Fixture sign-in](apptest/authtest/account.go) uses the real controller. Use the [HTML tokenizer](https://pkg.go.dev/golang.org/x/net/html#Tokenizer) in tests because an exact string match broke when a view author reordered attributes. Session helpers supply tokens on subsequent writes. Browser checks still submit the actual rendered controls.

**Upgrade trial.** Two local static binaries ran against each database, starting at `94804f0` and upgrading to `63f8339`. A legacy post and its reply survived the migration. The author signed in, the migration ran again, the same session published, and a signed-out reader replied to both posts. The old binary then served both stories and discussions behind a proxy allowing only GET and HEAD. It still offered guest publishing and ran its scheduler. Keep writes away from that binary. After a forward restart each database held two posts, three replies, three pending notifications, one account and no live sessions. No schema downgrade, production routing or live delivery was involved.

## D60. Recover an account by email

**Verified locally on both engines for [section 11](VISION.md#11-phase-2-acceptance-in-the-blog).** Start at the blog's sign-in page. Ask for the account address. A visitor gets the same instructions whether or not the address matches. Paste the code from the email in the requesting browser, enter and confirm a new password, then sign in again. Every existing session for that account ends. The owner receives a separate confirmation. Development uses its own accounts and the local inbox.

Use the first-party [auth](auth/) and [mail](mail/) contracts with standard Go randomness, HMAC and SQL transactions, and reuse D59 password verification. A bearer link is easy to click, but needs a trusted app URL and puts a secret in a URL. The deployed queue holds the message until delivery. Bind a short-lived random code to the requesting browser so the stored email alone cannot finish a reset. The extra paste and same-browser requirement are the cost. Use the [OWASP guidance on password recovery](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html) as a design input. Keep passwords, codes and credentials out of URLs and diagnostics.

Prove the old app lacks recovery first. Check rate limiting, invalid or expired codes, single use, cross-browser and development isolation, independent accounts, failure rollback and concurrent changes on both databases. Replace the password, consume the code, revoke sessions and queue the confirmation in one transaction. A sign-in that verified the previous password must not finish after the change. Use a first-party test mailbox and separately perform the workflow through the running app. Follows from sections 1, 3, 4, 6, 8 and 11 and invariants 3–7, 9 and 10.

**[Implementation](auth/reset.go).** Give the browser an HTTP-only cookie for the recovery window, separate from the login token. Store a keyed digest and expiry in the private schema. A request after the one-minute cooldown can replace the code. The browser receives the same instructions for unknown addresses, throttled requests and queue failures. The database work can take different amounts of time. A failure to enqueue rolls back issuance and logs a generic error. The queued message contains the code until delivery. The cookie is also needed. A code can expire in the queue.

A login form open for nine minutes could expire a minute after the code was sent. [An independent check](blog/internal/router/recovery_test.go) found that the valid code led to a bare HTTP 403. Keep that status and render a new form with a fresh token so the visitor can enter the same code. Clear credentials on every retry. After a successful reset a one-minute cookie scoped to the sign-in path shows a fixed notice on the next visit. It confers no identity or authority.

The old blog failed at the missing recovery link. [Chrome](internal/check/recovery.go) exercises the real standalone app and local SMTP receiver. [App tests](blog/app/controllers/passwords_test.go) use ordered mailbox snapshots. [Framework tests](auth/reset_test.go) cover expiration, delayed sign-in, isolation, rollback and simultaneous changes. [The upgrade check](auth/upgrade_test.go) keeps a pending code through a second migration.

## D61. Compare a moved read with the old Rails behavior

**Local experiment.** [Section 1](VISION.md#1-north-star) asks whether an agent arriving without the original discussion can change an app and show a person what happened. Start with one read. An old bookmark should still work after a move. An unlisted chapter should stay hidden. An editor who stayed in Rails should be able to take a chapter offline while Tram is serving it. Returning reads to Rails should keep that edit. [Section 4's release trial](VISION.md#4-the-reference-app-the-golden-path-executable) is a separate promise.

The **baseline** used real Rails routing, controller rendering and Active Record on invented SQLite data. One agent recorded a small library with a subscription, two books and three chapters. A fresh agent got that fixture, the README and a CLI installed from an isolated module proxy at the source from PR 9. It received no framework checkout or design discussion. An independent reader then extended the checks.

The starter missed every case. The first implementation matched 12 responses covering a public chapter, a draft, a missing chapter and the wrong book before and after two Rails writes. Yet the old `.html` and trailing-slash links returned 404. Removing the publication condition in a test copy exposed a draft. The reader's own tests passed and the comparison with Rails failed. Add the old links, the other book as a positive control and a direct assertion about publication. The revised reader matched 20 URLs before the edit, after it, after withdrawal and after republication. Stop the reader and repeat all 20 in Rails before and after another withdrawal and republication. The schema, Rails migration records, IDs and unrelated rows stayed unchanged.

**Cost.** Tram's server and compiled HTML handled the response. The app still had to use Go's HTTP router for two named path segments, open the SQLite driver directly in read-only mode and keep an unused starter route for generation. Ordinary typed resource routes assume integer IDs. Starting a new schema would avoid these issues by discarding the very history we want to keep. Never use a migration command to discover a foreign schema. [The original command](db/migrate.go) could write before finding an incompatible column. Start with explicit, scoped reads. A general Rails importer would assume more than we have checked.

Keep this an [opt-in comparison](internal/check/testdata/rails/) using synthetic data. The reference blog continues to define everyday app code. The experiment covers selected fields and access at one route. It leaves production traffic switching, existing sign-in sessions, file links, write ownership, PostgreSQL and full HTTP compatibility open. It adds no Ruby dependency to the framework or normal tests. Follows from sections 1, 4, 6 and 9 and invariants 1–4, 9 and 10.

### Protect the existing database on first migration

[D215](#d215-check-the-first-app-migration-after-installing-jobs) supersedes the rule below for a database with ordinary tables and only framework versions.

**Approved by Drew in [invariant 10](VISION.md#5-architectural-invariants).** A developer trying out the blog can leave the old application's `DATABASE_URL` in the shell. Running a first migration against a synthetic Rails library on either engine added twelve tables before the CLI reported an unsupported column. The deployed binary did not need a schema dump and reported success. A different example with an existing `posts` table failed but still acquired an empty migration table. A compatible `labels` table silently became a generated model. These probes ran on disposable copies. The original text survived.

**Choice.** Check before the first write in the migration path shared by `go tool tram db:migrate` and the deployed `migrate` command. Use the database catalogs and the local Tram migration history. Stop on existing application tables without recorded Tram history. An empty tracking table alone is safe to retry. With existing app tables an empty tracking table is no evidence of a migration. Reject an invalid tracker or an ambiguous target. Do not borrow another PostgreSQL schema’s history. Start a new app in its own empty database or schema, or restore its actual history from backup. Keep the read-only chapter experiment independent of migration commands.

Recognizing Rails by its table names would miss the ordinary table. Looking only at column types would accept that table and would come too late to prevent writes. A table name alone would accept a marker left by a failed first attempt. The tradeoff is that intentionally sharing an untracked database also stops. This check cannot tell two Tram apps apart or undo changes already committed. An existing app still needs its own credentials and a verified backup. Follows from sections 1, 4, 6 and 9 and invariants 3, 5, 6, 9 and 10.

**How it works.** Both paths call [`db.Migrate`](db/migrate.go). Inspect the target before applying versions, installing system tables, dumping or regenerating. On SQLite ignore only engine tables and check the tracker in the main file. On PostgreSQL require a single application schema on the effective search path. Otherwise even an app with its own tracker could alter a table found only in a second schema. This can require a narrower search path on an existing installation. Keep the schema and connection settings stable during migration. The low-level `db.Apply` caller owns its database.

A usable history has the expected version column and key with at least one recorded version. Check the stored values too. A blank, null or binary value must not make a database look tracked. Reject invalid text when registering a migration for execution so the next invocation can still read the history. Versions installed by the framework count. The existing jobs, cache and attachment collision tests now start with simulated prior history so they keep reaching their own checks.

**Evidence.** Before the fix the blog's [two commands](internal/check/refusal.go) both wrote tables on SQLite and PostgreSQL. The CLI also changed the schema dump and generated files. With the fix, all four invocations reported missing history. The catalog, one original row, dump and generated files stayed unchanged. A separate review reproduced 9 unsafe SQLite cases and 13 PostgreSQL cases on the old version. The new [catalog checks](db/target_test.go) also cover a failed first migration followed by a repair and another version. Recorded versions establish history only. They cannot prove who made it.

In a separate rehearsal, recreate the old library schema and a variant with a conflicting `posts` table. The two commands on two databases refused all eight attempts. Rails metadata, rows, sequences, dump and 15 generated files stayed intact. No Tram marker appeared. Four positive controls built the blog with its first two migrations, saved a post and comment and applied the third migration with each command on each database. Both original records survived. The post had no assigned owner. Only the CLI refreshed the dump. This used synthetic tables and the current program with a version omitted for setup. The [actual Rails reader](internal/check/testdata/rails/) never needs the commands.

### Keep the schema dump separate from the database

**Where the data went.** The second argument of [`db.Migrate`](db/migrate.go) names a replaceable JSON file. The database comes from `DATABASE_URL`. On disposable copies at `553b890`, `db.Migrate(ctx, "archive.sqlite3")` returned success, replaced an unrelated database with three bytes and created the default database. Giving it the selected database as output replaced that database too. In the blog, directing `DATABASE_URL` to a tracked database at `db/schema.json` replaced 126,976 bytes including a post with 1,586 bytes of JSON. Even `generate --check` passed. The migration history check did its job on the input. It had nothing to say about the output.

**Decision.** Keep the [generator](blog/cmd/migrate/main.go) and the [deployed binary](blog/main.go) on one migration API. A caller supplies a distinct dump file for generation or the empty string for deployment. [Check the paths](db/output.go) before opening SQLite. Compare names in the same directory, including case variants, and file identity where files exist. Reject a link at the output, a dangling database link and SQLite `file:` URIs. Use a plain filename. Confirm SQLite’s actual path before applying versions and recheck the output before writing. A failure after a migration commits cannot roll it back.

**Why check both directions?** An early fix preserved the main file and still let a dump replace a different database’s active `-wal` file. Opening that database again failed. In the opposite direction, opening `sales` could delete a database named `sales-journal` even with the dump disabled. Check for a recognizable SQLite database at the would-be side files, and reserve `-wal`, `-shm` and `-journal` beside a recognizable database. The migration command can refuse before SQLite touches these files. Keep ordinary databases away from these names for all programs that open them.

**Tradeoff.** A suffix rule would miss a database named `schema.json`. Requiring an existing dump to parse would break recovery after an interrupted write. A new public argument type would break existing apps and still admit two names for one file. Keep output paths stable and dedicate the output to the dump. Ordinary files and unrelated empty or unrecognized databases can still be replaced. Run SQLite migrations in their own process with writers stopped. Reading file headers and closing those files [can release SQLite locks held in the same process](https://sqlite.org/howtocorrupt.html). The checks apply to migration commands. Custom database opens are still the caller’s responsibility.

**Proof.** On disposable SQLite files the first guard passed three direct calls and ten blog command cases, including recovery of separate stale, missing and malformed dumps. [The CLI regression](cmd/tram/main_test.go) has a pending scaffold and checks both tracked and absent databases. [The output tests](db/output_test.go) also cover a different SQLite file while migrating PostgreSQL. The first guard failed all 18 [inverse cases](db/sidefiles_test.go) and lost ten databases. The revised guard refused all 27 independent collision probes. Both migration modes still worked with a normal WAL database opened by a separate process.

At `3dcaef3` an independent operator repeated the original 13 cases and exercised 12 more through the two real blog commands, in both directions for each side filename. All 25 passed on SQLite. The original post survived and `generate --check` passed again.

In a separate Windows CLI trial, case variations, relative paths and a directory junction each named `db/schema.json` as the database. All ten attempts failed. The checksums of existing databases stayed the same, missing paths stayed absent and normal migrations to a separate file still worked. Follows sections 1, 4 and 9 and invariants 3, 5, 6, 9 and 10.

## D62. Generate account access without choosing the app’s policy

**Decision for [section 8](VISION.md#8-subsystem-parity-map).** In a new app run `go tool tram generate auth`, review the edits, migrate, create a development account with `go run . account:add --dev` and open `/sessions`. A developer should be able to sign in, sign out and recover a password before adding a single protected resource. Make the command say which actions remain public. The blog decides who can publish. An app decides where to put links and which actions call `auth.Require`.

Seed editable files once, following [the scaffold approach](internal/generate/seed.go). Share controller forms, HTML, an example mailer, named accounts and tests with the handwritten blog. Use ordinary Go templates and syntax tools for the integration points, with literal routes inspected before writing. Keep the setup used by both migration paths explicit and pass the router to the job server to deliver mail. Installing auth and workers in every new app would burden the basic blog. Runtime registration would hide which commands install the tables. A generator that overwrites edited boot code can lose a schedule. Refuse ambiguous changes before writing anything and explain how to connect a customized entry point. Preserve all unrelated user edits.

A fresh reviewer added one log line to the starter. The first design asked them to copy the example and then refused their file again on the next attempt. Keep the default refusal. Offer `--keep-custom-startup` to update untouched startup files, leave edited files alone and print the examples to merge. This option cannot bypass app file collisions. Only a developer can reconcile two startup paths. Run `go get ./cmd/migrate` before migration so dependencies are available even if a controller does not build. Use the same account fixtures in the generator and blog. Return a checked response from `AssertStatus` so a test can inspect the replacement form on a 403.

Check parity against the real blog. Exercise the two scaffold orders, collisions, a fresh module, customized startup, repeated generation, an app with a broken controller and an outside installation. Keep the initial installation and repair commands usable without compiling the app. Prove the user journey on SQLite and PostgreSQL. Follows from sections 1–6, 8, 9 and 11 and invariants 1–10.

## D63. Attach a file to an author’s post

**Decision for [section 11](VISION.md#11-phase-2-acceptance-in-the-blog).** An author can attach one public file to their post. Readers can download it from the same page after a restart. Posting another author's ID, copying a byline or signing in with a matching address grants no control over the post. Older posts without an account remain readable and cannot be claimed this way.

Start with the blog. A model method names the attachment. A nested form and a typed controller make ownership, the field name and the download route explicit. Reserve the simple call `post.Attachment().Attach(ctx, ctx.File("attachment"))` for the app. The test uses `apptest.File` and `s.AssertStored` with an isolated fake. A valid session and form token are required. The file is public only when the post has a committed attachment. Do not replace an earlier file silently.

Use standard Go multipart parsing, bounded reads and the filesystem for local objects. Keep the app in control of accepted types and sizes. Store opaque keys outside the web root and download through the app. Treat names and declared media types as untrusted. See [the OWASP guidance on file uploads](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html). Use ordinary database rows for the association. Putting the entire file in a database row would force even a cloud-backed app to keep the body there. A file path in a post would tie app models and tests to one provider. Compare maintained S3 clients in the actual blog before selecting a wrapper. Keep the SDK out of controllers, model signatures, fakes and the CLI.

The old blog signed the author in and published, then failed at the missing multipart form on both databases. The revised test uses a real file picker in Chrome and checks an anonymous download after restart. Limit multipart requests to 6 MiB and blog files to 5 MiB. File bytes above the memory threshold can use temporary disk until the request completes. Check names, extension and signature. These checks do not establish that the contents are safe. Force downloads. File bodies are buffered before storage and again before delivery.

Keep `apptest.Form` as a literal with mixed values. A separate upload builder would split a single HTML form across two helpers. A new string-like type cannot safely turn an arbitrary string into a file read. Use `any` for test form values and reject everything except a string or an explicit `apptest.File` at the call site. Raw `map[string]string` users must switch to `apptest.Form`. The app still receives typed parameters. Compare the generated auth setup with the blog after removing the one storage import and registration. They belong only to apps that enable storage.

The database association belongs to a record type, permanent ID and field. Keep the object private until its association commits. Delete the losing upload on a confirmed conflict. An uncertain database outcome can leave unlinked objects. Keep the database and objects together for backup and restoration. The blog has no post removal action.

**Revised before merge.** A maintenance test deleted the last attached post using a Tram database connection. [SQLite reused the ID](https://www.sqlite.org/autoinc.html) and gave a new author’s post the original download. PostgreSQL allocated the next ID. The earlier shared table could not reference all the possible owners. Merely switching new SQLite tables to AUTOINCREMENT would leave older databases exposed. Require `storage.Schema("posts")` in [app setup](blog/db/setup/setup.go) and install a private association table for each opted-in table with `record_id` referencing its owner. Reject deletion while a file is attached. This runs after app migrations. Limit table names to 45 lowercase ASCII letters, digits and underscores beginning with a letter, leaving room for the private prefix on PostgreSQL. Parameters carry all record values. Maintenance connections must also [enforce foreign keys](https://sqlite.org/foreignkeys.html). Removing a file or its parent needs an explicit lifecycle first.

Exercise concurrent submissions, a failed store, a failed database write, empty and oversized files, unauthorized requests, form tokens, the deployed binary and the development loop. A storage write and a SQL commit are separate events. Document what is recoverable on either side of that boundary. Follows from sections 1, 3–6, 8 and 11 and invariants 1–10.

## D64. Change the object store at startup

**Decision for [sections 8 and 11](VISION.md#11-phase-2-acceptance-in-the-blog).** Keep the directory as the blog default. Make the other choice explicit in the blog’s startup code. Use a first-party `storage/s3` package that implements the same `storage.Store` as local files and the test fake. The only app files that need to know about the provider are startup and configuration. Keep SDK types out of the app.

The standard library does not provide an S3 client. Maintaining signing and retries ourselves would put protocol details into Tram. We built the blog with an early directory implementation, the [AWS SDK](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/go_s3_code_examples.html) and [MinIO Go](https://github.com/minio/minio-go). With static Go 1.27.5 builds, MinIO added 42 packages and 3.01 MB. AWS added 71 and 8.88 MB with explicit credentials or 115 and 13.20 MB with the configuration chain. The explicit AWS and MinIO builds both met the live edit budget in these trials. The directory run missed twice and AWS with configuration missed once. These observations do not isolate the cause of the misses. Choose the smaller wrapper and keep the import optional for apps. Use a patched compression dependency for [GO-2026-6865](https://pkg.go.dev/vuln/GO-2026-6865).

Require an explicit endpoint, region, private bucket and credentials. Allow local unencrypted HTTP only on a loopback IP. Use [conditional creation](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) for immutable keys. Verify reads before sending a success response. Check configuration, failure responses, actual upload, restart, download and conflict cleanup without outside accounts. A fresh directory at restart makes silent fallback to local files fail. Against [a disposable RustFS instance](internal/check/testdata/s3/), each database kept one private object with the original bytes after a second upload. Unsigned reads returned 403 and a conditional overwrite returned 412. Disabling conflict cleanup in a test copy left an extra object and failed the check. The SDK uses explicit credentials with no automatic refresh. This rehearsal leaves hosted providers, production policy, credential rotation and recovery after a provider outage unverified.

Changing a store does not move objects. A switch requires copying and verifying them with writers stopped. Follows from sections 1, 4–6, 8 and 11 and invariants 4–10.

### When the uploader stops

[Open the same post through two running copies](REFERENCE.md#read-an-upload-through-a-second-copy). The old restart check still passed when only the second copy used an empty directory. Its page had the link but the file returned 500 on SQLite and PostgreSQL. The [new check](internal/check/attachments.go) inspects the guest’s original HTML and requests the bytes through that copy. Putting the link in a comment fooled a text search. [Parse the link](internal/check/attachments_test.go) before a live update can repair the page.

Both a shared directory and a single RustFS bucket on loopback served the original file after the uploader stopped. In a separate local trial, stopping RustFS left the link visible and the download failed. Restarting RustFS with its data restored downloads without restarting the reader. This covers two processes on a Linux host. Multiple hosts, network filesystems and managed object stores remain unverified. Follows from sections 5 and 13.

## D65. Check a whole day at the blog

**Decision for [section 11](VISION.md#11-phase-2-acceptance-in-the-blog).** One author recovers access, signs in again, publishes with a file and receives a reply. The reader can still get the file after a restart. The editor gets the queued notification and recurring summaries. A local preview keeps development mail inside the process. A command claiming this result must exercise both databases.

The individual checks cover the pieces and help find faults. Running them under one new name could still hide a conflict between a password change, existing posts, storage and queued mail. Add a continuous journey against one compiled blog and the same data across restarts on each engine. Use the existing browser, process, test database and mail checks. Keep the individual checks for focused failures. Confirm the first-party fakes through ordinary app tests with no service credentials. A separate optional check can exercise S3 without putting a bucket in the normal developer workflow.

Keep `go run ./internal/check` useful with SQLite alone. Require the dedicated PostgreSQL test database for an explicit `go run ./internal/check phase2` and run it in the reference job. A single-engine run cannot establish database parity. Follows from sections 1, 3–6, 8 and 11 and invariants 4–10.

**What failed and what passed.** Removing the preview handler in a temporary copy produced a 404 at the preview after the digests arrived. With it restored, both databases passed. Publishing the first post before recovery matters. The check must show that the old login and form fail, while a fresh form for the same author still attaches to the original post. The local preview uses the exact executable in the mode set by `tram dev`. The [notification check](internal/check/notifications.go) also starts the development command itself.

**A fresh maintainer.** A GPT-6.3 agent received a journal made with an installed CLI and a request to let only signed-in members publish, keep reading public and support account recovery. The existing SQLite post was “Ferry schedule” at `/posts/1`. The agent used the generator and discovered the public page’s form token in the generated sessions controller and `go doc`. No framework source or conversation history was needed. Three app edits outside the generated account files protected the create action, showed the form only to members and added tests. The agent verified 401 for a guest, 403 for a stale token, a real development reset, a second public post and the original link and text. This is one observed task, with a locally packaged module and development mail.

**A maintainer’s upgrade.** Three binaries from `94804f0`, `11f4aed` and `aab00a3` ran against the same data on each database. A guest post with the future author’s byline and a pending notification predated sign-in. A second post and login predated storage. The existing login could attach only to the second post. Both databases refused deletion of that attached post. After another migration and restart the original links, guest reply and download bytes survived. The original notification arrived through local SMTP. This trial used source revisions. [The separate app rehearsal](VISION.md#4-the-reference-app-the-golden-path-executable) remains a release requirement.

## D66. Keep an open discussion current

**Update.** [D152](#d152-share-a-public-refresh-on-one-router) shares the blog’s public refreshes. [D122](#d122-keep-a-long-discussion-readable) keeps only the latest 25 replies live. [D129](#d129-keep-an-unsent-reply-during-maintenance) protects an open draft during maintenance. [D144](#d144-slow-down-after-a-short-lived-connection) slows down retries after short connections.

**Decision for [section 12](VISION.md#12-phase-3-acceptance-in-the-blog).** A reader can type a reply while another person posts. Keep the draft, focus, form errors, page and frame intact. The reader sees the saved replies in database order, once each, on the post and the separate discussion. A disconnected reader can catch up on reconnect. A failed save sends nothing.

Start in the blog. On the existing discussion GET, find the post and authorize access before serving a stream. Use the generated discussion path as the topic and an ID specific to the post as the Turbo target. Share one compiled replies partial with the initial HTML. After the comment and mail transaction commits, call `ctx.Broadcast(routes.PostCommentsPath(post.ID))`. Subscribers refresh the public replies and any public download. No private form, token or unescaped body crosses the socket. The normal HTTP response still works with the socket closed.

Wrap [coder/websocket](https://pkg.go.dev/github.com/coder/websocket) for its context-aware API and origin checks. The standard library has no WebSocket protocol package. [x/net/websocket](https://pkg.go.dev/golang.org/x/net/websocket) points toward more actively maintained options. [Gorilla](https://pkg.go.dev/github.com/gorilla/websocket) would also work, with more explicit deadline management. Require a matching browser origin. Keep all transport types inside Tram. Reuse the shipped [Turbo stream renderer](https://turbo.hotwired.dev/reference/streams) and add a small same-origin source that reconnects. No broker or separate asset tool.

A router owns the in-process subscriptions. Subscribe before querying, send the current snapshot and coalesce pending changes for each reader. A complete replacement of the replies avoids an append racing the submitter’s own response or a missed reply during connection setup. Per-reader rendering costs a read and the full list on each update. Bound sends, handle slow clients and close connections explicitly on cancellation. [HTTP shutdown](https://pkg.go.dev/net/http#Server.Shutdown) alone leaves upgraded connections open. Private streams, multi-process fan-out and large discussions need separate evidence.

Check two readers and an unrelated post in a browser, failed writes, escaping, reconnects, concurrent updates and shutdown. Exercise the dev proxy as well as the standalone binary. Follows from sections 1, 3–6, 8, 9 and 12 and invariants 1–10.

**Review changed two defaults.** The earlier blog had no initial stream. An intentionally misdirected broadcast in the new app sent four messages to the wrong reader without a visible change there. Check socket traffic too. A reviewer delayed a successful HTTP response while a second reply arrived. The count dropped from two back to one and the next draft disappeared. Mark this list as append-only. At render time, guard both the frame and stream against replacing more entries with fewer. Preserve edits to the explicitly marked public textarea across the response. A future moderation or deletion feature needs a revision that can supersede a longer list.

A development rebuild used to keep the old server alive for the whole five-second drain. The old worker consumed previews meant for the replacement. In one 13-reply test the new inbox saw eight messages on SQLite and two on PostgreSQL. Cancel upgraded connections on a swap. Close the development child’s input pipe to stop background work while ordinary requests drain. A server that reads standard input at boot could wait indefinitely under `tram dev`. No app data travels through that pipe. Already delivered previews stay with the old process. With upgraded requests disconnected the new inbox received all 13 messages on each engine.

**A download on an open page.** The attachment was up to date on the next request. It stayed invisible to anyone already reading the post. A new [browser check](internal/check/live_upload.go) timed out with this behavior. Send a single message containing a list of typed `app.Update` values to cover replies and the optional [public link](blog/app/views/partials/attachment.html). Omit the attachment target until a file exists. Sending empty content would clear the owner’s form. Never send that form to establish the initial state. The check now sees the link on both guest and owner pages, with the drafts intact, and verifies the downloaded bytes.

**Two intermittent failures during review.** A sign-out click in the author check could land on an element from the previous page. Waiting for the navigation caused by each click removed the failure across 108 sign-ins and sign-outs with varied timings. In a separate SQLite run the second reader timed out. Deliberately holding a writer lock stalled the form response even after both replies were visible and the page recovered when the lock cleared. Ten ordinary repeats passed. We have no proof of the cause of the original timeout. Keep the five-second deadline and report the page state on failure.

**Cancellation belongs to the whole request.** A later cache test showed that a database driver can still be watching the request context after a query returns. The blog checks that a post exists before upgrading the connection. Changing that same context at upgrade time could race the driver. A [retained reader](app/stream_test.go) reproduced the race against the original implementation. Prepare disconnect cancellation before the action runs. The lookup and stream then see the same cancellation signal, including when a client disconnects during the initial read. The regression passed 40 times under the race detector.

## D67. Share public replies across readers

**Update.** [D122](#d122-keep-a-long-discussion-readable) changes the contents and key of the public cache entry. [D177](#d177-keep-two-discussions-in-memory) supersedes the slot choice in memory.

**Decision for [section 12](VISION.md#12-phase-3-acceptance-in-the-blog).** A page that has already loaded ten replies should be able to reuse them for its next visitor, standalone discussion and live update. A new visitor should never inherit another reader’s account, draft, private form or token. An author should see a new attachment immediately, even when the public replies come from cache.

Start with the blog model and a failing example. Keep only the public reply data in the cache. Read the owner, attachment and session normally. A cache of entire responses would mix public and personal data or require many sensitive keys. Prefer explicit typed application code using the standard library, Tram’s existing database access and a small first-party API for memory and SQL. Avoid a new server or background cleanup service. A cached miss must be recoverable from authoritative data. Read failure, cancellation, invalidation during a fill, rollback, expiry, restart and bounded growth need explicit tests.

Review the case of a reply committed as another request is loading the old list. A timeout alone cannot supply freshness. A failed cache update must never tell the author to resubmit a reply that already committed. Follows from sections 1, 3–6, 8, 9 and 12 and invariants 1–10.

**Choice.** Write `post.PublicReplies(ctx)` in the three app reads. Return an explicit public projection containing just the body and display date. Let `cache.FetchVersioned` infer the value type from a loader and return the group revision with the data. A format key in the app changes when the representation changes. If there is no store, the entry is too large or cache I/O fails, use the normal loader. Do not publish results read in a SQL transaction. Give memory and SQL the same bounded number of slots and maximum encoded size. Compare the full key on every lookup. A collision or an old fill can cost a hit, never substitute another post’s replies.

The [named fixture test](blog/app/controllers/comments_test.go) warms an empty discussion and then adds a reply without calling the controller. A controller-only eviction misses this write. A count can miss a deletion followed by an insertion. The latest ID can miss a later commit of a smaller ID on PostgreSQL. Use a revision for each post’s comments. Declare the tracked table and grouping column once in [setup](blog/db/setup/). The application opts in with `cache.Schema(Discussion)` during migration. Install narrow [SQLite](https://www.sqlite.org/lang_createtrigger.html) and [PostgreSQL](https://www.postgresql.org/docs/current/trigger-definition.html) triggers to advance the revision on insert, update or delete, in the writer’s own transaction. A changed parent affects both posts. Read that revision on each fetch, including stream refreshes. Pre-existing rows need no rewrite.

**Cost.** This adds a revision read even on a memory hit, a database write on a change, and a row per group that has changed. Writers must have permission to update the revision. This explicit mechanism belongs to tables the app is authorized to migrate. It does not apply to the read-only Rails trial. A direct write updates the next read, without starting a WebSocket broadcast. Use the app’s post-commit call for that.

**What review caught.** A tracing adapter wrapped a transaction in an ordinary `db.Executor`. The old check recognized only a bare transaction. On both engines it published uncommitted data into memory and a later transaction reused that revision after a rollback. Only `*sql.DB` and `*db.Database` are now eligible. Unknown wrappers and transactions read directly. Separate sessions have separate memory stores. Both stores use 256 slots, 128 KiB of JSON per entry and an explicit representation version. Expiry stops reuse but leaves old bytes in storage. Change the format key for field, display, policy and expiry changes. Never share private data.

A writer moved a reply between posts using [SQLite `REPLACE`](https://sqlite.org/lang_conflict.html). Its implicit deletion bypassed the trigger. Enabling recursive triggers would affect other app code and still miss other connections. Use [`ON CONFLICT DO UPDATE`](https://sqlite.org/lang_upsert.html) instead. The upsert test exercises both groups on both engines. Changes made with disabled triggers or unsupported bulk operations require stopping readers and writers, clearing stored cache entries and restarting with a fresh memory store. Resolve migration errors before serving. Never edit the private revision data to try to repair a stale entry.

[PostgreSQL `TRUNCATE`](https://www.postgresql.org/docs/current/sql-truncate.html) skips row triggers. A statement trigger now scans distinct affected parents before removal, including rows from before installation. This requires a maintenance role with full visibility at read committed. Migration verifies the installed function and triggers. A no-op replacement function previously passed that check.

**Evidence.** The [executable check](internal/check/cache.go) temporarily renames the comments table after priming one post. An unrelated cold post must fail. The warm post, discussion and socket still deliver the exact escaped text and date. SQL retains the value on restart. Memory starts empty. The check failed against the old app, with SQL caching switched off, with altered cached text and with an extra field in the stored data. The [blog tests](blog/app/controllers/attachments_test.go) also cover the owner and a different reader after upload.

**A shorter list can be newer.** At first the blog used the append-only comparison in [D66](#d66-keep-an-open-discussion-current). During a real disconnect a maintenance delete removed four replies. The browser received the empty list and kept the old four. Even the next new reply could stay invisible. A [browser check](internal/check/live_maintenance.go) now requires both the reconnecting page and an uninterrupted reader to show the new list and the next reply exactly once.

Return the verified group revision with the public items. Compare it as an integer in the browser, including values above the exact range of a JavaScript number. Keep the ordered list on an unknown or older revision. Check a miss against the revision again after loading. Retry once on change, then return an unordered result instead of assigning the wrong revision. This costs an additional revision read on a miss and requires a repeatable loader. Keep a separate key for verified fills. A cache hit requires only the initial revision read. A separate stress test submitted 12 replies concurrently. Two tabs showed all 12 once, in database order, with both caches on both engines. This does not measure sustained load.

**Race check.** Two cancellation tests reassigned the embedded context on a request a SQLite driver was still observing. The race detector caught the conflicting read and write. Give each test its own cancellable child and share the executor. The two affected tests passed 20 runs under the race detector on both databases. [D66](#d66-keep-an-open-discussion-current) covers the same mistake in the live upgrade path.

### Avoid rewriting a live cache entry

A Phase 3 run missed the five-second reply deadline twice on a busy WSL2 host using SQLite. On a separate instrumented run the sole SQLite connection was syncing a comment commit or a cache write while readers waited. That observation cannot explain either original timeout on its own. It did raise a testable question. When four readers miss the same revision together, how many copies do we write?

The [test](cache/fetch_test.go) holds four loaders until they have all missed and counts inserts and updates with a trigger. Both engines wrote four times. Keep independent loaders and cancellation. Have the [database](cache/store.go) skip the update when the stored key and bytes are identical and still live at the start of the attempt. A process lock would miss other servers. Sharing one request's loader would couple the other readers to its context. Another read before writing would still race.

The test now counts one write. The first expiry wins. If the entry expires while a statement waits for a lock, the next read will miss. An expired entry, another key in the same slot or changed bytes still get [replaced](cache/store_test.go). The SQL still runs and can take a lock. This does not guarantee a single query, a single load or a latency bound.

**In the served blog.** Eight guest clients fetched the same discussion after each of three new replies. We counted committed cache inserts and updates in disposable databases. On `14db100` the counts were 7, 7, 6 on SQLite and 2, 2, 2 on PostgreSQL. On `5b986e5` both wrote once per reply. All 24 responses per engine on each version contained the expected escaped replies exactly once. A further read after each group caused no new writes. A longer exploratory run on the old SQLite version outlived the one-minute test server. The three-reply comparison kept the same deadlines and durability settings.

**Diagnostic limit.** A run with the cache change timed out while checking a shorter list on reconnect. The last reply had already redirected and returned 200. The diagnostic requests for the script and the posts page both reported deadlines. We reproduced the same diagnostic with an exhausted browser context, so those messages cannot establish whether either route was slow. Now [test cancellation separately](internal/check/live_test.go) and distinguish skipped or interrupted probes from requests that reach their own deadline. Keep the original limits on the browser and every assertion.

### Check the restore before changing SQLite

Keep the current database settings. Changing the journal mode on open would modify existing files before the app has even checked the migration target. A comparison on one busy disk also cannot establish a new default.

On disposable SQLite 3.54.1 files, run the blog router with its database cache. Post a reply, then read the page and two discussions concurrently. Measure through the last of the three reads. Repeat with 24 replies in each group, using the default rollback journal, write-ahead logging twice, then the rollback journal again. Keep `synchronous=FULL`, one pooled connection and the same app code. Check each response, warm reads, write counts, integrity and the data on reopen.

* With the rollback journal the median was 1,924 ms. Two of 48 requests redirected successfully but exceeded five seconds including the reads. The worst took 5,574 ms.
* With [write-ahead logging](https://sqlite.org/wal.html) the median was 590 ms and the worst of 48 was 1,520 ms. Closing the database took 234 to 535 ms. This excluded network, browser and workers. System I/O varied throughout.

A separate trial crossed 1,000 pages and held a reader open. The writer had committed 2,342 rows. A passive checkpoint reported no busy error but copied only 3 of 1,330 frames. A live copy of the main file alone passed integrity checks with just 1,041 rows. Both [`VACUUM INTO`](https://sqlite.org/backup.html) and a copy after clean shutdown retained all 2,342. In a separate abrupt process exit, two committed rows survived and 800 pending rows did not. This did not test power loss.

[Verify the restored data](REFERENCE.md#verify-a-backup) before an upgrade. Reconsider the journal mode only with a recovery path, a full application comparison and evidence on other hosts.

## D68. Put a single binary in a container

**Decision for [section 12](VISION.md#12-phase-3-acceptance-in-the-blog).** A developer who already built the app for Linux should be able to put that same executable in a minimal image. Migrations, account setup and serving should use one image. A new container with the same storage should still serve the post, browser assets and exact uploaded file. No development database, uploads, source code or credentials belong in the final image.

Write the blog recipe first. Compare a [multi-stage build](https://docs.docker.com/build/building/multi-stage/) from source with a runtime recipe that accepts the result of a standard Go build. Exercise the blog’s local replacement and the independent app’s pinned module. A generated file is a small part of Tram’s own CLI. Use the existing generator conventions and standard Docker instructions. Leave building and running images to Docker. Keep the bare executable a complete option.

Use an unprivileged process, a writable data directory, trusted root certificates and an explicit shutdown signal. Keep the default database and attachments together on a [named volume](https://docs.docker.com/engine/storage/volumes/). Check a replacement with an empty volume as a negative control. Make any changes to a developer’s existing Dockerfile their choice. Follows from sections 1, 3–6, 8, 9 and 12 and invariants 3, 4, 6, 9 and 10.

**What we learned.** Generate the [blog’s recipe](blog/Dockerfile) with `go tool tram generate dockerfile`. The generator can work before a schema exists or while a controller fails to compile. It creates one app-owned file and refuses a collision, including the lowercase spelling or a symlink. A change to Tram’s recipe reaches an existing app through a deliberate edit. Rebuild the executable before every image and use a fresh context so a failed compile cannot quietly ship an older version.

Building the app from source in Docker would require access to the blog’s local framework checkout or the outside app’s private dependencies. An offline build could resolve neither from the app alone. Vendoring the independent journal worked, at a cost of about 149 MB of context and 33.9 seconds to build once. The same trial with a prebuilt executable took 3.1 seconds to package with a warm builder. A cold Go compile took 27.8 seconds before a 3.5 second packaging run. The work moves outside Docker. These samples do not establish a speed advantage. We chose the smaller input and a verifiable connection to the executable we tested.

The [container check](internal/check/container.go) builds for the local Linux engine. It compares the executable byte for byte, checks the non-root identity and assets, sends a file larger than the in-memory form threshold and replaces the container. On an empty volume SQLite loses the post. With the same PostgreSQL database the link survives but the bytes are missing. With the original volume both return the file intact. Traffic stays on an isolated loopback network. The [Phase 3 runner](internal/check/phase3.go) also checks browsers and both cache modes separately. A fresh operator also tried a Docker port bound to the host’s loopback address on SQLite. Plain HTTP served posts and rejected the WebSocket with 403. A temporary local TLS proxy preserved the browser Host and upgraded both connections. Two readers saw the reply once. Replacing the container kept the upload and the sign-out remained effective. No external host, remote builder, second architecture or Kamal deployment was involved.

## D69. Give an existing bookmark a typed route

**Decision from [D61](#d61-compare-a-moved-read-with-the-old-rails-behavior).** Start with the blog. Follow a post’s date to that month’s archive. Its route should fit on one line in [config/routes.go](blog/config/routes.go). The posts page can call `routes.ArchivePath(year, month)` and a normal controller can receive the two values. Existing links to posts and the sign-in rules stay unchanged.

```go
{Name: "archives", Only: route.Show, Path: "/archive/{year}/{month}"}
```

Then try the same convention on a legacy link. Preserve the path exactly even when the app that owns the book itself is still Rails.

```go
{Name: "chapters", Only: route.Show, Path: "/books/{book}/chapters/{chapter}", HTMLAliases: true}
```

Use Go’s HTTP matcher, URL escaping and ordinary controller arguments. Extend Tram’s own route generator, which already knows the public actions and checks their calls. A separate handwritten router works in the current experiment but leaves the old welcome route behind and bypasses the generated helpers. A special parent-and-two-slugs declaration would hide the exact old path, imply that a year is a parent resource and impose the reader’s URL shape on the blog. A fresh reader preferred seeing the path directly. An unrestricted routing language would require many decisions about other HTTP verbs, optional segments, types and conflicts. Keep the experiment to simple, named segments on an explicit read.

Prove both routes without a new table, a guessed Rails association or a new writer. The blog should still regenerate with a broken controller. In the reader, remove the welcome route and hand wiring. Keep Rails’ missing-page response, compare the same old links before and after a Rails edit, withdraw and republish, and switch back. Keep the control that catches a leaked draft. Follows from sections 1–6 and 9 and invariants 1–3, 6, 9 and 10.

**What the app decided.** The [date on the posts page](blog/app/views/posts/index.html) points to a [UTC month](blog/app/controllers/history/archives.go). Use one `Path` for a read with named string segments in URL order. Derive the controller and helper from the resource name. The month case has no aliases. An old application that used extension and trailing-slash forms opts in to `HTMLAliases`. Reject overlapping reads even if Go could pick the more specific one. Otherwise the helper might direct some requests to a different action. Reject an empty, dot, dot-dot, invalid UTF-8, NUL, slash or backslash segment. Reserve a final `.html` for the alias when enabled. A helper that cannot represent the supplied value returns the empty string. Validate inputs before linking.

The [archive](blog/app/models/monthly/month.go) selects titles and dates for a UTC year and month, including timestamps with offsets. The [model test](blog/app/models/monthly/month_test.go) checks the selected columns and counts the candidate rows in addition to checking the result. The tests cover a month boundary, leap day, two years, escaped titles, literal URLs and unsupported aliases. A correctly typed call can still pass two strings in the wrong order. Use different example values and request the actual old URL in addition to checking the helper.

**Migration evidence.** The new [reader](internal/check/testdata/rails/) failed on the old CLI at `unexpected field "Path"`. Replacing the welcome route and its test now works with an empty Tram schema. Regeneration succeeds with an unparseable controller and replaces both generated files. A stale action signature then fails in the generated router. Fix the action and rebuild. A plain `go build` can still serve old routes until regeneration. A separate trial added auth and two scaffolds afterward and retained the path and its aliases.

Keep publication policy and the original missing-page response in the [controller](internal/check/testdata/rails/reader/app/controllers/chapters.go) and [query](internal/check/testdata/rails/reader/app/models/chapter.go). The reader uses `ctx.TextStatus` to return the old plain text exactly. Other routes keep their existing error handling. The replay compared 24 links at eight checkpoints. Removing publication checks, swapping the two slugs or omitting the book filter failed in test copies. A second book containing a chapter with the same slug remained readable when the first was withdrawn. The replay compares selected fields on synthetic SQLite data. It leaves the legacy driver setup and SQL in the app.

**Independent review.** The [generator tests](internal/generate/routes_test.go) caught a collision with a collection helper that a custom read never emits. Reserve only the generated names. In a [fresh app](internal/project/bookmark_test.go) an extra encoded slash could match Go’s trailing-slash marker and return a chapter. Require a literal final slash on that alias. The old code failed those tests on both supported Go versions. Invalid segments rejected before the controller get the normal HTTP error. Keep the handoff to the tested HTML paths.

**How much to read.** The first implementation read all posts, including all bodies, to show the month’s titles. In a disposable test with 2,400 daily posts and a 3,840-byte body on each, it returned 2,400 records to find 29. On SQLite and PostgreSQL the median model times were 10.3 and 101.9 ms. Go allocated 11.9 and 21.6 MB. Selecting only IDs, titles and dates for the whole history reduced the times to 2.7 and 1.9 ms. Bounding that projection to a little over a month returned 33 candidates. The medians were 1.4 and 0.7 ms with about 10 KB allocated. These are five warm reads in isolated transactions, before rendering. There is no index on the date in the blog. The database still examines the history.

An exact SQL range passed PostgreSQL but missed valid SQLite records. A timestamp written by the SQLite default and a Go time with an offset can sort differently from their order in UTC. Keep a conservative window around both boundaries and make the final decision on the decoded UTC time. Special-case the year boundary where a five-digit year would sort before 9999. Keep the projection, dates and ordering in the application. Do not present a partial row as a complete `Post`. Like the [digest](#d58-run-the-editors-digest-on-a-schedule), this gives one observed use. Keep the general scope syntax open under [D31](#d31-the-query-surface).

## D70. Leave the next maintainer a starting point in the app

**Decision from the separate app trial.** A new maintainer working without the framework checkout had to infer how to show a form only to signed-in users. A second maintainer found the upload action but had to use `go doc` to discover storage setup. The maintainer added an ignore rule for the object directory by hand. A newly scaffolded app still printed commands for whichever `tram` happened to be on the machine. For an app that has just upgraded, that could be the old one.

Start with the [blog’s own README](blog/README.md). A person or fresh agent with just an app should find the request path, distinguish source from generated files, run the pinned CLI and verify a change. Keep the short guide in the app, owned by its maintainer. Keep setup instructions for first-party packages beside their Go APIs, available at the app’s version. Show what belongs to the app, including authorization. Avoid adding a second CLI manual and instructions specific to one agent. Ignore local objects in a new app from the beginning. Never update a user’s README or ignore rules during regeneration.

Check the blog copy against a new app. Test preservation of edits. Give a fresh maintainer only a pinned app and its feature request. Ask where the change first required guesswork. Follows from sections 1–6 and 9 and invariants 2, 3, 7, 9 and 10.

**What happened with only the app.** A fresh agent received a generated journal with one existing public notice, the installed Go tools and a feature request. With an isolated module proxy and no framework checkout, the agent added accounts and a public attachment. Generating accounts alone still allowed guest publishing. After the app change a guest got 401, missing or repeated form tokens got 403 and the owner of an existing session could publish. A second editor attached files to the original notice and to the first editor’s new post. That app allows shared editing. The reference blog restricts uploads to the author.

The first open question was how to report a rejected file. The journal accepted 65,536 bytes, rejected a larger or invalid text file with 422 and returned 409 for a second file. The original link and both files survived restart. Document the file limit and the larger request limit in [the storage package](storage/doc.go). The [real upgrade](#d57-exercise-tram-from-a-separate-app) also exposed a missing step before the first pinned command. Keep the same short recipe in the app and the framework guide. This is one observed change on SQLite. The permanent check verifies the generated files and preservation of local edits.

## D71. Check the old address through the switch back

**Decision from D69 review.** A team moves one read. A bookmark must keep working through the move and its reversal. The first [chapter replay](internal/check/testdata/rails/) checked the two applications separately. Stopping Tram and going directly to Rails cannot find a forgotten rule that sends one form of the URL to a stopped process. The original comparison also accepted a link to a book that actually returned 404.

Keep the experiment in the optional fixture. Use the standard library for one stable local address and the existing Rails and Tram handlers. Record which app actually serves each request. Move only the selected chapter GETs. Follow a real link back to a book that stays on Rails. Reverse the rule before stopping Tram. Check the same bookmarks while both processes are alive and again after shutdown. Leave a single trailing slash alias behind in a test copy and require the replay to catch the mistake even when both apps give the same answer.

This extends the check on the route used by the blog archive. A production proxy and a second writer would introduce deployment choices and questions about concurrent writes that a chapter read cannot answer. Keep Rails responsible for the data and compare the schema and rows throughout. Follows from sections 1, 4, 6 and 9 and invariants 6 and 9.

**Result.** One Python loopback listener sends requests to Rails’ Rack dispatcher or to the running Tram reader. Each backend identifies itself on the response. The check visits 24 bookmarks at nine checkpoints, follows each published chapter’s book link and compares responses with the frozen expectations and a direct Rails read. With both apps running after the return to Rails, a deliberately forgotten rule for `/books/coast/chapters/ferry.html/` served a perfect match from Tram. The check failed on the backend name. With Tram stopped that same request returned 502. Both failure checks now run every time. The full rehearsal succeeds with the correct rule, including another withdrawal and republication after Tram has stopped.

### Change who may follow a Rails bookmark

**Confirmed in a local rehearsal.** The publisher keeps a chapter published and makes it members-only. A query limited to published chapters still compiles and still answers the old tests. On SQLite and PostgreSQL the obsolete reader returned the new private title and body at all four chapter addresses. The [replay](internal/check/testdata/rails/replay.py) observes those answers only by contacting a disposable copy directly. Guest traffic stays on Rails until the replacement is checked. Follows sections 1, 4 and 5, especially the promise of a reversible move and safe defaults.

**Who decides?** Rails owns the [policy](internal/check/testdata/rails/library.rb) and the [new column](internal/check/testdata/rails/migrate/20240101000000_add_members_only_to_chapters.rb). The guest [query](internal/check/testdata/rails/reader/app/models/chapter.go) checks both publication and membership. The gateway leaves requests carrying a cookie or an Authorization header with Rails. Copying membership logic and sessions into the reader would expand the move. Checking only paths or status codes would miss the wrong app serving a matching 404. Compare the serving app and the response at the visitor address, including the cache policy.

**How to move back.** Return the routes to Rails and stop the old reader before changing the policy. Test the new reader directly against Rails before assigning it guest traffic. Reopen the chapter and restrict it again with that reader running. Return every address to Rails while the restriction is active and check again after the reader stops. Rolling back the route leaves the new data and rules in force.

**Evidence and limits.** On each engine the [exercise](internal/check/testdata/rails/README.md#when-rails-changes-who-can-read-a-chapter) made 17 comparisons of 24 addresses. The other book’s chapter with the same slug stayed public. Removing either condition made the [isolated test](internal/check/testdata/rails/reader/main_test.go) fail. Independent SQLite checks also caught a wrong serving app behind a matching 404, a changed media type, a public cache directive and sensitive fixture text split across markup. The Rails migrations and Rack requests are real. The cookie and local gateway are test fixtures. Sequential requests and checks for specific phrases cannot establish behavior for production sessions, caches, concurrent handoffs or arbitrary private content.

[D118](#d118-follow-the-next-chapter-after-the-handoff) takes the guest links through the removal of the switch and the next product change.

### Finish assigned requests before stopping the reader

**Confirmed in the [chapter rehearsal](internal/check/testdata/rails/README.md#when-a-request-is-already-on-its-way).** After the gateway selected Tram for a guest, we paused the request before opening the connection. The route switched back to Rails. Every new probe succeeded, but stopping the old binary at that point produced a 502 for the waiting guest. The routing rule was already correct. This is separate from leaving a stale rule behind.

On SQLite and PostgreSQL the first guest received the public chapter from Tram when the old reader stayed alive until the response completed. A new guest and member reached Rails while the first request waited. Only after that response and shutdown did Rails change the chapter’s audience. The [access checks](#change-who-may-follow-a-rails-bookmark) still apply.

The local switch coordinates one request with events. There is no fixed grace period that this test could justify. A real gateway may queue, retry or reassign work differently. The test covers neither a request that overlaps a policy write nor the behavior of a production proxy. This refines the return to Rails in D71 under sections 1 and 4.

## D72. Give the chapter reader limited access on PostgreSQL

**Decision from the database trial.** The reader's original SQLite query used `published = 1`. In a real PostgreSQL probe it failed because a boolean is not an integer. A chapter handoff should preserve the old data and publication rule on either database. Select published rows with `= TRUE` and bind the two slugs with numbered parameters. Prove that the same application query works on both. Keep it in the app. Nothing here justifies teaching the Tram migrator about a foreign schema.

Use the existing Go driver and the Rails adapter. Keep the PostgreSQL trial opt-in and isolated. Give the reader only the ability to connect and select the two required tables. Prove that it cannot write, including creating a table. The reader can still read drafts, so retain the publication test. Compare the same links before and after the switch. Check schema, rows and sequence values while Rails edits the data. Running against a shared development database or using the owner account would lose the protection we are trying to demonstrate. Follows from sections 1, 4, 6 and 9 and invariants 5, 6, 9 and 10.

**What the review caught.** PostgreSQL rejected writes, unrelated reads and table creation from the reader connection. The original check still passed if the reader was given extra insert or column privileges, or if a Go flag skipped the test. Check effective table and column permissions too. Require the named tests to pass before accepting their results. Deliberately advancing a sequence or changing a table changed the snapshot. Both modes reject a remote Docker endpoint. The PostgreSQL trial unwinds on ordinary interruption, including while waiting for the container ID. A hard kill or daemon failure can still interrupt cleanup.

The SQLite and PostgreSQL replays both passed. This proves a reversible read on invented data with Rails as the only writer. Keep the reader's database access separate from any connection used to migrate. A reader that can see drafts still needs the publication check in its query.

## D73. Let an author find older posts

**Decision for [D31](#d31-the-query-surface).** A long-running blog should still open quickly. Show 20 titles at a time on `/posts`. An author can open **My posts** and page through just their work. A byline is public text. The signed-in account decides which posts appear on that list, including when two writers use the same byline. Older posts with no account still have public links.

Start with two app calls. Keep the models and their methods in the blog.

```go
page, err := models.Posts().IndexPage(ctx, before)
page, err := models.Posts().AuthorPage(ctx, session.ID, before)
```

Both methods need one narrow read in descending ID order. Keep the optional author filter private to it. Require an actual account for the author call. A separate filtered value like `Posts().ByAuthor(id).IndexPage(ctx, before)` is worth revisiting when two operations reuse the filter. A general builder would require answers about fields, types and how a projected row differs from a complete model. Today we can give both lists the same summary as the monthly archive. No caller needs a partial `Post` or the full body here.

Fetch one more title to decide whether to offer **Older posts**. Link with the last displayed ID as `?before=`. Using a page offset repeated a post after a new publication in a disposable trial. A strict ID boundary keeps working if the boundary row goes away. It does not freeze a snapshot of the blog.

Use the standard library to parse the query separately from form bodies. Share a small `ctx.Query()` accessor with the app. The app checks for one positive numeric cursor and constructs the link from its existing route helper. No new route or query grammar in the generator. Check the literal URLs on both databases, including a new post arriving between pages and an attempted author override. Measure the cost of finding a writer with a small share of the posts before adding an index. Follows from sections 1–6 and 9 and invariants 1–3, 5, 6, 9 and 10.

**Result.** With 44 saved posts the previous index returned all of them at once and had no author list. After the change a deployed blog on both databases showed 20, 20 and 4 titles on the public pages. The first author's pages held 20 and 1. Publishing between pages did not repeat a title. Two authors could share a byline. A submitted account ID did not change whose work appeared. The tests [count the rows and columns](blog/app/models/post_page_test.go) and [delete a page boundary](blog/app/controllers/pages_test.go) before following a saved link. They also cover a missing, repeated, malformed or out-of-range value. On a missing parameter, start at the latest posts.

In a separate browser trial, revisiting either author page after sign-out returned 401. Public pages still worked. The deployment check used copies, including two editors and an old post without an account. The regular Chrome check now [visits the signed-in list](internal/check/authors.go), verifies the new title and signs out. Removing the link made it fail.

## D74. Find one author's posts by account and position

**Update.** [D138](#d138-index-the-orders-belonging-to-one-customer) uses the same column order for new nested scaffolds.

**Decision for the [blog migration](blog/db/migrate/2026121104_index_posts_by_author.go).** Use `m.AddIndex("posts", "author_id", "id")` in its own migration. Choose a conventional name from the table and column names. Validate the identifiers and the full name before running SQL. Reject unknown or repeated columns, empty lists and an existing index with the same name. The index adds no fields to the Go model, so the generator's column description stays unchanged. Check the actual index and column order on both engines, including after a failed migration and retry.

**Why now.** On a disposable blog with 10,000 daily posts and one author responsible for every hundredth post, the first two author pages needed just 21 titles each. PostgreSQL walked the primary key backwards and discarded 1,980 and 2,079 unrelated rows. Its buffer accesses fell from 301 and 314 to 23 each using the composite index. SQLite went from a table scan and a row ID range to an indexed search on the author and position. Public pages can keep using the primary key.

| Engine | First read, µs | Older read, µs | Insert 100 posts, ms | Add index, ms | Added space |
| --- | ---: | ---: | ---: | ---: | ---: |
| SQLite | 386 → 73 | 405 → 80 | 0.914 → 1.077 | 6.94 | 368 KiB |
| PostgreSQL | 636 → 319 | 652 → 321 | 1.614 → 1.747 | 12.89 | 592 KiB |

The test used the blog migrations and 1 KiB bodies. Run `ANALYZE` after seeding or adding the index. The table shows medians of 31 warm reads and 11 batches of 100 inserts. The older page used a boundary of 8100 and started with 8000. SQLite was in memory. These measurements exclude concurrent traffic and durable SQLite writes.

Use the database's ordinary transactional index creation. Adding an index costs space and slows writes. Use a scheduled migration window for large tables. An automatic index on every possible filter would make each app pay those costs. A backend-specific online build needs a different transaction and recovery policy. Leave that open until we have an app that needs it. Follows from sections 1–6 and 9 and invariants 1, 3, 5, 6, 9 and 10.

**Check.** [The migration tests](db/index_test.go) stop after index creation but before commit. Rollback must leave the version available for retry. The same migration can run twice safely. Reusing the index name in a different migration fails. [The blog test](blog/db/setup/index_test.go) reads each engine's catalog to check the column order.

## D75. Check the headers the browser receives

**Decision from the My posts trial.** In a controller test an author should be able to verify both what a page says and how a browser may store it.

```go
mine := s.As(first).Get("/my_posts")
mine.AssertHeader("Cache-Control", "no-store")
```

The independent deployment probe could inspect cache headers. The app test could only see status, redirects and text. Exposing the recorder or asking each app to set one up gives the test work that belongs in the first-party harness. A special assertion for one cache directive prevents another app from using the same check for the media type of a download. Use the existing recorder's final response and the standard library's header lookup. Keep the usual status expectation and omit header values from failure messages. Require exactly one matching field value so a conflicting second one fails.

Check the author page, a guest refusal and the next page. [The response tests](apptest/response_test.go) distinguish a missing field from an empty value and a later edit from what the server sent. They reject a repeated value and a conflicting second value. A browser still has to publish, follow **My posts** and sign out. Follows from sections 3–6 and 9 and invariants 7, 9 and 10.

**Which step failed?** A local journey stopped at the browser deadline after a queue warning. The same version passed on its own. We could not attribute the timeout to the queue or tell whether publishing failed. A field can become visible before the document has finished loading. For full-page submissions during recovery, sign-in, publishing and upload, wait for navigation, require the final 200 and still check the expected control. Report the action and the status with only recognized blog paths. In a disposable copy the second publish returned 422. The check identified the action, `/posts` and 422 without printing request data or response text. Keep the same time limits and keep the separate inline reply checks.

## D76. Give a view one condition for two outcomes

**Decision for [D30](#d30-views-are-written-as-html-escaped-by-default).** A maintainer starting from an installed app tried to show either an empty message or a list of headlines. `{{ else }}` failed generation. The workaround left an empty list in the page. The blog's [post index](blog/app/views/posts/index.html) repeated the account check to show either sign-in or the publishing form. A change to one test can leave both visible or both missing.

Start with the HTML an author would expect.

```html
{{ if data.Email == "" }}
  <p><a href="{{ routes.SessionsPath() }}">Sign in</a> to publish a post.</p>
{{ else }}
  <!-- The existing author forms go here. -->
{{ end }}
```

Keep the typed Go conditional and evaluate it once. Compile both branches and evaluate expressions only in the selected one. Keep [standard contextual escaping](#d36-compiled-html-views) in charge of markup. A pair of unrelated conditions forces every author to write the negation. A runtime template by itself would lose the compiler's checks on a branch not exercised by tests. Use only a single optional `else` on an `if`. Nest another conditional for a third outcome. Keep loops unchanged.

Check empty and populated lists, both account states and an outer loop containing a conditional. Reject a misplaced or repeated branch. A bad expression on either side must still identify the source HTML. Regenerate after editing a view and keep the last working page during a bad edit. Follows from sections 3, 4, 6 and 9 and invariants 1–3, 8–10.

**Result.** The old generator rejected the blog’s `else` at line 34 of the index. The [generated Go](blog/app/views/posts/index_gen.go) now uses one ordinary conditional. Each branch has a separate group in the markup. This reuses the current renderer but requires each branch to preserve its HTML context on its own. Splitting a URL between two conditional prefixes and a shared dynamic suffix can be ambiguous. Put the whole URL in each branch.

The [generated app test](internal/project/conditional_test.go) exercises both sides with unequal numbers of values, a partial, nested conditions, a loop, an empty arm and calls that record their order. Both arms filtered an unsafe URL and escaped text. The first compiler change hid a parameter named `add2` and confused an initializer named `data0` with its own variable. Scan the author's Go identifiers before choosing the generated names. Change only the names that conflict. [The diagnostics test](internal/generate/views_test.go) requires Go to report bad field, helper and type expressions on both sides at their original HTML lines.

**Could a maintainer find it?** A fresh agent revisiting the newspaper changed the empty-month workaround to a single `if` and `else`. The agent had to guess the syntax. The project's own README, CLI help and installed package docs did not show it. The [starter guide](blog/README.md) now points to `go doc github.com/tramhq/tram/view`. A separate check copied [that example](view/view.go) into a generated blog, rendered both branches and verified escaping. A bad field on line 8 failed on that HTML line.

## D77. Open an existing database for one read

[D217](#d217-start-a-transaction-on-a-reader) corrects the PostgreSQL default inside Go transactions.

**Update.** [D137](#d137-page-the-website-and-export-the-whole-month) pages the website when the month has more than 20 posts. The command still exports them all.

**Decision from the newspaper trial.** A team wants to check a saved month's archive against an older database before switching a route. With an explicit `DATABASE_URL`, run `./blog archive 2024-02` and compare the HTML with the same month from the running blog. Use the existing month query, public view and original links. No listener, migration, jobs, account or asset store is required. The app owns the command and assumes this blog's public posts. An unrelated publication needs its own access rules.

```go
database, err := db.OpenReader(ctx, os.Getenv("DATABASE_URL"))
```

For a reader, an unset source or missing file is an error. Keep ordinary changes to the source tables out of the reader's connection by default. Every physical connection needs those defaults. The ordinary `db.Open` has a different job. It can start a new app from an empty directory.

**Why a first-party call.** Two apps trying to serve existing links on SQLite had to construct a file URI, name the driver and wrap a SQL pool. One maintainer imported the driver directly after `db.Open` rejected a URI with `mode=ro`. A recipe alone would leave each maintainer to handle special characters and the driver's delayed opening errors. A disposable filename containing a NUL silently selected a different file in a driver probe. Reject that name. Use a literal escaped absolute path and [read-only mode](https://www.sqlite.org/uri.html). Leave locking and change detection on for a live database.

The newspaper check made 26 requests against a synthetic archive. It checked 20 links across five months, invalid dates, a story still served by the old site, an edit and a withdrawal. The first attempt needed a workaround for [conditional markup](#d76-give-a-view-one-condition-for-two-outcomes). The starter served no issues and opened an unrelated file. The new app ignored that file, rejected `migrate` and never created a missing archive. Its tests covered a live withdrawal and a rejected update.

In an additional test the SQLite database used [write-ahead logging](https://www.sqlite.org/wal.html#read_only_databases). Reading left the main file intact and created a 32 KiB shared-memory file and an empty log next to it. A read-only connection makes no promise about the directory. Never assume an actively edited database is immutable.

For PostgreSQL prefer the current wrapped driver and [read-only transaction defaults](https://www.postgresql.org/docs/17/runtime-config-client.html#GUC-DEFAULT-TRANSACTION-READ-ONLY). An app can explicitly change those defaults. Give it a role with only the reads it needs. Keep [the grants check](internal/check/testdata/rails/permissions_test.go) independent of those defaults. A rejection caused by a read-only transaction can hide excessive privileges. The Rails app owns its existing schema. The [migration safeguard](#protect-the-existing-database-on-first-migration) covers a separate connection.

The [connection tests](db/reader_test.go) check the defaults on both engines, including replacement connections. The [standalone check](internal/check/archive.go) compares command output to HTTP and reads a table with only the public fields and no migration history. It observes a committed change. A test copy using ordinary `db.Open` created a missing file. A query requiring the body failed on the old posts table. Both defects were caught. Follows from sections 1, 3–6 and 9 and invariants 1, 4–7, 9 and 10.

**Trying it outside Tram.** A fresh maintainer took the same newspaper app on a new local module snapshot, with no checkout or replacement. The starter guide led directly to `db.OpenReader`. The app kept its SQLite-only configuration check and verified the columns before serving. It dropped the driver import, file URI and pool setup. A separate writer in the tests still used `database/sql` for a filename with a literal question mark, which ordinary `db.Open` rejects. No public version or upgrade was involved.

A clean copy ran the app tests and passed the independent 26 requests again. It rejected missing configuration, a missing file and the standalone migration command. The fixture, the edit and the withdrawal matched the original expectations. With write-ahead logging the main file again stayed byte-for-byte unchanged. The extra files failed a separate probe requiring an unchanged directory. The [starter guide](blog/README.md) points to `go doc github.com/tramhq/tram/db.OpenReader` for this limit. PostgreSQL coverage comes from the blog and chapter reader.

**Which command belongs in a reader upgrade?** An independent app used only the reader connection but still had the starter migration program. The original upgrade guide always ran `go tool tram db:migrate`. That created a migration history on an empty scratch file. It correctly refused a separate file with an existing books table and left the file’s digest unchanged. With both the reader source and `DATABASE_URL` unset, `go tool tram generate` succeeded from the checked-in schema. The [app guide](blog/README.md#upgrade-tram) now separates this step from migrating a database the app owns.

## D78. Test a reader against the old schema

**Decision.** An editor wants to withdraw the last February post. The old database has only three columns. Can the app test show that the next request to the original URL returns 404, without running migrations?

```go
reader, source := apptest.NewReader(t)
source.Exec("CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at TIMESTAMP)")
source.Exec("INSERT INTO posts VALUES (83, $1, '2024-02-29 12:00:00')", "Leap day")
reader.Get("/archive/2024/02").AssertContains("Leap day")
source.Exec("DELETE FROM posts WHERE id = 83")
reader.Get("/archive/2024/02").AssertStatus(404)
```

The editor writes through `source`. The router gets its own [reader](#d77-open-an-existing-database-for-one-read). Start with an empty, disposable database for each test. A test must never accept a production URL or take its source from the app's environment. Keep the PostgreSQL test schema and ordinary SQLite default for app tests. This two-connection test needs a private SQLite file. Do not run app migrations, install systems or queue tables, or expose a writable session to the handler.

Use the existing Go HTTP recorder and response assertions. A handler-only helper would still leave a controller test to choose two connections and wire up its internal router. The usual `apptest.New(t)` rightly applies the application's migrations. A flag to skip them would leave writable fixture, mail and job operations on a session with none of those tables. Wrap just this combination in the app’s generated test package. Reload that wrapper with `go tool tram generate` when the app is out of step. Keep the actual binary checks for configuration, permissions, middleware and the real cutover. Follows from sections 1, 3–7 and 9 and invariants 1–3, 5–7, 9 and 10.

**What the tests catch.** [The archive test](blog/app/controllers/archives_test.go) starts with only those three columns. It observes an edit through the original bookmark and gets 404 after withdrawal. The [harness checks](apptest/reader_test.go) start two sessions with different rows, reject a write from the handler and leave the development database absent. Check exact body bytes with `AssertBody`, including after an expected 404. Failures omit the body and the expected string.

We generated a fresh [chapter reader](internal/check/testdata/rails/reader/main_test.go) without its migration program. Its tests ran independently on SQLite and PostgreSQL, including the same chapter slug in two books and a withdrawal. In each optional Rails rehearsal all 24 links agreed at nine checkpoints. Removing the publication condition in a disposable reader made the known draft return 200. The test rejected that response at the original address. This separates publication policy from the [database grants](#d72-give-the-chapter-reader-limited-access-on-postgresql).

## D79. Let an editor supply a reading time

**Decision.** In [the first CLI example](VISION.md#3-target-developer-experience-the-golden-path), `account:references` describes an ID. `amount_cents:integer` describes a value. A maintainer with the installed CLI created Account and then got `unsupported field "amount_cents:integer"`. The command left the app intact. Treating the amount as text would require the app to supply conversions and ordering. Floating point would lose some integers.

First, try an optional estimate on the [blog post](blog/app/views/posts/show.html). Authors can account for diagrams or code samples. A word count would miss that judgment. A numbered series would also require a decision about gaps, order and uniqueness.

```html
{{ if post.ReadingMinutes > 0 }}
  · {{ post.ReadingMinutes }} min read
{{ end }}
```

On the old blog a signed-in author could submit seven minutes and the page would omit the estimate. A negative number or a fraction also saved the post. The same tests failed on both engines. Keep old posts, links, sessions and forms working. Leave the monthly and author queries alone.

**What gets stored.** Use `t.Integer("amount_cents").Null(false)` for a new required value. Use `m.AddInteger("posts", "reading_minutes")` to add a non-null column with a zero default for existing rows and old writers. For the blog only, zero hides the estimate. Keep `int64` in models, parameters and fixtures. Use a signed 64-bit SQL column on each engine. Keep IDs, including unconstrained integer names ending in `_id`, out of writable fields. A missing foreign key must not quietly turn a reference into an ordinary value. Reject unknown defaults, nullable columns and narrower PostgreSQL integers in this path.

**What gets accepted.** Bind only permitted form values from the body. Parse exactly one signed decimal with Go's `strconv.ParseInt` in base ten. Missing or empty input can mean zero only for a column with that default. Repeated values, a fraction, exponent, spaces and overflow fail as invalid form data before the action runs. Return 400 without quoting input. An authenticated author who submits a syntactically valid negative time gets the model's validation error and 422. A direct Go call gets that same rule. As with strings, callers building a Go struct are responsible for its zero values.

**What the compiler does.** Keep the typed HTML expressions. Support decimal `int64` next to strings without permitting arbitrary values through a general formatter. Keep contextual escaping and Go errors at the original HTML line. Use the standard library for parsing and formatting, and Tram's existing migration, schema, binding and view generators to connect them. A code generator makes these choices from the dump and route declarations. Regenerate with `go tool tram db:migrate` after a schema change, even with a broken controller. Keep the previous binary available to verify reads. This follows from sections 2–7 and 9 and invariants 1–3, 5–10.

**A rejected migration must be correctable.** Both engines recorded `editor_id` as a plain integer before regeneration rejected it. Correcting that version did nothing. Another trial found two more failures after the commit. The pairs `id_count` and `i_d_count` both declare `IDCount`. An editor's `posts` field collides with the generated `Editor.Posts()` collection.

Share the [name checks](internal/schema/names.go) between migrations and generation. Reject unsupported integer names and nullable plain integers before issuing that DDL. For a pending change to a model, use one catalog query in the same transaction. Compare the fields and collection methods on affected models before recording the version. This also covers a new child table adding a method to an existing parent. [D92](#d92-retry-a-rejected-migration) adds a SQLite check for the key of a referenced parent. Check the entire dump during regeneration. The [retry tests](db/selectors_test.go) cover both orders and retained rows. In an independent replay, correcting the names in the same version worked on both databases, the models compiled and a repeat did nothing. Names added by hand in Go still need the compiler. This check cannot distinguish an unrelated table that happens to follow the model conventions.

**In the browser.** An installed app's nested form accepted `9223372036854775808`. The server returned 400 without saving it, yet Chrome showed no explanation. A text control with a simple decimal pattern and a small delegated validity check kept the draft, focused the amount and let the maintainer correct it. The signed limits and a value padded with 100 leading zeros survived exactly.

Start with the blog's optional minutes field. Mark the input with `data-tram-integer`. Keep the decimal syntax in the pattern and distinguish the signed limits using digit strings. Avoid a long regular expression for the range, conversion to a JavaScript floating-point number or sending an incomplete page back to a frame. Serve this small first-party check alongside the already loaded Turbo module. Keep the vendored source intact. Existing layouts using the module need no extra script. A custom layout without the module still gets the server checks. Only a marked input opts in. The blog may restrict its field to nonnegative values. The server remains responsible for every submission, including direct requests and scripts that bypass browser validation.

**Deployment evidence.** With the old blog at `d99c1bc` running, the trial at `0a92e97` migrated twice. A previously opened form and session still worked. The existing post, the post from the older form and the new post stored 0, 0 and 7 minutes on SQLite and PostgreSQL. Both binaries could read the three posts and the original attachment. The old binary received only GETs after the upgrade. This did not verify an older writer or schema downgrade. With a syntax error in a controller, the migration command recreated all 17 generated outputs, including the dump.

The first [browser test](internal/check/authors.go) failed on SQLite when an author submitted one above the upper limit. With the marked input Chrome focused that field, showed the limit, kept the title and body, and published the correction on both databases. The handler checks input and reset events. The [server tests](blog/app/controllers/reading_minutes_test.go) cover requests made without it.

### Keep the next author’s form empty

On a shared browser, start a post and sign out. Sign in as a second author. Use Back to reach the original page. Chrome Headless Shell 159 showed the new identity and the previous author's unsent title, byline and text. A fresh response on each database contained none of it. The browser restored the controls after loading the page. A test that looks only at the response misses this.

Ask the browser to discard that state with `autocomplete="off"` on the [New post form](blog/app/views/posts/index.html). HTML defines [how controls are restored](https://html.spec.whatwg.org/multipage/browsing-the-web.html#persisted-user-state-restoration). A server cache directive alone did not solve it. Avoid clearing unrelated fields or interfering with password managers across the app. The tradeoff is that even the same author can lose unfinished work when going Back. This does not clear another tab that is already open.

[The browser test](internal/check/post_history.go) failed with the original form. With the change Chrome showed the second author and four empty controls, including the new reading time. That author could publish from that exact history entry and find the post in My posts. Both engines passed. This tests Chrome and makes no claim about all browsers. Follows from section 5, invariants 9 and 10.

An unsent reply also returned on the post and on the separate discussion page after switching authors. Replies are anonymous. The risk was exposing unfinished text to the next person using this browser. Apply the same hint to the [shared form](blog/app/views/comments/discussion.html). The test now visits both pages, switches accounts, goes Back and submits a new reply in the original frame. Leave `data-tram-draft` in place. While the reader stays on the page, a live update still preserves typing and focus.

### When Back restores the whole page

On both GitHub runs the author check timed out. Full Chrome 158 and 159 reproduced the problem locally. On the separate discussion page Chrome restored the whole document and its unsent reply without a new load event. The form hint alone did not protect that text. Waiting longer for the event would have hidden the failure.

Keep the hint for fresh pages. Also send `Cache-Control: no-store` for discussion HTML, including validation errors and posts with a file. [Chrome can still restore those pages](https://developer.chrome.com/docs/web-platform/bfcache-ccns) when the session stays the same. Signing out changes the session cookie. Public reply data can still use the app cache. Asset delivery and live updates are unchanged.

[The test](internal/check/history.go) follows individual history entries, including consecutive visits to the same URL. It checks the displayed document even if Chrome restored it. Before the header change it found the previous reply. Both full browsers passed with the change on SQLite and PostgreSQL. In a separate ChromeDriver 159 run on SQLite, we followed 18 steps back through the attached post, discussion, New post and validation error. With a different author or signed out, each step was clear of unfinished text. This covers the tested session changes in Chrome. Always close other tabs when sharing a browser.

### Keep the post editable after a validation error

Clearing the form on Back had another cost. A writer entered three spaces as a title, a byline, seven minutes and a two-line body. Both versions saved nothing and returned a plain error. On SQLite in Chrome Headless Shell 159, Back restored all four inputs at `f6f4e22` and none at `ddf4294`. Requiring a nonempty field in HTML still allows spaces. Relying on browser history for recovery would expose the first writer's text again.

On a model validation error, [the create action](blog/app/controllers/posts.go) returns the same index with HTTP 422, an alert and the fields filled in. Reuse the original form and token. Keep only the allowlisted user fields in the markup. For minutes, keep the exact input string as well as its parsed number so blank, zero and leading zeros stay distinct. A line break just inside the textarea preserves the writer's own first newline. Return the original error without reflecting the submission on invalid UTF-8 or NUL. A malformed or repeated integer still gets 400.

[The Chrome check](internal/check/post_history.go) failed on the missing form. With the new response both databases retained the byline, `+007` and body. Correcting just the title was enough to publish. In a separate SQLite trial, signing out from the 422 page and using Back after switching authors gave an empty form. The browser issued no second POST. A [controller test](blog/app/controllers/posts_test.go) checks escaping and keeps an untrusted owner value out of the response.

## D80. Scaffold an invoice with an amount in cents

**Decision.** A maintainer tried the command in [section 3](VISION.md#3-target-developer-experience-the-golden-path) in an installed app after scaffolding Account. The old CLI rejected `amount_cents:integer` and left the files untouched. Try that same request again.

```sh
go tool tram generate scaffold Account name:string
go tool tram generate scaffold Invoice account:references amount_cents:integer status:string
go tool tram db:migrate
go tool tram test
```

Start from the app code in [D79](#d79-let-an-editor-supply-a-reading-time). An invoice needs a value even if it is zero. Use `t.Integer("amount_cents").Null(false)` without a default. Let the route supply the account. A user can change which fields the action accepts by editing its permit list. A scaffold does not grant access to a protected account. A real billing app needs its own authorization and business rules.

Use plain decimal input, a typed fixture and a direct `{{ item.AmountCents }}` in the invoice list. Keep the complete signed 64-bit range through the browser. A floating-point conversion in the page would lose precision. Let an integer be the first or only field, including the title of a top-level record. A required numeric field must reject absent, empty and repeated values. A signed amount can represent a credit. Leave its meaning to the model. Keep the existing string validations.

Teach Tram's seed templates to use the existing parser, model and view support. A separate form library or another layer over the generated controller would duplicate that contract. Check the names we can see before writing any files. An account with an `invoices:integer` field and a nested Invoice passed both scaffold commands. Migration then stopped because the Go field and collection method would both be `Invoices`. [The preflight](internal/generate/scaffold_test.go) now checks the Go names in the parent's permitted fields and leaves all files alone on a conflict. The check also catches `IDCard` against `id_cards`. Migration still checks the full schema, including columns the controller does not accept. Generate seeds once, even if an app file fails to compile. Apply migrations and regenerate the dependent code before repairing stale hand-written files. Preserve edits on a subsequent generate. Follows sections 2–7 and 9 and invariants 1–3, 5–7, 9 and 10.

**From an empty directory.** A maintainer copied the original section 3 example. Without `cd billing_app` the CLI could not open `go.mod`. Inside the app it asked for a top-level Account before Invoice. With both steps added and `go tool tram` selecting the pinned version, the app passed tests and served the account and its invoice in development. The generated migration requires an explicit status. The separate desired `.Default("draft")` declaration still failed to compile. The trial entered `draft` as form data.

**From an older app.** On a private file proxy a maintainer upgraded an account-only app with a saved account. No framework checkout was available. The invoice scaffold originally rejected `amount_cents:integer` without disturbing the app or database. On the first candidate (`4446bfc`) both signed limits saved exactly. In Chrome the next value beyond either limit received 400 and silently left the form in place. After trying a small listener on a separate copy, we put the [opt-in behavior](#d79-let-an-editor-supply-a-reading-time) in the blog and the generated field.

On `b95c8b9` the unchanged layout picked up the check. Chrome retained the entered status and focused the invalid amount on the account and invoice pages. The four overflows sent no POST. Correcting just the amount saved the exact limit inside the same Turbo Frame. Bypassing the browser check returned 400 without adding a row. The restarted app and SQLite agreed on 12 invoices for the original account and one for the other account. The [repeatable app test](internal/project/invoice_test.go) exercises both databases, including a typed credit fixture, forged parent ID, an integer-only title and regeneration with an unfinished controller. The fresh browser upgrade used SQLite.

### Correct the invoice in its frame

[Update in D143](#d143-keep-a-child-form-with-its-own-page). A new invoice scaffold now uses `invoices.Input`. Older partials still work.

On both the account and the separate invoices page, type `+0009007199254740993` cents and three spaces for status. The old form showed “Status is required.” after HTTP 422 and cleared both fields. Correcting just the status could no longer submit. As on the [blog’s New post page](#keep-the-post-editable-after-a-validation-error), relying on Back can lose work or restore it for another person.

Use ordinary app-owned Go data beside the HTML. For a top-level form this is `Input` in the resource's view package. A nested form shares a named type such as `partials.InvoiceInput` with its parent page. Both views take an input value and a message. For a fresh form, give them an empty value and no message. On validation failure the controller sets each field explicitly. It takes strings from the submitted parameters and preserves the original spelling of a valid integer from the POST body. Leave parent IDs with the route. No browser storage, generalized form API or new dependency. This adds one editable Go file per scaffold and requires checking the prefilled fields alongside the form when changing the allowed inputs. Regeneration leaves the controller and input file alone.

**Visibility.** Scaffolds serve public examples. A warning after generation and the app guide both say so. Skip refilling a small set of conventional credential names, listed in [the seed](internal/generate/scaffold.go). That cannot classify private data. The generated actions still accept and display saved fields. Use the authentication generator for credentials. Enforce the app’s access rules on each protected action.

**Check.** The original [app tests](internal/project/invoice_test.go) failed on lost fields for an account, invoice and memo. Invalid bytes also returned in a trial response. Reject invalid UTF-8 and NUL without echoing the submitted fields. Keep the error in the Turbo Frame for a nested resource. Check escaping and a first newline inside a textarea. A new invoice worked against the previous account scaffold and preserved the parent signature. In Chrome Headless Shell 159 on SQLite, both invoice pages retained the exact amount and spaces after rejection. Correcting only the status saved one row per attempt in the original frame, with the exact integer in SQLite. The other account remained empty. Back returned to a blank form. The trial with two public accounts did not involve signing in.

### Add sign-in to that billing app

The next maintainer followed the sign-in instructions at `88feb98`. Both command orders stopped at `refusing to replace apptest/account_fixtures.go`. The generator preserved the existing files. Moving just the file failed at compile time. Both sets of tests used `Fixtures.Account`, and only the billing model had `Invoices()`. A private trial renamed the login helper to `Fixtures.Login` and worked, but that could have repeated the conflict in an app with a Login model.

Keep the billing account on the app's fixture set and put the [login helper](blog/apptest/auth.go) on the app's test session. Use the same two types in a generated app as in the [workflow test](internal/project/invoice_test.go).

```go
account := s.Fixtures().Account("first")
login := s.LoginAccount("first")
s.As(login).Get(routes.AccountInvoicesPath(account.ID))
```

A login identifies a person. A billing account groups invoices. The former has a string ID and the latter an integer ID. The app has to establish their relationship. Both commands work in either order without reserving a business name, and the compiler distinguishes the two account types. A separate collection of authentication fixtures would add an extra lookup for the single kind of login record. The ordinary Go method stays in `apptest/auth.go`, outside the scaffold file pattern. The generator refuses to replace either auth test file. A custom method named `Session.LoginAccount` in another file would need a rename.

The old CLI failed the two new tests on both databases. After the change an existing account and its credit fixture kept their edits, a named login could sign in and the credit was visible at the same account path. The reverse order has a generation check. In a separate SQLite upgrade using a local dependency, the previous login fixtures retained an edited email and still passed their sign-in tests. Scaffolding Account there required [moving the existing helper](REFERENCE.md#test-with-named-records) by hand. Regeneration cannot rewrite app-owned code. This is an app test change and needs no migration.

**Testing a repeated amount.** A controller test needs to reject two submitted amounts even when they are equal. Its first draft built HTTP requests by hand. Let [the app test harness](apptest/form.go) send a `[]string` for one field, preserving the order across both URL-encoded and multipart forms. An empty slice sends no values. The workflow now checks missing, repeated and malformed amounts, then saves `+4900` through the same session. This follows sections 3, 5–7 and 9.

**The guide.** A maintainer ran both compiled-server examples exactly on Linux. In empty directories the billing app opened its list and the blog had no author. After creating a login in the printed directory, publishing and restarting, the same article and invoice were still available. The app guide now names both login commands. We also ran the [package example](auth/doc.go) against a fresh Post scaffold. On both engines a guest saw only the list, a guest POST got 401, a bad token got 403 and an author could retry after 422 with the title intact.

### Keep the next reader’s invoice form empty

The first browser trial used Chrome Headless Shell. In full Chrome 159 at `6c5affe`, a new reader saw `845` and `unsent` after the previous reader signed out. Both the account page and invoice list restored the original document, including its Turbo Frame. Neither value came from the database. The saved invoices had the right values. The public scaffold has no ownership checks, but another person should never inherit a half-written reply or invoice merely by signing in.

Use the blog’s two-part [history policy](#when-back-restores-the-whole-page) for forms in new scaffolds. Ask the browser to skip field restoration and send `Cache-Control: no-store` on the HTML. Include a parent's Show action when adding a child form, including to a compatible older scaffold. Leave pages without forms alone. Existing app-owned controllers and forms need [an explicit edit](REFERENCE.md#start-from-an-empty-directory).

On the test billing app the same person could still return to an unfinished invoice. After a session change, Back fetched new documents with blank forms on both pages. [The installed journal check](internal/check/consumer_history.go) also found the first reader's text on both reply forms before this change. It checks the top-level form too. That one was already clear on this run. With the new headers all three forms were empty on SQLite and PostgreSQL in full Chrome 159. The second reader stayed signed in and the saved post and reply were unchanged. Check the headers directly for GET and 422 responses as well. Only the repository check uses a browser. Ordinary app tests still run without Chrome.

**Private upgrade trial.** An independent billing app at PR 32 had two accounts before the upgrade. Its guide described upgrading the dependency, but omitted a nested integer example. On a copy we upgraded to `1b0683c`, regenerated, added Invoice and migrated. The compiled server ran its migrations twice. In Chrome, save zero and `9007199254740993`. After a 422, `000147` stayed in the form. Changing only the status saved 147. The server rejected a fraction and an overflow with 400.

Restart the local server and restore a backup. Run the previous binary on that file, then return to the new one. Both original accounts still opened. Only the first had invoices. All three amounts and statuses, SQLite's integrity and foreign keys and a byte comparison of the three copies agreed. This exercise used local processes and one SQLite database. It leaves the public release test on a clean host open.

## D81. Correct a published title without losing a newer edit

**Trial.** An author spots a typo after sharing a link. Let that account correct the title without replacing the post. Keep the original URL, publication date, byline, reading time, body, replies, download and ownership. A second tab may contain older work. Reject its stale submission even if the current title happens to be the same again. Keep the attempted correction available and show the current title. A forged owner field or matching byline must never grant access.

Start with a fresh agent and a private copy of the blog. The app pins a module assembled from `d6b2ac9`. It has its own README and no framework checkout. Ask for working app code, a failing test, the paths and commands to verify it and the first missing instruction. Compare the result with a general Update action or generated save method only after seeing the app. A full save can overwrite unrelated changes. A read followed by an independent write can lose work.

Require a browser check and both databases. Use two tabs and compare old and new links. Simulate an older server taking back traffic after a correction and accepting a new reply. Verify both writes after switching forward again. Keep this trial separate from writing to a Rails database. The chapter experiment still leaves Rails in charge of every write. Follows sections 1–7 and 9 and invariants 1–10.

**What the first agent saw.** The installed app test started with a guest POST returning 404 instead of 401. A maintainer used a nested form, a title revision with a zero default and a conditional SQL update. No route extension or generated update method was necessary. The first question the guide missed was how to bind a required number on a form with no table. The app read it as a string and parsed it in the action.

All of the installed app's own tests passed, including one title changed back to the original and a stale attempt after that. The [cache check](internal/check/cache.go) on `2c2a9a7` then failed. The post still contained the author's private token after upload because a new title form was always present. This was the owner's page. The test does not establish that another reader received it.

**Keep the public page simple.** Offer the owner a link to a separate correction form at `/posts/{post_id}/corrections`. Require the owner on both the GET and the POST. Keep the current title, the proposed text and the revision on that screen. Keep the original post page and URL for successful saves. A short second page costs a click and keeps the correction token out of the discussion. A successful correction should change only the title, its revision and the update timestamp. Keep the original checks for guest and owner forms, uploaded files and broadcast contents.

**Which edit survives?** With the separate page at `88598d4`, [two tabs in Chrome](internal/check/corrections.go) prepared competing titles on both databases. One saved, the second showed the latest title, kept its draft and offered a deliberate retry. In a separate HTTP trial we held back the final byte of two saves for the same revision, then released both. All 100 pairs per engine returned one redirect and one conflict. We checked the winner and revision in the database, the attempted value in the form and the public title. An earlier long SQLite run stopped during a read. The helper shuts its server down at one minute. A controlled repeat reached the post at 59.38 s and got a refused connection at 60.50 s. The original run did not retain the error type. The complete run allowed a longer lifetime for the disposable server and finished in 29.67 s. Shipping checks kept their limits.

**Switch back.** Start the installed blog from `d6b2ac9`, add a post with a reply and a file, stop it, migrate and run the candidate. Confirm the original session works. After a correction check the original address, monthly archive and both lists. Compare the author, creation time, byline, reading time, body, reply and download bytes. Run the previous binary on the upgraded database. Have it add a new post and reply. Switch forward again, correct the new post at revision zero and check both writes. Both engines passed. This tests one server at a time and retains the added column. It says nothing about downgrading the schema or returning to a version from before ownership checks.

**When Back restores a form.** After the author left an unsaved correction, a second tab saved a new one. On both databases Chrome Headless Shell 159 showed the new heading and revision 1 alongside the earlier unsent input. The server would have accepted that combination as a fresh correction. Ask the browser to clear the correction field on history navigation with `autocomplete="off"`, as in [the New post form](#keep-the-next-authors-form-empty). The two-tab check reproduced the mismatch at revision 2 and now requires agreement between the displayed title, the form and the revision. An explicit stale submit still retains the attempted correction. A visit through Back can discard it. The original author must still sign in. A different account received 403 on this page.

**When the whole document survives.** Full Chrome 158 sometimes brought back the old page for the same signed-in author. It kept the original title, the unsent input and revision 1 together. A test requiring revision 2 in every case failed there. The [browser check](internal/check/corrections.go) now checks the identity of the document. A fresh page must show the latest title, the latest revision and matching input. When the same document returns, the test requires all three original values, then submits the form. The save must receive 409, leave the newer title in place and present the attempted correction alongside revision 2. Both pathways passed on SQLite and PostgreSQL.

**An imported revision.** A post created with the last signed 64-bit revision exposed a difference between the engines. A further correction redirected on SQLite but stored a floating-point result the generated reader could no longer scan. PostgreSQL rejected the addition and returned 500. The [model](blog/app/models/post.go) now stops before adding one to a matching maximum. The [test](blog/app/controllers/corrections_test.go) saves the final valid increment, verifies a stale maximum still gets 409 and requires 422 with the proposed text on a matching maximum. Both engines keep the saved title, revision and timestamp unchanged on rejection.

**Which build are we measuring?** In the direct checks, [one diagnostic file per binary](DEV_LOOP.md#isolate-the-timing-file-for-each-build) prevents reading a previous build's timings and avoids truncating that file on the next edit. The cost is a few extra temporary files. Keep Go’s timing detail and both writes inside the measured build. All HTTP checks, sample counts, the Linux limit and the live checks are unchanged. Follows [D29](#d29-linux-is-the-reference-environment) and invariants 8 and 9.

## D82. Test duplicate form fields in the app

**How the [invoice harness](#add-sign-in-to-that-billing-app) got repeated fields.** A controller test needs to send `revision=0&revision=0`. Reading the first value makes that look like a valid correction. A separate HTTP trial could send the duplicate but a key in `apptest.Form` accepted only one string or file. Having each app construct an HTTP request would give up the test session, cookies and automatic form token.

Let an app supply `"revision": []string{"0", "0"}` in the same form. Use the standard library's repeated values and send each occurrence in order, including when a file makes the request multipart. Keep single strings and files working. Empty slices supply no values. Record whether the app explicitly provided the token field before filling in a token. Keep errors free of form data.

Keep the app's rule in its action. A title revision must consist of unsigned decimal digits within the existing signed range. Bind a permitted string on this custom form, authenticate the account first and ask `ctx.FormInt64` to check the body for a single required number. Check for a sign as part of this app's rule. The parsed body is shared. Parsing just the permitted string loses duplicates and file parts. Inferring a constraint by inspecting an unfinished controller would make regeneration depend on application code. Adding a special type to every route is premature with one example. The schema still supplies the types on table-backed forms.

**Check.** Use the real correction action to reject a repeated revision and a file named revision. Verify both form encodings in the harness. Reject the old shorthand of reading just the first value in a deliberately broken copy. Follows sections 2–7 and 9 and invariants 7, 9 and 10.

**Observed.** The old test helper rejected the repeated values before reaching the controller. The new checks passed on both databases. Substituting a parse of the first string in a disposable SQLite controller made both repeated revisions redirect with 303 instead of returning 400. The file-only case still failed as it should because the first string was empty. The same API let the [invoice tests](internal/project/invoice_test.go) remove their hand-written HTTP setup.

## D83. Keep a public Markdown address

**The first real book.** We ran the published [Writebook](https://github.com/basecamp/writebook/tree/45422f2d243e364d9ec69baae28eafca5f330164) Rails application locally with invented books on SQLite. [Its routes](https://github.com/basecamp/writebook/blob/45422f2d243e364d9ec69baae28eafca5f330164/config/routes.rb) put an ID at the very start. A URL such as `/1/field-notes/1/intro.md` asks for the Markdown source of one leaf. [Writebook](https://github.com/basecamp/writebook/blob/45422f2d243e364d9ec69baae28eafca5f330164/app/controllers/concerns/set_book_leaf.rb) finds the book the reader may see and then an active leaf of that book. Old slugs still work after a rename. A private book, a trashed leaf or an ID in the wrong book must stay missing.

A fresh agent began with `tram new reader` from a private module proxy pinned to `772a98d`, the app instructions and the public Rails source. A guest request test returned 404 instead of 200. The first route they wrote was `/{book_id}/{book_slug}/{id}/{slug}.md`. Generation rejected the initial capture. With a prefix it rejected the ending with the same message. There was also no way to return Markdown through the controller. A local adapter rewrote the URL, inspected the result and replaced the plain text media type. It served the right content but omitted three headers. A stricter comparison failed for cache control, the entity tag and Vary.

**App first.** Give a reader the original text of a blog post at a stable link derived from its UTC publication month and ID. Keep corrections, account details, replies, file contents and form tokens out of the source. Link it from the post. The original HTML address continues to work. Serve source as text with its own media type. Never render the Markdown as HTML.

```go
{Name: "post_exports", Only: route.Show, Path: "/{year}/{month}/posts/{id}.md"}
```

**Decision.** Reuse the typed read in [D69](#d69-give-an-existing-bookmark-a-typed-route) and Go's standard HTTP matcher. Let a named segment start a path with multiple segments. Allow one required, literal final extension on its last capture. Keep HTML aliases separate. The helper adds the suffix. Before dispatch, remove it once and validate the decoded value. Refuse overlap using the pattern the server actually registers, even for two different extensions on the same captures. The matcher reserves that whole path shape. Keep the framework's `_tram` namespace inaccessible through a leading capture. Generated code still has to catch a wrong controller signature and a bad link at compile time.

Write `return ctx.Markdown(post.Body)` for the response. Send the exact source as `text/markdown; charset=utf-8` with sniffing disabled. An arbitrary writer would bypass the response state Tram already tracks. A separate handler for each migrated link bypasses the generated paths, controller and tests. A full content negotiation layer or a Markdown renderer would do work neither app needs. Keep publication, canonical URLs, representation-specific escaping, cache policy and the handoff boundary in the app.

**Check.** Start with a failing blog link. Compare the downloaded bytes with the post as entered, including characters that HTML would escape. Reject a wrong date and identifier. Generate with a broken controller, verify a conflict fails before replacing files, repair the action and boot. Test the installed reader without the URL and media type adapters. Compare anonymous reads against the actual Rails application before, during and after moving the link. Follows sections 1–7 and 9 and invariants 1–4, 6–10.

**What changed for the reader.** The blog on its old generator failed the link assertion before upload. Its route failed at `{year}`, then at `{id}.md` with a temporary fixed prefix. The new action failed to compile at `ctx.Markdown`. After integration, Chrome [saved the file](internal/check/downloads.go) and compared its bytes and filename on both databases. A separate request checked its headers. The attachment and live checks now distinguish the two downloads and require the exact count before and after an upload. See [the controller test](blog/app/controllers/post_exports_test.go) for a title correction, the UTC month boundary and special characters.

The same external maintainer upgraded to a local module containing `073b49b` and removed the URL and media type workarounds. Only the publishing app knows how to authenticate a reader, normalize an ID and slug, compute a canonical URL and reproduce its cache headers. Its test for the generated route uses the app's `apptest.NewReader`. To test its extra HTTP middleware it passes the wrapped handler to the framework's `apptest.NewReader` explicitly. The first version of the upgrade guide assumed every reader should migrate. We corrected [the guide](blog/README.md#upgrade-tram). The first route guide still required a fixed prefix, so the new examples now ship in the app as well.

## D84. Compare one moved read with its actual Rails application

**Decision.** Keep a small, optional experiment alongside [the synthetic chapter replay](internal/check/testdata/rails/). The chapter replay exercises both databases, role permissions and more spellings of old URLs. It cannot tell us which assumptions about an established Rails app were wrong. A hand-written imitation of Rails would repeat those assumptions. Use a pinned copy of Writebook as the source of its own schema, routing, access rules, rendering and edits. Create only disposable books. Do not copy the upstream application or its error page into Tram. Keep this experiment out of normal app tests. A real deployment and a change of writer remain separate decisions.

Start a fresh Tram reader and use one loopback address for the comparison. Allowlist only the anonymous Markdown requests we can prove. Capture the Rails responses before switching. Compare the serving app, exact public response bytes, media type, cache headers and redirects. For a missing resource, require an independent 404 on the reader with no book content. Let Rails present its own error page to the browser. Reject a false 404 even if a fallback could supply the page.

Keep writing in Rails during the experiment. Edit a page, rename it and the book, withdraw and restore the book, trash and restore the leaf. Verify the original bookmark and the new address on one running reader. A read from the wrong book or to a private, trashed or missing leaf must fail throughout. Check the SQLite schema and data between intentional writes. Switch back with Tram running, then stop it and check again. A stale public copy after withdrawal and a leftover routing rule should both break the comparison.

A proxy in a test, an anonymous allowlist and invented content let us ask one question without handling accounts, deploying a service or importing customer data. Keep other addresses, formats, queries, conditional reads, sessions and writes with Rails. A green result applies only to the requests compared, the Rails revision and the SQLite setup used. Follows sections 1, 4–7 and 9 and invariants 1, 3, 4, 7, 9 and 10.

**Evidence.** [The comparison](internal/check/testdata/writebook/) uses the Rails application at [45422f2](https://github.com/basecamp/writebook/commit/45422f2d243e364d9ec69baae28eafca5f330164) with its actual models and views. On the initial app we compared exact public bodies on ten reads. That missed absent `Cache-Control`, `Vary` and weak `ETag` headers. The stricter check failed on the first page. After the app restored those headers, all ten matched. On eight missing reads the reader returned nine bytes of plain text. Rails returned 4,237 bytes of HTML. Verify the 404 before having Rails present that page. The frontend then matched on all eight. A misplaced route can serve the right content, so keep checking which process handled the request.

A fresh developer upgraded the installed app with a local module containing the new route and response. The same comparison passed without the URL and content type workarounds. It also passed against a reader generated by the [replay command](internal/check/testdata/writebook/replay.py) from an archive at `0a973cc`. The repeatable version checks hidden pages at every stage, catches four deliberate failures and refuses the test host's private headers even when present with an empty value. It does not perform an authenticated request. The application-specific response adapter still buffers one leaf to compute the tag. It deliberately limits slugs and leaf types. Both the content and deployment are disposable.

### Let the original app keep a link when the title changes

On a disposable book, the old bookmark worked after the editor changed “Intro” to “Café”. Both readers returned 200. Rails wrote `cafe` in the canonical URL and our reader wrote `caf`. “Straße” became `strasse` in Rails and `stra-e` in the reader. A browser could have cached different pages for the same bookmark. Looking at the incoming URL misses an editor's rename.

Keep the publisher in charge of transliteration. The [reader](internal/check/testdata/writebook/reader/app/controllers/leaf_exports.go) checks access in the database first. If the current leaf title contains a non-ASCII character, return `501 Use publisher` with `no-store` to the [local test frontend](internal/check/testdata/writebook/switch.py). Accept only that exact handoff. The frontend asks Rails to serve the original address. Rails already stores the book slug, so the reader can still serve an ASCII section in the renamed book. A second transliteration table or library would have to match the publisher's locale and future changes. This narrower contract costs another request on delegated pages.

The old reader failed at the new handoff. On both databases the app test checks the current and old addresses, hidden pages and a return to an ASCII title. With the real Rails app on SQLite all eight stages passed. The test compares the final response with Rails and requires the right serving app, even when a different app could supply identical bytes. A public 404 remains a failure. A hidden page must never produce the handoff.

**An installation outside the checkout.** The reader pinned to the earlier private commit (`786f5db`) still had the 33-line URL and response type adapter. We upgraded the dependency from GitHub to the merged version (`321786a`), tidied the module, ran `go tool tram generate` against its empty schema, tidied again and ran the app's tests. We used no local replacement or source database. After removing the adapter and changing the route, tests passed on SQLite and PostgreSQL. The standalone binary linked the new revision.

In a separate comparison against Writebook on SQLite, 23 reads stayed on Rails, 11 used the reader and eight misses went from the reader to Rails. Successful responses matched on the compared headers. The reader's own short 404 carried `no-store` while the Rails error page lacked that header. Return the publisher's complete error response. The SQLite dump and data version held between edits. Both switchbacks passed. This installed version of the reader handled plain titles and unconditional reads. The [repeatable comparison](internal/check/testdata/writebook/) also exercises the delegated accented title.

## D85. Avoid a second commit for a local mail preview

**What the reader experienced.** A reply succeeded with HTTP 303 on SQLite in development. The redirected page was still waiting after 4,386 ms when the live check stopped. An asset responded but another request for posts also stalled. Two repeats with diagnostic instrumentation passed the original checks. On one repeat the third reply redirected in 1,040 ms. The next GET took 949 ms. Thread samples showed the post action waiting for the only database connection while the preview worker was claiming the message and acknowledging delivery. Those operations took 530 and 419 ms and included filesystem synchronization. Inserting the message into the in-memory inbox took 26 microseconds. Two other redirected GETs were each under a millisecond. This shows how the page can stall. It cannot establish the cause of the original timeout.

**Try a narrower transaction.** Keep enqueueing the message with the reply itself. For the [local preview](#d55-separate-preview-and-delivery) only, try doing the claim and acknowledgement in one transaction around inserting the preview into memory. Only the concrete in-process inbox qualifies. SMTP and any other sender must still release the connection before calling out. Check for work first on SQLite. Even a no-op update would take a writer lock. Leave the delivery modes, durability, number of database connections, retirement of workers on reload and all timeouts as they are.

On a failed commit or a cancelled worker, keep the queued message available for another worker. An already displayed preview can appear twice if its acknowledgement fails. Do not delete it durably before attempting delivery. Validate the retry path for a malformed queued message. A second mail queue or broker is unnecessary. Leaving the work to the web request risks making an uncommitted reply visible in the preview.

**Check.** Count committed database changes from a separate SQLite connection. Compare the old and new worker over a backlog and one isolated message. Hold the writer lock when idle. Exercise cancellation, a database failure, two workers and the deployed queue on both databases. Run the real browser journey before and after a development edit. Report what happened to delivery and page times separately. Follows sections 4–7, 9 and 11 and invariants 4–7 and 9.

**Result.** [The worker](jobs/queue.go) now uses one transaction for a real development inbox. Acquire the connection within the claim deadline and release it on every outcome. Only the in-memory sender qualifies. Both queues still choose messages and back off failed deliveries using the same SQL. A cancelled transaction leaves its message available. A failed commit can cause a second preview when the message is tried again.

The [SQLite check](jobs/preview_commits_test.go) observes delivery through the inbox and the database from a separate connection. With the default rollback journal the file change counter advanced twice for one message on the old worker and six times for three. Now it advances once and three times. A separate trial of 55 messages measured 110 commits before and 55 after. In both runs the queue drained and the latest 50 previews appeared once each in reverse delivery order. Counting changes with `PRAGMA data_version` would have missed this. Its value on the observer advanced only once for 55 enqueue commits.

**What broke on failure?** A deferred constraint on the first message kept its deletion from committing. The first change replayed that message three times without showing the second one. The previous worker showed both. After a failed acknowledgement release the transaction and connection, then back off the original attempt if it still exists and its counter is unchanged. Never recreate a row or delay a later claim. The [regression tests](jobs/preview_test.go) and an independent two-database trial checked this with the constraint still present, an expired lease, two later claims and a deleted row. Both messages appeared and only the blocked one remained queued. The retry needs a working database. This cannot preserve progress during a database-wide failure.

**Latency remains variable.** On a real Chrome run with the new worker, four replies before a development edit caused four preview commits, plus the original application commits. On one reply the single preview commit alone took 1,343 ms and the redirected GET waited 1,344 ms. The other three redirected GETs took under 0.5 ms each. These were separate runs under different loads. They establish fewer commits and a continuing risk from slow storage. They do not establish a speedup. The check passed including preview after reload.

## D86. Check the submitted app before repairing it

[Also check for a leftover model after a partial restore](#d173-find-a-model-left-behind-after-a-restore).

A maintainer asks an agent to show writers what will be public. The [view](blog/app/views/posts/index.html) gains a warning just above the sign-in or publish form. Can the next maintainer tell whether the submitted binary will show it?

In a separate app an agent received the commit with just this HTML change. The agent confirmed the revision in a clean build. Both signed-out and signed-in visitors received a 200 at `/posts` without the warning. In a second clean copy, `go tool tram test` passed and changed `app/views/posts/index_gen.go`. The new build showed the warning to both visitors. The first missing instruction was how to check the submitted generated files **before** any regeneration.

Run `go tool tram generate --check` on a clean copy. Exit silently on agreement. Otherwise stop and name the files that generation would create, update or remove. Run `go tool tram generate` to repair the app, review those changes, include them in the commit and repeat the check. Keep ordinary `test` and `dev` convenient when editing.

**Why a flag?** Running `generate` and checking a Git diff changes the evidence, misses untracked files by default and needs a repository. Comparing a saved checksum is another source of truth. Share the generator's own read, validation, formatting and ownership checks. Separate the plan from its application and use Go's standard library to compare bytes. This is part of Tram's command interface. It adds a mode and a duty to keep both paths together when generators change. Report relative filenames without dumping generated code.

This checks what plain generation can derive from this app's current sources and saved schema. It cannot establish that the schema matches a running database, that app code builds, that a file is committed or that an HTTP response is correct. Preserve stale-build recovery even with a broken controller. Follows from sections 1, 3, 6 and 9 and invariants 2, 4 and 9.

**Proof.** [The app test](blog/app/controllers/publishing_test.go) failed on the missing warning. Once the view was regenerated, both visitor states passed. The old CLI returned usage instead of a diagnosis. [The repository check](internal/check/main.go) now runs the pinned command on the submitted blog before testing it. With an unparseable controller the candidate stopped on an HTML-only change, separately named a missing routes file, then accepted the restored files. [D3](internal/check/migrate.go) checks the stale page and repair instruction with that controller still broken.

In a separate read-only copy without Git the clean check passed. A mixed case reported the obsolete view, missing paths and stale view. Names, bytes and modification times were unchanged. Plain generation repaired all three. In the original outside app both an installed candidate and the app tool after a local module upgrade independently named only the stale view. Regeneration may still fail at write time.

**A second maintainer.** With only the pinned app and its guide, a fresh agent ran the check before testing. It named one file and left Git clean. The agent rejected the submission, built the unchanged app and observed the missing notice on both pages. The agent repaired the view and added a regression test that failed on the submitted app. In a fresh archive of the corrected app, the agent checked, built and then tested. Both SQLite responses now showed the warning once before the relevant control. The first missing instruction was how to add an author. The guide now points to the app’s own command and distinguishes local accounts from deployment accounts.

**A merge that looked clean.** At `8d00560` Git combined the notice above New post with a form that keeps rejected values. Neither the HTML nor its generated Go had a merge conflict. The check named just `app/views/posts/index_gen.go`. Six `//line` directives were one line behind the HTML. Regeneration changed only those six positions. Checking the merged commit preserves the compiler’s source locations as well as what the visitor sees.

**When the field disappears from the route.** In the blog and a new journal, removing `byline` from `Permit` changed the output of `go tool tram routes`. Both apps still built and passed `go test -count=1 ./...`. In request tests both stored `Old field` on SQLite and PostgreSQL. Regeneration left that column empty on the same submission. The blog’s existing tests then caught the change in behavior. The journal’s tests stayed green.

Keep the [comparison before the build](blog/README.md#run-the-compiled-app), as [sqlc does for queries](https://docs.sqlc.dev/en/latest/howto/ci-cd.html). A fresh maintainer given only the journal and its README put it first and stopped on the router. A trial `tram check` gave the same diagnosis. A generated test comparing the declarations to a snapshot passed after restoring just an older router. Even a test invoking the CLI could give a [cached result](https://pkg.go.dev/cmd/go#hdr-Test_packages). Keep one comparison in the pinned generator. [TestCheckDrift](internal/generate/generate_test.go) exercises a narrowed form, the untouched submission and repair.

## D87. Keep a new app's generated files stable through a Git checkout

Two new copies of the same app commit disagreed on [D86](#d86-check-the-submitted-app-before-repairing-it). On Linux we used Git's `core.autocrlf=true` option for one checkout. It changed the line endings in a generated Go header. Both checking and repair refused to overwrite what now looked like a user file. Keeping only the generated Go files on LF still changed both compiled views. Their source HTML had also been converted. Sections 4 and 5 require identical generated output and protection for app files.

The [starter](internal/project/starter/.gitattributes) now requests LF at checkout for the view inputs and the specific generated Go paths. The reference repo already uses LF. Leave ordinary app code and uploads alone. Do not rewrite Git settings, normalize all output during comparison or relax ownership checks. These files belong to the new app once created. Existing apps can adopt the patterns themselves. Editors still control the bytes saved between checkouts.

[The starter check](internal/project/new_test.go) uses a disposable Git index and a checkout with CRLF in `main.go`. On the old app it failed on `app/views/layouts/page_gen.go`. A two-scaffold app with the new attributes passed the check. Editing one page then implicated just that page. Repair preserved the source, a custom controller and a binary file. In another fresh checkout account generation worked and the opt-in path preserved custom startup code. This is a Git behavior check. The Windows job checks the actual platform. Follows from sections 1, 4, 6 and 9 and invariants 2, 3, 9 and 10.

## D88. Let developers edit the blog without scanning uploads

Leave [the blog](blog/storage.go) running under `go tool tram dev`. Fill its local store with a few thousand objects. The next edit should refresh the page without walking every uploaded file. If the developer lacks permission to list the upload directory, the app should still be able to start, report its own storage errors and reload a controller or a view.

The watcher checks its inputs every 25 ms to catch even a same-size edit with the same timestamp. In two isolated Linux trials on the blog at `bd1c639`, 100 polls per case, an empty local store cost 40–42 ms of CPU each second. With 4,000 five-byte files named like the real stored objects, that rose to 158–159 ms. The 53 source inputs were identical. A directory with no access stopped the first scan. Individual objects with no access did not. Real object names could not trigger compilation. These samples measure the watcher alone.

Use the standard library's directory skip for `var/storage` at the app root, the default used by the blog and [new apps](internal/project/starter/.gitignore). Leave neighboring packages, directories of the same name deeper in the tree and all other source checks intact. Never infer the actual storage location from app-specific environment variables. The watcher will still visit custom paths under the app. Keep runtime objects away from source code. This change affects neither file permissions nor the app's ability to access an object. Follows from sections 1, 3, 4, 6 and 9 and invariant 8.

**Before and after.** [TestInputs](internal/dev/dev_test.go) initially found a stray Go file under the default store. It now skips the store while still watching `var/example.go` and `other/var/storage/kept.go`. With 4,000 objects the isolated watch loop cost 37–38 ms of CPU per second after the change. With no objects it cost 37–46 ms.

An independent maintainer started both blog versions under `go tool tram dev` on SQLite. With the directory inaccessible, the original served only 503 for four seconds. The fixed blog reached 200 in 1.26 seconds. With one real attachment and 4,000 synthetic objects, neither version restarted on object creation. When access was revoked live, the original still served the stale page two seconds after each edit. The new version served the controller and HTML edits in 679 and 614 ms. On both versions the download itself returned 500 while access was denied. The post stayed readable and the original bytes returned after restoring access. These are individual observations. They do not predict build or disk latency.

### Tell a file write from a build

The direct controller and HTML checks measured the whole save, but the column called “compile” included writing the source. A diagnostic run with 50 extra resources measured a 1,146 ms HTML edit. The report attributed 756 ms to compilation. The source write took 519 ms. Other work in the Go build outside the link took 237 ms. A separate Go action graph timed the link at 326 ms. This distinction matters on [slow storage](DEV_LOOP.md#what-delayed-saves-on-wsl2).

Keep the [same total](internal/check/devloop.go) from the instant before writing the file until the edited page reaches HTTP. Show save, generation, build excluding link, link and restart through HTTP separately. For a controller the build starts immediately after the save. A clock discrepancy can make wall-time diagnostics unusable. In that case show the two affected numbers as unavailable and keep the measured total. A missing graph still fails. The [regression check](internal/check/devloop_test.go) accounts for the sample above and checks a simulated slow write ending exactly at the Linux limit as well as one nanosecond below it. The running server and its live check do not change.

### Account for time after linking

One [direct view edit](DEV_LOOP.md#checking-generated-model-names) spent 3,511 ms after the link action, before `go build` returned. That interval includes installing the executable. The old result cannot say which part was slow.

For edits that reach one second, [read the existing graph](internal/check/devloop.go) after the HTTP check. Show the time from link completion to the start of Go’s `link-install` action, the action itself and the remaining time until the command returned. These three parts divide the reported “after link” interval. Adding them to the total would count the wait twice. Installation covers whatever Go did in that action. It cannot tell us how much time the disk spent writing.

This uses an internal Go diagnostic. Keep the original breakdown if install times are missing, malformed, ambiguous, out of order, outside the build or inconsistent with the elapsed clock. [Tests](internal/check/devloop_test.go) exercise the one-second boundary and the fallback. A missing link action still fails the check. There is no extra work between the save and its HTTP response. Live reload and the budget stay the same.

### Trace a running build

When a live edit misses [one second](VISION.md#5-architectural-invariants), look for `tram dev: app ready` in the log. The [five misses after a model change](DEV_LOOP.md#repeating-the-empty-directory-check) showed how long the build took. They could not tell us how much of it we spent preparing files for Go or checking the sources again.

[Time the command](internal/dev/child.go) with Go’s monotonic clock. Both [overlay paths](internal/dev/overlay.go) use the same boundary. In the [test](internal/dev/dev_test.go), the 510 ms build ends with this breakdown.

```text
[before go build 3ms, go build 505ms, after go build 2ms]
```

These times divide the build already reported on that line and round independently. The middle includes starting the command, waiting for it and collecting its output. It says little about CPU usage. Keep the times with the child that actually served the edit. A failed attempt cannot supply the next build’s times. The live checks request this detail and keep the log on failure. Ordinary `tram dev` output stays the same.

To see where the time went inside Go, run `go run ./internal/check watchtrace` separately. It repeats the edits on a disposable blog, including repair after a compile error, and [reads Go’s action graph](internal/check/watchtrace.go) after each new heading reaches HTTP. Keep the normal check as the measure of the experience. Tracing writes a graph during the build and renames it before starting the app. That rename counts toward startup. An earlier build may have stalled at a different point.

Reuse Go’s diagnostic and the direct check’s reader. A timer around the command alone cannot separate these cases. Tracing every build would put the extra writes in the path we are measuring. Only this check creates a private directory in its temporary app. Each successful build moves its graph there with the build’s start, finish and elapsed time. The check requires a single build in the save interval and a single timed link inside it. Reject a wall clock discrepancy of more than one displayed millisecond. [Missing or ambiguous details](internal/check/watchtrace_test.go) fail the diagnostic. If the graph goes missing after a successful build, the new app still answers. Keep the raw graphs out of check output and discard them with the app.

The [controlled trial](DEV_LOOP.md#following-a-running-build) delayed three different parts of a build. Only the new check distinguished all three. No generated files change. Follows from sections 5, 6 and 9, especially invariants 8 and 9.

## D89. Check a returning visitor's request

A fresh maintainer wrote [the blog test](blog/app/controllers/pages_test.go) to follow the two scripts linked from the posts page. On a second request the browser can reuse an unchanged script. On a stale tag it should get the current one. The test stopped at the first header read. The response could assert a known value, but the maintainer needed to send the value from the running app.

```go
first := s.Get(path)
tag := first.Header("ETag")
s.GetWithHeader(path, "If-None-Match", tag).AssertStatus(304).AssertBody("")
```

Use one header on one GET. Support the same call in a normal app session and in [a reader test](#d78-test-a-reader-against-the-old-schema). Read exactly one nonempty value from the committed response, after checking the status. Keep header values and payloads out of assertion diagnostics. Preserve the current `Get` signature. Avoid setting sticky headers on a session, parsing the layout inside the framework or requiring the test to calculate the server's hash. Use the existing Go HTTP recorder.

**A second app needs the same test.** A direct comparison with the pinned [Writebook publisher](#d84-compare-one-moved-read-with-its-actual-rails-application) found a 109-byte 200 where a repeat visit to the original address returned an empty 304 in Rails. The first visit and the tag itself matched. The publisher also distinguished the exact weak tag it sent from a strong form, a list and a wildcard. Keep those rules in the reader's own adapter. Delegate only a single matching-format request header to that app in the experiment. Resolve current visibility and content before comparing the tag. Keep all previous controls. Follows from sections 1, 3–7 and 9 and invariants 2, 5–7, 9 and 10.

**Checks.** [The blog test](blog/app/controllers/pages_test.go) failed to compile at the first header read. With the two calls both script links returned an empty 304 for a current tag and the correct script for a stale tag. Use the existing `x/net/http/httpguts` validators for test inputs. They stay inside the harness. Callers cannot change the host with a header.

[The installed reader's test](internal/check/testdata/writebook/reader/app/controllers/leaf_exports_test.go) and the [publisher comparison](internal/check/testdata/writebook/) both rejected the original reader's full 200. The updated app matched the original on the first repeat visit, edits, renames, withdrawal, republication, trash and restore. Both rollbacks reached Rails, even with an unchanged tag. A client that silently discards an unexpected 304 body could hide a difference. Check for a stray byte on the connection and reject a content length or type on that response. This covers one conditional form and keeps the original comparison of anonymous reads.

### Tell which browser action stopped

On one Linux runner the standalone SQLite check reported a Chrome document warning and a bare deadline. It left two pages, several actions and the final database-backed read in question. A second runner stopped before the first navigation, while waiting for Chrome's initial response. Both went on to pass the author check. These observations do not establish a common cause.

**Decision.** [The reply check](internal/check/browser.go) identifies the post or discussion page, startup, opening the page, checking the form, sending either reply, waiting for the original frame or reading the saved result. Start Chrome explicitly inside the existing 25-second allowance so startup has its own time. Keep the five-second limit for an inline response. Report fixed action names and selected error categories. Browser errors can carry page content or private addresses. [Exercise the failure message](internal/check/browser_test.go) without requiring Chrome.

**Proof.** A missing submit button must still fail. Disabling one in a disposable app failed at 25.07 seconds before the change and 25.08 seconds with the action named. Both versions passed 16 ordinary page checks in total across Chrome 158 and 159 and both databases. In a separate controlled trial a delayed document reply alone produced a submission error. Holding both the document and script evaluation replies reproduced the earlier bare deadline and document warning. The updated check reported the post page and form evaluation. This shows which failures the diagnostic can distinguish. The original stall remains unexplained. Follows sections 4, 5 and 10 and invariants 9 and 10.

**When startup times out before navigation.** On [main after #74](https://github.com/tramhq/tram/actions/runs/49183255587/job/151300889684) and [the #81 trial](https://github.com/tramhq/tram/actions/runs/49194963470/job/151338626207), startup used the whole allowance. Both passed on an unchanged repeat. Pausing three different startup calls gave the same message. [Distinguish](internal/check/browser_test.go) a connection that never completed, a connected browser still finding or attaching a tab, and setup on an attached tab. The injected delays each failed at 25 seconds as before. An already expired deadline checks the first message through the real startup call without launching Chrome. Recheck these boundaries on a chromedp upgrade. The cause of the original stalls is unknown.

## D90. Resume a private draft

**Confirmed.** Give each signed-in author one [private workspace](blog/app/views/drafts/index.html). A partial title or body is enough to save. The author chooses when to save and can return after a restart. This adds a table, a route and a second form to the blog. It keeps the publishing form immediate and leaves the rules for private writing in the app. Follows sections 1, 2, 4–6 and 9, especially invariants 2, 3, 6, 9 and 10.

**Why separate the data and the address?** Older readers of `posts` know nothing about a draft flag. During [a rollback](internal/check/draft_handoff_test.go), even a submission marked `intent=draft` to the old `/posts` action creates a public post. That same server returns 404 for an open draft form sent to `/drafts`. Leave the new table in place when switching binaries. Test each version pair before relying on this.

**Two tabs can both start empty.** A lookup before inserting leaves a race. After creating the table, write `return m.AddUniqueIndex("drafts", "author_id")`. This [small migration helper](db/table.go) reuses the checks and naming of `AddIndex`. Both databases enforce the same non-null key. Creating the index fails if a name is already taken or the existing rows conflict. [The migration tests](db/index_test.go) cover correcting duplicates and retrying. Run `go tool tram db:migrate` from the app to refresh the schema and generated model even while the controller is stale.

**One winner per revision.** The [controller](blog/app/controllers/drafts.go) takes the author from the session. The [model](blog/app/models/draft.go) uses a conditional insert for the first save and matches the author and revision on subsequent writes. Reading the full row reuses the generated column list and scanner, which couples that method to two package-local names. A rejected edit retains its version. A conflict returns 409 and lets the writer compare both copies before trying again. If a later app has emptied the row, keep the attempted text and say there is no saved copy to compare.

**Checks.** [Chrome](internal/check/drafts.go) saves from two tabs, switches writers, goes Back and opens both saved copies after restarting the server. Keep `autocomplete="off"` for the [same reason as New post](#keep-the-next-authors-form-empty). A tab already showing text can retain it. [Submitting that tab after a switch](blog/app/controllers/draft_history_test.go) must fail. In a separate trial on each database, two signed-in sessions submitted 50 pairs of edits. All 100 pairs produced one redirect and one conflict. Synchronizing the requests did not dictate the order of the SQL statements.

## D91. Publish the reviewed revision once

**Confirmed.** Open [Review saved draft](blog/app/views/publications/index.html) in another tab. The author can read the exact saved title and body while keeping later edits in the original editor. A second button on the edit form could submit unfinished text. Replacing the editor with a review would risk losing it. A separate page costs another request and makes the transition to public clear. Follows sections 1–6 and 9, especially invariants 2, 3, 5–7, 9 and 10.

**Which copy?** The [form](blog/config/routes.go) posts the draft ID and revision with the session token to `/publications`. The [action](blog/app/controllers/publications.go) checks the signed-in author’s own row and builds the post from that row. A partial draft can stay private. Publishing requires both a title and a body. The form identifies the reviewed version. An author can also deliberately submit the current values for their own draft. This checks ownership and freshness. It cannot prove someone read a page.

**What if two requests arrive together?** Within `ctx.Transaction`, [the conditional update](blog/app/models/draft.go) matches the ID, author and revision. A matching row keeps its identity, clears its text and advances its revision. Deleting it could let a new draft reuse revision one and make an old edit form valid again. The post is created in the same transaction. A failed insert rolls both writes back. Checking the revision only before the transaction would leave a window for another tab to change the row. A simulated failure before clearing the draft would miss a broken rollback. The [controller tests](blog/app/controllers/publications_test.go) force an insert failure and retry. [Another test](blog/app/controllers/publication_history_test.go) restores identical text after a change and resubmits the first review.

**Recovery.** [D90](#d90-resume-a-private-draft) already added the table. Regenerate the route and views with `go tool tram generate` even with a broken controller. The earlier editor can still save and advance the same revision. It has no publication route. In a trial on each database, the writer lost a successful response, switched to the earlier editor, saved another draft and switched forward. The old form got 409. The new draft stayed private. Only one post appeared.

**Evidence.** On each database, 25 pairs of submissions competed to publish the same revision. A further 25 pairs raced an edit with publication, and ten delayed the edit. Every pair returned one redirect and one conflict. Both orders occurred. [Chrome](internal/check/publications.go) checks the visible copy, late edits and every byte of the anonymous Markdown download. A fresh maintainer followed the [app guide](blog/README.md#save-two-changes-together) to save a post with its first comment. Removing the transaction on disposable copies left an unwanted post after a rejected reply on both databases.

## D92. Retry a rejected migration

**Confirmed.** Under sections 4 and 5, the migration tools must work while the app is broken and keep the same behavior on both databases. We added `t.String("title")` to `notes` on a clean database and one with a post and a private draft. The field allowed nulls. The generator could not represent it. The old CLI reported failure after the database had recorded the version. The deployed binary skipped generation and reported success. Editing the migration to require a title changed neither database. Both skipped the recorded version.

**Where to check.** Both commands call [db.Migrate](db/migrate.go). Before recording each version, check the new fields in its transaction using the [same rules as generation](internal/schema/fields.go). Correct a rejected version and retry. Rebuild the deployed binary first. Checking inside the CLI would leave deployments exposed. Generating the whole app inside the transaction would make a view error block a migration and require the deployed binary to carry source files. Checking every existing column would also bring unrelated legacy fields into scope. The lower-level `db.Apply` keeps its broader choice of field types.

**One version at a time.** An earlier successful version stays committed. Some apps add the first writable field in a later version. If generation reaches a model with only its key and a reference, it [asks for a new migration](cmd/tram/main_test.go) with a field such as `m.AddString("comments", "body")`. For a field that an old command has already committed, the CLI points to the recorded schema. If a model cannot use that field, [plan a repair on a copy](REFERENCE.md#recover-after-a-failed-migration) and preserve later writes. The deployed command can still report success with that old field present. These checks do not compile app code or prove that every generated name is available in the package.

**Replay from an empty database.** PostgreSQL needs the parent when creating a reference. SQLite could defer the error until the first write. Both migration paths now require the parent first, even in one version. With the SQLite driver, [preparing an insert](db/table.go) resolves the key without executing the statement. A previously recorded order can therefore work on upgrade and fail on a fresh install. Test both paths. For a new model reference, require one non-null integer primary key named `id` on the parent. In addition to [D79’s catalog read](#d79-let-an-editor-supply-a-reading-time), SQLite needs [one query per new reference](db/schema.go) to distinguish a rowid alias from a primary key index that permits nulls.

**Evidence.** The [field tests](db/model_test.go) and [reference tests](db/references_test.go) run against both engines. In an independent rehearsal of both commands on both engines, a first migration added `drafts.subtitle`. The next added `drafts.summary` and created `notes` with the nullable title. The subtitle stayed. The summary, table and second version were absent. Making the title required and retrying twice gave matching schema dumps after refresh. All eight combinations of command, database and starting state passed. On populated copies the original author could still open the post and private draft, and other visitors could not read the draft.

## D93. Reserve generated package names before recording a new table

**Confirmed.** With `posts` present, add a table called `post_params` with a required title. The collection function for the new model and the type for creating posts would both be `models.PostParams`. Both migration commands used to accept this version. Even `generate --check` could pass. The compiler then rejected two declarations in one package.

**Decision.** [Calculate the names](internal/schema/names.go) from the table and its references. Check the model, query, parameters and top-level collection. A child collection is a method on its parent and uses the existing selector check. Validate the new declarations against one another and existing tables inside the pending migration. [D92](#d92-retry-a-rejected-migration) describes how to retry. Generation checks the full schema dump before changing any files. This catches an older recorded conflict. If a conflict is already recorded, [test a repair on a copy](REFERENCE.md#recover-after-a-failed-migration). The compiler still checks the app’s own Go code. The independent migration command must work through a broken build. See sections 2, 4 and 5, especially invariants 3 and 6.

**What else might claim a name?** An [installer](db/migrate.go) identifies its tables after pending migrations run. Some installers depend on new app tables, so running them first would break fresh installs. With a custom installer that owns a plural table named `posts` with an `id` primary key, a fresh install of `post_params` can pass while an upgrade stops. At the start of an upgrade, that table looks like a model. A stale dump cannot settle who owns it. Start new system table names with an underscore, as the built-in installers do. The dump omits only the names returned by registered installers.

**Evidence.** [Both databases](db/model_test.go) rejected the pending conflict and accepted a corrected table in the same version. The existing post, private draft and author access survived both commands. An independent trial of a genuine child table also succeeded. The collection belonged to its parent. [Generator tests](internal/generate/changes_test.go) cover the two commands on a conflicting dump and check other ways that names can coincide. No new rule applies to raw `db.Apply` callers. An older binary still accepts a collision, so test fresh installation as well as upgrade.

## D94. Check recorded attachments against a stopped backup

**The missed failure.** An operator restores a post, opens the latest download and runs a database integrity check. Both pass. On two earlier posts the links can still return HTTP 200 with each other’s files. The set of object keys and the digest of every file can match the original. The missing fact is which post owned each upload.

**Confirmed in the blog.** Give the [blog](blog/attachments_check.go) a command that runs with writers stopped, independently of HTTP, jobs and migrations. Require explicit storage and database settings. [Read the database](db/reader.go), check that each attachment belongs to its recorded post and field, then use the [download checks](storage/attachment.go) on one object at a time. A complete check reports verified and failed counts and the first failing post ID. An interrupted scan has no usable result.

For a table with one attachment field, another app can call [`storage.CheckAttachments`](storage/check.go) with its existing connection, store and field definition, for example `models.Post{}.Attachment()`. The app owns its command and access policy. A generated scaffold has neither an attachment model nor this command.

**Why keep a fingerprint?** A local check has no way to recognize a missing association or two existing posts that traded files. Keep a SHA-256 digest outside the backup. Cover the table and field even for an empty set, then the ordered record IDs, object keys, names, media types, sizes and verified content digests. Lengths delimit each value. Emit the result only after a successful scan. Compare it with a trusted result from the same binary using [the restore procedure](REFERENCE.md#match-each-attachment-to-its-post). A human-readable manifest would help locate a difference but would also list private filenames and keys. The compact result tells an operator when to stop and investigate.

**Evidence and limits.** The [browser check](internal/check/attachment_restore.go) checks a restored upload, then removes it, changes one byte without changing its size, moves the association and deletes the association. SQLite uses a separate database. PostgreSQL copies the two relevant tables to a separate schema. An independent trial found a SQLite field stored as binary that looked correct to Go but made the download return 404. Matching the field in SQL catches that case. A local RustFS rehearsal checked reads on both engines and rejected the wrong bucket. A hosted object store, production backups and concurrent writers remain untested.

Each run holds one database connection and reads every linked file. It can incur storage read charges. The result says nothing about unrelated rows, orphan objects or data lost before the first scan. Two paths can point to the same store. Verify the destination independently. Follows from sections 1, 4 and 5.

## D95. Finish a reply when a Linux service stops

**Confirmed in the blog.** A service manager such as [systemd](https://www.freedesktop.org/software/systemd/man/latest/systemd.kill.html#KillSignal=) can send SIGTERM during an upgrade. The old [blog](blog/main.go) listened for Ctrl+C. On SQLite and PostgreSQL, SIGTERM ended the process after the server had started reading a comment. The client got no redirect and the restarted blog had no reply. This concerns a request already at the app. A [request still at the gateway](#finish-assigned-requests-before-stopping-the-reader) needs a separate handoff.

**Let the executable decide.** Use [signal.NotifyContext](https://pkg.go.dev/os/signal#NotifyContext) just before serving in the blog, the [starter](internal/project/starter/main.go.tmpl) and the [auth example](internal/generate/auth_boot/main.go.tmpl). Keep the [existing server shutdown](internal/serve/serve.go). It closes the listener, signals open WebSockets to disconnect and gives ordinary requests up to five seconds to finish. Installing a handler inside a library would change signal handling for its callers. Catching SIGTERM at the start of every command could leave an account prompt waiting on standard input. Changing the Dockerfile alone would miss standalone deployments. The image already requests SIGINT.

**What belongs to the app.** A version bump leaves `main.go` alone. Follow the [manual upgrade](REFERENCE.md#stop-a-linux-service). A first auth install can still replace an exact older starter, including one with CRLF endings. Compare [known versions](internal/generate/auth_boot.go) before writing. A single added comment is enough to require the custom startup path. A second install in an app with session routes still stops at the route conflict.

**Proof and limits.** The [Linux check](internal/check/shutdown.go) holds the last byte of a reply. After HTTP 100 Continue it sends SIGTERM, waits for the listener to close, completes the form and requires a 303 to the post, exit status zero and one copy of the text after restart. The old executable failed. A clean Linux VM also tested keeping the body back past the deadline. The updated process exited with status 1 after five seconds, without a redirect or a saved reply. An interrupted response alone cannot tell a client whether a write committed. Check before resubmitting. Follows sections 4, 5 and 12.

## D96. Find a post by part of its title

A maintainer received [the blog guide](blog/README.md) and a reader’s request to find an old title, switch between all posts and one author’s work, and share a page of results. The first gap in the guide was how to read a query on a GET request. Use `ctx.Query()` and Go’s `net/url` for links. The [view](blog/app/views/posts/index.html) submits a regular search form. The same guidance goes in [new apps](internal/project/starter/README.md.tmpl).

```go
filter := models.PostFilter{TitleContains: "a+b", Before: before}
page, err := models.Posts().AuthorPage(ctx, session.ID, filter)
```

[D73](#d73-let-an-author-find-older-posts) used a single cursor. Both lists now take one typed [filter](blog/app/models/post_page.go). Replacing the cursor in this blog costs a change to its callers. In return the two lists and their links carry the same value. The first attempt added two more methods for the title variants. A chain of reusable scopes would need another query type. This is still one projection and one ordering. Keep these reads in the app and leave [D31](#d31-the-query-surface) open. Account identity comes only from the signed-in session and stays separate from anything in a link.

Match a literal fragment, preserving case and spaces. Reject repeated or malformed values, including line breaks the single-line control would drop. Bind the fragment and compare the title with the result of removing it. SQL `LIKE` has wildcard and case rules that would surprise readers. SQLite’s `instr` and PostgreSQL’s `strpos` would need separate queries. Both engines support `replace` on the blog’s schema. It can scan many titles and construct a replacement string per row. Measure before adopting this example for a large catalogue. Custom collations are untested.

[Controller tests](blog/app/controllers/title_search_test.go) first found unrelated titles and the wrong page boundary. The [browser check](internal/check/post_history.go) caught Chrome restoring an unsent search after an account switch. The input now asks the browser to disable autocomplete. A submitted search remains part of the URL. A saved link to **My posts** always uses the current account. Regenerate after editing the HTML and run the tests. No database change or framework query API is required. Follows from sections 1, 5, 6 and 9.

## D97. Read the routes of a broken app

A fresh maintainer inherited the blog partway through adding nested annotations and four spellings of a chapter bookmark. They read the guide, existing controllers, generated paths, router and `go doc`. They could infer the missing helpers but could not confirm them. The generation check correctly flagged both files as stale.

Run [`go tool tram routes`](REFERENCE.md#find-the-action-behind-a-url) before the next migration or rebuild. The [listing](internal/generate/list_routes.go) and [generator](internal/generate/router.go) share the declaration parser, action order and naming rules. Use Go’s tab writer for text output. Booting the app would require a successful build. Reading checked-in helpers can silently show a previous version. A second parser would have to reproduce the same decisions about names, nesting, suffixes and aliases.

Each public spelling from `config/routes.go` has a row. Show the canonical helper once, along with the keys in `Permit` for a Create. Reuse route checks that can run from the declaration alone. Bad declarations fail before printing rows. The listing omits checks requiring the model schema. A listed route can still fail generation or compilation, or be inaccessible to the visitor. Keep [checking for drift](#d86-check-the-submitted-app-before-repairing-it) and test requests. No generated output needs updating to start using this command.

The [new-app check](internal/check/benchmark.go) requires the nested reply URL and its exact permitted field before migration. [Generator tests](internal/generate/list_routes_test.go) cover aliases, custom suffixes, conflicts and output errors. On Linux, an independent trial matched 29 URL rows to 27 registrations in an extended blog. An HTML alias and the canonical path can share a registration. Removing the schema and breaking both a controller and generated files left the listing unchanged. Old and new generators produced identical files. Follows from sections 1, 2, 5 and 6, especially invariants 1, 3 and 9.

## D98. Close replies without losing a draft

**Confirmed in the [blog](REFERENCE.md#close-replies-on-an-older-post).** A maintainer tried to close replies on a post. The natural model field was a boolean. The available column type forced the app to choose integer values and explain the rest. Old posts and old inserts must start open. Use a [typed migration](blog/db/migrate/2026121203_add_replies_closed.go).

```go
return m.AddBoolean("posts", "replies_closed")
```

On both databases this means non-null with a false default. SQLite also checks that values are zero or one. On a new table `t.Boolean("featured").Null(false)` requires a value without a database default. [Generation](internal/generate/models.go) produces Go `bool` fields and parameters. Keep nullable booleans, arbitrary defaults and a scaffold convention out of this choice. See [the binding rules](REFERENCE.md#store-a-true-or-false-value) and [a generated invoice test](internal/project/invoice_test.go).

**Who can change it?** The public Create route leaves the field out of `Permit`. Only an owner sees [Manage replies](blog/app/views/reply_settings/index.html). [The action](blog/app/controllers/reply_settings.go) requires the signed-in author and a valid form token. It reads one explicit `true` or `false`. Repeating the request sets the same state. A toggle could reverse it. The last successful setting wins, independent of title revisions. The [update](blog/app/models/reply_settings.go) matches the owner again.

**Which write wins?** [D133 replaces the locking update](#d133-keep-guest-replies-out-of-the-post-history) described here. Checking the post before a transaction lets a reader save after the author has closed replies. Start the reply transaction with an update that assigns the column its current value and returns the post. The statement acquires the SQLite writer lock or locks that row on PostgreSQL before we make the decision. Hold it through comment creation and mail enqueue. Broadcast only after commit. This serializes submissions on a post, can fire update triggers and creates a row version on PostgreSQL. The blog has no such triggers. A database-specific locking read would still need a different SQLite path. The [contention test](blog/app/models/reply_settings_test.go) failed on both databases with a plain read. Code writing directly through a comment model bypasses this app policy.

**What happens to a reader?** An open tab keeps its form until it submits or reloads. A late submission gets HTTP 409 and a copyable reply. When a reader changed the field while waiting, a single recovery box lost either the rejected text or the new edits. After a successful reply, the redirect could also arrive after closure and discard the next draft. Give [the submitted text and later edits](blog/app/views/comments/discussion.html) separate read-only fields outside a form. Only the latter participates in the existing browser script’s draft handling. Updating the script alone would miss tabs opened before the deploy. The frame carries a style to hide an empty second box. Without support for that style a reader may see an extra empty box. [Chrome](internal/check/live_replies.go) holds real responses, then checks both pages again after a new live reply. In a separate rehearsal seven Chrome tabs loaded the previous server. We stopped it, migrated and restarted at the same address. Both databases preserved the copies even after a new live reply. The earlier script-change approach lost later edits on both pages. Neither draft goes into the public list or stream.

**Version boundary.** Drain old writers before anyone closes replies. In separate upgrade trials on both databases an already running old server and a restarted one each accepted a reply on a closed post. Both queued mail. The new binary still saw the saved setting. An older CLI could also commit a pending change before failing to dump the new column type. Its old dump could still pass a drift check. Keep the current migration tools, compare the recorded versions and rerun `go tool tram db:migrate` with the current app to refresh a stale dump. Check the [rollback sequence](REFERENCE.md#check-a-rollback-with-a-private-draft). The operator must keep reply submissions away from older writers. Schema compatibility alone cannot enforce that.

Follows sections 3 to 6, especially typed generation, explicit transaction errors, consistent database behavior and safe defaults.

## D99. Read Rails timestamps in the monthly archive

**Update.** [D137](#d137-page-the-website-and-export-the-whole-month) distinguishes dates reached on one page from those read by the full export.

A Rails SQLite table with `t.timestamps` and a readable post failed [the archive command](blog/internal/archive/export.go). The driver returned the `datetime(6)` value as text. Scanning it into a Go time failed and the command suggested checking permissions. The same archive worked on PostgreSQL.

Keep the conversion in [the blog query](blog/app/models/monthly/month.go). Accept the driver's time value or UTC text down to a second or exactly six fractional digits. Check that the value formats back to the same text. Guessing the timezone could put a post in the wrong month. Changing the driver, generated models or source schema would impose this example’s assumptions on other apps. Sections 1 and 5 favor a small, reversible read with the original app still in charge.

[The regression test](blog/internal/archive/export_test.go) checks both month boundaries, links and escaping. A bad date in the rows scanned, even in the margin on either side, fails the whole read without quoting the value. Retry after fixing the source or adapting the query. The command does not validate dates outside the query or decide who may read a post. Rebuild the blog binary to pick up this change.

## D100. Hand one title correction back to Rails

Could [the blog’s title action](blog/app/models/post.go) save an edit to a Rails table and let Rails resume? The first attempt failed on the missing `title_revision` column. The fixture has integer owners and `lock_version`. Repeating the same title at the current revision leaves Rails timestamps and revision unchanged. The blog normally counts that submission as an edit.

Sections 1, 4 and 5 favor keeping the original app’s behavior and one reversible change. Adding blog columns to Rails would change the schema before proving the handoff. Writing two copies would need a policy for partial success. Keep one set of rows. A [fixture command in the blog](blog/testdata/rails_editor/main.go) uses Tram’s database connection and ordinary parameterized SQL. Rails owns migrations. Only the caller changes between edits.

The [Linux check](internal/check/testdata/rails/README.md#give-a-title-correction-back-to-rails) includes a second row with the same owner and revision. Removing the ID condition changed both rows. Removing the version condition overwrote a newer title. Both faults failed the comparison on SQLite and PostgreSQL. The test also follows the archive link through Rails after each handoff.

This proves one sequence on invented data. Keep writes serialized. Before moving a real edit, account for how the old app authenticates its writer, drains in-flight work, runs callbacks and handles retries. The test editor ships in neither the blog binary nor a generated app.

## D101. Start a reader without a migration program

A fresh agent started a book reader from an installed CLI. `go tool tram routes` listed the integer route. Generation on `{}` told the agent to migrate. Giving the same action a custom path worked, at the cost of parsing the ID by hand. The app still had two ways to run migrations. Adding an unrelated table to the dump also made the original route work.

Keep one CLI and use `tram new --reader library` when a different app owns the schema. The [reader starter](internal/project/starter/reader/main.go.tmpl) requires an explicit source, uses [D77](#d77-open-an-existing-database-for-one-read) and omits both migration entry points. It shares ordinary routes, typed helpers, tests and builds. With no tables, only a model-backed Create needs migration advice. A show action takes the usual positive integer ID. Do not infer the owner from live tables. That would require a connection at generation time and a wrong connection could change the app. A second CLI would duplicate the workflow. This uses the existing generator, standard library and first-party database API. Follows from sections 1, 4, 5 and 6.

There is no persistent mode flag. The CLI checks for the `cmd/migrate` directory before scaffold, auth and migration. A customized owner app that intentionally omitted it must restore the package for those commands. A reader can still run handwritten code. Use real database permissions, check who may see each row and test the original application’s rules. The [CLI test](cmd/tram/reader_test.go) covers integer routes, drafts, withdrawal, malformed flags in SQLite, missing sources and rejected POST requests. In a separate Linux container trial a PostgreSQL reader saw publication changes on the next request and its role could not update the table.

Existing apps keep their startup files. To use integer reads on an empty dump, upgrade the pinned tool, keep `db/schema.json` as `{}`, run `go tool tram test` and rebuild. The [chapter](internal/check/testdata/rails/replay.py) and [Writebook](internal/check/testdata/writebook/replay.py) checks now start with the reader and keep their own startup code.

## D102. Find the right command in a broken app

**Confirmed.** A new maintainer tried `tram new --help`. The CLI treated the option as an invalid name. A separate trial on a broken blog got the one-line usage error for `go tool tram --help`. It listed both starters without explaining how to choose who owns the database.

Answer `--help` and `-h` on complete command names before opening the app. Print to standard output and exit successfully. Keep `tram new help` as an app creation request. Reject unknown topics and misplaced flags through the ordinary argument checks. Leave usage errors on standard error with a pointer to the guide. [The text](cmd/tram/help.go) ships with the selected CLI, so a pinned tool can describe its own behavior without a network lookup or a current checkout.

A command library would add a dependency and change parsing for already valid arguments. A single long usage string would obscure the distinction between inspecting the app and rewriting generated files. Keep a small Go lookup and update [its tests](cmd/tram/help_test.go) when commands change. A second trial found a maintainer could mistake a dash in `PERMIT` for a form with no inputs. Clarify that the list shows what the router binds. A boolean read by hand after authorization does not appear. Declaring that key as a controller form parameter today binds only the first string. Parsing that string would miss duplicates. Generating an eager required boolean check would reject an unauthenticated request with a missing value before checking the session. Keep that distinction explicit in [the app guide](blog/README.md#follow-one-request).

Upgrade the CLI to get help and the revised listing. New owner apps get the guide. Existing apps keep their own README. Router output is unchanged. Follows from sections 1, 2, 5 and 6.

## D103. Diagnose an action without logging its inputs

**Confirmed.** A reader following [the starter](internal/project/starter/reader/README.md.tmpl) returned an error from a database query. The caller got a generic error. The server log contained a value from the query. A second test on an archive route showed both a private path segment and a driver message after the action had already returned a successful response.

Have [the router](app/http.go) report the registered pattern and whether it sent a 500 or the response had already started. This covers a returned unexpected error, including one after a write. Leave ordinary validation and missing records alone. A response in progress keeps its original status and bytes. Keep route declarations free of private literals. A route is not necessarily a copy of the URL shown in [the listing](REFERENCE.md#find-the-action-behind-a-url). The Markdown action checks the suffix itself.

Removing only the URL would leave the driver message. Wrapping every database error by hand would put the responsibility on every action, including the next scaffold. Silencing the event would hide failures after a write. The cost is losing the immediate cause. Find the action with the app’s own CLI, then reproduce the failure with disposable inputs. [The tests](app/http_test.go) use synthetic values in both places. A reader can return the original error without a custom fallback. Older code with that fallback still works. Upgrade the dependency and rebuild. No migration or regeneration is required for the log change.

The live reply check faces the same tradeoff. A browser reported a failed 422 after the response headers. A truncated body and an intentional cancellation both produced that report. Include the elapsed time, cancellation bit and [a short list of known browser error codes](internal/check/live.go) when a matching fetch fails. Treat any other text as unknown. Keep the same wait and assertions. These changes cover two specific diagnostics. They do not filter application logging, panic output, proxy messages, validation text sent to the caller or every browser error. Follows from sections 1, 4 and 5.

### Finish copying the response

[An interrupted validation page](DEV_LOOP.md#finish-a-validation-response-in-development) made an empty reply look as if nothing had happened. For a positive `Content-Length`, the [development proxy](internal/dev/child.go) now forwards through `io.LimitReader` and retains the original closer. Go’s server has already bounded the request. The outgoing transport can check for extra bytes without reading the incoming body after it closes. Unknown lengths still stream as before.

[The regression](internal/dev/child_test.go) controls when the app starts and finishes the response. Enabling [full duplex](https://pkg.go.dev/net/http#ResponseController.EnableFullDuplex) also passed the trial, but changes how the server handles an early response during an upload. Buffering would delay large requests. Retrying a submitted form could write twice. Keep the check on the real response, including the body. Use the updated CLI. No app changes or regeneration needed.

## D104. Keep a private reading list

**Confirmed.** A new maintainer working from the app guide and an installed dependency could add a save button and a list. A button on the publication page can take the author away from unfinished writing. Returning every saved title also grows without a bound. Use [a link on a signed-in post](blog/app/views/posts/show.html) and [a separate confirmation form](blog/app/views/saves/index.html) for saving or removing. One more click keeps private state out of the public reply stream and avoids a bookmark query on each post. The list has no post editor.

The [action](blog/app/controllers/saves.go) checks the session and form token before reading a single required `saved` value. It takes the reader from the session. [The model](blog/app/models/bookmark.go) sets the requested state. A unique reader and post pair plus a conflict check lets two tabs save without creating two entries or moving the original. Removing twice is safe too. If one tab saves and one removes, the last effective write wins. The account and its form token stay out of the public reply cache.

Reuse [the blog’s title filter](blog/app/models/post_page.go) for three lists. Join by post ID so corrections appear on the next read. Sorting by the post’s ID would hide a newly saved old post at the end. Keep an index by reader and save position as well as the unique pair. With 100 synthetic readers and 1,000 saves each, the second index let both engines read an ordered page without first sorting that reader’s matches or walking unrelated saves. Searches still have to check titles. A second index costs space and maintenance on writes. These three queries still fit one model. Keep [D31](#d31-the-query-surface) open.

[D157](#d157-refresh-a-private-list-in-another-tab) keeps an open list current across tabs. [Chrome](internal/check/bookmarks.go) follows two people saving the same post, a removal and Back after a session change. [The request tests](blog/app/controllers/saves_test.go) check invalid submissions, paging and isolation. The list is private to the signed-in account. Its search and page position are still in the URL. A shared browser can retain them. A numeric position may also reveal gaps between saves. It never grants access to another account.

The [migration](blog/db/migrate/2026121204_create_bookmarks.go) is additive. Upgrade the framework before compiling it. A prior blog binary could serve and publish posts with the new table present. It had no list. Switch binaries without running older migrations after testing compatibility on a copy. An older CLI imported a new model into old source and left it unable to build. Follows from sections 1, 4 and 5.

## D105. Keep older links stable after a list is cleared

**Update.** [D121](#d121-keep-older-links-valid-on-an-existing-table) covers existing tables.

**Confirmed.** [The first page](blog/app/models/post_page.go) returned a public post ID as a boundary. Removing that save and saving it again in another tab moved the boundary. An older link repeated 19 titles. Put the save’s position directly into `before` and ask for smaller positions for the signed-in reader. The position can outlive the row. This gives a live list. It does not freeze search results or establish commit order across simultaneous writes.

In the [clearing test](blog/app/controllers/saves_test.go), a reader saved 21 posts and kept the older link. After clearing the list, the next save got ID 1 on SQLite and 22 on PostgreSQL. The old link could show the new entry on SQLite. A timestamp would need a tie breaker and a clock policy. Keeping rows for removed saves would retain information the reader asked to remove.

Use `t.NoIDReuse()` inside [the new table](blog/db/migrate/2026121204_create_bookmarks.go). It uses SQLite’s `AUTOINCREMENT` and PostgreSQL’s existing identity sequence. Both now returned 22 and showed no older posts. SQLite maintains an extra counter. Avoid its cost and any change to replayed migrations on tables that do not need it. A schema dump describes the same fields. [Database tests](db/table_test.go) cover retry, deletion and the ordinary default.

The guarantee covers automatically assigned committed IDs on a new table. Explicit IDs, sequence resets and restoring an older backup can break it. Editing an applied migration will not change an existing table. Plan a separate forward migration to change an existing table. Follows from sections 4 and 5.

## D106. Stop with an unused connection open

**Confirmed.** [D95](#d95-finish-a-reply-when-a-linux-service-stops) checks a reply that has started when the server receives SIGTERM. On [one Linux run](https://github.com/tramhq/tram/actions/runs/49026504332/job/150800185469) the application returned a redirect and then exited with a deadline error. That prevented the restart check. In a local copy of the earlier blog, opening one extra TCP connection and sending it nothing reproduced the five-second failure.

In a second trial, holding back the body of a login response until Go’s client started another dial left an unused connection. The client reused the first socket for every request. The in-flight reply got a 303 within 3 ms of SIGTERM and the process failed about five seconds later. This explains a way to get the failure. The hosted run did not trace the client’s connections.

The server waits up to five seconds for a new client’s first headers. Waiting that long for an unused connection during shutdown can exhaust the entire drain period. [Track connections](internal/serve/serve.go) from acceptance until they start their first request or close. On shutdown close those still pending, including an acceptance that races the listener closing. Leave active handlers to finish normally. A client still sending initial headers can lose that connection. Drain the gateway first. A request the gateway has yet to send cannot count on reaching a server that is shutting down.

Extending the timeout would delay upgrades. Closing every connection immediately could lose the reply. Draining one additional response in the test client would leave the same problem for a browser that connects ahead of time. Keep both five-second limits and pay for a small map of pending connections. [The Linux check](internal/check/shutdown.go) now holds an unused socket open until after the process exits. Both databases returned a single reply on restart. [A separate test](internal/serve/serve_test.go) covers the last connection arriving during shutdown.

Upgrade and rebuild the app to get this behavior. Keep [the signal handler](REFERENCE.md#stop-a-linux-service) in the app. Follows from sections 1, 4 and 5.

## D107. Stop an older build before it migrates

**Confirmed.** An author tried the earlier blog after adding [saved posts](#d104-keep-a-private-reading-list). Its old server still worked. Running `db:migrate` on the previous source imported the new table into the old dump and wrote a model with no matching validation method. The next build failed. The deployed `migrate` command reported success. A separate test with an unrelated pending version showed both a write and a call to an installer.

During the existing [target check](db/target.go), require each recorded application version to appear among the build’s registrations. Check set membership. A timestamp comparison would miss an absent migration in the middle of the history. Pending versions can still precede recorded ones. Finish checking for malformed values before diagnosing a missing migration. The recovery error identifies the target setting and the missing registration problem without copying stored text into the log. Refuse before running pending versions, installers or refreshing the dump, including in deployment mode. Keep normal server startup independent of this check.

Archiving an applied migration or changing its version will now stop migration. Keep the original registration available to the build. A renamed file with the same registration still works. Versions under `tram:` belong to framework installers. This does not compare the contents of migrations, recognize another app with the same version names, detect every schema difference or serialize concurrent migrators. Use one migrator at a time. Applications calling the lower-level `db.Apply` still choose and check their own targets.

[The command check](internal/check/refusal.go) builds a newer blog, migrates it and tries both older commands on both databases. It also checks a pre-existing table without Tram history. [Database tests](db/target_test.go) cover pending work, invalid history, dump contents and recovery. With both app revisions rebuilt against the new framework, a live trial upgraded the blog, switched back and upgraded again on both engines. The same session could read a post, save it privately, publish a second post through the earlier server and see both posts and one save on return. All table contents and both app directories survived each refusal. Previously distributed tools cannot gain this protection until upgraded. Follows from sections 1, 4 and 5.

## D108. Keep the title and its history together

For an inbox that both writers must update, see [D214](#d214-keep-a-notice-when-the-writer-changes).

See [D140](#d140-keep-the-revision-that-supplied-the-old-title) for the revision check when a second editor has already read the post.

**Confirmed.** A correct title can still leave a broken handoff. We added a Rails [`after_update`](internal/check/testdata/rails/editor/posts.rb) to the [earlier experiment](#d100-hand-one-title-correction-back-to-rails). With the previous Go editor, Rails saw the new title and revision. Its history was missing an entry on both databases.

Rails still owns the [history table](internal/check/testdata/rails/editor/migrate/20210204090000_create_title_changes.rb). A changed title adds one row under the post ID and new revision with the author and both titles. Transferring a post updates the owner, revision and timestamp without adding a title change. An unchanged title at the current revision leaves everything alone. The [fixture editor](blog/testdata/rails_editor/main.go) checks the owner, updates with the expected revision and inserts that row in one SQL transaction. Sending both writes to Rails remains an option when its behavior is unknown. Recreating the callback system would make this one obligation harder to see. An independent follow-up job could leave Rails with an incomplete history.

[The replay](internal/check/testdata/rails/edit.py) occupies the next history key, tries to change the title, compares every row, frees the key and repeats the same request. Test both writers. A deliberately early commit gave the expected error but advanced revision 6 to 7 on both engines. The check caught the changed post. A separate PostgreSQL check limits the editor’s history access to inserting the five named columns. The archive reader needs none.

There is a limit even on this small edit. The Go editor rejects a title containing a null byte. Rails saved it on SQLite and raised an error on PostgreSQL. For that input the test selects Rails **before** attempting the write. It never sends an unsuccessful Go write to a second writer. A Unicode line separator in a valid title also exposed a bug in the comparison itself. The PostgreSQL snapshot now splits records on the actual newline delimiter.

This exercises one explicit side effect with trusted input, one writer at a time and invented data. It cannot establish a different app’s callback, authorization or retry behavior. Follows from sections 1, 4, 5 and 7.

## D109. Choose a public path without renaming the model

**Confirmed.** A new maintainer with an installed Tram app needed `/stories/7/replies`. The original scaffolds used `storys` and `replys`. Changing the declarations to `stories` and `replies` changed the Go names too. Patching requests at the edge left redirects pointing at other addresses. An automatic change to English plurals could break established table names and Go APIs. A [custom Show path](#d69-give-an-existing-bookmark-a-typed-route) alone cannot handle both the forms and the nested collection.

Keep [the resource name](route/map.go) as the source for the controller, table, helper and parent ID. An optional `Segment` replaces one literal URL component. The parent’s segment follows that parent into its child paths. Changing it moves every standard action on the resource. Keep existing addresses in mind before dispatching requests. No automatic aliases or redirects. A separate custom `Path` stays exactly as declared.

Use the same declarations for [listing](internal/generate/list_routes.go), [helper generation](internal/generate/paths.go) and dispatch. Run `go tool tram generate` after editing. A build can still succeed with the previous helpers. Check `go tool tram generate --check` and test the expected public paths directly. [The blog test](blog/internal/router/routes_test.go) now matches each named helper to its declaration. Comparing only the set of paths missed a swap.

Two resources can now share a literal. Reject overlapping routes for the same HTTP method before writing. A different wildcard name cannot disambiguate them. Comparing every pair made reading 3,000 ordinary declarations take about 286 ms on one CPU. [Index the ordinary patterns](internal/generate/show.go) by method and path with the wildcard names removed. Compare custom Show paths individually. The [benchmark](internal/generate/scale_test.go) took about 20 ms with the index and 18 ms before adding segments. These synthetic declarations each had three actions. Many custom paths can still cost more.

[The scaffold check](internal/project/scaffold_test.go) follows a parent form and a child form on new paths without migrating again. In a separate app on both databases, an independent maintainer kept the original tables, typed associations and records. After the upgrade only the route declaration and generated paths changed for the URL change. Old default addresses gave 404. The reference blog keeps its public URLs. Follows from sections 1, 2, 4, 5 and 6.

## D110. Open the selected SQLite file

**Confirmed on Linux.** During a check of an older app, a reader and a writer followed different paths to a file with the same name. The blog’s [archive](blog/internal/archive/export.go) returned the wrong title. A separate test found that a missing directory followed by `..` could still let the deployment command create 15 tables in a different file.

Use the same rule as the operating system for plain filenames. Preserve the directory names through the original lookup. Let the OS check that the path can be traversed. A [writer](db/db.go) can create the final regular file in an existing directory. A [reader](db/reader.go) needs the file to exist. The [migration check](db/output.go) shares the writer’s check before looking for journals or touching the dump. PostgreSQL and in-memory tests use their existing paths.

On Unix, cleaning a path before looking up a directory link can remove the link itself. Resolving links alone missed an inaccessible directory. Check the original path first and resolve the reader’s absolute path before encoding it for SQLite. A shell may preserve a linked directory in its working directory. Windows keeps its own path rules. Ordinary writable files can still be new. A dangling final link or nonregular file is now refused by the plain filename writer too.

Independent tests exercised the archive, a fresh app and both migration commands with links, missing directories, distinct contents and non-ASCII filenames. Keep paths stable during use. Reopen a reader when changing the target of a link. This does not detect replacement between operations or change low-level connection URI behavior. See [reader tests](db/reader_test.go) and [writer tests](db/output_test.go). Follows from sections 1, 4, 5 and 6.

## D111. Inspect migration status in a broken app

**Update.** [D126](#d126-use-the-checked-migration-history) refuses custom triggers and rules on the history table and checks completed versions in one pass.

**Confirmed.** Given two SQLite copies and a controller that would not compile, the first maintainer had to discover `tram_migrations` and compare its contents by hand. A fresh agent using the app’s updated dependency found `go tool tram db:status` through help. The command identified one pending migration on the first copy, refused the second and left 40 files unchanged. Put the command before the migration instructions in [the starter guide](blog/README.md).

**Use the app’s registrations.** A filename may disagree with the actual version. An initializer can register several at once. A flag on the old `cmd/migrate` program can be ignored and run the migrations. A new program in every app would require editing older apps first. Instead [the CLI](cmd/tram/status.go) compiles a temporary main with Go’s standard build settings. It imports the app’s `db/migrate` package and calls [the app’s pinned Tram library](db/status.go). It can work before model generation or with a syntax error in a controller. A broken migration package still has to be fixed. Building this command takes time and runs trusted package initialization. Keep startup code in those packages limited to registration.

**Check one snapshot.** Open the existing database as a reader. On PostgreSQL, use a read-only repeatable read transaction. On SQLite, open the file read-only. Share the [target and history checks](db/target.go) with migration. Quote one application version per line in migration order. A normal result may include pending work. Missing or invalid history fails before printing a list. Keep unknown stored strings out of the error. Return failure if the output cannot be written. Skip the framework’s installer identifiers.

**Compare names the same way.** On a restored tracker, a pending `01a` could disappear during a successful migration with `01A` already recorded. The next status check still showed `01a` pending. Both engines reproduced this. Reject incompatible key comparisons at the shared preflight before either command trusts the tracker. A column and its unique key can even disagree on SQLite. One such column let an app migration commit before the mail installer counted an extra marker. Use [SQLite’s compound select rules](https://www.sqlite.org/lang_select.html#compound_select_statements) to check how the column treats case and trailing spaces without inserting anything. PostgreSQL marks [nondeterministic collations](https://www.postgresql.org/docs/current/catalog-pg-collation.html) in its catalog. Ordinary trackers and compatible length checks still work. This cannot predict arbitrary expressions, triggers or custom collation rules. See [the restored tracker tests](db/target_test.go).

The check reports recorded version names. It cannot certify the selected app, the schema, the contents of a migration or a later run. A custom migration program may import additional packages. Review those separately. A workspace with incomplete checksums created `go.work.sum` while resolving the Go tool. An offline vendored build worked. A standalone module with missing checksums failed without changing the module. SQLite can create WAL side files.

[The interrupted build](internal/check/status.go) removes generated files and the schema dump. A migration program that panics at startup must stay untouched. A deliberately truncated report passed an early check that looked at only the first and last versions. The check now compares every line before and after migration on both engines. [The installation test](internal/check/consumer.go) runs the upgraded tool with an outstanding scaffold. Follows from sections 1–6.

[D119](#d119-add-a-column-after-the-migrations-the-app-registered) uses the same registration order to add a column without opening the database.

## D112. Filter saved posts before paging

“Let me filter my saved posts to the ones I can still reply to.” A new maintainer received just that request, the blog and its [guide](blog/README.md). The app pinned [670573a](https://github.com/tramhq/tram/commit/670573a3b0877801f5479638f016624eb3fe3428) without a local replacement. The maintainer used `go tool tram routes`, followed the existing search and changed seven files, including a regenerated view. They reported no step that needed outside framework knowledge. They had to correct a chained test assertion and account for HTML escaping. A clean build and the app tests passed on SQLite. This is one agent working in an app with a similar feature already present.

```go
filter := models.PostFilter{TitleContains: "A+B", OpenRepliesOnly: true}
page, err := models.Posts().SavedPage(ctx, session.ID, filter)
```

**Keep the rule in the app.** A Rails developer could narrow the reader’s saved posts to open discussions before asking for a page. The [existing Go query](blog/app/models/post_page.go) already joins posts to saves. Check the current reply setting there. Checking it in the view could leave a page empty with matching posts still to come. Copying it into every save would require updating other readers’ rows when an author closes or reopens replies. The query can scan many saves to fill one page. This is still one list with another condition. Leave generated scopes open under [D31](#d31-the-query-surface).

**Keep the reader out of the URL.** The [saved list](blog/app/controllers/bookmarks.go) takes its owner from the session. Search and paging keep `replies=open`. Changing lists keeps only the title. Reset the page position when changing filters. The list can change after it loads. [The reply transaction](#d98-close-replies-without-losing-a-draft) still decides whether a submission succeeds.

**What failed.** On both databases the old app included a newly closed post and displaced an open one onto page two. An independent check followed the links with literal punctuation in the title, switched readers and tried a guest. A reply begun before closure returned 409 with the draft and queued no mail. Reopening restored the save. See the [request tests](blog/app/controllers/saves_test.go) and [browser check](internal/check/bookmarks.go). Regenerate the edited HTML with `go tool tram generate` and include its Go output. No migration or framework change is needed. Follows from sections 1, 4–6, 9 and 13.

## D113. Keep saves and pending replies across a rollback

**Confirmed for two builds.** [Run the exercise](REFERENCE.md#check-a-rollback-with-saved-posts-and-queued-replies) with [the last blog before saves](https://github.com/tramhq/tram/commit/06dae55138e2b3be5b33bd708c0b0802952d64ae) and the blog at [e4e32d1](https://github.com/tramhq/tram/commit/e4e32d1b5e3f04776aa84ef5f453d8d6e96fc2d5). The change adds [one table and two indexes](blog/db/migrate/2026121204_create_bookmarks.go). This older server already has reply settings. It showed the existing discussion and accepted a new reply while the saved-post table stayed in place. Rolling back the migration would discard a reader’s choice. Rolling back the database would also lose work accepted since the backup. Stop the server, keep the data and start one known compatible binary at a time. [D107](#d107-stop-an-older-build-before-it-migrates) explains why the older migrator stays out of this sequence.

**Count the right messages.** A deliberately broken older writer queued the first body again for a later reply. The single-message restart check passed. With two public replies, the receiver counted two deliveries. Both described the first reply. A separate version showed only the newest reply while the old server was running, then showed all of them on the return. Checking only the end state missed that failure.

[The handoff](internal/check/saved_post_handoff_test.go) keeps both sessions, checks ownership and public replies at each switch, and verifies the private list when it is available. It reads the stopped queue before and after migration. It checks the envelope and matches each delivered notification to a single expected reply in any order, including a fresh reply after restart. It checks for extra deliveries and leftover rows. A handoff test now knows the queue schema. That cost buys a check that can catch an undelivered retry even when the receiver has gone quiet.

On SQLite and PostgreSQL, the three pending replies arrived once each and only the fourth arrived after restart. Substituting a queued body, duplicating a delivery, changing a recipient, hiding earlier replies or dropping the save failed the exercise. This run leaves delivery off during the switch. It does not cover simultaneous writers, incompatible schema changes or a crash during acknowledgement. Keep the [draft trial](REFERENCE.md#check-a-rollback-with-a-private-draft) for an older server that cannot enforce closed replies. Follows from sections 4, 5, 11 and 13.

## D114. Keep two people signed in to one test app

**Confirmed on SQLite and PostgreSQL.** The author closes a discussion while a reader is writing. Can the reader get their draft back and post it once after the author reopens replies? Rails integration tests can [open another session](https://api.rubyonrails.org/classes/ActionDispatch/Integration/Runner.html#method-i-open_session). The blog should be able to name both browsers and send ordinary requests.

```go
author := apptest.New(t)
author.As(author.LoginAccount("first"))
reader := author.NewBrowser()
reader.As(reader.LoginAccount("other"))
```

Calling `As` twice on one browser replaced the first login. The author’s next request returned 403. Changing `As` to return a new browser would silently break callers that ignore the result. Two calls to `New(t)` isolate the data. A maintainer had to inspect how the harness builds a router. Their 125-line test managed cookies and form tokens by hand and bypassed the cache, mail and storage wrappers for one browser.

Keep [D18](#d18-test-isolation) and [D50](#d50-name-records-in-the-test-session) at the test app boundary. Every `New(t)` owns one app. Its browsers share the router, database, cache, fixtures and fakes. Each starts signed out with its own Go cookie jar and no token helper. Use them in turn. Tests can run in parallel.

The [adapter](blog/apptest/app_gen.go) gains one forwarding method, first tried by hand. Without it, the promoted Go method returns a framework session, losing `As` and `LoginAccount`. Run `go tool tram generate` even when tests no longer compile. A handwritten `NewBrowser` survived regeneration. The drift check passed and the compiler named both declarations. Rename the handwritten helper and update its callers.

[Check both identities](blog/app/controllers/browsers_test.go) because a guest can also get a 409. [Two logins to one account](blog/app/controllers/browsers_test.go) reject each other’s form tokens. Giving each browser its own cache passed until [a test](apptest/session_test.go) counted two loads of the same entry.

A second maintainer got the same app with the [guide](blog/README.md#test-two-people-in-one-app), generated adapter and a locally packaged dependency. They added a 50-line test in one file. It caught a lost draft, duplicate mail and an accepted late reply. Their first dependency lookup checked whether `AssertEmailEnqueued` rejects extra messages. The guide now explains that assertion and when to read a token. These individual trials cover sequential requests. They do not measure general productivity or a distributed upgrade. Follows from sections 3, 4, 6, 7 and 13 and invariants 1–3, 5–7, 9 and 10.

## D115. Reuse unchanged work on a live save

**Confirmed in the blog and generated apps.** Edit the `"Posts"` heading in `app/controllers/posts.go` with `go tool tram dev` running. The app should start with one resource and keep the same files and command at 128. The [baseline](DEV_LOOP.md#growing-one-generated-app) missed all ten ordinary controller saves at that size. A generation pass took about 100 ms and the build about 900 ms. [Checking the full schema](internal/check/growth.go) also caught an extra column or a Boolean in place of the integer. Both wrong migrations passed the scaffold test. Even the old SQLite row read back as zero with either type.

**Keep reading the files.** [D34](#d34-regeneration-inputs-and-ownership), [D49](#d49-keep-the-development-address-open-through-a-bad-save) and [D51](#d51-retire-the-compiled-view-with-its-html-source) still apply. Skipping generation when only a controller changed served the new heading alongside a stale view. A second test blocked a later write, leaving an earlier output changed. Restoring the old source exactly made a shortcut based on the last good input snapshot serve the failed edit.

**Reuse two results.** Each [watcher](internal/dev/watch.go) has a sequential [generator session](internal/generate/generate.go). Compile a view again if its module, path or source changes. Reuse the Go formatter’s output only for byte-identical input. Every pass still discovers files, checks ownership and compares current outputs before writing. Retain the last successful pass across bad edits. Throw it away on exit. The one-shot CLI, app code and generated bytes stay the same. See [how later builds handle a second save](#keep-overlapping-saves-out-of-a-running-app).

On a 128-resource fixture, parallel formatting with eight workers still took about 61 ms per generation pass. Reusing only formatting took 48 ms. Reusing unchanged view compilation too took 18 ms. In [two runs](DEV_LOOP.md#reusing-view-compilation-and-go-formatting) all 100 saves passed. A [further run](DEV_LOOP.md#checking-both-headings-together) missed once at 1,013 ms, then passed on an unchanged repeat. This is still close to the limit. The final session retained roughly 1.7 MiB in a separate heap sample. Old and new results coexist during a pass. These figures do not bound peak memory.

[The watcher test](internal/dev/dev_test.go) damages a generated page without changing its length. The next controller save must repair the file and serve the original page with the new HTTP status. A [test server](internal/check/watchloop_test.go) that lost the controller edit when the view changed passed the individual saves. The live check now requires both final headings in one response. [The generator test](internal/generate/session_test.go) covers source changes, refusals and recovery. Correct a broken view and save it. If a handwritten file blocks a generated output, move it out of the way, then change the contents of a watched source file or restart `go tool tram dev`. The watcher ignores generated files and saves with identical contents. `go tool tram generate --check` still inspects the app independently. A change to one model can still make a focused test compile every view package. Follows from sections 3, 4, 6, 10 and 13 and invariants 1–3, 8 and 9.

## D116. Register each resource in its own function

**Confirmed on the blog and generated apps.** A maintainer changes the heading in [the posts controller](blog/app/controllers/posts.go) and saves. [D115](#d115-reuse-unchanged-work-on-a-live-save) reduced generation to 17 ms on a 128-resource fixture. One [repair still missed](DEV_LOOP.md#checking-both-headings-together). Go spent 951 ms building. The controller package changed and the router that imports it compiled again.

Keep the [two entry points](#d16-router-entry-points), the same generated file and the same route declarations. The [blog router](blog/internal/router/router_gen.go) starts registration for posts like this.

```go
func drawPosts(handle func(string, func(*app.Context) error)) {
    posts := new(controllers.PostsController)
    handle("GET "+routes.PostsPattern, posts.Index)
    // The show and create handlers use the same posts controller.
}
```

Keep the root redirect first. Call the functions in declaration order. Each function creates one controller and registers its actions. Keep the checks and permitted fields visible at each call. The [comparison](DEV_LOOP.md#compiling-the-generated-router) found a higher compilation cost with one long function. Sharing form and ID adapters added another place to look up how a request reaches the action. Moving wiring into the controllers package would put more generated names alongside application code and need a way to retire stale files.

On the disposable app, splitting the function saved about 80 ms per warm build at 128 resources. Moving the wiring saved another 9 ms in that comparison. Keep the package boundary. The cost is a longer generated file and another function call per resource when constructing the router.

Use the first registered pattern for each function’s name. Nested `id_cards` and top-level `i_d_cards` can both use `IDCardsController` for different actions. Naming their functions after the controller would declare `drawIDCards` twice. [The generator test](internal/generate/router_test.go) distinguishes `drawPostIDCards` and `drawIDCards`. A nested comments list and a custom Show route also use distinct names.

After upgrading, run `go tool tram generate`, review the changed `internal/router/router_gen.go` and run `go tool tram generate --check`. If you restore an earlier version, regenerate with its pinned tool. Checking the earlier blog before regenerating reported just the router.

All 29 registrations kept their order. A separate probe with a nonempty controller caught a new receiver for Show after Index. A fresh router must get its own instances. The generator test now catches a missing nested action and a missing parent prefix too. The [two live runs](DEV_LOOP.md#live-saves-after-splitting-the-router) passed all 100 saves. The slowest took 912 ms. Follows from sections 2, 4, 6, 10 and 13 and invariants 1, 3, 5, 8 and 9.

**Limit found with related resources.** See [D142](#d142-keep-the-router-when-only-a-controller-body-changes) for the controller saves. Each [group of four](internal/check/related.go) has a parent and three child collections. At 128 resources, [all five controller saves missed](DEV_LOOP.md#editing-related-resources). Splitting registration into functions still leaves one package to compile. Editing one comment button also made a bookmark test on a different parent compile 129 view packages. Count dependencies as well as changed files. Keep the unrelated case as a control.

## D117. Keep replies and ready mail moving

For two workers claiming messages before either commits, see [D132](#d132-keep-a-second-mail-worker-busy).

**Question.** Can a guest still reply to a quiet post while a busy post’s notification waits for the mail server? After a crash, does ready mail sit behind the interrupted message? [D54](#d54-pass-the-transaction-to-the-same-model-methods) keeps the reply and its notification together. [D56](#d56-give-pending-deliveries-a-recoverable-claim) gives a worker a minute to deliver a message. [The rollback check](#d113-keep-saves-and-pending-replies-across-a-rollback) drains a queue without a blocked delivery.

**Confirmed on both engines.** Start [the blog router and a real mail worker](blog/testdata/pressure/service_test.go) on the same database pool. Cap the pool at one on both engines. A worker that kept that connection during SMTP would block the site. Read the queue and pool statistics through the same pool. The [boundary test](internal/check/boundaries_test.go) initially rejected this second test entry point. Allow that file to start the router alongside the server and generated test helper. An import from a neighbouring test file still fails. No production endpoint exposes these measurements. A fake sender alone would miss what happens while the mail server waits. A graceful shutdown can return work early. Kill only the test service after the receiver reads the body and before it accepts the delivery. Leave the reservation and the database clock alone.

**Try to fool it.** Picking the lowest message ID before checking when it was due blocked every later delivery on both databases. The first post-restart SMTP wait failed. A different fault showed every reply on both posts. The stored replies and deliveries were all correct and the first check passed. [Check each page](blog/testdata/pressure/pressure_test.go) for every expected body once and none from the other post. A ten-second first reservation also passed when only the retry was timed. Read database time on either side of the first claim and require the original 60-second reservation. Both databases then rejected the short lease and a burst that ran entirely in sequence.

**Workload and budgets.** Run [the exercise](REFERENCE.md#keep-replying-while-mail-is-stuck) alone. Every visit reads the post, submits a reply, checks the 303 and opens the post again. Allow five seconds per HTTP request. First try one reply to Quiet. Send three to Busy and one to Quiet in sequence, waiting for each delivery. Interrupt the next Busy delivery. Add two more to Busy, then start four Busy visits and one Quiet visit together. Require the Quiet visit to overlap at least one Busy visit and finish the hold within 20 seconds. Check both pages before stopping the service and again after restart. All seven ready messages must arrive within ten seconds of starting recovery and before the original reservation expires. Observe its second claim within five seconds of expiry on the database clock, measured in whole seconds.

**One run.** Go 1.27.5 on WSL2, 16 logical CPUs, local SQLite and PostgreSQL 17.12 in a local container, memory cache, HTTP and SMTP on loopback. The maximum is the slowest single guest request in each group, in milliseconds. Waits are changes in the pool’s wait count and total wait time between inspections. The check reports waits during inspection separately.

| Visits | SQLite max | PostgreSQL max | SQLite waits / ms | PostgreSQL waits / ms |
| --- | --- | --- | --- | --- |
| One to Quiet | 4.00 | 3.33 | 0 / 0 | 0 / 0 |
| Four in sequence | 4.34 | 2.66 | 9 / 10.82 | 10 / 4.02 |
| Five together | 15.75 | 17.48 | 48 / 79.15 | 44 / 69.74 |
| Quiet in that group | 8.89 | 10.71 | — | — |

On each engine the Quiet visit overlapped all four Busy visits. The slowest of the first five messages took 1.007 and 1.003 seconds from POST to SMTP completion, in table order. The receiver held the next delivery for 38 and 43 ms. Eight messages were pending at interruption. All seven ready messages reached the receiver within 52 and 27 ms of restart. The worker reclaimed the first message in the database second when its reservation expired. Delivery finished 61.13 seconds after the POST began on each engine. Each run ended with all 13 replies on the right pages, 13 accepted messages and an empty queue.

**Scope.** The [mailer](blog/app/mailers/comments.go) sends both discussions to the same editor. Check each message by its envelope, headers, post title and reply body. This test covers two posts and a single worker. It omits the digest, member sessions and external mail services. It doesn’t measure sustained traffic, establish fairness between tenants or prevent a duplicate if a receiver accepted mail just before a crash. Follows from sections 4, 6 and 13 and invariants 4, 6, 7 and 9.

## D118. Follow the next chapter after the handoff

**Question.** Two books have a chapter called `ferry`. One is now for members only. After [the publisher changes access](#change-who-may-follow-a-rails-bookmark) and the guest switch goes away, can someone add a link to the next public chapter as easily as in an app built in Tram?

**Try the same request twice.** Give two fresh agents a small working app each, its own guide and the same request. Show the next chapter’s title in slug order within this book, with `rel="next"`. Skip anything a guest can’t open. Keep old links working as access changes. Both apps pinned [5035437](https://github.com/tramhq/tram/commit/50354377010bfe2f41f1bcf73554911c0d5df77d). One started with `tram new`, migrations and generated models. The other used [the reader starter](#d101-start-a-reader-without-a-migration-program), handwritten queries and a copy of the Rails tables. The request concerned the chapter page. Neither maintainer saw the builder’s discussion.

| What changed | Reader from Rails | New Tram app |
| --- | --- | --- |
| First failing check | Missing next link in `main_test.go` | Missing next link in `chapters_test.go` |
| First framework detail to look up | Which slugs `ChapterPath` can use | How to put a condition in a view |
| Handwritten files | Model, view, test | Model, controller, view, test |
| Regenerated | Chapter view | Chapter view |

An independent HTTP check tried both books, the four old URL spellings, title escaping, unusable slugs, restrictions, withdrawals and restoration. On each database each original missed 48 links in 144 requests. Both changes passed 192 requests including 48 visits to the linked chapters. Neither needed a schema or framework change. This compares two agents on one small feature. The guides and starting apps differed. It says nothing about how long a human maintainer would need.

**What the comparison missed.** Each visible chapter still linked to a book. In the first replay without Rails, chapter requests on the new port hid a dead book link. Both engines gave a 404 for the book and a refused connection at the original visitor address. The [replay](internal/check/testdata/rails/README.md#read-the-next-chapter-after-rails-stops) now remembers that address, closes the gateway and starts the reader there. It requests every book destination. These book titles are public in [this app](internal/check/testdata/rails/library.rb). Add a [book action](internal/check/testdata/rails/reader/app/controllers/books.go) for that existing link. Leave the publisher in charge of book links during the temporary switch.

**Choose the next guest page.** Keep the rule in the [reader’s model](internal/check/testdata/rails/reader/app/models/chapter.go). Selecting the next row without applying the guest rule can reveal a private title. Omitting membership only on that lookup left every direct chapter test green. [TestNextChapter](internal/check/testdata/rails/reader/main_test.go) caught the disclosure. Both trial solutions scanned later rows in order. Instead, select one candidate after the current slug within the book. Use the same publication and membership predicate for both reads. If the generated helper or the app’s slug rules reject the candidate, start after that slug. An old nullable copy of the schema exposed two more failures on both engines. A missing title made the current page fail with 500. A missing body advertised a destination that failed with 500. Skip incomplete neighbours. The Rails fixture requires both values.

**Confirmed on both engines.** In the revised replay the guest uses the original host and port. The handoff reader opens all 24 old links with their expected statuses, four additional spellings of Bay and every linked book. It fails the new navigation check. The updated reader links Valley Ferry to Summit and stops at Summit and Bay. A separate HTTP check on the updated app passed 192 chapter requests and 128 book visits per engine. Pointing the reader at the backend port again failed at the visitor address even as a direct request to the backend succeeded.

**Cost and recovery.** One more read per public chapter, plus one per unroutable candidate. Use the database’s slug ordering for the lowercase ASCII examples. There is no snapshot across a publisher edit. Recheck access on every visit. Regenerate and rebuild the reader after a route or view change. The membership-aware binary without navigation can still serve the same data. The obsolete reader cannot safely serve guests. This completes the guest reading exercise. Authority over the schema, editing and membership stays with the publisher. Follows from sections 4, 6, 9 and 13 and invariants 2, 3, 5, 6, 9 and 10.

## D119. Add a column after the migrations the app registered

**Confirmed on both engines.** A journal has one post. Keep the post and add an optional estimate in whole minutes. Here the app treats zero as no estimate, as in [D79](#d79-let-an-editor-supply-a-reading-time). A maintainer should be able to prepare this change with a broken controller and no database connection.

```sh
go tool tram generate migration add posts reading_minutes:integer
```

Review one new file in `db/migrate/`. The app owns the file. For example, `20261213070851_add_reading_minutes_to_posts_migration.go` contains the following registration.

```go
package migrate

import "github.com/tramhq/tram/db"

func init() {
    db.Migration("20261213070851_add_reading_minutes_to_posts", func(m *db.Migrator) error {
        return m.AddInteger("posts", "reading_minutes")
    })
}
```

**Why the version matters.** A [scaffold](#d45-seed-editable-resources-before-migration) created `posts` with version `20261213070810_create_posts`. Copying [the blog’s migration](blog/db/migrate/2026121105_add_reading_minutes.go) verbatim put the new column before the table. [Status](#d111-inspect-migration-status-in-a-broken-app) showed pending before applied. The upgrade kept the existing post, old inserts got zero and generation checked clean on both databases. A fresh `TestCreatePost` failed at setup with no `posts` table on SQLite and 42P01 on PostgreSQL. Changing the version on a fresh copy fixed both paths. Editing a version that has already shipped would create a different problem.

**Compare.** [Rails](https://guides.rubyonrails.org/active_record_migrations.html#adding-columns) uses a timestamp and can infer an operation and table from a name like `AddReadingMinutesToPosts`. A Go migration is only nine lines. A short guide helped a fresh maintainer write it correctly and keep a post on SQLite. A warning in `db:status` could flag a pending version before an applied one. It needs a database and cannot tell which of two pending versions should run first. A template with an empty body can silently record a version before it does any work. Choose one explicit operation, table and field. Use the existing Go migration methods and their defaults. Leave the form, product meaning, validation and backfills to the app.

**Use the app’s registrations.** A file named `more.go` registered a pending `zz_create_notes`. A timestamp picked from filenames ran the column addition first and failed on SQLite. Reuse [the temporary program](cmd/tram/status.go) from status to import the app’s migration package alone. [RegisteredMigrationVersions](db/status.go) shares validation and ordering with the migration runner. Read the names through a private file, so output from an initializer cannot supply a fake version. This costs a build and executes trusted migration package initialization. Tram needs no database access or working controller for this step.

**Write one file.** Use the standard library and [the existing scaffold writer](internal/generate/seed.go). Pick a UTC timestamp after all registered timestamps. Check the full version against every registration. If the timestamp cannot sort last, explain how to write a later version by hand. Keep the file suffix `_migration.go` outside the registration. Otherwise a table like `windows` can turn the filename into a Go build constraint. Check the proposed field against the app’s schema dump before starting the helper. Refuse to replace a file or repeat the same registered addition. The scaffold also uses `Published` for a method. Leave that field name to an app that has changed the method and writes its own migration. The dump can be stale. Two pending text columns `legacy_id` and `legacy_i_d` passed separately. Migration caught the `LegacyID` collision and left the second one pending. Review the migrations together.

**What passed.** A broken app registered two versions through a loop in `more.go`, ending at `20991231235959`. The [new command](internal/generate/add_column.go) wrote only one file, starting at `21000101000000`. It refused a repeat after a rename. The old binary could write before and after the upgrade. Both posts had zero minutes. Both databases passed fresh tests. The [installed app check](internal/check/consumer.go) displays the old post’s missing estimate after upgrading and after adding sign-in. Without the new migration, the fresh app test failed at the view’s reference to `record.ReadingMinutes`.

**A maintainer still has to change the form.** Give two fresh agents the same request and a journal with one post. Both kept the post and stored numbers that sort correctly. The first maintainer had to look up how a blank number binds. The short migration guide alone led to a number control. In Chrome 159, `4.0`, `1e2` and overflow reached the server, returned 400 and left Back with an empty draft. The [second app guide](blog/README.md#let-authors-enter-optional-minutes) showed the exact feature, including the existing text pattern and `data-tram-integer`. On both databases Chrome kept the draft through all three errors. Correcting only the number sufficed. A missing title kept `007`. Blocking the script still lost the draft on overflow. The second app also had the new command and a newer Tram version. This shows the recipe works, without isolating the command’s effect.

**Try another field.** A third agent used `go tool tram generate migration add posts spoilers:boolean` to put a warning above a post. The guide covered the command and checkbox permission. The first uncertainty was whether a conditional inside a tag could restore `checked`. It worked. The maintainer had to override the starter’s full-width input style. Chrome 159 kept both checkbox states through a missing title, on wide and narrow pages, fresh installs and upgrades, on SQLite and PostgreSQL. Older posts and posts from the earlier writer stayed unmarked.

**Keep the label beside the box.** Two maintainers independently had to override the [starter layout](internal/project/starter/app/views/layouts/page.html). In Chrome 159 the text field rule stretched a checkbox to 565 pixels on a wide page and 245 pixels on a narrow one. A radio button did the same. Resetting every property with a more specific selector stopped a later app class from sizing the control. Exclude both types from the text field rules with `:where` so an app class still wins. At 1280 and 320 pixels both controls kept their native size beside the first line. Labels wrapped, clicks and keyboard input worked and text fields kept their width. The [installed app check](internal/check/consumer_history.go) measures the layout in Chrome. Existing apps own their styles. To adopt this change, compare the two input rules, edit the layout and regenerate.

The [clinic maintainer](#d120-keep-scaffold-files-in-the-go-build) also needed to inspect a rejected form. The [app example](blog/README.md#check-a-rejected-form) keeps the result of `AssertStatus`. A fresh Article test passed with the example and failed when the content check used the original response, which expects 200.

**Recover.** Check the selected development copy before `go tool tram db:migrate`. That command regenerates the schema and code. A plain build or `go tool tram generate` alone can still use the old schema. Review the generated diff, run `go tool tram test` on a fresh database and exercise the old binary on the upgraded copy. Do not run its migration command against the newer history. Follows from sections 3, 4, 6, 9 and 13 and invariants 1–3, 6 and 9.

## D120. Keep scaffold files in the Go build

**Confirmed.** Run `go tool tram generate scaffold BookingWindow title:string` in a new Linux app. Keep the model in `app/models/booking_window.go`, the controller in `app/controllers/booking-windows.go`, its test in `booking-windows_test.go` and the migration in `db/migrate/<stamp>_create_booking-windows.go`. Keep the URL `/booking_windows`, the version `<stamp>_create_booking_windows`, the Go names and the SQL names.

**Failure.** A resource name that works in a Rails application can quietly select a different Go build. Previously Go left both `_windows.go` files out of the build. A migration command in the binary reported success with no new registrations. A build with an old router still served the welcome page. The new collection returned 404. The CLI’s migration and the full tests caught the missing table. Go also treated the editable validation in `practice_test.go` as test code and `robot_arm.go` as architecture specific. A later Practice scaffold needed `practice_gen.go`, already owned by PracticeGen.

**Compare.** Forbidding these domain names asks authors to know every target platform. Flattening names loses the distinction between PracticeTest and Practicetest. Adding `_model` collides with PracticeTestModel. Changing every filename would break ordinary paths that maintainers already know. Use [Go’s filename check](https://pkg.go.dev/go/build#Context.MatchFile) without selecting a particular target, plus the test and generated suffixes. Change only the last separating underscore when necessary. A hyphen cannot occur in a schema identifier. Check the whole migration filename. Even Window alone produces a suffix of `_windows.go`.

**Proof.** The [starter check](cmd/tram/main_test.go) now creates a BookingWindow and a nested RobotArm. The old CLI failed at migration because the parent table was missing. In a separate twelve-resource app, Go compiled the validators for PracticeTest, PracticeGen and RobotLinuxArm alongside Practice and its ordinary tests. On both databases an upgraded clinic kept an existing visit, the migration version and the edited parent’s model, view and controller. A nested Reservation could be submitted. With a deliberate syntax error, the routes command still found both actions and the compiler pointed at the broken controller line.

**Where to stop.** [Check the existing paths](internal/generate/scaffold_paths.go) before writing. Do not guess whether a lone `practice_test.go` is ordinary test code or abandoned validation. If every other part of a former PracticeTest scaffold is gone, the new app can build with default validation while the full tests fail for duplicate methods. [Merge any old validation](REFERENCE.md#find-a-scaffold-that-go-skipped) and keep the tests. [Conflict checks](internal/generate/scaffold_test.go) cover both migration spellings and an editable file on a future generated path.

**Another maintainer.** Hand an eleven-resource clinic and its guide to a fresh reader. Ask for a drop-in option on booking windows. The reader used `go tool tram routes` and the action name to find `booking-windows.go` immediately. A new boolean column left existing windows appointment only. An existing reservation and one on a new drop-in window both appeared in SQLite. The first missing instruction was how to inspect the response to a rejected form. The reader also had to change the checkbox width, like the [spoiler warning](#d119-add-a-column-after-the-migrations-the-app-registered).

**Cost and recovery.** A few paths differ from their resource names. The next scaffold must find the same parent controller. Leave ambiguous paths and existing edits alone. Before repairing an older app, check `go list -f '{{.GoFiles}} {{.TestGoFiles}} {{.XTestGoFiles}} {{.IgnoredGoFiles}}' ./app/models ./app/controllers ./db/migrate` and inspect the files. Rename only the affected app files, keeping migration registrations intact. Run `go tool tram db:status`, check the selected database, migrate and run the app’s full tests. A successful build alone can still use yesterday’s router. Follows from sections 2, 4, 6, 9 and 13 and invariants 1, 2 and 6.

## D121. Keep older links valid on an existing table

**Update.** [D136](#d136-upgrade-a-parent-with-replies-and-files) allows specific incoming references when rebuilding a parent.

**Confirmed.** In a trial with 26 replies, an older link asked for IDs below 2. After a maintenance delete cleared every reply, SQLite gave the next reply ID 1. A new reply appeared in the old history. [D105](#d105-keep-older-links-stable-after-a-list-is-cleared) covered new tables. Editing the original migration would leave installed apps behind.

Use a [forward migration](blog/db/migrate/2026121301_keep_comment_ids.go) on the table whose IDs appear in links.

```go
db.Migration("2026121301_keep_comment_ids", func(m *db.Migrator) error {
    return m.NoIDReuse("comments")
})
```

A timestamp needs a tie breaker. A new generation number needs storage and coordination with every delete. A signed link can still point at a reused number. Keep a single positive integer and let the database assign it. This gives a live list ordered by ID. Two concurrent writes can still commit in either order.

* SQLite needs an [extra counter](https://www.sqlite.org/autoinc.html). [Rebuild](db/id.go) a Tram table inside its version, copying rows before restoring indexes and triggers. Keep foreign keys enabled. [Dropping a parent](https://www.sqlite.org/foreignkeys.html#fk_schemacommands) can silently delete its children. Refuse incoming references, including a self-reference, before the drop. Refuse an unfamiliar key declaration. Leave recovery of other schemas to their owners.
* PostgreSQL already has a sequence. Check the identity and leave the counter alone. In a [two-connection test](db/id_test.go) with `CACHE 10`, one connection got 5, another got 15 and the first got 6 after a delete. Require the [default of 1](https://www.postgresql.org/docs/18/sql-createsequence.html). Changing the setting can [leave old reservations in use](https://www.postgresql.org/docs/18/sql-altersequence.html).

The starting point on SQLite is the largest ID still present. Deletions before conversion leave no record of earlier highs. As in D105, use generated IDs and retain sequence state across restores. A rebuild takes space and writer time. [Rehearse on a copy](REFERENCE.md#keep-older-links-valid-after-deletes) before relying on it. The columns and generated Go stay the same.

[Clear and reply again](blog/app/models/comment_test.go) on both databases. [Upgrade tests](db/id_test.go) cover rollback after a drop, a mixed-case cascading reference, a misleading table named `pragma_foreign_keys`, repeat conversion, validation and trigger effects. In separate upgrades from the previous blog, the rows, timestamps and cache revision survived. A failed history insert rolled the change back. Retrying kept the original data and new replies advanced the revision. Follows from sections 4, 5, 6 and 13.

## D122. Keep a long discussion readable

**Confirmed.** In a trial with 100,000 replies, the next live update sent every reader all 100,001. [Discourse](https://meta.discourse.org/t/performance-improvements-on-long-topics/30187?page=2&tl=en) found even long lists of IDs costly on phones. Keep [D66](#d66-keep-an-open-discussion-current)’s replacement and reconnect behavior for the latest 25.

**Reading.** With 26 replies the [post](blog/app/views/comments/replies.html) shows 2–26 in order. Earlier comments opens a new tab with reply 1 and a way back to the latest. History has ordinary links, no socket and no second form. Reply 27 shifts the live window to 3–27. Keep the link’s DOM ID stable. A reader who tabbed to it lost focus on every replacement in the first trial. [Check the rollovers at 26 and 27](internal/check/live_rollover.go). Before reply 27, focus the link in one tab and select part of a draft in another.

**Changing it.** In [one app method](blog/app/models/reply.go), scope by post, seek below the oldest visible ID and take 26 in descending order. One extra row tells us whether to offer another link. Reverse up to 25 in Go. Offsets move under new replies. A count adds another read. [D121](#d121-keep-older-links-valid-on-an-existing-table) covers a [saved link after a clear](blog/app/controllers/discussion_pages_test.go). Edits, deletes and overlapping writes can still change the list between visits.

Cache only the first page under a new key. [D67](#d67-share-public-replies-across-readers) still applies. A test version that cached arbitrary cursors passed the app tests and left 218 entries in one trial. [Check the actual stored bytes](internal/check/cache.go) after requesting two different boundaries. Only the latest page should add an entry with 25 public bodies, display dates and one boundary.

**Size.** On each engine, use the database cache, one connection, a post with replies `busy-1` through `busy-100000` and a second post with two replies. Submit `fresh-<&` to the busy one. Its uncompressed socket update fell from 7,489,112 to 2,198 bytes. Traversing 4,001 pages returned every reply once. One reply of 131,073 letters still gave a 133,261-byte update and missed the cache. These are synthetic examples. Each subscriber still renders a page.

**Database work.** Without a supporting index, finding the two quiet replies took 100,001 SQLite full-scan steps. Indexing just `post_id` helped that post. [Add the position too](blog/db/migrate/2026121302_index_comments_by_post.go) so PostgreSQL can [supply the order](https://www.postgresql.org/docs/18/indexes-ordering.html) from the same index. Pay for storage and writes. See [GitLab’s pagination guidance](https://docs.gitlab.com/development/database/pagination_performance_guidelines/).

[Repeat the uneven workload](REFERENCE.md#check-the-work-behind-25-replies). Even with both columns, PostgreSQL 17 and 18 chose the primary key and filtered 18,000 unrelated rows for the latest page and 12,000 for the earlier one. SQLite chose a scan and a row ID search. Check the [rows returned](blog/app/models/reply_page_test.go) and [index order](blog/db/setup/index_test.go) separately. No plan or scan limit is guaranteed.

**Upgrade.** [Drain writers](REFERENCE.md#upgrade-a-long-discussion). [D74](#d74-find-one-authors-posts-by-account-and-position) uses one transaction per index. In a trial, an uncommitted update to one comment on PostgreSQL held up index creation. Submitting a reply to another post waited 1.8 seconds for the migration’s lock timeout. A GET still worked. Only the counter version remained applied. On SQLite we provoked the same stopping point by rejecting the second history insert. Retrying offline succeeded. Keeping that schema across a binary rollback preserved replies and pending mail on both databases. Running the new app first on old SQLite let it issue a link that migrating later could not fix.

[GitLab](https://docs.gitlab.com/development/database/avoiding_downtime_in_migrations/) uses concurrent builds outside migration transactions. In a separate PostgreSQL 17 trial concurrent creation let the unrelated insert through. Cancelling left an invalid index with the right name and columns. Even ordinary `CREATE INDEX IF NOT EXISTS` on a valid prebuilt index waited behind the writer. Keep explicit errors for name collisions. Follows from sections 4–6 and 13.

## D123. Test a job while a page is broken

**Confirmed.** A maintainer inherited [the editor digest](blog/app/jobs/digest_test.go) and an unfinished archive page. Add the number of posts without replies. Two replies on one of two posts should leave one unanswered. Count when the job runs.

The job built. Its tests failed at `archives.Month` in the controller. [The app test adapter](blog/apptest/app_gen.go) imports the router, which reaches every controller and 13 view packages. The first maintainer read generated code and framework docs, wired an unused HTTP handler and replaced named fixtures to run the test. A second maintainer started from the same fault with [a helper in the blog](blog/internal/testdb/session.go). The first failure was the old digest text. Both solved the change on SQLite in three app files. This was a maintenance exercise. The published digest still has its original fields.

```go
s := testdb.New(t)
s.Enqueue(jobs.EditorDigest)
// Change the journal before the worker runs.
s.PerformEnqueued(jobs.EditorDigest)
```

Keep the isolated database, migrations, app systems, [job transactions](apptest/jobs.go) and mail assertions. A web request fails with advice to use the blog’s `apptest.New(t)`. For a test that actually submits a form, [test the controller](blog/app/controllers/comments_test.go). Keep [named records](#d50-name-records-in-the-test-session) and [shared browsers](#d114-keep-two-people-signed-in-to-one-test-app) there. A trial shared typed fixtures across both test setups. It worked and required wiring each shared type twice. For the digest it is clearer to create the earlier post and its reply where the test needs them. Leave the starter and generator alone.

[Shopify’s Packwerk retrospective](https://shopify.engineering/a-packwerk-retrospective) makes a case for checking actual dependencies. Go can show them directly with `go -C blog list -deps -test ./app/jobs`. Count each app package once, including the target and excluding test binaries and external test packages. Dependencies fell from 22 to 6 for jobs, 21 to 4 for models and 21 to 3 for mailers. Each went from 13 web views to zero. These counts measure reachability. They say nothing about elapsed time. The [attachment setup test](blog/db/setup/attachments_test.go) still drives the web app. A broken file inside the shared models package can still stop all three.

[Break a controller](internal/check/migrate.go) on the disposable copy. Confirm the app build fails, then run the three packages. A mailer test that imported a compiled page still passed that check. Ask Go for all three dependency lists too, including tests. Both probes run in the blog’s [stale-build check](internal/check/migrate.go) on SQLite. Run the healthy tests on both databases. Regenerate as usual after a schema change. The helper belongs to the app and survives generation. Follows from sections 3, 5, 6 and 13.

### Count posts still waiting for a first reply

[D134](#d134-test-the-monthly-export-in-isolation) separates the monthly query from these tests. The database work measured below still matters.

[Discourse readers](https://meta.discourse.org/t/how-can-i-show-topics-that-have-not-received-an-answer-yet/267669) want to find unanswered topics. Our editor cares about posts that still accept replies. On a disposable blog at [the earlier revision](https://github.com/tramhq/tram/tree/515642965b88e5094d823ba15f1ada338933bfa1), break the [archive](https://github.com/tramhq/tram/blob/515642965b88e5094d823ba15f1ada338933bfa1/blog/app/models/archive.go) by returning `newestFirst(entries), rows.Err()` before writing the helper. Add this count to the [digest query](blog/app/models/activity.go) and check it with `go -C blog test -count=1 ./app/jobs` after closing one post and replying twice to another between enqueue and execution.

```sql
SELECT COUNT(*) FROM posts
WHERE replies_closed = FALSE
  AND NOT EXISTS (SELECT 1 FROM comments WHERE comments.post_id = posts.id)
```

Two fresh maintainers independently chose that query. One needed a separate copy to test around the broken model. Putting the query, message and test in the job package let the other run the test immediately, at the cost of hand-written SQL for test records. Keep typed setup. Moving the files helps only while the job stays independent of models.

In a local trial with 100,000 posts, a quarter closed, and 300,000 replies, two thirds on one post, start a guest reply to a different post as the digest begins. Take the median of five runs with fresh planner statistics. Adding the count raised the digest’s time alone from 5 to 50 ms on file SQLite and from 20 to 44 ms on PostgreSQL 18. The guest went from 9 to 53 ms on SQLite, exceeding our 25 ms allowance for extra delay. A separate connection still waited on the writer. The guest held at 6 ms on PostgreSQL. With four other guests replying to the busy post, the next job in the same lane waited 65 ms on SQLite and 47 ms on PostgreSQL, up from 22 and 23 ms. No SMTP or polling delay was included. Keep the published digest small. This trial establishes no capacity limit.

## D124. Retire a schedule after the last accepted run

**Confirmed.** The editor wants to stop daily summaries. The last promised one still matters. A maintainer removed the [D58](#d58-run-the-editors-digest-on-a-schedule) registration and restarted twice. A ready job and a delayed retry stayed pending. An app-only workaround took 89 lines of Go and private queue SQL for SQLite alone. [GitLab’s worker retirement guide](https://docs.gitlab.com/development/sidekiq/compatibility_across_updates/) separates stopping producers from deleting the handler. Keep the actual work here until the last run commits.

```go
jobs.Drain(blogjobs.EditorDigest)
```

Pass this to [Serve](jobs/serve.go) in place of the clock registration. Keep the durable name, normal worker, transaction and retry policy. Record `drain` in the existing schedule row. It is outside the cron grammar. The [schedule checks](jobs/cron.go) reject new explicit runs and exclude workers with an obsolete expression. No migration or extra worker. A far-future cron would eventually fire and would keep accepting new work.

[Check the count](blog/main.go) with `blogjobs.EditorDigest.Remaining(ctx, database)`. Use one statement on the primary to verify the persisted state and count all committed deployment runs, even those waiting for a retry. This is a snapshot. It proves neither that a worker is alive nor that mail arrived. Preview uses its own queue.

**Stop producers before switching.** On PostgreSQL we held an explicit enqueue open, installed the drain and saw zero. Committing the earlier transaction raised the count to one. Taking a shared lock on each schedule during enqueue prevented that race in new code. It also deadlocked an ordinary restart. One request queued beta then alpha while the installer locked alpha then beta. The [regression test](jobs/drain_test.go) requires the unchanged installer to finish with an enqueue still open. Let producers and their transactions finish first. A restarted older binary can still turn the clock back on.

**Evidence.** [Run the retirement check](REFERENCE.md#retire-the-daily-digest). The old app failed at startup on the new setting. On both databases a saved reply and an independent digest reached a local mail receiver. The command reported one delayed run. A restart processed it and left zero. Forcing an overdue clock sent no new message in the observation window. Restoring a clock in a disposable copy triggered an unexpected delivery. Separate process trials included a failed mail insert, termination, retry and starting the old scheduler again. The original maintainer repeated the task on SQLite using the guide with no source edits. The count went from two to one to zero. Follows from sections 4, 5, 6 and 13.

## D125. Leave another version’s jobs in place

**Confirmed on both databases.** A worker knows the names and schedules in its own build. One queue can also contain earlier runs for a removed name or one whose schedule changed. The old job query started at the head of the queue even when it could do no work. One idle PostgreSQL poll visited all 50,000 earlier rows. The next poll did the same work again.

[Rails Solid Queue](https://github.com/rails/solid_queue#queues-specification-and-performance) keeps polling queries simple enough to use an ordered index. Here we also have to respect the active schedule. Add [one index](jobs/schema.go) on queue, name, due time and ID. Keep the original index for older binaries. Leave app registrations, tables, retries and the handler transaction alone.

* [Start from matching schedules](jobs/cron.go). Pick the earliest due job in time and ID order across their names. SQLite uses [CROSS JOIN](https://www.sqlite.org/optoverview.html#manual_control_of_query_plans_using_cross_join) to start with the schedules. On PostgreSQL a simple equality lookup sometimes revisited the old index for every name after a change in the mix of work. Seek from the name, time and ID together. Reject a different name or a future time after the bounded read.
* [Lock one job](jobs/worker.go). On PostgreSQL, taking a single candidate per name and skipping locked rows can hide the second run of the first name. Locking each name can block other workers. Start with one candidate per name and try the global winner with [SKIP LOCKED](https://www.postgresql.org/docs/18/sql-select.html#SQL-FOR-UPDATE-SHARE). On a collision, try the next 16 in global order. If they are all busy, continue from the last pair under the original deadline. [Test the boundary](jobs/worker_test.go) with 35 occupied rows and a tie. When we held 1,000 earlier jobs on PostgreSQL 18, a prototype making one trip per lock took 468 ms. Batching brought that trial to 38 ms. A locked schedule itself can still delay progress until another poll.

**Reproduce the read.** Run [the backlog exercise](REFERENCE.md#upgrade-a-worker-with-pending-jobs). Ten idle polls on file SQLite took 219 ms before and 1.3 ms after. The plan changed from the queue index to a covering lookup by name. PostgreSQL 18 went from 237 to 7.8 ms. The new uncontended plan returned one index entry for each of two matching names. After four current jobs the previous worker took the two oldest IDs. These are local observations, with plans printed so the next maintainer can spot a regression.

**Cost.** One run of 50,000 explicit enqueues over a single connection in 50 transactions, alternating two names, added 1.54 MB on SQLite and 3.51 MB on PostgreSQL 17. On SQLite writing the jobs took 1.60 then 1.74 seconds. On PostgreSQL it took 14.93 then 15.23 seconds. Processing 100 ready jobs took 331 then 345 ms on SQLite and 215 then 249 ms on PostgreSQL. With just one job, median processing over 20 trials rose from 3.23 to 3.27 ms and from 2.00 to 2.19 ms respectively. On a tiny empty queue the mean of 30 polls went from 47 to 73 microseconds on SQLite and from 534 to 702 on PostgreSQL. These samples show the tradeoff and do not predict production throughput. More registered names or locked rows can still cost more. Follows from sections 4, 5 and 13.

## D126. Use the checked migration history

**Confirmed.** In a copy of the blog we attached a trigger to `tram_migrations` that silently skipped a new version. The command succeeded. The index existed, status said pending and retry failed on the existing index. A second trigger recorded the *next* version too. Status reported every version applied although a column was missing. These failures required a customized history table.

Counting affected rows misses a later delete. Reading the new version back inside the transaction misses a [deferred PostgreSQL trigger](https://www.postgresql.org/docs/18/sql-createtrigger.html). [SQLite can abandon the insert](https://www.sqlite.org/lang_createtrigger.html#the_raise_function) while keeping earlier changes. Reserve this one table for the framework. [Inspect its triggers and rules](db/target.go) before trusting history in migration and status. Apply the same guard in `db.Apply`, including temporary SQLite triggers on the caller’s connection. A temporary trigger on a table with the same name in another attached SQLite database can also cause refusal.

This costs the use of custom audit triggers on the history table, even when disabled. Triggers on application tables and PostgreSQL’s own foreign key triggers remain usable. A stable schema and one migrator are still required. This check cannot prove earlier history was accurate. [Rehearse the refusal and retry](db/target_test.go) with `go test -count=1 ./db -run 'Test(MigrationHistoryTriggers|HistoryTriggerScope|ApplyTemporaryHistoryTrigger)$'`.

**An unchanged app should have little work to do.** [Rails discusses loading a schema instead of replaying old migrations](https://guides.rubyonrails.org/active_record_migrations.html#schema-dumping-and-you) and [GitLab combines older migrations](https://docs.gitlab.com/development/database/migration_squashing/). Here even an up-to-date database paid for one transaction per version. [D107](#d107-stop-an-older-build-before-it-migrates) already reads the whole history. [Use that result](db/migrate.go) after checking every registration. Keep the transaction check for each pending version, even one that sorts before a recorded version. Keep installers and dump updates. `db.Apply` works on a caller-owned database and still checks each step itself.

In a deliberate failure on PostgreSQL, a second connection removed version 03 while version 02 ran. Using the initial list alone let the command report success with 03 missing. After any pending app work, read back the set of app versions once before running installers or publishing the dump. If a version is missing or unknown, stop. A count can miss one deletion and one addition. Versions 02 and 04 had already committed in the trial. [D170](#d170-stop-before-the-next-migration) stops before 04 in that case. This check cannot prevent later changes or replace the single-migrator requirement.

From the repository root run this [exercise](db/history_test.go) with `TRAM_TEST_POSTGRES_URL` unset for SQLite, then with a [disposable PostgreSQL database](REFERENCE.md#checks).

```sh
go test -count=3 -v ./db -run '^TestMigrationHistory$' -migration-history
```

Local median milliseconds over three runs of `db.Migrate` on a seeded table with a saved title follow. Each pair shows the old and new time. This excludes setup, installers, dumps and compiling the CLI.

| Recorded versions and upgrade | SQLite | PostgreSQL 18 |
| --- | ---: | ---: |
| 1,000 with no change | 30.99 → 0.83 | 420.34 → 5.16 |
| 1,000 with one earlier version pending | 33.62 → 4.60 | 451.41 → 10.08 |
| 1,001 with one later version pending | 33.72 → 4.62 | 433.96 → 8.85 |

[The regression check](db/migrate_test.go) fails if the migration loop revisits a previously checked version or trusts an earlier result for a pending one. A fresh install still runs the full history. No existing versions are removed. Follows from sections 4, 5, 6 and 13.

## D127. Keep unrelated schedules moving

**Confirmed.** A running daily digest holds its schedule stable while it commits. When the next deadline arrived on PostgreSQL, a scheduler waited on that row and failed a five-second deadline. Another job due at the same time could be left waiting. Even with nothing due, every registration with a clock cost a separate read each second. [37signals’ account of Fizzy](https://dev.37signals.com/fizzy-infrastructure/) explains how even short trips to a database add up.

Keep the [app’s registrations](blog/main.go) and the existing schema. [Read due schedules together](jobs/cron.go), matching the names and expressions in this binary. Close the rows before writing on SQLite. Check the deadline and expression again in the conditional update. On PostgreSQL skip a locked schedule, leave its deadline due and pick it up on a later poll. Keep each advance and enqueue atomic. Competing schedulers still have to win the same update. Preserve the [one outstanding run](#d58-run-the-editors-digest-on-a-schedule) through retries and downtime.

* **Keep time per advance.** One timestamp for the whole poll seemed cheaper. After a 2.2-second pause on the first of eight two-second schedules, we finished all eight jobs and immediately polled from a second scheduler. The prototype queued all eight again. Read database time in each transaction without touching a table. SQLite can still start with a write. Only the stalled job was queued again. [Hold the first advance across a clock change](jobs/cron_test.go) to check the second job’s time.
* **Keep failures local.** Always stopping on the first rejected insert starved every later name in deadline order. Return an error and try the others. Stop on cancellation or a busy SQLite writer. Waiting 50 ms for the same writer per name cost 1.24 seconds across 24 schedules. Waiting once took 52 ms and all 24 recovered on release. A missing jobs table can still cause a failed attempt per due schedule. Repair it before restarting.
* **Check the cost.** [Run the schedule tests](REFERENCE.md#keep-unrelated-schedules-moving). With 128 registrations, ten idle polls took 40 ms before and 5.8 ms after on file SQLite. PostgreSQL 18 went from 339 to 5.9 ms. One due job among them took 7.4 then 4.0 ms and 36 then 2.3 ms respectively. These are individual local runs. The check counts one idle lookup, zero for a pool of retiring jobs. It checks enqueue and recovery separately.

The scheduler sleeps a second after each poll. It still installs schedules individually and starts a transaction per due name. In a burst with 1,024 one-second schedules a single poll took 4.17 seconds on SQLite and 1.60 seconds on PostgreSQL 17. Earlier names were due again before it finished. A single worker can still be occupied running a job. See [D125](#d125-leave-another-versions-jobs-in-place) for the separate cost of claiming work. Follows from sections 5, 6 and 13.

## D128. Open the first page when the address appears

**Confirmed.** A developer started from an empty directory, generated two scaffolds and opened `/posts` when `go tool tram dev` printed its address. The app was ready half a second later. Chrome was still showing the 503 four seconds later. The [live check](internal/check/watchloop.go) retried the first request for up to 30 seconds and passed.

Change [D49](#d49-keep-the-development-address-open-through-a-bad-save) for the first visit. Keep announcing the stable listener as soon as it opens. Hiding the address until a successful build makes a script reading it wait indefinitely on a compile error. Automatically refreshing the error page would still make every early visitor see an error.

Have the [development proxy](internal/dev/dev.go) wait on one Go channel for a plain GET. [The watcher](internal/dev/watch.go) closes it after the first completed attempt, successful or otherwise. A [discarded build](#keep-overlapping-saves-out-of-a-running-app) leaves it open. Allow 30 seconds, the same upper bound as the original check. Stop waiting on disconnect or shutdown. When the proxy handles a write, a request with a body, an upgrade or an `Expect` header, it never waits for a build. On one HTTP/1 connection Go can still dispatch a second request after the first page finishes. A failed build still shows a short 503 with diagnostics in the terminal. After correcting the error, refresh when the app is ready. A broken later edit keeps the last good app. There is no change to production serving or generated code. New apps get the [updated guide](internal/project/starter/README.md.tmpl). Existing apps keep their own guide.

Run `go run ./internal/check watchloop` with [the matching CLI](REFERENCE.md#checks). Check the first response once. Keep polling through the previous heading on edits. The tighter check failed before any edit on the old CLI. In a separate trial on the blog, Chrome finished loading the waiting message in 17 ms before the fix and the journal in 885 ms afterward, each in one navigation. [Use a simulated clock](internal/dev/dev_test.go) to check a two-second build, the timeout and cancellation. The one-second budget still applies to each save. Follows from sections 3, 5 and 10.

### Keep overlapping saves out of a running app

**Confirmed.** A developer saved a view, then a controller while Go was building. The old server could start a process with the new HTTP status and the previous page. That pair never existed in the app. A broken follow-up left the combination serving requests. Even a short-lived process can run an initializer or claim a job. [The first failed check](DEV_LOOP.md#saving-during-a-build) caught a stale page. These separate reproductions show a way it could happen.

**Why a retry can fail.** [Go hashes source files](https://go.dev/src/cmd/go/internal/work/exec.go) before compiling them. In a disposable module, pause at the compiler with `-toolexec`, change a constant, compile and restore the original file. A second plain build reused the value from the intervening edit. Comparing the files after the build would have let that value through again.

**Give both reads the same bytes.** Use [Go’s build overlay](https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies) for the [watcher’s](internal/dev/watch.go) settled Go sources, HTML and schema, and the [generator’s](internal/generate/generate.go) approved output. Keep the module and working directory in place. Check watched bytes as the generator reads them. Reject a new watched view at this point too. A temporary view created and removed around generation reached a real request with HTTP 200 in an earlier prototype. Otherwise an editor that moves a view aside, writes another version and puts the original file back can fool the last comparison. Still check and repair generated files on disk under [D115](#d115-reuse-unchanged-work-on-a-live-save). Rewrite only [relative line directives](https://pkg.go.dev/cmd/compile#hdr-Line_Directives) in the private copies. A stack trace from the first prototype pointed at a temporary view, even on a later plain build. Keep [one copy](internal/dev/overlay.go) per watcher and reuse unchanged files between sequential builds. A rename can require copying the tree again. Remove it on shutdown.

**Check again before starting the process.** Compare watched names, contents, modification times and file identities. An undo by rename can restore the original bytes and timestamp. Discard a superseded attempt and settle again, even on failure. The first page keeps its original timeout. A running app keeps serving. A touch alone between builds still does nothing.

**Limits.** This protects edits of existing watched files. It cannot make several saves atomic. A file created and removed entirely during a build can escape the check. A save during process startup may be noticed only on the next pass. Module resolution, external replacements and unwatched files remain live. A temporary `db/setup/setup.go` can still affect the generated test adapter. Check generation after moving files. An explicit developer overlay takes precedence with a warning. Restart after changing Go settings. The watcher cannot repair a previously incorrect cache entry.

Run `go test -count=1 ./internal/dev -run 'TestFirstPageDuringEdit|TestGeneration|TestBuildOverlay|TestLinePaths|TestWatch'` on Linux. [Change a view, undo a Go edit and visit once](internal/dev/overlap_linux_test.go). Only the final app should start. The previous server answered the first visit with the old page. Follows from sections 2, 5, 6, 10 and 13.

## D129. Keep an unsent reply during maintenance

**Confirmed for the reference blog.** A guest was still typing when the server stopped. With no listener, Turbo left the draft in place but gave no visible warning. An ordinary HTML maintenance page replaced the form with a missing-content error. A text response left the guest unsure whether the post worked.

Run [one command](REFERENCE.md#keep-a-guest-reply-during-maintenance) from the blog binary while the journal is offline. [Start before opening any services](blog/main.go). Keep the operator’s choice explicit. A missing database on an ordinary start should still be an error. A proxy can serve a maintenance notice, but needs to know how this particular form behaves.

* [Keep the form](blog/app/views/comments/maintenance_stream.html). With Turbo, send a 503 stream updating just the warning. A replacement textarea could discard edits made after submission. In a 720-pixel window a guest stretched the field to 900 pixels high. A warning above the field ended up 420 pixels above the screen. Put it by the button. On a native form POST the browser navigates, so offer [an escaped copy](blog/app/views/comments/maintenance.html) of the guest reply. Keep other form data out of the response. The [handler](blog/maintenance.go) writes no drafts or mail.
* [Try twice](internal/check/browser_maintenance.go). Change the draft during submission and type again after retrying. Count warnings after Turbo finishes. A check that read the old alert too early missed a duplicate. The revised check failed on the duplicate, an HTML substitute and an offscreen warning after resizing the field. After a normal restart, confirm the story in a new tab, copy the draft, submit it and check both tabs, one stored reply and one queued notification.

The first full run passed 11 of 13 checks. [The boundary test](internal/check/boundaries_test.go) caught two missing view names in the [regeneration list](internal/check/migrate.go). That also left compiled views on disk when the stale-build check expected no outputs before `db:status`. Add both targets and keep the independent check.

The automated maintenance check covers the post with Turbo on Linux. In a separate Chrome trial on both pages a native form retained a 1,048,526-byte encoded submission. At 1,048,616 bytes the native form showed only the notice. Going Back lost the draft on the discussion page.

**Where a restart stops being safe.** [D66](#d66-keep-an-open-discussion-current) and [D67](#d67-share-public-replies-across-readers) assume that the journal continues forward. An older backup can have smaller revisions and different records under the same links. The server cannot infer the missing history from that backup. A trial adding a restore label to form actions and stream addresses affected 13 templates and still could not reconcile old links or pending deliveries.

Keep the [restore rehearsal](REFERENCE.md#when-the-backup-is-older-than-the-live-site) separate. On two loopback hosts at the same port, an old tab’s reconnects and two attempted posts left the isolated journal unchanged. A fresh tab showed the restored data. Manually copying one reply after checking the story produced one saved reply and one notification. We tried both caches, a stopped SQLite copy and two PostgreSQL 17 schemas representing the two states. This was a local browser trial. It did not cover a production proxy, a PostgreSQL backup tool or delivery to external systems. [GitHub’s recovery account](https://github.blog/news-insights/company-news/oct21-post-incident-analysis/) illustrates why interrupted writes and notification backlogs need their own checks. Follows from sections 4, 5, 12 and 13.

## D130. Keep a fresh install in step with an upgrade

**Confirmed for generated migration versions.** A maintainer put the registration for `20991231235959_create_posts` in `history.go`. The old scaffold chose a version for comments by looking at filenames. It sorted before posts. An upgraded journal kept its post and accepted the change. A fresh install failed while adding the reference to the missing parent on both SQLite and PostgreSQL.

**Use the app’s order.** [Rails records applied versions too](https://guides.rubyonrails.org/active_record_migrations.html). In Tram the version lives in a Go call. A file can contain a loop, several calls or none. After checking routes and file conflicts, [scaffold](internal/generate/scaffold.go) now uses the [same inspector](cmd/tram/status.go) as [adding a column](#d119-add-a-column-after-the-migrations-the-app-registered). A timestamp must sort after every registered version, including pending ones. With the parent above, the child can start at `21000101000000`. With a last version of `zz_create_posts` the command stops before writing. Write the later migration by hand.

* The inspector builds and initializes trusted `db/migrate` and its imports. An initializer ran in the trial. Keep that code to registration. Tram skips `cmd/migrate` and the migration bodies. No database or working controller is needed. A broken package imported by the migrations will still block the command. Use `go tool tram` in the app. With an older dependency lacking `db.RegisteredMigrationVersions`, a newer external CLI stopped. Check the pin and `go build ./db/migrate` before retrying.
* We traded time for a reliable first install. Eight successive warm `go tool tram generate scaffold` invocations for distinct one-field resources took 1.07 seconds before and 4.44 after on WSL2. The first Post in a separate trial took 410 then 854 ms. The [empty-directory check](internal/check/benchmark.go) measures the complete start and the [edit timings](DEV_LOOP.md#scaffolding-after-registered-migrations) cover the separate one-second guarantee.

**Give each addition its own version.** Two branches each added a column in the same second. Both got `21000101000000_add_clicks_to_links_to_posts`. Git flagged a file conflict on merge. Switching branches against a database with the other change already applied was worse. Status showed the version as applied. Migration and generation checks succeeded with one column missing.

[Separate the names](internal/generate/add_column.go) with a double underscore only if there is more than one legal split. Identifiers cannot contain that separator.

| Table and column | Suffix |
| --- | --- |
| `links_to_posts.clicks` | `_add_clicks__to__links_to_posts` |
| `posts.clicks_to_links` | `_add_clicks_to_links__to__posts` |
| `posts.clicks` | `_add_clicks_to_posts` |

[Check the whole generated operation](internal/generate/migration.go). Creating `HowToCreateWindow` should not block `Window`. An early attempt treated any timestamp as proof of a generated name. Independent review got a duplicate column after `21000101000000_manual_add_clicks_to_posts`. Keep the conservative suffix check on custom names. A hand-written version that looks exactly like a generated one remains indistinguishable. No name check can verify a migration body.

**Try it.** Run [the starter check](cmd/tram/main_test.go) with `go test -count=1 ./cmd/tram -run '^TestBlogStarter$'` and [the split cases](internal/generate/add_column_test.go) with `go test ./internal/generate -run 'TestAmbiguousAdditions|TestScaffold'`. Independent fresh and upgrade trials with 14 registrations produced identical dumps on both databases and kept the saved post. For an older ambiguous version, [inspect both the records and the table](REFERENCE.md#check-merged-migrations). This does not settle the order of fields added by independent branches. Follows from sections 2, 3, 5, 9 and 13.

## D131. Keep field meanings across branches

**Supersedes the column order in [D17](#d17-migration-and-schema-handoff).** Two newsletter changes landed independently. On one database the preview arrived before the subject. A new database got the subject first. Running `go tool tram db:migrate` on each changed the same Go type back and forth. Code in `app/models` compiled both ways. On one it wrote “Plant now” into the subject instead of “June issue”. The same-package `go vet`, generation check and existing tests passed.

**Make both installations give us the same Go.** [Rails developers reported the same source of noisy schema diffs](https://github.com/rails/rails/pull/53281). In Go the order also determines what a [positional literal](https://go.dev/ref/spec#Composite_literals) means. [Read the database](db/schema.go) as before and [order the dump](internal/schema/column.go) by column name with `id` first. Use the same rule [when generating from an older dump](internal/generate/generate.go). Keep the form’s permitted fields and app validation in the order the developer chose. No extra file, callback replay or data migration. Preserving a prior dump’s order worked when both fields were in it but diverged from a common dump missing both.

```go
params := models.PostParams{Title: "June issue", Body: "Plant now"}
```

* **Catch the old calls.** In [both generated structs](blog/app/models/post_gen.go) start with `_ struct{}`. [Named fields](https://go.dev/doc/go1compat#struct_literals) work as before. A positional literal written for the previous generator can no longer compile by accident. A caller inside the model package can still deliberately fill the blank position. Equality and JSON values survived. JSON key order can change, and `%+v` now shows the blank field.
* **Catch both ends of hand-written queries.** Given a table created with title before body, reading `SELECT *` with the new scanner returned the body as the title with no error. Using the generated column list with old manual scan destinations did the same. Rename both package-private helpers together so either use stops at compile time. An early scanner name for posts was the old helper for `post_projections`. Start with `read` to keep them distinct. Pair [the full selection with its reader](blog/app/models/draft.go), including [on writes](blog/app/models/reply_settings.go). A new hand-written mismatch can still compile.
* **Recover.** [Regenerate, then fix the callers](REFERENCE.md#upgrade-generated-models). Generation works even with broken model methods. Keep the old app and its own files together for rollback. A prior writer with only one new field still wrote to both upgraded and fresh tables on SQLite and PostgreSQL 18. This shows compatibility for these additive migrations with defaults.

**Reproduce.** [Apply two migrations in two orders](db/column_order_test.go) and [compile old callers against the new output](internal/project/column_order_test.go). From the repository root run `go test -count=1 ./db ./internal/project -run 'TestIndependentColumnMigrations|TestUpgradeFromDeclarationOrder'` on each engine. The tests compare dumps, check a saved preview, force each build failure and check the named insert against the table. The earlier layout failed the dump comparison. Generated code against a saved dump can pass `go tool tram test` even when another database would have produced different code.

**An incoming maintainer.** Give a fresh reader the old app guide, five synthetic posts and a local dependency upgrade. The first test after regeneration failed on two missing pairs of query helpers and the newsletter literal. The first step that needed Tram knowledge was finding the new names. Comments in the generated models and the `Find` implementation sufficed. The [app guide](blog/README.md#upgrade-tram) now includes both the pairing and local replacements. The reader fixed the three callers and tested a July newsletter against new and upgraded SQLite databases. All 15 tables matched after the upgrade. One post already had its subject and preview reversed. It stayed that way. An upgrade cannot infer a writer’s intent.

The [growth check](internal/check/growth.go) had its own assumption about column order. An explicit [six-column fixture](internal/check/growth_test.go) failed with the new integer at the end. Insert the expected field before the title independently of the dumper. Keep the byte comparison. Follows from sections 1, 2, 5, 9 and 13.

### Stop an older tool before it rewrites a model

**Confirmed on SQLite.** Leave the previous `tram dev` running on a Post scaffold with title then body. Put `PostParams{title, body}` behind the form in the model package. Change the pinned dependency and run `go tool tram db:migrate` without any pending migrations. The first prototype added the blank field. The old watcher then regenerated without it, now with body first. Submitting “June issue” with body “Plant now” gave HTTP 303 and stored “Plant now” as the title. The old generation check passed.

**Mark the input.** A new generated-file header protected a completed upgrade. A broken view stopped generation after the dump changed. Fixing just the view let the old watcher reverse the values again. Running the migration command separately exposed the same gap. [Add `"$tram": 2`](internal/schema/dump.go) to a nonempty dump when writing it. The previous generator expects a list of columns at each key. It cannot decode the number, so it stops before replacing files. A wrapper around all the tables would change every line of the dump. This adds one entry outside the allowed table names. An empty reader stays `{}`. The new tool accepts earlier dumps and rejects unknown versions.

**Reproduce.** Run `go test -count=1 ./db ./internal/generate -run 'TestOrderedDumpVersion|TestSchemaReaders'` on each engine. [Read the new dump with the old Go type](db/dump_version_test.go) and require a failure. Check [each reader](internal/generate/version_test.go) before it writes. To try the real former tool with a clean checkout, run this in Bash at the repository root.

```sh
(
  set -eu -o pipefail
  old=$(mktemp -d)
  printf 'Working in %s\n' "$old"
  git archive c05d84d4d1fe5d5e4ab7b14cd652e1c4ffcd0ba7 | tar -xf - -C "$old"
  go -C "$old/blog" tool tram generate --check
  go -C "$old" build -o "$old/tram" ./cmd/tram
  go -C blog tool tram generate --check
  cd blog
  "$old/tram" generate --check
)
```

The final command should fail at `db/schema.json` decoding the number into a column list. It should leave the blog alone.

An independent maintainer repeated the upgrade on SQLite with [the previous CLI](https://github.com/tramhq/tram/tree/c05d84d4d1fe5d5e4ab7b14cd652e1c4ffcd0ba7) still watching. The watcher rejected the new dump after a complete migration, after running `go run ./cmd/migrate` alone and after fixing a broken view. In each case the last working app still saved title and body correctly. Switching back to the entire older checkout preserved three rows and saved a fourth. A request made before the listener opened could not connect and wrote nothing.

**Recover.** [Stop watchers before upgrading](REFERENCE.md#upgrade-an-installed-app). An old process may keep serving the previous app. A marked dump cannot stop a generation already in progress or protect an old unmarked dump. Regenerate with the matching tool and check the callers. In the trial the next correctly named write stored both values in the intended columns. The previously reversed row needed separate review. Any other tool reading the dump must now account for the format key.

## D132. Keep a second mail worker busy

For one worker sharing a pool with real guest requests see [D139](#d139-measure-a-reply-and-its-mail-separately).

**Confirmed on PostgreSQL.** Two people reply to different posts. Each has a notification ready. Start two copies of the [worker](jobs/queue.go) against the same database. The second could wait for the first claim to commit, find no message and sleep for a second. The earlier test checked two simultaneous polls followed by two *successive* claims. It passed. [D117](#d117-keep-replies-and-ready-mail-moving) checked a sender blocked after committing its claim.

**Test the overlap.** [Hold the first claim open](jobs/claim_test.go) in one transaction. Require a second worker to take and acknowledge the next two messages, then find no other claimable mail. Roll back the first claim and check that its original message and attempt number return. The previous query hit the five-second deadline on the second worker’s first claim. In a separate PostgreSQL 18 trial the server confirmed a lock wait. Committing the first transaction let the waiter return immediately with no work despite another ready message.

**Lock only what changes.** Use [`FOR NO KEY UPDATE SKIP LOCKED`](https://www.postgresql.org/docs/18/sql-select.html#SQL-FOR-UPDATE-SHARE) in the existing selection on PostgreSQL. Only the deadline and attempt count change. `FOR UPDATE` also skipped a row held by a [key-sharing reader](https://www.postgresql.org/docs/18/explicit-locking.html#LOCKING-ROWS). [Preview cancellation](jobs/preview_test.go) then failed before the delivery reached the inbox. A reader may still delay deletion. Table locks still apply. [SQLite serializes writers](https://www.sqlite.org/isolation.html). Leave its claim alone. Keep the lease and check the deadline again. Commit before contacting SMTP and allow redelivery after a crash. Keep [the local preview](#d85-avoid-a-second-commit-for-a-local-mail-preview) in its transaction. There is no new service, schema, setting or application code.

**Cost.** On WSL2 with Go 1.27.5 and PostgreSQL 17, start two real polling loops together, each with a one-connection pool. Have a fake sender hold both deliveries until both enter. Across five trials the second arrived in 1,004–1,005 ms before the change and under 3 ms after. File SQLite took 6–13 ms. With just one locked row and a rollback after 250 ms, skipping it cost a poll. The delivery took about 1,005 ms instead of 252 ms. With 50,000 due and one held, PostgreSQL visited two entries in `_tram_mail_due`. Skipping 50,000 held rows to reach a final message took 40 ms.

**One editor can still delay another.** [Gusto describes similar interference among jobs](https://engineering.gusto.com/scaling-sidekiq-at-gusto-vol-2-52a67cc31002). In [this trial](jobs/mail_backlog_test.go), keep one worker in its sender after it commits. The other has earlier mail for Busy, then one message for Quiet. Hold each earlier send for 25 ms. Start timing when the second worker can begin. Check every message and the empty queue. [Run it locally](REFERENCE.md#time-a-quiet-editors-mail). In milliseconds to Quiet / final acknowledgement, one run gave these results.

| Earlier Busy messages | SQLite | PostgreSQL 17 |
| ---: | ---: | ---: |
| 0 | 3 / 10 | 2 / 4 |
| 4 | 139 / 146 | 115 / 117 |
| 20 | 661 / 669 | 572 / 574 |
| 80 | 2,890 / 2,898 | 2,384 / 2,387 |

With 80 ahead, both missed a trial target of 1.5 seconds to Quiet. Both emptied the queue in under six seconds. Acknowledging without sending, misrouting or duplicating mail failed the check in independent trials. Arrival order and timing are observations. This does not promise fairness, external delivery time or a maximum throughput. Old workers can still wait during a rolling upgrade. Restart them on the new binary. Follows from sections 4, 6, 11 and 13.

## D133. Keep guest replies out of the post history

[Update in D145](#d145-start-a-sqlite-write-before-the-first-read). A writable transaction on SQLite opened through Tram now reserves the writer at the start.

**Replaces the locking update in [D98](#d98-close-replies-without-losing-a-draft).** With an audit trigger, a guest reply recorded an edit to the post. With [redundant updates suppressed](https://www.postgresql.org/docs/18/functions-trigger.html) the guest saw a 404, even on a closed post that should return the unsent draft. We reproduced both failures on both engines.

**Lock, then decide.** [Rails reloads a record under a lock](https://api.rubyonrails.org/classes/ActiveRecord/Locking/Pessimistic.html#method-i-with_lock). [Fizzy’s close action](https://github.com/basecamp/fizzy/blob/main/app/models/card/closeable.rb) distinguishes a choice from an actual change. In the [blog model](blog/app/models/reply_settings.go) take the lock as the first operation. Hold it until the reply and mail commit together. For settings, recheck the owner and current value. Closing twice used to record two edits. A trigger could turn the retry into a 404 on SQLite when both timestamps fell in one second. Skip only a choice that still holds. The other tab may have reopened replies. A zero-row write can still mean a required change failed.

* **SQLite** permits [one writer](https://www.sqlite.org/lang_transaction.html). Reserve it before reading with an update matching no rows. [Row triggers](https://www.sqlite.org/lang_createtrigger.html) stay silent. A plain read let the owner execute an update, even though the commit could block later.
* **PostgreSQL** uses [`FOR NO KEY UPDATE`](https://www.postgresql.org/docs/18/explicit-locking.html#LOCKING-ROWS). An update matching no rows could still fire a statement trigger. The locking read left the post’s `xmin` unchanged. A guest on another post could commit.

**Why serialize guests?** A maintainer working from the app chose `FOR SHARE`. It protected the setting and passed the old test. But [a lower ID can commit last](https://blog.sequinstream.com/postgres-sequences-can-commit-out-of-order/). On PostgreSQL 17, pause a reply after ID allocation with a `BEFORE INSERT` trigger. Leave foreign keys, cache revisions and mail enabled. Let a guest on another post commit ID 2, then 25 on the first post commit IDs 3 to 27. Release ID 1.

[The live page](blog/app/models/reply.go) went from revision 25 to 26 with the same 25 bodies. The last commit appeared only through `?before=3`. Pausing after insert instead blocked a second insert at the cache revision after spending an ID. [The new test](REFERENCE.md#keep-the-post-history-accurate) rejects both a plain read and `FOR SHARE`. A second guest now waits before ID allocation. This covers the blog action with the default sequence. Later traffic can still push a reply into history. Direct writes bypass the rule.

### Keep the transaction and its database together

In actions use [`ctx.Transaction`](app/transaction.go). In jobs use the supplied `*app.Tx`. Only a model needing different SQL asks `tx.IsPostgres()`. A wrong flag passed separately made PostgreSQL take the SQLite path. With `WHERE 0 = 1` the query succeeded without a lock and let a late reply through. SQLite accepts `WHERE 0` and PostgreSQL rejects it. Existing `app.NewTx` adapters still support queries and enqueues, but a raw transaction cannot identify its database. `IsPostgres` returns an error there.

Outside requests and jobs, keep one owner. The [contention test](blog/app/models/reply_settings_test.go) can now hold two transactions and release them in either order.

```go
owner, err := app.BeginTx(ctx, database, nil)
if err != nil {
    return err
}
defer owner.Rollback()
if err := post.SetRepliesClosed(owner.Tx(), true); err != nil {
    return err
}
return owner.Commit()
```

Returning a separate SQL handle let callers discard the only way to release a connection. In a callback trial cleanup was automatic. Holding two transactions required nested callbacks and [the worker](jobs/worker.go) had to track claim recovery across the callback. With one owner the caller must remember rollback. Pass only `*app.Tx` to the work. A [job that cleared that argument and panicked](jobs/worker_test.go) caused a second panic during recovery. Keep the SQL handle on the owner. Treat the argument as read-only. A driver can still be using its context after a call returns.

**Try a nested transaction.** An early version took a second connection for work passed a request or transaction context. With one connection the inner call waited for its deadline. With two, an inner commit survived outer rollback. Both failures reproduced with direct contexts and their timeout children on both databases. Extend [D54](#d54-pass-the-transaction-to-the-same-model-methods). Refuse an independent start before pool access. Carry just the refusal through request and transaction contexts, including derived timeouts. A separately captured pool and unrelated context can still escape. Run `go test -count=1 ./app -run 'TestRequestCannotEscapeTransaction|TestTransactionOwner'` on both engines.

No schema or generator change. Old writers can still trigger audits during deployment. Review earlier history separately. Follows from sections 3–6, 9 and 13.

## D134. Test the monthly export in isolation

**Extends [D123](#d123-test-a-job-while-a-page-is-broken).** A maintainer working from the app and its guide tried adding a count to the HTML printed by `blog archive 2018-01`. An unfinished bookmark model and controller kept the export tests from compiling. Moving the command alone left [the view](blog/app/views/archives/show.html) importing every model through the type of its argument.

**Check both directions.** Keep one three-field [published summary](blog/app/models/published/summary.go) with its date formatting. A local [Entries type](blog/app/views/archives/entries.go) tells the view compiler what it receives. Existing Go code can still name `models.PostSummary`. Putting the archive query with that type let the [export](blog/internal/archive/export.go) compile with broken bookmarks. But changing a return to `newestFirst(entries)` before writing that helper still broke the job, model and mailer tests.

Move the [query](blog/app/models/monthly/month.go) into a sibling package. Keep its [database test](blog/app/models/monthly/month_test.go) with it, so that the typed insert on the current schema remains covered without pulling migrations into the four old-source export tests. Move the shared [query recorder](blog/internal/testdb/read.go) once. Four other model tests changed to use it.

[Shopify’s experience](https://shopify.engineering/a-packwerk-retrospective) suggests checking which dependencies actually cross a boundary. Here Go already records them. Run `go -C blog list -deps -test ./internal/archive`. Count each app package once, including the target and excluding test binaries and external test packages. The old tests in the main package reached 22 app packages. The first split reached five and the final split six. Job, model and mailer tests each gained the shared summary, reaching seven, five and four app packages. All three still exclude web views. The [broken app exercise](internal/check/migrate.go) checks which tests still run. A test-only import of models or migrations in an export test failed that exercise. So did a job test importing the monthly query. A shared summary edit still reaches both sides. These counts describe dependencies. They do not measure speed.

**Check the assembled app.** The count trial passed the app suite on both engines but failed [the deployed comparison](internal/check/archive.go). The web page and export disagreed. A second layout took a 3,812-byte page to 7,203 bytes, still returned 200 and passed the old tests. Keep the original HTML. [Compare the bytes inside the app](blog/app/controllers/archives_test.go) as well. Changing only the export title or adding a space only on the site failed there. Keep the independent checks of heading, links, escaping and dates.

[Run the checks](REFERENCE.md#test-the-export-during-an-unrelated-edit). The reader still needs valid public data and [the same source format](#d99-read-rails-timestamps-in-the-monthly-archive). There is one binary and no new setting, generator rule or startup step. Follows from sections 1, 2, 5, 9 and 13.

## D135. Keep a saved address with one record

**Extends [D105](#d105-keep-older-links-stable-after-a-list-is-cleared).** A maintainer followed the app’s guide to scaffold announcements. After a maintenance delete the old link returned 404, then 200 for the next announcement on SQLite. The first extra knowledge needed was how to reserve the old ID. A second trial left a form open. Posting an order meant for the first customer returned 303 and delivered it to the next one.

Put the choice in the [new scaffold migration](internal/generate/seed/migration.tmpl), including nested resources. It is visible and editable before the migration runs.

```go
return m.CreateTable("articles", func(t *db.Table) {
    t.NoIDReuse()
    t.String("title").Null(false)
    t.Text("body").Null(false)
    t.Timestamps()
})
```

[Rails](https://github.com/rails/rails/blob/main/activerecord/lib/active_record/connection_adapters/sqlite3_adapter.rb#L123) also uses [SQLite’s counter](https://www.sqlite.org/autoinc.html) for its default integer key. PostgreSQL already uses an identity sequence. Keep the existing integer URLs and types. A second public identifier would require another column, lookup and route convention. A new default on `CreateTable` would change the replay of old migrations while leaving existing installations alone.

**Cost.** In a disposable SQLite 3.54.1 file with one connection and 4,096-byte pages, enable WAL, turn off automatic checkpoints, create just the scaffolded articles table with a title, then truncate the WAL with a checkpoint. Insert 128 rows with title `one` using individual statements. With one commit per row the WAL grew from 131 frames in the old design to 259 with the counter. Committing every 16 rows gave 11 and 19 frames. One transaction gave four and five. The shared `sqlite_sequence` table took one more page in this example. This measures log writes for that fixture. It says nothing about request latency.

**Upgrade.** [Test a generated shop](REFERENCE.md#keep-older-links-valid-after-deletes) on both databases. Check saved GET and POST requests, the replacement’s orders, the next nested ID and the original migration files after generation. In a separate trial a new replies table kept its own IDs but the replacement article still received a reply meant for its predecessor on SQLite. Check the parent before adding a reference. Use [a forward migration](#d121-keep-older-links-valid-on-an-existing-table) where possible. Regeneration leaves existing migrations alone. A missing new table needs `go tool tram db:migrate`, then `go tool tram generate --check` and `go tool tram test`. The column dump cannot tell which table reserves IDs. The guarantee assumes generated IDs, committed records and retained sequence state. Follows from sections 4, 5, 6 and 13.

## D136. Upgrade a parent with replies and files

**Extends [D121](#d121-keep-older-links-valid-on-an-existing-table).** [New scaffolds](#d135-keep-a-saved-address-with-one-record) leave existing tables alone. On the old blog, a guest loaded post 1 and kept the form open. After maintenance removed that story, SQLite published the next one at the same address and accepted a reply meant for the first author. PostgreSQL used a fresh ID. The first attempt to [upgrade posts](blog/db/migrate/2026121303_keep_post_ids.go) safely refused to rebuild a table with replies, bookmarks and attachments.

**Keep the children in place.** Use `m.NoIDReuse("posts")` in a new version of its own. PostgreSQL checks the existing sequence. SQLite can [act on children when dropping a table](https://www.sqlite.org/foreignkeys.html#fk_schemacommands). Keep enforcement on, refuse actions that could change those rows and check for existing violations. [Check the schema](db/id.go) before trusting SQLite’s metadata functions. A table named `pragma_table_xinfo` used to give an error about a missing function. Name the conflict.

For supported keys, [defer the checks](https://www.sqlite.org/pragma.html#pragma_defer_foreign_keys) to the end of this transaction. Let commit or rollback end deferral. Turning it off earlier can clear SQLite’s record of violations. The pinned driver also defers the attachment’s `RESTRICT` action under this pragma. [Test with a real reference](db/parent_ids_test.go) across driver upgrades.

**Copy twice.** The first trial renamed a populated copy. A foreign key check found no problem, but commit failed. Recreate the parent under its original name and insert the rows before restoring its own triggers. Even that failed at commit with error 787 on a one-row parent and one reply. SQLite could [transfer rows directly](https://github.com/sqlite/sqlite/blob/master/src/insert.c) between identical tables. Reading in primary key order forced each insert to settle outstanding references. Check counts and references again. The no-child path keeps its single copy and rename.

**Time with writers stopped.** [GitLab reports timeouts on deletes](https://docs.gitlab.com/development/database/foreign_keys/#indexes) when a referencing column lacks an index. SQLite can [scan a child table](https://www.sqlite.org/foreignkeys.html#fk_indexes) for every parent row. On a copy with 10,000 posts, 20,000 replies and 10,000 bookmarks, the reader-first indexes on bookmarks still gave an 8.32 s rebuild. Adding an index on `post_id` ahead of time gave 85 ms. Creating and removing it inside the transaction took 103 ms including the rebuild. These individual prototype trials used short stories, a title index and an insert trigger. [Repeat with just the keys](REFERENCE.md#keep-older-links-valid-after-deletes) on the current code. If no suitable leading key exists, build an index in the main database and drop it in the same transaction. Allow space for the extra table, indexes and journal. Checking all foreign keys can also read unrelated tables.

**[Rehearse the upgrade](REFERENCE.md#keep-older-links-valid-after-deletes).** In independent trials on SQLite and PostgreSQL 17 an error recording the version rolled back the change. A failure at SQLite commit also left the original schema and a usable connection. Retry and fresh installs passed. The old and new apps could read the original reply, bookmark and attachment bytes. Writers built either way advanced past a deleted ID. The old migrator still stopped at the unknown version. The [guest test](blog/app/controllers/posts_test.go) checks both requests and rejects stray replies and mail. The counter protects future generated IDs. It cannot recover a high ID already deleted before this change. Follows from sections 1, 4, 5 and 13.

## D137. Page the website and export the whole month

**Extends [D77](#d77-open-an-existing-database-for-one-read), [D99](#d99-read-rails-timestamps-in-the-monthly-archive) and [D134](#d134-test-the-monthly-export-in-isolation).** The [website](blog/app/controllers/history/archives.go) shows 20 links at a time. The [offline command](blog/internal/archive/export.go) keeps every entry. Use one view. A month of up to 20 valid posts still gives the same HTML on both paths. Rebuild the blog to change the web behavior. No new schema, reader permissions or setup.

A maintainer followed the app guide and the posts example to page the web route without changing the command. Inserting a post between clicks worked. But collecting 20 links and stopping in Go still took in all 25,000 PostgreSQL rows, about 3.58 MB in a trial with long titles. [The driver reads remaining messages on close](https://github.com/lib/pq/blob/v1.12.3/rows.go#L40).

**Decide where to stop.** Read below the last visible ID. An optional integer keeps a missing boundary distinct from zero, even when an older source has negative keys. The blog’s own detail routes still need positive IDs. Check the source’s actual link destinations before switching a route. In an independent trial with 2,000 signed IDs across 12 months, the reader visited all of them in order over 106 pages on each engine.

* On PostgreSQL [use UTC bounds](https://www.postgresql.org/docs/18/datatype-datetime.html) in the query with `LIMIT 21`. A timestamp without zone must represent UTC. Test a different session zone and the last microsecond before the next month.
* On SQLite, timestamps can have offsets and different precision. SQLite’s [date functions](https://www.sqlite.org/lang_datefunc.html) can lose submillisecond distinctions. Keep the margin and compare instants in Go. Retrying an ordered query in batches of 21 repeatedly sorted the same 25,000 March dates in a trial with a date index. One replay counted almost 30 million visits. Instead stream IDs and dates in order once and fetch only the visible titles in [the same transaction](https://www.sqlite.org/isolation.html). A writer moved a story to March between the two reads. In a WAL trial the current page kept it in February and the next visit found it in March.

**Check both pages.** [GitLab recommends inspecting the second query too](https://docs.gitlab.com/development/database/keyset_pagination/). A deliberate first-page over-read passed the original checks because the second page replaced the record of the first. [Record each query](blog/app/models/monthly/month_test.go) and check the first result before following its link. Removing the first PostgreSQL limit, fetching titles with the SQLite dates or adding a discarded query now fails. This counts `QueryContext` calls and replays their results. It cannot measure all work inside a database.

[Repeat the uneven workload](REFERENCE.md#open-a-busy-monthly-archive). With 400,046 rows, a PostgreSQL 17 run took 5,013 shared buffer hits on page one and four on page two. It returned 21 summaries each time. Replaying the two SQLite date queries returned 25,044 and 24 rows. An independent count at the driver saw just 25,021 and 22 consumed. Both pages fetched 20 titles.

**Keep the limits visible.** A date index helped sparse months in a different SQLite trial, but raised visits on page two from 41 to 25,061. Adding ID to that index increased storage without fixing the first-page PostgreSQL scan in that trial. Leave the schema alone. No scan, byte or latency guarantee. A malformed date after the web page stops can still fail a later visit or the entire export. The [command tests](blog/internal/archive/export_test.go) require zero output on that error. Follows from sections 1, 4, 5 and 13.

## D138. Index the orders belonging to one customer

**Extend [D74](#d74-find-one-authors-posts-by-account-and-position) to a [new nested scaffold](internal/generate/seed/migration.tmpl).** For `Order customer:references description:string`, end the migration with this line after creating the table.

```go
return m.AddIndex("orders", "customer_id", "id")
```

The [association](internal/generate/model.go.tmpl) knows both the parent and the order. `customer.Orders().All(ctx)` reads in ID order. `Last(ctx)` starts at the other end. Neither should need to walk other customers’ purchases. The same leading column lets the database find references before deleting a customer. [GitLab saw deletion incidents](https://docs.gitlab.com/development/database/foreign_keys/#indexes) when the database had to scan for children.

**Try one quiet customer.** A maintainer working from a generated shop added one migration. The app guide described unique indexes. Finding the ordinary index took `go doc` and judging it took a query plan. [Rails adds an index by default](https://api.rubyonrails.org/classes/ActiveRecord/ConnectionAdapters/SchemaStatements.html#method-i-add_reference). A single column helped `All`, but on PostgreSQL 17 `Last` still walked the primary key backwards past 49,999 other orders. With the pair, buffer hits for `Last` fell from 790 to three. SQLite could already use the row ID order within a customer index. Use the pair on both databases to keep one migration.

**What does it cost?** Start with a quiet customer, one with no orders and 500 others. Create 50,000 orders in one transaction. Give just the first to the quiet customer and cycle through the 500 for the others. Use `Synthetic parcel` as the description. Compare separate fresh shops without an index, with just the customer and with the pair. Measure before `ANALYZE`, then inspect the plans. On SQLite the single and paired indexes added 548 and 716 KiB to the in-memory database. On PostgreSQL 17 they added 464 and 1,952 KiB to the orders relation including indexes. Each insert must maintain the index. These observations describe this fixture. The optimizer can choose another plan. The [generated list](internal/generate/seed/controller.tmpl) still loads every order belonging to that customer.

### Try a customer with one old order

Use an empty disposable shop from [the walkthrough](REFERENCE.md#check-an-index-for-one-customer). This version of the trial uses explicit IDs to repeat the distribution. Run in a single PostgreSQL session. On SQLite omit both `OVERRIDING SYSTEM VALUE` clauses and use `EXPLAIN QUERY PLAN` in place of `EXPLAIN (ANALYZE, BUFFERS)`.

```sql
BEGIN;
WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<502)
INSERT INTO customers(id, name) OVERRIDING SYSTEM VALUE
SELECT i, 'Shop' FROM n;
WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<50000)
INSERT INTO orders(id, customer_id, description) OVERRIDING SYSTEM VALUE
SELECT i, CASE WHEN i=1 THEN 1 ELSE 3+(i-1)%500 END, 'Synthetic parcel' FROM n;
ANALYZE orders;

EXPLAIN (ANALYZE, BUFFERS) SELECT id, created_at, customer_id, description, updated_at
FROM orders WHERE customer_id=1 ORDER BY id;
EXPLAIN (ANALYZE, BUFFERS) SELECT id, created_at, customer_id, description, updated_at
FROM orders WHERE customer_id=1 ORDER BY id DESC LIMIT 1;

DROP INDEX index_orders_on_customer_id_and_id;
CREATE INDEX by_customer ON orders(customer_id);
-- Repeat both EXPLAIN statements here.
DROP INDEX by_customer;
-- Repeat both EXPLAIN statements again.
ROLLBACK;
```

On PostgreSQL 17 the standalone customer index again left `Last` discarding 49,999 rows. SQLite searched by customer with either index and scanned without one. Check the results and plans for the two queries separately. Discard the shop.

### Name the index once

Keep the familiar `index_orders_on_customer_id_and_id` where possible. Two migrations for `Order users_on_account:references` and `OrdersOnUser account:references` both wanted `index_orders_on_users_on_account_id_and_id`. Even the first key alone for a warehouse delivery confirmation and an international shipping customer exceeded 63 bytes. [Rails shortens long names with a digest](https://github.com/rails/rails/blob/main/activerecord/lib/active_record/connection_adapters/abstract/schema_statements.rb#L1701). The first draft used a digest only for a long name or a table containing `_on_`. A fresh shop with both examples passed. But an existing shop that had followed D74 already had the conventional index on `orders_on_users`. The new orders migration failed on both databases. Rollback kept the existing order and an explicit name worked on retry.

Use a short name for either side of that ambiguity. When the conventional name exceeds 63 bytes or the part after `index_` has more than one `_on_` including overlaps, [generate](internal/generate/scaffold.go) a readable table prefix and 16 hex digits from SHA-256 of the table and parent key separated by a zero byte. Write the result in `m.AddIndexAs`. A duplicate still stops the migration. The [explicit name](db/table.go) also gives an app a way to resolve a real conflict. Leave existing `AddIndex` and hand-written tables alone.

**Upgrade.** [Inspect an existing shop](REFERENCE.md#check-an-index-for-one-customer). Keep previous migrations and add a later version only if the needed index is absent. An index changes neither generated columns nor existing readers. Check the physical keys because the column dump cannot show a missing index. A failure must roll back creation and leave the version pending. [Test a scaffold](internal/project/scaffold_test.go) on each engine. [Test duplicate names and retry](db/index_test.go). Follows from sections 1, 4, 5, 6 and 13.

## D139. Measure a reply and its mail separately

**Extends [D117](#d117-keep-replies-and-ready-mail-moving) and [D132](#d132-keep-a-second-mail-worker-busy).** Keep one mail sender in the [default process](jobs/serve.go). The [burst exercise](REFERENCE.md#time-one-reply-behind-a-burst) shows why a quick redirect says little about when a notification arrives.

**Try one connection.** Use a fresh reference blog with a memory cache, two posts and one editor. The [service](blog/testdata/pressure/service_test.go) runs the actual router and worker with HTTP and SMTP on loopback. One visit reads a post, submits the reply, checks its redirect and reopens the post. Start with one Quiet visit, then 20 visits alternating Busy and Quiet at half-second intervals. Drain between phases.

Hold the first Busy message after reading its body. Add 79 more Busy visits in groups of up to four, then a Quiet visit. Require overlapping visits. Confirm all 81 messages are pending, including the first lease. Release and delay each Busy acceptance by 25 ms. Measure arrival at the end of SMTP DATA. The first message is already there. Include its acceptance delay. Measure drain through the observation of an empty queue.

**Try to meet three targets.** Allow 500 ms per guest request, 1.5 s from release to Quiet’s arrival and 6 s from release to drain. These are experimental. With a serial sender taking the 80 earlier messages first, the delays alone add up to two seconds. Both engines missed Quiet. All 306 requests met their target. Both queues drained on time.

| WSL2, Go 1.27.5 | SQLite | PostgreSQL 17 |
| --- | ---: | ---: |
| Baseline POST to DATA, s | 1.003 | 0.998 |
| Steady POST to DATA, median / p95 ms | 514 / 665 | 511 / 588 |
| Slowest guest request, ms | 24.65 | 17.19 |
| Busy pool waits before Quiet / aggregate ms | 652 / 1,016 | 712 / 955 |
| Quiet POST to redirect, ms | 4.22 | 2.18 |
| Release to 79 waiting Busy messages, median / p95 s | 1.440 / 2.775 | 1.161 / 2.204 |
| Release to Quiet / drain, s | 2.909 / 2.913 | 2.320 / 2.322 |
| Service CPU with startup and shutdown, ms | 539 | 607 |

One run per engine on a shared host. An independent run on SQLite and PostgreSQL 18 measured 2.778 and 2.323 s for Quiet. [The check](blog/testdata/pressure/burst_test.go) also reports Go heap and goroutine samples. It excludes the local receiver and database server from service CPU. No internet delivery, multi-host traffic, process crash or production capacity claim. Exercise [a crash and retry](REFERENCE.md#keep-replying-while-mail-is-stuck) separately. An interruption after acceptance can still repeat a message.

**Why keep one sender?** In separate trials start several copies of the server in one process, with separate listeners and a shared pool. Send all guest traffic to one. Hold additional SMTP greetings until release. With four workers overlapping 25 ms delays, Quiet arrived after 1.096 and 1.026 s on SQLite and PostgreSQL 17. A serial receiver gave 2.229 and 2.172 s. Even with overlap, 100 ms delays gave 2.495 and 2.357 s. These trials also changed the number of pollers and HTTP listeners. They do not establish a deployment recipe. Across 17 runs, including one unchanged repeat and two with four leases acquired before release, every Busy message reached DATA ahead of Quiet. Twelve runs missed the Quiet target.

[Both stories](blog/app/mailers/comments.go) go to the same editor. Splitting by recipient would leave the original line intact. [Queue priorities](https://github.com/rails/solid_queue#queue-order-and-priorities) require deciding which messages can wait. [Fizzy](https://github.com/basecamp/fizzy/blob/main/app/models/notification/bundle.rb) can group unread notifications over a user’s chosen period. That would change the blog’s promise to send a notification for each reply. Leave that product choice to the app.

**Catch a failure that heals on refresh.** Truncate just the first page after the Quiet submission to the new reply. The first trial saw the right body, checked the database and opened the correct final pages. It passed despite 11 missing replies on the page the guest saw. Capture both Quiet reads from that visit and compare them with the rows in order. Follow every earlier link against the committed IDs. During development, attempts to send twice or skip delivery, a wrong heading, reversed history and a skipped group each failed the check. The [driver](internal/check/pressure.go) requires the completion count and a passing top-level test. Follows from sections 1, 4, 5 and 13.

### When another sender helps

[Run the same burst](REFERENCE.md#compare-mail-senders-on-postgresql) on one shared PostgreSQL database. Count acceptance by the local relay. A fast drain can hide time waiting for idle workers to notice the queue.

One WSL2 run on Go 1.27.5 and PostgreSQL 18.7. Start each row with one visit, then 20 spaced half a second apart. Then hold one Busy message per copy while the queue fills. At release the 80 Busy messages and one Quiet message all await acceptance. Both rates end at the observed empty queue. The first starts at release. The second starts at the first Busy visit of the burst.

| Copies × Busy slots | Drain/s | With fill/s | Quiet ms | HTTP p95 ms | CPU ms | Heap KiB | Mail index scans |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 × 1 | 34.27 | 21.41 | 2361 | 12.32 | 570 | 1832 | 422 |
| 2 × 2 | 68.52 | 25.35 | 1180 | 7.27 | 604 | 3502 | 441 |
| 4 × 2 | 78.72 | 26.62 | 1003 | 6.54 | 682 | 7578 | 478 |
| 8 × 2 | 77.88 | 39.24 | 953 | 6.63 | 774 | 18415 | 533 |
| 8 × 8 | 260.81 | 60.71 | 297 | 6.29 | 771 | 16199 | 530 |

Only Quiet with one sender missed the 1.5 s target. All guest requests finished in under 17 ms. Each schema recorded 102 mail inserts, 102 updates and 102 deletes. With two Busy slots, four and eight copies occupied them for over 98% of the drain. With four copies the first Busy message reached the relay 988 ms after its POST. With eight it took only 8 ms. That accounts for most of the difference in fill times. [Idle workers](jobs/queue.go) can wait a second between checks.

Each of the 102 guest visits used a distinct reply ID. The [check](blog/testdata/pressure/copies_test.go) matches the receipt to the story and body. It compares both pages of each visit with the ordered replies that could have committed at that moment. A refresh after the burst would miss a stale redirect.

**Keep one sender per copy.** Two copies can overlap the wait for the relay. Once both Busy slots were occupied, moving from four to eight copies barely changed the drain rate. Removing that limit increased the rate again with the same eight copies. In a separate experiment two senders shared a single connection in one process. They drained 68.83 messages/s against 69.00 for two ordinary copies. Total time waiting for a database connection was 992 ms in one process and 360 ms across both copies. Guest requests took 12.37 vs 7.62 ms at p95. One run cannot tell us how much of that difference came from the workers’ polling schedule. Keep the [ordinary process](jobs/serve.go) simple.

CPU covers all blog processes from startup through shutdown. Go heap is a sample before release. Per-phase samples use the first copy. Schema counters include setup, polling, guests and verification. They show scans, rows fetched and writes. They cannot establish database CPU or disk traffic. The trial covers one finite burst on one host. Actual mailbox delivery, sustained load and a production copy count remain open. Follows from sections 1, 5 and 13.

## D140. Keep the revision that supplied the old title

**Extends [D108](#d108-keep-the-title-and-its-history-together).** When moving a write, finish outstanding work before switching. Then check what happens if one edit was still in flight. Keep one owner of the feature.

[Pause the Rails editor](internal/check/testdata/rails/editor/posts.rb) after it reads revision 9, “Ferry at dusk”. Let Go save “Ferry at dawn” at revision 10. Resume Rails with “Late return” and a submitted revision of 10. This intentionally mismatched request catches a case that two old forms cannot. The fixture used to assign the submitted version to the record. On both databases it wrote revision 11 and claimed it had changed “Ferry at dusk”. It overwrote a title it had never seen.

[Go](blog/testdata/rails_editor/main.go) could do the same on PostgreSQL. With the correct revision on SQLite in WAL mode it returned a generic error. Another connection had committed after the lookup. [SQLite](https://www.sqlite.org/isolation.html) would not let that read transaction write. Simply moving the read outside the transaction exposed the incorrect history on SQLite too.

**Check twice.** Both editors validate the title and reject a submitted revision that differs from the one loaded. Keep [Active Record’s optimistic lock](https://api.rubyonrails.org/classes/ActiveRecord/Locking/Optimistic.html). In Go, read the owner’s title and revision, then start the transaction with a conditional update matching ID, owner and revision. Zero changed rows means the edit is stale. Write history in the same transaction. This keeps the read short and avoids reserving a writer during validation. It relies on every writer advancing the revision when the title or owner changes.

[The regular Go test](blog/testdata/rails_editor/main_test.go) interrupts the first save with another on the same record. Run it with the blog tests on both engines. This catches regressions in the write and history without making the everyday test suite install Ruby or need Docker.

[Run the full comparison](REFERENCE.md#hand-one-correction-back-to-rails) when either writer changes. Pause each editor once with a matching revision and once with the next one. The other editor commits a different title. Require four stale results and compare every row after each save. The fixture uses a pipe and a Ruby fiber to choose the order. Neither editor needs a timer to decide who won.

A matching unchanged title can still report success as of the read. It writes nothing and makes no claim about what another editor saved afterwards. There is no traffic switch, retry policy or guarantee about a different app’s callbacks here. Keep this exercise out of the generated app. Follows from sections 4, 5 and 13.

## D141. Read a whole page in a controller test

**Extends [D89](#d89-check-a-returning-visitors-request) and [D137](#d137-page-the-website-and-export-the-whole-month).** On an inherited shop a maintainer changed a list from 25 orders to 15. They wanted to follow each link, place another order along the way and show that all 47 earlier orders appeared once, in order. The app’s test found the expected text and checked individual addresses. To read every row and follow the actual links they built the executable and started a server.

Try a smaller failure in [the blog](blog/app/controllers/archives_test.go). Duplicate a middle entry on page two, replacing its neighbor. Checking the two ends still passed. Checking the text alone cannot catch a swapped destination.

```go
page := reader.Get("/archive/2024/02?before=0")
body := page.Body()
```

Use [the recorded bytes](apptest/session.go) as an immutable Go string. Keep the test’s status check. An unchecked response requires 200. Use the value returned by `AssertStatus(422)` to read a rejected form. Keep assertion failures short. Pages can contain private data. Reading twice preserves the content, including null bytes and invalid UTF-8.

A second maintainer found `Body` with `go doc github.com/tramhq/tram/apptest.Response` in the same shop with its old guide. Their SQLite test used an HTML parser to follow four pages, starting from a rejected form. It caught swapped orders, a duplicate in place of another order and an extra order from a second customer. They needed no server.

Go’s `strings` package is enough to check each article against this fixture’s title and destination in order. Leave the meaning of a row and how to read it with the app. A framework list assertion would have to choose a markup convention. Giving tests the recorder would expose mutable state.

On both databases the [test](blog/app/controllers/archives_test.go) now rejects a duplicate, a swapped pair, a missing or extra article, the wrong title or link, and a `data-href` in place of the destination. Its exact markup can reject a harmless styling change and accept a link inside an inert `<template>`. Use a browser to check visibility and navigation. As in [D137](#d137-page-the-website-and-export-the-whole-month), signed IDs test page boundaries. Only positive IDs reach the blog’s detail page. Follows from sections 3, 4, 6, 7 and 13.

## D142. Keep the router when only a controller body changes

**Extends [D116](#d116-register-each-resource-in-its-own-function).** Change the heading in [the posts controller](blog/app/controllers/posts.go). A maintainer should be able to save it and keep working in the same file. In an app with 128 related resources the Go compiler spent more than 300 ms on generated registrations that hadn’t changed. [All five saves](DEV_LOOP.md#editing-related-resources) missed a second.

[Shopify’s experience isolating a Rails package](https://shopify.engineering/a-packwerk-retrospective) showed that removing a dependency can make the resulting code harder to follow. A maintainer should be able to edit an action without restating its arguments elsewhere. Keep [the concrete Go call](blog/internal/router/router_gen.go) and the type checking it provides. As it writes each call, [the generator](internal/generate/router.go) names the controller and any controller-owned form type in [one package](blog/internal/router/internal/controllers/aliases_gen.go).

```go
type CorrectionsController = appcontrollers.CorrectionsController
type CorrectionParams = appcontrollers.CorrectionParams
```

These are the actual types from [the app](blog/app/controllers/corrections.go). There’s no adapter to invoke or new list to maintain. The generated router imports the aliases. On the measured edits, Go recompiled this small package and reused the router. A method signature or other change to what Go exports can still invalidate it. Keep measuring [the whole save](DEV_LOOP.md#saving-with-controller-aliases).

**Alternatives.** Moving controllers into four Go packages gave [faster saves](DEV_LOOP.md#which-part-of-a-controller-edit-costs-a-second) but made a maintainer choose a package and broke the next scaffold. Splitting off method signatures required another contract for each action. A trailing variadic argument still worked at the original call and failed through that contract. Type aliases keep both that call and errors for missing required arguments. A compiler error may now include both full package paths.

**Ownership.** An earlier location, `internal/router/controllers`, gave a working app an import cycle. Its post controller already imported a helper there. The new `internal` directory lets Go restrict the dependency to the router subtree. [The export test](internal/generate/export_test.go) builds the older helper unchanged. [Scaffolding](internal/generate/scaffold.go) and [account setup](internal/generate/auth_test.go) check the new generated path before writing. The blog adds 21 aliases and changes one import. No table, hand-written controller or route declaration changes.

**Switching tools.** [Stop the watcher and regenerate](REFERENCE.md#upgrade-the-generated-router). The old watcher can restore its own import after you save. The earlier tool can also report a clean check with an unused alias file left behind. Retire the Pages controller and the app can build while its tests fail to compile that package. Restore the entire tracked app when switching back. Keep the generated file on LF. The first checkout test converted its line endings and failed the ownership check. The [starter attributes](internal/project/starter/.gitattributes) now cover that path.

A reader submitted distinct numbers through a nested form, changed the order of permitted fields and withdrew one of the two numbers. On both databases the remaining number stayed 314 and the withdrawn field changed from 42 to the default of zero on new records. The previous records kept both numbers through the upgrade and rollback. Follows from sections 2, 4, 6, 10 and 13 and invariants 1, 2, 3, 8 and 9.

## D143. Keep a child form with its own page

**Confirmed.** Updates [D36](#d36-compiled-html-views) and [D80](#correct-the-invoice-in-its-frame) for new scaffolds. Change “Add comment” once. Refresh the post and the comments page. Both should show the new label. A bookmark test on a different parent [compiled 129 view packages](DEV_LOOP.md#editing-related-resources) because every collection imported the same Go package for its form.

Put the [list and form](internal/generate/seed/partial.tmpl) in the child package with its [index](internal/generate/seed/nested.tmpl) and [input](internal/generate/seed/input.tmpl). The post’s [editable helper](internal/generate/seed/list_helper.tmpl) calls the list with the child’s input. The parent view still receives the actual rows. [The blog](REFERENCE.md#write-views-as-html) uses the same pattern for the discussion. The [attachment](blog/app/views/partials/attachment.html) stays shared.

```html
{{ render commentList(record, comments) }}
```

[New helpers](internal/generate/connect.go) cost one ordinary Go file per child. Changing just a child page can still rebuild its parent. Adding a template import directive would save the helper and give the compiler another naming rule. Passing rendered HTML from controllers kept the templates short but silently swapped comments and reviews when their two arguments traded places. Keeping the model types means Go catches that error. Neither the runtime nor the template language changes.

**What the next person touched.** Two maintainers added a default review rating of 5 on the post page only and a rule requiring 1 through 5 everywhere. Both worked from the app with its guide and used SQLite. Both preserved a rejected `07` for correction. In the old app this touched the shared partial and the parent view. In the new app it touched the child list and the parent’s Go helper. Each also edited the review model and its tests.

**Existing apps.** Regeneration never moves the old partials. Leave them in place, including their input types. Add the next collection with the new scaffold. [D197](#d197-add-payments-after-paging-invoices) allows a named model type in an existing child’s place. Other changes to the parent signature still stop the scaffold. Update any other callers of the expanded `Show` signature. Check custom Go names after scaffolding. [The generator](internal/generate/scaffold_paths.go) reads declarations in the two affected view packages. It does not load every imported package or type check your controllers.

A first version added a `templateList` helper for Template even though a parent view named `List` already compiled to a variable with that name. A Citation also broke a parent with a `citations()` helper when the new file imported the child package. Both apps had compiled with the previous tool. [The checks](internal/generate/scaffold_test.go) look for these collisions before the first write, even when no view has been compiled yet. Go still resolves implicit import names. A custom local variable in the parent controller can still conflict with the slice added for a collection.

The old tool could also seed a Route that hid the routes package in `show.html`. `generate --check` found no drift but compiling the post failed. The argument is now `routeItems`. Run both checks.

**Upgrade trial.** Start with three children, a custom aside on the post and an edited comment button. Regenerate, then add a Citation. The edits survived on SQLite and PostgreSQL. A rejected form kept `+007` and `-008` distinct. The previous app could add a comment and the new app read it alongside the citation. Stop the old watcher before [changing tools](REFERENCE.md#upgrade-the-generated-router), regenerate and check the app tests. To roll back, restore the earlier sources together. Leave the extra table in place.

Follows from sections 2, 4, 6 and 13 and invariants 2, 3, 8 and 9.

## D144. Slow down after a short-lived connection

**Confirmed.** [D66](#d66-keep-an-open-discussion-current) sends the current discussion when a reader connects. [Test Track](https://github.com/tramhq/test-track/blob/a0b715e08fa8d3b03ceb56ab6cb87beec906dccc52a34d18481cb8aaea5e1414/trials/quiet/observations.md#trams-own-element-reconnects-four-times-a-second) counted 37 snapshots in 20 seconds when a relay dropped each connection after 300 ms. A refused connection slowed down correctly. The first successful message reset the retry delay even if the connection failed immediately afterwards.

**What a reader should see.** Open a post immediately. Keep typing through a short outage. [Request a fresh list](app/assets/streams.js) without submitting the draft. Stop when the reader leaves. A long healthy connection may be quiet, so measure how long the socket stays open from the open event, independent of messages or time spent connecting.

[The WebSocket guidance](https://www.rfc-editor.org/rfc/rfc6455.html#section-7.2.3) recommends spacing out retries and varying the wait across clients. Choose 250–499 ms for the first retry. Double the starting wait each time and vary the delay up to just below twice that wait. Stop growing at 4,000–7,999 ms. After eight seconds continuously open, start again with the short wait. A different source or a restored page starts straight away. A connection can fail just after eight seconds. Recovery after a longer outage can take almost eight seconds even when the server is available. A browser can delay a timer further.

**Check.** Run [the live check](internal/check/live.go) on both databases. A separate tab drives the deployed element with a controlled clock and sockets. The second short connection requested another attempt after 250 ms on the old script when the chosen random sample called for 750 ms. The other tabs still depend on real requests for reconnect, late replies, draft and cursor checks.

**A real interruption.** In Chrome with the shipped module and a local server, close each connection 50 ms after the opening update. In 3.9 seconds requests fell from 13 to four. At 300 ms they fell from eight to four. Refused connections went from five to four. In the longer 50 ms trial the waits after seven failures were 424, 850, 1,150, 3,879, 5,412, 6,506 and 6,341 ms. After an idle 11 seconds connected, the next retry took 409 ms. The fresh list appeared once, a late older list did not replace it and the draft survived. No more attempts arrived in the 8.3 seconds after navigation. One run with one reader cannot establish how many the server supports.

Rebuild the app to embed the new script. Reload an open page to pick it up. An earlier binary and an older tab still use the same wire format. This changes no app file or table. Follows from sections 4, 6, 12 and 13 and invariant 9.

## D145. Start a SQLite write before the first read

**Confirmed.** Extends [D54](#d54-pass-the-transaction-to-the-same-model-methods). A request can read a row, decide and write inside `ctx.Transaction`. [Test Track](https://github.com/tramhq/test-track/blob/a0b715e08fa8d3b03ceb56ab6cb87beec906dccc52a34d18481cb8aaea5e1414/trials/quiet/observations.md#a-transaction-that-reads-first-fails-at-once) saw 155–199 immediate failures in three trials of 400 saves each. Their app used a single statement and avoided the problem. In a separate two-process trial, hold a write for 125 ms on one post and insert a reply on another. A direct insert waited and succeeded. Reading before inserting gave HTTP 500 after less than a millisecond at the insert, despite a five-second busy timeout.

[SQLite may skip the busy handler](https://www.sqlite.org/c3ref/busy_handler.html) when waiting on a lock upgrade could deadlock. [Rails 8.1](https://github.com/rails/rails/blob/v8.1.2/activerecord/lib/active_record/connection_adapters/sqlite3/database_statements.rb) starts ordinary SQLite transactions with an immediate write reservation. [Configure the Go driver](db/db.go) once per connection. With [`BEGIN IMMEDIATE`](https://www.sqlite.org/lang_transaction.html#deferred_immediate_and_exclusive_transactions), both processes committed one row in the trial. The second took about 134 ms. No callback ran twice. Repeating arbitrary app code could duplicate effects. The busy timeout can still expire.

**What became slower?** Asking for the writer on a read-only archive request turned a successful page into HTTP 500 while another process held the reservation. [Use a snapshot](REFERENCE.md#read-before-a-write). SQLite fixes its view on the first table read. PostgreSQL uses a read-only repeatable-read transaction. The [separate Go type](app/transaction.go) lets both reads use the ordinary query methods without offering the job or mail methods on `*app.Tx`. A writer waiting on the same pool can still occupy its only connection. A snapshot can also hold up a commit on SQLite.

**Why guard the read?** Passing only `sql.TxOptions{ReadOnly: true}` skipped SQLite’s reservation but still committed an insert. PostgreSQL rejected it. Pin one connection and enable [`query_only`](https://www.sqlite.org/pragma.html#pragma_query_only) for the callback. Restore its previous setting before returning the connection, including on cancellation or panic. Discard the connection if restoration fails. Losing the last connection can lose an in-memory database. This protects ordinary writes to application tables. Leave connection settings alone and keep using [a dedicated reader](REFERENCE.md#start-a-reader) for another app’s database.

```sh
go test -count=1 ./db ./app -run 'TestSQLiteReservesWriterAtBegin|TestSQLiteRequestWaitsBeforeCallback|Snapshot'
go -C blog test -count=1 ./app/controllers/history ./app/models -run 'TestArchiveReadsWhileSQLiteWriterActive|TestReplyHoldsPostUntilCommit'
```

**Keep the older guarantees.** [D133](#d133-keep-guest-replies-out-of-the-post-history) still needs the row lock on PostgreSQL. Keep its SQLite check for a misidentified pool or a caller that still starts a deferred transaction. The [clock test](jobs/cron_test.go) now observes one failed begin before running any clock. Trying the next schedule as well failed the test. An idle worker still reads without claiming the writer.

Rebuild to adopt the change. No schema, generator or journal-mode change. An old binary still risks a failed lock upgrade and can still block a new writer. Follows from sections 2, 4, 6 and 13 and invariants 5, 6 and 9.

## D146. Leave room for readers between batches

**Experiment.** A Rails application can [throttle a maintenance task](https://github.com/Shopify/maintenance_tasks/blob/main/README.md) or [adjust the pace of a batched migration](https://docs.gitlab.com/development/database/batched_background_migrations/). Ask what we need for one imported archive before adding a job system for migrations. [Run the same guests](REFERENCE.md#keep-serving-guests-during-a-backfill) with no backfill, one commit per 50 estimates and the same commits with time for others between them. Keep the regular worker running in the app process.

[The import](blog/testdata/pressure/estimates_test.go) alone treats zero as missing. The [blog](#d79-let-an-editor-supply-a-reading-time) lets authors omit a reading time. Never apply this interpretation to their posts. Read an ordered page up to a fixed final ID. Close the rows and count words in Go before taking the writer. Change only rows whose body and missing estimate still match. Start again at the lowest possible ID. A saved cursor alone could skip unfinished work, including IDs of zero or less. The test changes one later row between attempts. Concurrent edits during the run could still leave work for a later pass.

**Recovery.** After 100 committed changes an error returns immediately after a successful update in the third batch. Check the rollback, keep an editor’s new value and finish the rest. Compare every row, including the 100 posts beyond the import and all editor estimates. Running once more must commit nothing. This exercises a failed transaction and an explicit restart in one process. It does not test a host crash.

**What did we learn?** [In the trial](DEV_LOOP.md#serving-an-archive-while-estimates-change) the fastest SQLite backfill caused the worst delays. Waiting 20 ms after committing reduced the 95th percentile for overlapping reads from 1,750 ms to 5.4 ms. The same pause added nearly 12 seconds on PostgreSQL, where the unpaced run already met both trial targets. Keep the pause in this exercise. A production backfill needs a budget and measurements on its own workload. The check adds no production code or setup to an app.

**Keep the comparison honest.** A headline without the article once counted as success. Requests before interruption also counted even when no guests returned during recovery. Require each article and its heading, both kinds of traffic during the resume window, the expected commits and time spent pausing after commit. [The runner](internal/check/pressure.go) rejects a successful exit with a missing, skipped or mislabeled comparison. Follows from sections 1, 4, 9 and 13 and invariants 5 and 6.

## D147. Keep MySQL in production

See [the first generated insert](#read-a-reply-with-a-second-statement), [the repeatable trial with two writers](#d210-read-the-reply-that-this-writer-saved) and [recovery with existing data](#d225-recover-a-mysql-migration-after-a-disconnect).

**Proposed path.** A team starting a blog or moving one Rails feature should be able to stay on MySQL indefinitely. [Invariant 6](VISION.md#5-architectural-invariants) sets that destination. Today Tram supports SQLite and PostgreSQL. Keep both on every change. MySQL adds no V1 requirement. [Check which writes invalidate a reply](#d178-read-replies-after-a-commenter-leaves) before sharing a cache.

**Start with two applications.** These trials used synthetic data on MySQL 8.4.13 with InnoDB. They used a separate Go program with `CGO_ENABLED=0` and [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql/tree/v1.11.0). Tram does not yet connect to MySQL.

* [Generate a blog](REFERENCE.md#start-from-an-empty-directory). Use the same Post and Comment files, tests and deployment command. A reply must belong to a real post. Adapting [the table definition](db/table.go) for MySQL but keeping inline `REFERENCES` still let an orphan through. MySQL [ignores inline references](https://dev.mysql.com/doc/refman/8.4/en/ansi-diff-foreign-keys.html). A table constraint rejected it. [Generated inserts](internal/generate/model.go.tmpl) also assume numbered parameters and `RETURNING`. In the trial, inserting and reading back by the result’s ID inside one transaction preserved the generated ID, Unicode and microseconds. Repeat with generated code and force the read to fail. The insert must roll back.
* [Hand a correction back to Rails](internal/check/testdata/rails/README.md#give-a-title-correction-back-to-rails). Keep Rails in charge of its schema. Switch one published link to a Go reader while Rails writes, then switch back. A draft stayed hidden. On `utf8mb4_0900_ai_ci`, an Active Record lookup for `Café` found `Cafe`. Rails 8.1 nevertheless recorded `Cafe → Café → CAFÉ` as two edits. Adding `title <> ?` to the update skipped both. Keep [exact comparison and a revision check](blog/testdata/rails_editor/main.go). In a separate trial with an adapted Go editor, strict mode rejected a 256-character title. With strict mode off, the edit reported success but saved only 255 characters in **both** tables. Compare each value with the submission, interrupt one edit, resume in Rails and check the next edit too.

Start from the current checks on a clean checkout with database settings unset. Expect the failed migration to roll back, bad references to fail and the interrupted correction to preserve the winning revision. These commands exercise SQLite.

```sh
go test -count=1 ./db -run 'MigrationRollbackAndRetry|ForeignKey'
go -C blog test -count=1 ./testdata/rails_editor -run InterruptedCorrection
```

**Recover before claiming ownership.** [MySQL commits around schema changes](https://dev.mysql.com/doc/refman/8.4/en/implicit-commit.html). Exiting the client after creating a table but before recording its version left the same evidence as an unrelated table with that definition. Reversing [the order](db/migrate.go) as in [job installation](jobs/schema.go) left a committed marker even when creation failed. The marker survived rollback. Before allowing migrations, interrupt each step on a fresh database and an upgrade. Require status, CLI and deployed binary to agree. Preserve unrelated rows. Stop on ambiguous ownership. Matching columns alone cannot justify adopting or dropping a table.

**Let the exercises drive the API.** Reader URLs now use an explicit check. [Snapshots](app/transaction.go) still treat a negative PostgreSQL check as SQLite. Carry the engine choice through from connection time. Keep engine details out of ordinary app code. Prove schema dumps, isolation, competing workers, pending jobs across restarts and cache invalidation separately. Keep the SQLite start free of server setup.

**Aurora MySQL remains unverified.** On a real cluster, change the [writer](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Endpoints.Cluster.html) during a post and its queued notification. Check existing and new connections. Reconcile an unknown commit outcome before retrying. Verify one accepted post, its pending work and the reader’s view after recovery. Local MySQL cannot establish this.

### Check what survives an interrupted migration

[Run the MySQL exercise](internal/check/testdata/mysql/#interrupt-a-migration-and-save-a-reply). On MySQL 8.4.13 the wrong foreign key could reject one orphan and accept the intended reply. Both candidate parents happened to have ID 1. Put ID 2 only in the unrelated table and require a reply to post 2 to fail. Deleting post 1 with a reply must also fail. Read the migration version back exactly after rollback following an `ALTER`. A count missed a replacement. This check reproduces the engine behavior. The choice of a recovery protocol remains open.

### Compare the handoff with what the author submitted

[Run the Rails exercise](internal/check/testdata/mysql/#read-a-rails-post-during-two-corrections). A strict Rails connection still lost a space after 255 characters on a MySQL `VARCHAR(255)` column. Both applications, the edited row and the history agreed. Keep an incompatible edit on the original path until the application chooses how to handle it. Avoid silently changing column comparisons across the application. Separately verify untouched records. A draft returned 404 even after deleting its title history. Comparing every revision caught that loss.

**Where does the framework first get in the way?** The [reader starter](REFERENCE.md#start-a-reader) treated a MySQL connection string as a SQLite filename. In a trial, supplying a MySQL pool in the app and replacing `$1` with `?` in the query let a reader follow a post through withdrawal and republication. [A snapshot](app/transaction.go) then tried SQLite’s `PRAGMA query_only` and failed before the callback. With two reads around a committed edit, an explicit engine choice and a read-only repeatable-read transaction kept the original revision visible. A separate import kept the MySQL driver out of the SQLite binary. How to expose that choice without changing ordinary app code remains open. The optional exercise checks the Rails contract independently.

**How far did the same blog get?** On precreated MySQL tables, two adapted [generated models](internal/generate/model.go.tmpl) and a replacement test setup ran the scaffold’s original post and reply tests. Twenty-four writers on eight connections each got their own rows. The insert and read used the same transaction. In a caller’s transaction, ignoring a failed read and returning success committed the insert. Returning the error rolled it back. Regeneration would still undo both model edits. Preserve the controller calls and test both transaction paths before changing the generator.

**Can we just plan a migration first?** On SQLite a [migration callback](db/migrate.go) handled a failed unique index immediately. Replacing the index operation with a stub that returned success took a different Go branch. In a separate MySQL trial, copying and swapping a parent table hid an intervening write, reused a deleted ID and left replies referencing the old table. One `ALTER` adding a column and index preserved the data. Keep that narrower option open. It still leaves a separate commit for history.

### Recognize an unsupported database URL

The same Rails address led [status](db/status.go) to ask for a supported source, [the reader](db/reader.go) to ask for a filename and [migration](db/output.go) to warn about SQLite files. [Choose once by scheme](db/db.go) before inspecting any SQLite path. Recognize `mysql://` and `mysql2://` so the [diagnostic](REFERENCE.md#check-a-database-url) can name the missing support. Omit the input from that message. A single colon can be part of [a real filename](db/db_test.go). Do not guess the engine from a word like `mysql` in the name.

### Count open invoices for each account

A new maintainer used [one query](internal/check/testdata/mysql/invoices_test.go) for one account and 20. The [call count](#d149-count-sql-calls-for-the-whole-request) stayed flat. The same query could still overstate the number of open invoices. On MySQL 8.4.13 the default comparison matched `OPEN` to `open`. Switching to `utf8mb4_bin` still counted a value with a trailing space.

[Replay three comparisons](internal/check/testdata/mysql/#count-open-invoices). Consider `utf8mb4_0900_bin` for new columns where the application needs exact status values. The tested values also matched with `TEXT` in a separate trial. Before choosing defaults for other fields, test search, sort and unique keys separately. Keep the original application’s comparisons on a handoff. Changing those rules can change which row a lookup finds.

### Let an editor publish while the queue is busy

[Run two claims and two publications](internal/check/testdata/mysql/#publish-while-two-jobs-are-running). On MySQL 8.4.13, two workers that used [`SKIP LOCKED`](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking-reads.html) took different jobs. An unrelated editor still couldn’t publish. The insert needed the [gap](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking.html) before the first digest in the name index. Only the notice that sorted before it timed out. Roll back the whole publication on a queue failure. Waiting for the editor to reload cannot recover a post committed without its notice.

The [exercise](internal/check/testdata/mysql/jobs_test.go) forces one possible plan to make that failure reproducible. MySQL also chose a different index for two ready jobs. Locking known existing IDs let both inserts through. In a separate trial a lookup of a missing ID at the end of the table could block a new insert if the worker reused that transaction. Try a fresh transaction after a miss. Still test competing workers for the same candidate, an empty queue, retries and old registrations before choosing how to [claim real work](jobs/worker.go). Lowering isolation for a worker would also change the application code running in that transaction.

### Retry the same form in the other application

[Move a reply](internal/check/testdata/mysql/#retry-a-guest-reply-across-the-handoff) from Go to Active Record and back. A no-op duplicate update reported zero affected rows in Go by default. The [Rails adapter](https://github.com/rails/rails/blob/v8.1.4.1/activerecord/lib/active_record/connection_adapters/mysql2_adapter.rb#L55-L61) uses `FOUND_ROWS`. [MySQL then reports one](https://dev.mysql.com/doc/refman/8.4/en/insert-on-duplicate.html) for either a new receipt or an unchanged one. With that setting, both writers duplicated the reply if they treated one affected row as proof of an insert.

Keep the [blog’s guarantee](#d150-keep-one-guest-reply-when-the-redirect-is-lost). Use the outcome of a unique insert to decide who can write. For an existing receipt compare every saved input in application code. In a separate trial, including the submitted text in an Active Record lookup still returned `Cafe` for `cafe`. In another, a [repeatable-read snapshot](https://dev.mysql.com/doc/refman/8.4/en/innodb-transaction-isolation-levels.html) taken before a competing commit missed a receipt after a duplicate error. A locking read found it. With a separate auto-increment primary key, pausing after the duplicate error even blocked a fresh insert for another post. Test concurrent writers and recovery separately before choosing an adapter contract.

## D148. Accept a job without a recurring schedule

**Extends [D58](#d58-run-the-editors-digest-on-a-schedule), [D91](#d91-publish-the-reviewed-revision-once) and [D124](#d124-retire-a-schedule-after-the-last-accepted-run).** Publishing a reviewed draft can request an activity digest in the same transaction. The reader of [the action](blog/app/controllers/publications.go) can see where the request originates and what happens if the queue refuses. Leave the daily digest as the default. [Choose publication at startup](REFERENCE.md#queue-a-digest-when-a-draft-is-published).

[Fizzy](https://github.com/basecamp/fizzy/blob/main/config/recurring.yml) has recurring work and [explicitly enqueued jobs](https://github.com/basecamp/fizzy/blob/main/app/models/notification/bundle.rb). The [Rails guide](https://guides.rubyonrails.org/active_job_basics.html#transactional-integrity-on-jobs) explains how the location of the queue affects commits. Tram already has the job table in the application database. Calling `jobs.EditorDigest.PerformLater(tx)` can roll back with the draft change and post. A separate enqueue after commit leaves a gap if the process exits. Sending mail inside the action would hold the transaction open across the network.

**Give the worker a name and a job.** Use `jobs.OnDemand(blogjobs.EditorDigest)` in [the server](blog/main.go). A distant cron date can still fire, and a draining job rejects new work. [Use the existing registration](jobs/cron.go) with no deadline. Claim explicit runs and previously accepted work including scheduled retries. Never advance a clock for this registration. An explicit run sees current activity, including posts written since the request. This does not preserve a snapshot of the publication or promise exactly one mail delivery after a crash.

**A switch takes more than a worker restart.** On both databases a daily server published one post without a job after a second server installed the new setting. It had no reason to ask the queue. Each of the next two reviews through the new server added one post and one job. Resubmitting either returned 409. Stop old publishers as well as workers and wait for outstanding requests before changing the trigger. A worker starting with the old expression can still take the registration back. Publication in the new mode then fails and preserves the draft. Rebuild and coordinate the next restart. No migration or regenerated code is needed for the trigger itself.

[Controller tests](blog/app/controllers/publications_test.go) reject a failed enqueue and preserve the exact draft. [The browser check](internal/check/authors.go) reads the summary, registration and pending work. Receiving one message did not rule out a second one tomorrow. [Switching modes](jobs/cron_test.go) checks accepted work, a competing clock, another name, a delayed retry and drain. The [deployment check](internal/check/scheduled.go) restores the daily expression after drain and verifies the next 08:00 UTC deadline. Changing the default to 09:00 passed the earlier deployment check. Testing the hour alone let a deadline 100 days late through. Compare the date with the database clock on both sides of the restart. Follows from sections 1, 3, 4, 8 and 13 and invariants 2, 4, 5 and 6.

## D149. Count SQL calls for the whole request

**Decision.** In a controller test use [`s := apptest.NewWithSQLCounts(t)`](blog/apptest/app_gen.go), then `page := s.Get(path)` and `page.SQLCalls()`. Keep [the visible result](#d141-read-a-whole-page-in-a-controller-test) under test. A redundant lookup in [the controller](blog/app/controllers/bookmarks.go) escaped a model test. One saved post and 20 both cost two calls. A lookup for every title changed those counts to three and 22 on both databases. The first check missed the same mistake behind `?replies=open`. [Test both paths](blog/app/controllers/saves_test.go) and keep a closed story at the head of the filtered list.

**Compare small with full.** [Rails](https://api.rubyonrails.org/classes/ActiveRecord/Assertions/QueryAssertions.html) can count queries in a block. [GitLab](https://docs.gitlab.com/development/database/query_recorder/) compares requests before and after adding records. In a fresh generated app a maintainer added open invoice counts beside account names. One query handled one account, then 20, including duplicate names. An extra lookup for every account raised the counts to two and 21. The first missing detail was how to make more records without submitting every form. Pass the test session to `Create`.

**Keep this out of ordinary queries.** Wrapping a model’s executor missed other reads. Replacing the pool or transaction with another executor changed [cache behavior](#d67-share-public-replies-across-readers). Count at the [driver boundary](apptest/sql_driver.go) only on request. Keep `*sql.DB`, `*sql.Tx`, [the same database setup](apptest/database.go) and [named fixtures](internal/generate/adapter.go). Test the counter with a known read before trusting zero. Do not log SQL, values or request data.

This costs a driver wrapper in counted tests. `sql.Conn.Raw` sees a different type there. A first version broke SQLite’s connection limit lookup. Check that, PostgreSQL array conversion and COPY, cache hits, prepared statements, transaction rollback and unrelated pools [when changing drivers](apptest/sql_test.go). The [count](apptest/sql.go) includes driver attempts that fail or retry. A [fallback to a prepared statement](https://pkg.go.dev/database/sql/driver#ErrSkip) can cost two calls. Other work on the same pool can inflate it. Use browsers in turn. Count neither setup nor a separate form token request. Leave reader tests and ordinary `apptest.New(t)` unchanged.

**Third driver.** The original counter declined drivers that implement `driver.DriverContext`. [D202](#d202-keep-one-connection-configuration-per-pool) replaces that check with a configured connector. A trial forwarding MySQL’s connector counted one literal query and two attempts for a parameterized query. Dropping the first attempt would hide a failed prepare. Before [adding MySQL](#d147-keep-mysql-in-production), wrap the configured connector in counted tests and check cancellation and conversion again. Compare small and full pages with the same engine and options.

**Limits.** In a separate trial a saved list showed 20 stories and their reply counts. Moving a busy story from position 22 to 21 left the page and the two calls unchanged. The query counted replies for the extra row used to decide whether to link to another page. A SQLite probe saw 21 inputs become 100,020. PostgreSQL 18 reported 80 shared buffer hits then 1,296. A count cannot bound the rows read. [Inspect the plan](REFERENCE.md#check-the-work-behind-25-replies) too.

**Upgrade.** A stale adapter leaves `apptest.NewWithSQLCounts` undefined. Run `go tool tram generate`, review `apptest/app_gen.go` and rerun tests. Rename an app helper if its name now conflicts. The generator leaves hand-written files in place. See sections 1, 3, 4, 6, 9 and 13 and invariants 2, 3, 5, 6 and 7.

## D150. Keep one guest reply when the redirect is lost

**Extends [D53](#d53-commit-a-comment-and-its-notification-together) and [D98](#d98-close-replies-without-losing-a-draft).** One click in Chrome for Testing 159 on Linux produced two POSTs when a test server closed the connection after committing the first. Two independent trials on SQLite counted one form submission, two saved replies and two queued messages. A transaction protected each pair. It could not identify a second attempt. [HTTP describes this uncertainty](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2). The trials did not identify which layer retried or how often it happens.

**Give each rendered form its own ID.** A guest can mean to say the same thing twice. A new form and a retry must therefore look different. [Shopify’s payment work](https://shopify.engineering/building-resilient-graphql-apis-using-idempotency) also keeps the same key across attempts. Here all three writes fit in [one transaction](blog/app/controllers/comments.go). After locking the post, [reserve the ID](blog/app/models/reply_receipt.go), check for closure, save the comment and queue the notification. Refusing the comment or failing to enqueue rolls back the reservation. On reuse, compare the post number and SHA-256 of the exact submitted body. A match redirects without posting, queueing or broadcasting again. Do this before checking closure. A mismatch returns 409. A first version lost the submitted draft when the guest cleared the field while waiting. [Keep it apart from the latest edit](blog/app/views/comments/discussion.html).

**Why keep a separate receipt?** In a trial storing the ID on the comment, editing a reply turned a retry into a conflict. Deleting it let a retry restore the comment and enqueue a second notification. Instead [keep one indexed row](blog/db/migrate/2026121401_reply_receipts.go) per accepted form, even after moderation. The post number has no foreign key so the receipt cannot prevent removal of a story. This adds a write and retains the ID, post number and body hash indefinitely. An old backup or expiry can forget an accepted request. Keep that tradeoff in the blog. A reviewed [publication](#d91-publish-the-reviewed-revision-once) already has its own identity. Scaffolds need no new field, table or JavaScript.

**When the form grows.** A fresh maintainer added an optional public signature. Before the change, editing just that field on a retry returned 303 because the blog accepted only the body. Including each saved value in the comparison gave 409 and preserved the proposed signature in a SQLite controller test. The maintainer also had to update the [public query and its cache key](blog/app/models/reply.go). Check old receipts after a change like this. The signature trial did not cover edits in the browser while waiting.

[Rehearse the change](REFERENCE.md#retry-a-guest-reply). With separate processes on SQLite and PostgreSQL a second submission waited behind the first enqueue, then both returned 303. One comment and one pending message remained. When the first transaction failed after enqueue, the second succeeded. A conflicting index name rolled back the new table and version on both engines. Resolving the collision and rerunning preserved existing comments and pending mail. Mixing versions duplicated the reply in **both** orders. Route every attempt to a writer that records receipts. See sections 1, 4, 9 and 13 and invariants 2 and 6.

## D151. Count the work until a guest sees the change

**Test delivery.** A controller test saved a reply, then fetched the discussion as a guest. It passed with the broadcast removed. With eight guests waiting, counting only the request showed the same five calls on SQLite and four on PostgreSQL as a save with nobody watching. Waiting for the messages exposed 29 and 22 calls in one trial. The totals varied with cache misses.

**Keep the test in the app.** In the [blog test](blog/app/controllers/live_guest_test.go), call `next := s.OpenPublicStream(path)` and check the initial HTML. Put the save and the next read in `s.CountSQLCalls(func() { … })`. Use the [existing counter](#d149-count-sql-calls-for-the-whole-request) and check the content too. For one waiting guest on the blog’s in-memory test cache, budget four additional calls. A redundant post lookup raised that to five on both databases. A [delayed query](apptest/stream_test.go) must count as zero during the POST and one through delivery.

Calling the router directly needed imports that regular app tests cannot use. A separate module needed its own app wiring and client. Use a short-lived loopback listener on the test app with an anonymous guest. Only the harness needs a WebSocket library. Wait for the handler before test database cleanup. Application code must respect cancellation. A full page broke the library’s 32 KiB default. Give each test message five seconds and 1 MiB, with a distinct failure for the size limit. Leave browser behavior to the [browser check](internal/check/live.go).

**Upgrade.** Both methods come from the embedded session. If `NewWithSQLCounts` is missing after upgrading, [regenerate](REFERENCE.md#upgrade-an-installed-app). No app registration or production dependency changes. A fresh maintainer used both calls to check live open and closed labels, but first had to find the methods in Go documentation. Give the [app guide](blog/README.md#check-a-live-update) the first example. See sections 3, 4, 6, 9 and 13 and invariants 6, 7 and 9.

## D152. Share a public refresh on one router

**Update.** [D153](#d153-follow-the-public-reads-on-each-server) narrows the blog’s public method to `live.Context` so another server can follow the same reads. `StreamPublic` still takes `db.Context`.

**Confirmed in the blog.** [D66](#d66-keep-an-open-discussion-current) signaled each reader to load the page. With 96 guests the [first upload and next reply](blog/app/controllers/live_guest_test.go) added 192 and 240 SQL calls in one SQLite run. Sharing reduced those to two and four. Even a warm cache needed a revision check and attachment lookup for every guest. Share the read, render and immutable message when everyone can see the same thing. Keep a separate write and one pending change per reader.

**Show who can share.** The [blog](blog/app/controllers/comments.go) gives `publicDiscussion` its own integer type and a `PublicUpdates(db.Context)` method. A function closing over one request could accidentally choose a reader’s version for everyone. Group by router, topic, named type, ID and [built-in cache installation](cache/store.go). Only that cache follows the work. Keep request values out. Keep `ctx.StreamUpdates` for independent reads.

**Subscribe first.** A cache of the last message could miss an edit with no broadcast. Combining simultaneous loads alone misses readers who start refreshing after a fast render. Take a fresh sample at each opening. When a save overlaps it, require a later read. Existing readers share [one result](app/public_stream.go) and release it after delivery. A slow reader may skip intermediate updates. Avoid reversing their order.

A stalled opening once missed every change while another guest kept receiving updates. Bound each cooperative read to five seconds. The browser retries if a read times out. A second refresh can wait behind the first. [Exercise](app/public_stream_test.go) overlapping opens, abandoned reads and cancellation. New connections racing a change can need extra reads. Database caches also have their own cost. The [test budget](REFERENCE.md#count-sql-through-delivery) covers established readers with the memory cache. It says nothing about capacity across processes. See sections 1, 5, 6, 9, 12 and 13.

## D153. Follow the public reads on each server

**Confirmed in the blog.** On two copies, a fresh visit showed a saved reply while the original guest kept a working socket and missed it. Follow the [inputs to the public view](blog/app/controllers/comments.go) on the reader. Keep [local broadcasts](#d152-share-a-public-refresh-on-one-router) for prompt delivery. [Enable checks](REFERENCE.md#keep-a-discussion-current-on-two-servers) only where needed. The writer, database schema, new app and one-file deployment stay the same.

**Which change matters?** Fizzy [touches the card](https://github.com/basecamp/fizzy/blob/64df0b6fdd348923989161c127be383ab020779c/app/models/comment.rb) for a comment and [broadcasts refreshes](https://github.com/basecamp/fizzy/blob/64df0b6fdd348923989161c127be383ab020779c/app/models/card/broadcastable.rb). [Solid Cable](https://github.com/rails/solid_cable/blob/bba76c2f4377faad994338aed457c88d8588a3d0/README.md) polls a message table. Our guest needs current state. A trial cursor advancing to the highest visible ID missed a lower ID committed later on PostgreSQL and MySQL. Rendering and hashing 129 quiet discussions took over a thousand SQL calls in 3.5 seconds in another trial. Reuse the [revision](cache/watch.go) and the [first upload’s presence](storage/watch.go) instead.

**Keep the list of inputs in one place.** An explicit list missed a new field. Sampling a Boolean missed a close and reopen between checks while a guest joined. [`live.Context`](live/live.go) makes an ordinary database finder a compile error in the public method. Follow the reads it makes. The loader still gets a database handle, so its author must honor the [group boundary](REFERENCE.md#reuse-public-replies). Two reads of the same group and ID once gave a count and list from different revisions. Reject that sample even locally. Different inputs have no common transaction.

**Share the work.** [Group](app/watch.go) by the same rules as D152 and the polling installation. Combining concurrent calls alone misses a reader joining during a refresh. Only a render sets the baseline. Require another read for a conflicting opening. Keep one pending change per connection, compare the rendered bytes by digest and cancel the last poller when the last watched group leaves. Go’s ticker, contexts, channel and mutex cover the scheduling. The [batches](internal/watch/check.go) and the limits on concurrent renders bound individual work. Waiting time, total readers and the cost of more routers can grow.

**Try to miss a save.** [Keep Chrome open](internal/check/live_copies.go) through an anonymous reply, rollback and first upload. With polling disabled on the second copy it timed out on the first new reply. [Interrupt a read, race a new guest and close the last socket](app/watch_test.go). In a trial with one and then 96 established readers on one story, each quiet 2.25-second window cost four SQL calls. The next 1.25 seconds after departure cost zero. [D155](#d155-count-the-stories-on-each-reader) tries many distinct stories and a busy writer. See sections 1, 5, 6, 9, 12 and 13.

## D154. Choose what Tram must maintain

**Confirmed for the examples below.** Apply [section 6](VISION.md#6-what-we-build-vs-what-we-wrap) to the cost over the life of an app. Prefer a maintained library when it can take a problem off our hands. [Object storage](#d64-change-the-object-store-at-startup) and [schedule parsing](#d58-run-the-editors-digest-on-a-schedule) do this today. So do [directory notifications in the CLI](#d169-leave-a-large-app-open) and [evicting old entries from memory](#d177-keep-two-discussions-in-memory). Compare the same app, failure handling, test coverage, release history and security fixes, upgrade work, build and save costs, deployment and recovery. Include development tools in the review. Identify what we can delete and who would keep it working if upstream stopped.

**Which boundary?** [D36](#d36-compiled-html-views) rejected a view backend before timing it. The [blog check](internal/check/boundaries_test.go) flags even a private import in generated Go. A type alias or an exported signature can also expose a type without a direct import by its caller. Judge a replacement by what app authors have to write, learn, debug and upgrade. Allow a private generated import in a trial. Before shipping one, narrow the check to the proved case, test for leaks through public types and require a swap back with the same handwritten code. Keep the check intact for today’s outputs.

**Views.** On `6671da8`, [templ v0.3.1118](https://pkg.go.dev/github.com/a-h/templ@v0.3.1118/generator) behind [the replies partial](blog/app/views/comments/replies.html) preserved the HTML and controller sources, public Go signature and [edit budget](DEV_LOOP.md#trying-another-generator-behind-the-same-html). It added an app dependency. Changing only the framework left the pinned tool missing checksums. With matching module files and a normalized ownership comment the previous CLI could regenerate the old view. Our translator added 82 lines across dispatch, translation and error handling, retired none and silently changed [literal braces and quotes](internal/generate/views_test.go). These were our translation mistakes. [D168](#could-a-library-take-over-the-view-compiler) tries native components in six views with errors on the editable line.

**Queries.** On `3873d25`, [sqlc v1.31.1](https://github.com/sqlc-dev/sqlc/releases/tag/v1.31.1) generated three bindings from one [invoice report](internal/check/testdata/mysql/#count-open-invoices) with `sqlc.arg(status)`. It caught a misspelled selected name but emitted code for a misspelled join column. Our cast to get a typed sum silently capped an overflow on MySQL. Without the cast, SQLite stopped on integer overflow. PostgreSQL and MySQL returned the exact decimal and Go rejected the overflow. For this read, adapting the executor and rows took 53 Go lines against 32 by hand, plus SQL, schema input and configuration. [D158](#d158-count-the-work-behind-one-readers-page) tries all three lists in the blog. Test deletion of obsolete outputs too. The tool’s diff missed an extra generated file. [Try the generated models](#can-sqlc-take-over-model-queries) too.

**Migrations.** On `0de2fb5`, [Goose v3.30.2](https://github.com/pressly/goose/blob/v3.30.2/provider.go) kept [existing versions](db/history_test.go) on SQLite and PostgreSQL with a custom store mapping names to temporary ranks. Keep Tram’s reader and runner. Even delegating only transactions added 12 lines. Removing the in-transaction recheck replayed a step. For a Goose handoff try its lower-level history reader. Calling provider status on an empty writable database created a version table. [Try the session lock](#d170-stop-before-the-next-migration) separately.

**Schema.** On the same base [Atlas v1.4.0](https://github.com/ariga/atlas/blob/v1.4.0/sql/sqlite/inspect.go) matched both blog dumps and found a dropped index absent from [the dump format](db/schema.go). The two-table fixture went from one catalog call to 12 on SQLite and seven on PostgreSQL. The stripped blog grew by 4.3 MB. SQLite inspection omitted a populated `sqlitebooks` table. Keep both existing queries. On `d3002af`, a comparison with a clean replay missed an invalid PostgreSQL index on the [reply key](blog/app/models/reply_receipt.go). A rename produced a difference while retries still worked. Consider Atlas for finding unexpected changes. Verify the affected operation before relying on it.

[River](#d53-commit-a-comment-and-its-notification-together) remains a candidate as retry and recovery work grows. Repeat the [paired run](DEV_LOOP.md#choosing-the-notification-queue) against the current app before deciding. [D165](#d165-queue-work-for-one-record) tries a job for one story and the existing digest. See sections 2, 3, 5, 6, 9 and 13.

## D155. Count the stories on each reader

**Confirmed for the blog.** [Measure overlap](REFERENCE.md#count-sql-across-reading-servers) before changing how a server gets live requests. Keep the [local default](#d153-follow-the-public-reads-on-each-server) and let each reader work with any writer. Grouping guests by story could save reads. It could also concentrate the most popular discussion on one server.

**Use the same guests.** With 258 guests on 129 stories in one process, one reading router made eight idle SQL calls in 2.25 seconds. Two reading routers each watching every story made 16. Splitting the stories gave eight again. Subtracting the cost of 129 guest posts without readers, the three bursts cost 520, 1,040 and 520 extra calls on SQLite and 520, 1,040 and 522 on PostgreSQL. Sampling can catch part of a poll. A separate trial with independent pools measured 129, 258 and 129 renders on both databases.

**Try to fool the check.** Sending both guests to one router still delivered every reply. Count guests and paths at each router. Turning off sharing raised one reader’s estimate to 846 calls on SQLite while idle cost stayed at eight. One router behind two prefixes also passed both path counts but cut the estimate from 1,040 to 520. Investigate an average outside three to five extra calls per story on each router. Today a refresh takes four. A slow machine can spend more time polling. A lower count could mean a real improvement.

**Delay a reader.** Holding every connection in one reader’s pool for 2.3 seconds in the separate trial delayed story 129 to about 2.6 seconds on both databases. Its peer delivered in about 0.6 seconds. Both caught up on the existing sockets. The check reads sockets in order. Its elapsed time includes the client and depends on the timing of polls. Use these timings to investigate delays. Production capacity and a delivery deadline remain open. See sections 1, 5, 12 and 13.

## D156. Retry a form accepted before the backup

**Confirmed for the blog.** Rehearse [one real write and retry](REFERENCE.md#retry-an-accepted-reply-after-a-restore) with an earlier accepted form. Keep [migration status](#d126-use-the-checked-migration-history) about versions. A read-only inspection can help find a missing index. It cannot tell us whether the operation still works or which requests were already accepted.

**Try the alternatives.** GitLab describes [missing and invalid indexes](https://support.gitlab.com/hc/en-us/articles/30507531079964-Database-Diagnostics-Schema-health-check-reports-missing-deployments-and-events-indexes). In the [Atlas comparison](#d154-choose-what-tram-must-maintain) a renamed key looked different but worked. An invalid PostgreSQL index looked the same and failed. A separate catalog query on each engine identified 26 broken keys across both. The query also passed seven cases where saving or retrying failed, including a renamed column and a conflicting constraint. Running the form through the [existing test server](blog/testdata/pressure/service_test.go) reuses the production queue without adding a framework API, starting workers or delivering mail.

**Try a real restore.** On PostgreSQL 18.7 we took a custom-format dump of the stopped blog with one synthetic reply. We restored it into separate empty databases and used [archive lists](https://www.postgresql.org/docs/18/app-pgrestore.html) to omit just the unique index on `reply_receipts.request_key` in one and just the table’s data in another. Both partial restores reported all 13 app migrations applied. The first failed both submissions. Restoring the missing index from the archive fixed both. The second accepted a fresh form and its retry correctly, then duplicated the earlier reply and its notification. Even the sequence values had survived.

**Read what the worker can use.** In a SQLite trial a trigger stored the mail queue name as bytes. Reading it into a string in Go still gave `smtp`. The [worker](jobs/queue.go) could no longer find the message. Include its queue and due-time comparison in the check. Keep [delivery and interruption](REFERENCE.md#lose-a-sender-after-the-relay-accepts-mail) separate. See sections 4, 5, 6 and 13.

## D157. Refresh a private list in another tab

[D233](#d233-check-a-saved-search-while-typing) lets a reader check for changes while the page stays visible.

**Confirmed for open tabs in the blog.** Keep [the list](#d104-keep-a-private-reading-list) behind its [ordinary GET](blog/app/controllers/bookmarks.go). Share a hint that something changed. Each open list reads its own URL with the browser’s current login. Only the newest request can update the page. Clearing the old account also invalidates outstanding reads. Keep the search control for the same reader even when a new version changes the sign-out form.

**Which tabs?** [Test Track](https://github.com/tramhq/test-track/blob/9286c126ca2c6f8c93d1db6466ce36277f766fbcb2364d2cb125296706173177/findings/003-quiet-list.md) measured what it took for a private list to stay current on two servers. A fresh blog maintainer used the browser’s [BroadcastChannel](https://developer.mozilla.org/en-US/docs/Web/API/Broadcast_Channel_API). That works across servers for tabs sharing one browser and origin. It leaves changes from another device, a different storage partition or a background job to the next read. Keep this [example](blog/app/views/partials/saved_updates.html) in the blog. [D181](#d181-notice-a-save-from-another-device) tries two signals for a page that needs those writers. [D183](#d183-return-to-a-saved-search) refreshes on return to the tab.

**Try the library first.** Fizzy [broadcasts refreshes](https://github.com/basecamp/fizzy/blob/64df0b6fdd348923989161c127be383ab020779c/app/models/card/broadcastable.rb#L5). With [Turbo 8.0.23](app/assets/turbo.js) a [morphing refresh](https://turbo.hotwired.dev/handbook/page_refreshes) preserving the input kept an unfinished search. A second refresh during a slow visit could be lost, even on sign-out. A hook recovered that visit. A frame trial still needed five Turbo events. On HTTP 503 the blog’s frame style kept a stale result visible. Stay with a normal read and explicit replacement of the results.

**Count the reads.** Opening the list, following the open filter and submitting a search cost three GETs. Reading again on every open cost six. It eventually corrected an out-of-date initial document but still showed the old page while waiting. A stored timing hint missed a change during the writer’s redirect when we tried to avoid that extra read. Accept the [limits on delivery](REFERENCE.md#keep-a-saved-list-open) and keep one read per ordinary visit. No change to other apps, databases or the wire format of public streams.

**Install accounts without a reading list.** Keep the messages in the blog. [Compare the editable views](internal/check/consumer_auth.go) with [a fresh installation](#d62-generate-account-access-without-choosing-the-apps-policy) after adding just those hooks in memory. The two apps now compile different views. Run `go tool tram generate --check` in the installed app too.

**Delay a read.** [On two copies](internal/check/saved_tabs.go), hold a filtered page with a title saved only by the second reader. Sign out in the other tab and release that page. Removing the check for a newer request brought the old reader back briefly. Then delay the first response for the returning reader. Remove its only match before releasing it. Ignoring notices while the page was empty lost this change. Once the account form finishes, let a save or removal supersede even that first read.

**Stop after the commit.** Stopping the writer during a redirect could suppress the notice. Send an account hint on submission. In Chrome, also [listen for a navigation failure](https://developer.mozilla.org/en-US/docs/Web/API/Navigation/navigateerror_event) after a save. Neither event proves a commit. Reload when the outcome is uncertain. See sections 4, 5, 6, 9 and 13.

## D158. Count the work behind one reader’s page

**Keep both checks.** The [request](#d149-count-sql-calls-for-the-whole-request) still makes two calls. [Replay the model query](REFERENCE.md#check-a-private-list-as-other-accounts-grow) with its arguments and current statistics. As in [Mastodon](https://github.com/mastodon/mastodon/blob/85d9053b36674ebf1b4fdefa0028d5784b1845c7/app/controllers/api/v1/bookmarks_controller.rb#L17-L40), page the reader’s bookmarks and show the related stories. A story ID can skip saves. [Filter by current title and reply settings](#d112-filter-saved-posts-before-paging) before taking 20 and one extra for the link.

**Start at the account’s newest entry.** [The author index](#d74-find-one-authors-posts-by-account-and-position) helped a regular writer. On `73c2537` a writer returned after 80,000 other posts. PostgreSQL walked the primary key backwards and discarded all 80,000. With one owner fixed by equality, sorting by ID alone gives the right order. It can be expensive to find where that owner’s rows start. [Express a range of one account](blog/app/models/post_page.go) with `BETWEEN $1 AND $1` and order by account and position together.

| First page after growth | Before | After |
| --- | ---: | ---: |
| Author | 1,364 | 4 |
| Saved | 1,636 | 67 |
| Saved with both filters | 1,673 | 103 |

These are [PostgreSQL 18.7 shared block accesses](https://www.postgresql.org/docs/18/using-explain.html) including repeat hits. Count the root once. [Allow 512](blog/app/models/list_page_test.go) for an unfiltered first page in this exercise. That leaves room for different plans and caught both regressions on 17 and 18. It measures this fixture alone. A rare title still checked 12,100 posts. With just this account’s data the change added 14 hits to each rare search.

**Keep the older query.** An older link across 130,000 other saves still skipped all 130,000. A [two-column cursor](https://www.postgresql.org/docs/18/functions-comparisons.html) helped there. On a deep link into 80,000 saves, SQLite lost its direct seek. The [instruction count](https://www.sqlite.org/c3ref/c_stmtstatus_counter.html) in an instrumented driver rose from 244 to 879,854. Keeping both comparisons made PostgreSQL look up 980 posts and sort for another reader. A [covering index](https://www.postgresql.org/docs/18/indexes-index-only-scans.html) including the post ID added 23% to the ordered index in a trial and failed to help on fresh writes.

**Try the same read on MySQL.** In an InnoDB trial on 8.4.13 the first bookmark scan fell from 130,021 entries to 21. The older link still scanned 130,021. Bind the owner twice for `BETWEEN ? AND ?`. With [the default comparison](internal/check/testdata/mysql/#count-open-invoices) both predicates matched `reader` and `réader`. Searching for `"\u0301"` in `"Cafe\u0301"` missed a match. [Replacement](https://dev.mysql.com/doc/refman/8.4/en/string-functions.html#function_replace) removed the accent but the result still compared equal to the original. Testing with `utf8mb4_0900_bin` recovered both distinctions. Check the [existing app’s rules](#d147-keep-mysql-in-production) before choosing a comparison.

**Would [sqlc](#d154-choose-what-tram-must-maintain) help?** On `8e10e19` sqlc v1.31.1 handled numbered parameters and row scanning for [all three lists](blog/app/models/post_page.go). One generated package passed the same 17 tests on each engine. PostgreSQL still skipped the same 130,000 saves. An optional cursor written with `OR` in our SQL also cost SQLite its two-column seek. Its instructions would walk past 10,020 newer saves in a deep read. A separate upper bound restored the seek.

**Try the next feature.** Finding open stories with no replies took one change in the shared Go filter. The generated version needed the predicate and its argument in three places. We also owned the input schema, an adapter because sqlc expected `PrepareContext` on [the executor](db/db.go), and obsolete output detection. An invalid join survived generation and offline vet. The app tests caught it. Removing the trial restored all 171 blog files. Keep shared Go for this family. Reconsider sqlc for independent projections where it can retire more work. See sections 1, 5, 6, 9 and 13.

## D159. Wait for a saved order to appear

**Extend [inline submission](#d41-inline-means-the-page-stays-in-place) on [new nested scaffolds](#d143-keep-a-child-form-with-its-own-page).** In a generated shop on `f43e7fb`, submit an order. Let the 303 through. Send headers and a few bytes of the next page. **Add order** worked again while the rest was in transit. A second click or Enter saved the same order again. Delivering the earlier response last showed only one, with both in SQLite. A slow rejection erased corrections too. [A Rails user saw the button come back early](https://github.com/hotwired/turbo/issues/766).

**Keep [Turbo](#d43-serve-turbo-frames-from-the-binary).** In 8.0.23 the [frame starts reading](https://github.com/hotwired/turbo/blob/v8.0.23/src/core/frames/frame_controller.js#L231-L251) and the [submitter becomes available](https://github.com/hotwired/turbo/blob/v8.0.23/src/core/drive/form_submission.js#L157-L165) before rendering finishes. Styling the busy form helped only until the headers arrived. Restoring changed text at render time still let the second order through. Copying the response to detect an interruption would cost another read of a page that can already exceed a megabyte.

**Give the user a way to check.** A [small addition to the bundled module](app/assets/submit.js) uses [Turbo events](https://turbo.hotwired.dev/reference/events). Show a [status and a link](REFERENCE.md#wait-for-an-invoice-to-appear) as soon as Turbo submits. Keep text available to copy. Only the replacement supplies editable controls again. Another form on the same page still works. If confirmation fails, the link opens an ordinary GET in a separate tab. The user may have to reenter the order. Never retry a write from the script.

**Try the next change.** A maintainer given just the shop and its guide added a rush checkbox and changed the message. [The starter guide](internal/project/starter/README.md.tmpl) needed an example of showing the check again after rejection. [A read-only field](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/readonly) still let the checkbox change. Disable that control while waiting. A field named `elements` also hid `form.elements` in Chrome. Find the controls by selector. A field called `matches` still produced a Turbo prefetch error when the pointer entered the form in both versions. Both saved the submitted fields. [Exercise the second click](internal/check/pending_comment.go) on the freshly deployed comment form after the empty-directory timing. Check the submitted text, the link, a checkbox and both saved replies, including the next deliberate one.

**Correct the reply immediately.** [The first hosted benchmark](https://github.com/tramhq/tram/actions/runs/49248399553/job/151512029976) on `bcf85a9` timed out after a rejection. Locally, a click in the new field let the first few letters through before [Turbo applied autofocus on the next repaint](https://github.com/hotwired/turbo/blob/v8.0.23/src/core/frames/frame_renderer.js#L25-L34). The alert took the remaining keystrokes. SQLite held a partial reply. Move focus to the alert during replacement only if the waiting message still has focus. [Begin a correction](internal/check/browser.go) the moment the field appears. After rendering, send the keys without focusing it again.

**Keep controls inside the form.** A review moved one item number outside the frame and linked it with `form=`. Disabling every associated control left that number locked even after replacement. The next order saved the previous number. Limit the change to controls that leave with the form.

**Limits.** The previous CLI regenerated the edited view. Old assets left the paragraph hidden. Unmarked forms and native submissions keep their behavior. A missing frame or interrupted transfer leaves the link available. A complete response containing a matching but empty frame still replaces the form. A [guest reply](#d150-keep-one-guest-reply-when-the-redirect-is-lost) has its own identity and can keep an unsent edit. The generic form cannot infer whether two requests represent the same purchase. A connection failure, two tabs or another client can still create two orders. See sections 4, 6, 10 and 13.

## D160. Read one page of invoices

**Keep the query in the app.** A [Rails scaffold](https://github.com/rails/rails/blob/4f31aac3197e4f884a933561bd23d4b6b28a83dc/railties/lib/rails/generators/rails/scaffold_controller/templates/controller.rb.tt#L7) starts with all rows. A real shop might show just [completed orders by completion time](https://github.com/solidusio/solidus_starter_frontend/blob/7a5c9d7fe9c84d2fe667736314921b6d6f84fb77/templates/app/controllers/users_controller.rb#L10). Keep `All` for the whole list. Teach [one method](db/db.go) beside the model for the 20 highest invoice numbers. Use the generated account key, projection and scanner together as fields change. In a trial `SELECT *` broke when scanning the status. The [workflow test](internal/project/invoice_test.go) copies the pinned example with a broken controller and exercises it after repair. It will also catch a rename of the generated helpers.

**Where to resume?** Show drafts 22 down to 3. Invoice 1 is also a draft. Between reads, 2 becomes a draft. Remembering 1 as the start of the next page lost 2. Starting strictly below 3 returned both. Check ownership and filters on every page. An older link can survive deletion of 3. It gives a live view. A lower ID can commit later.

**Try the next filter.** A trial generated a fixed page in 32 lines. Adding status needed another 35 app lines. A private condition helper cut the app code to 11 lines but left the developer counting SQL parameters across files. Extending the handwritten page took nine more lines in one place. The [starter guide](blog/README.md#add-a-feature) now points to the method. In a fresh shop a maintainer used that path and the generated `All` to [walk 10,000 orders](REFERENCE.md#look-up-an-old-order) both ways on SQLite and PostgreSQL. Showing only orders of five units or more added four lines to the model. Most of the work was keeping the filter in the links.

**Could a library take over?** We tried a description filter and a repeated customer parameter in [a private generated file](#d154-choose-what-tram-must-maintain). The helper took 28 lines with the standard library, [goqu v9.27.1](https://pkg.go.dev/github.com/doug-martin/goqu/v9@v9.27.1) took 25 and [Squirrel v1.5.4](https://github.com/Masterminds/squirrel/tree/v1.5.4) took 21. Both builders handled optional arguments. The same Go caller worked with each one. Both builders needed a literal `$1` to reuse the first slot. A misspelled column reached the database with all three. After switching back to the standard library, the unchanged app tests passed on both engines. They added about 888 and 208 KiB respectively to the stripped Linux binary and retired no generator work. Reconsider for a family of dynamic filters or when a builder can own dialect differences too.

**Check the work.** [Compare the first page and a later link](https://docs.gitlab.com/development/database/keyset_pagination/). Returning 21 orders can still involve a walk past 100,000 others. See sections 1, 5, 6 and 13.

### Try a returning customer

Use the same empty [shop](REFERENCE.md#check-an-index-for-one-customer) and [transaction](#try-a-customer-with-one-old-order) as D138. Keep the index on customer and order. Create two customers instead of 502. In the second insert, raise the limit to 180000. Replace the line starting with `SELECT i, CASE` with

```sql
SELECT i, CASE WHEN i BETWEEN 79981 AND 179980 THEN 2 ELSE 1 END, 'Synthetic parcel' FROM n;
```

After `ANALYZE orders`, run these queries. On SQLite use `EXPLAIN QUERY PLAN`. Repeat without `EXPLAIN` to see 79980 down to 79961, with 79960 in reserve for the link.

```sql
EXPLAIN (ANALYZE, BUFFERS) SELECT id, created_at, customer_id, description, updated_at
FROM orders WHERE customer_id=1 AND id<179981 ORDER BY id DESC LIMIT 21;
EXPLAIN (ANALYZE, BUFFERS) SELECT id, created_at, customer_id, description, updated_at
FROM orders WHERE customer_id IN (1,1) AND id<179981
ORDER BY customer_id DESC, id DESC LIMIT 21;
```

For the return trip use `id>79980` and change every `DESC` to `ASC`. Expect just 179981 through 180000. Then try a deep link with `id<401` in descending order. Finish with `ROLLBACK`.

On PostgreSQL 18.7 both queries for `id<179981` examined 21 rows. Returning to the newest purchases, equality rejected 100,000 rows. Using the same customer twice in `IN` and ordering by both keys cut shared block accesses at the root from 1,308 to four. On the deep link this also caused a sort of 400 rows instead of reading 21. Another `ANALYZE` removed the sort. With 600 characters per description even the first older link rejected 100,000 rows with equality. SQLite 3.54.1 used the row ID for that link and the paired index for the other five plans. Measure on your own data before adopting a rewrite.

## D161. Keep the original invoice number

**Can a Rails customer follow an old link after moving the read?** [Replay the links](internal/check/testdata/mysql/#follow-a-rails-invoice-link-across-the-signed-limit) with a standard Rails table and one that [explicitly uses unsigned IDs](https://github.com/rails/rails/blob/v8.1.4.1/activerecord/lib/active_record/connection_adapters/mysql/schema_definitions.rb#L79-L92). A signed Go key worked until the first large value. Starting the list at the [largest signed integer](https://dev.mysql.com/doc/refman/8.4/en/integer-types.html) silently hid 21 of 62 invoices. Keep the scaffold’s positive `int64` IDs. For an inherited unsigned key, use its full width in the reader or leave the route with Rails. [Check the number and amount](internal/check/testdata/mysql/invoice_links_test.go) even on a successful response.

**Look before switching.** Run `SELECT id FROM invoices LIMIT 0` and check [the column type](https://pkg.go.dev/database/sql#ColumnType.DatabaseTypeName). With [this driver](https://github.com/go-sql-driver/mysql/blob/v1.11.0/fields.go#L53-L59) a bare column revealed the difference while the same 41 values still fit a signed integer. A cast masked it. The column type alone also passed on a composite key with repeated IDs. Verify the key, ownership rules and actual links on a copy. Repeat after schema changes. This covers a read. [Inserted IDs](https://pkg.go.dev/database/sql#Result) have their own signed interface.

**Keep the parameter type steady.** [Parse the decimal address](https://pkg.go.dev/strconv#ParseUint) in Go and keep the ID exact. In another trial a reused [prepared statement](https://dev.mysql.com/doc/refman/8.4/en/prepare.html) found all six invoices as `uint64` or decimal strings. After a single `float64` lookup of the maximum, the same statement missed five of the six with either earlier type. A fresh statement found all six. This was one connection on MySQL 8.4.13.

**Try a generated reader.** On `b2bd115` the [reader startup](db/reader.go) refused both MySQL URLs as expected. In a separate experiment we supplied the test pool directly to the generated router. The [usual Show route](app/http.go) returned 404 for 22 of 64 invoices across two accounts before reaching the controller. Adding `Path: "/invoices/{id}"` to the route passed a string. Parsing it as `uint64` and binding it directly found all 64. Every request as the other account got 404.

[SQLite tests](apptest/reader.go) rejected high unsigned arguments. Binding a checked decimal string to `id=?` worked for individual reads on the original MySQL column and on a SQLite `TEXT` test column. Ordering those strings puts 10 before 2 in ascending order. Test the list on its actual engine.

**Read one version of the invoice.** Between reading the amount and the status, let Rails change 1,042 cents paid to 6,100 cents open. Two independent reads showed 1,042 cents open. [Snapshot](app/transaction.go) sent SQLite’s `PRAGMA query_only` to MySQL and got a syntax error. The driver already handled a read-only repeatable read with `BeginTx`. That returned the original pair and the next request saw the new pair. For a third engine, choose SQLite setup explicitly when opening the database. A negative PostgreSQL check cannot make that choice.

**What could a library own?** In a [further sqlc trial](#d154-choose-what-tram-must-maintain), v1.31.1 took the two `SHOW CREATE TABLE` results unchanged and got `uint64` rows and parameters right. It handled binding, scanning and closing the rows. Adapting the three reads for the app took 31 lines of Go versus 38 by hand, plus 11 lines of SQL, the schema snapshot and generation. The same callers and the buyer’s 62 links worked after switching back. The old signed output still read the same first 21 rows after the type changed. Regenerate from fresh inputs before trusting it.

[Atlas v1.4.0](https://github.com/ariga/atlas/tree/v1.4.0/sql/mysql) found the key, signedness, automatic numbering, owner index and foreign key in seven calls including opening the driver. Prefer it for a trial that needs a broader inventory. For this one type, use the Go driver and check the key separately. Keep both out of a new app. See sections 5, 6, 9 and 13.

### Have MySQL number the next invoice

**Keep creation and confirmation together.** [Two buyers place orders](internal/check/testdata/mysql/#save-a-rails-invoice-and-hand-the-next-back) on a Rails table with an explicitly unsigned key. After a plain insert for one new invoice, read its ID, account, cents and status with `WHERE id=LAST_INSERT_ID() AND account_id=?` on the **same Go transaction**. Queue the exact ID in that transaction. Return the link only after commit. Keep the unsigned value exact in the link and pending table. This also fits [Tram’s job ID format](jobs/id.go). The [Go driver](https://github.com/go-sql-driver/mysql/blob/v1.11.0/packets.go#L713) returned `-9223372036854775808` with no error for `9223372036854775808`. Converting back to `uint64` recovered this ID with v1.11.0. That depends on how this driver stores the result.

**Why read it again?** MySQL [remembers an ID per connection](https://dev.mysql.com/doc/refman/8.4/en/information-functions.html#function_last-insert-id). The pool returned the other buyer’s number. Looking up the newest invoice for one buyer also passed the first test. Overlap two purchases for that same buyer and it returns the 57-cent invoice for a 9,700-cent purchase. A separate trial committed a notice pointing at the wrong invoice even though its link returned HTTP 200. A rollback left a missing invoice’s ID on the session. An ignored duplicate left the previous ID there. This recipe requires a successful single-row insert that allocates an ID and no intervening insert on that connection. It cannot resolve a lost commit response.

**What did [sqlc](#d154-choose-what-tram-must-maintain) take over?** In a separate trial v1.31.1 generated exact unsigned fields and bindings. [`:execlastid`](https://github.com/sqlc-dev/sqlc/blob/v1.31.1/internal/codegen/golang/templates/stdlib/queryCode.tmpl) returned the same negative number. With [transaction-bound queries](https://github.com/sqlc-dev/sqlc/blob/v1.31.1/docs/howto/transactions.md), an insert, read and notification passed through overlapping writes, rollback and retry. We removed the generated package and passed the same checks by hand. Both took three statements. The shortest adapter took 11 Go lines against 15 including SQL by hand. It added six lines of SQL, 11 of configuration, 14 of schema input and 112 generated Go lines. Regenerating from the signed schema caught the type mismatch at compile time. Keep this one example in Go. Revisit with more queries sharing the same verified schema. See sections 5, 6, 9 and 13.

## D162. Save a second story after a restore

**Confirmed for the blog.** Run the [guest retry](#d156-retry-a-form-accepted-before-the-backup) and [the second save](REFERENCE.md#save-a-second-story-after-a-restore) in the ordinary test run. Keep the expected result in the app. A database can accept the write and lose an earlier one.

**Try to fool the check.** An extra unique index on `bookmarks(reader_id)` allowed the first save for each reader. All 13 app migrations and the expected keys were present. The second save failed. In another trial we added a trigger that kept only the last story. Both submissions redirected and the guest check passed. [Read both lists back](blog/testdata/pressure/restore_account_test.go) after each save, including the original bookmark numbers. Give the two authors drafts at the same revision. An update matching on revision alone changed both drafts in a trial.

**Which problems can a library find?** [GitLab checks for specific differences before an upgrade](https://docs.gitlab.com/administration/raketasks/maintenance/#validate-the-database-schema). We compared a fresh install with a populated upgrade on each engine using [Atlas v1.4.0](#d154-choose-what-tram-must-maintain) in a separate Go program. Across the trials it identified the extra key and a change to `ON DELETE CASCADE` that erased a bookmark when we deleted a story. An index check missed the latter. Atlas also reported a harmless extra index. It missed the trigger on both engines. Comparing native definitions found the trigger but also flagged differences in spelling.

**Keep inspection separate.** Two inspections of the same SQLite table, `CREATE TABLE x(a,b,UNIQUE(a,b))`, gave Atlas an index to drop and another to add. Our workaround for [name normalization](https://github.com/ariga/atlas/blob/v1.4.0/sql/sqlite/diff.go#L129-L139) in memory needs a check at each upgrade. The trial took 222 lines of Go with Atlas versus 166 for a narrower comparison of native definitions. Revisit Atlas when we need to explain more changes across engines. Neither program can decide which differences to repair.

**Check the cost separately.** Adding `WHERE reader_id='departed'` to the [list index](blog/db/setup/index_test.go) kept its name and columns. We still got the right 20 stories. With 3,000 saves and 12,000 unrelated readers, one PostgreSQL plan joined 3,000 rows instead of 21. SQLite needed a temporary sort. [Measure the actual read](REFERENCE.md#check-a-private-list-as-other-accounts-grow) before trusting a busy list.

## D163. Run app commands from the module root

**Confirmed for the CLI.** In a new journal try `go tool tram db:migrate` from `app/controllers`. Go finds [the module’s tool](https://go.dev/ref/mod#go-mod-file-tool) there. Tram used to suggest restoring `cmd/migrate` even though it was present at the root. [Copy the package to `app/controllers/cmd/migrate` and create `app/controllers/db`](cmd/tram/migration_test.go). Go can build the program using the enclosing module. In two trials the old command created a second SQLite database and schema before reporting the missing `go.mod`. The original app still needed its migration.

**Let the caller choose the directory.** [Rails searches for the app’s executable](https://github.com/rails/rails/blob/main/railties/lib/rails/app_loader.rb). Changing directories automatically in Tram could point a relative SQLite path at a different database. Check for the local module file before running the app command. Point back to the [app’s pinned tool](REFERENCE.md#run-a-command-from-a-subdirectory). Leave tool selection to Go. A second lookup [cost time even at the correct root](#start-without-a-checkout). In a workspace, the framework and app built together also gave the tool the same development version label as a standalone local build.

**Keep recovery possible.** Help, app creation and a listing from an intact route file work without a local module when the executable is available. At a real root, keep the existing [reader guidance](#d101-start-a-reader-without-a-migration-program). A controller can be broken and the migration program can use a different filename. A link to the whole app works. A `go.mod` link outside the app let a migration run even though generation could never read that file through [os.Root](https://pkg.go.dev/os#Root). Check that case before migrating. Status can still inspect the app.

Upgrade the tool to get the diagnostic. A separate module in a subdirectory can have a real `go.mod` of its own. This check cannot choose the intended app, verify database ownership or undo an earlier write.

## D164. Distinguish a canceled request from a controller failure

**Confirmed for the router.** [Test Track’s U10](https://github.com/tramhq/test-track/blob/8a0a05781511975609dac4ace3bdd1a67a8d39967b094666bbe7b02009a47d12/trials/quiet/reviews/pr3/u10_test.go) showed an abandoned read and a broken query producing the same HTTP 500 log. We reproduced it on both databases. Let the controller return its error. [Log the observed cancellation](REFERENCE.md#read-a-cancellation-in-the-server-log) without changing the response or exposing inputs, reasons or errors. Rebuild to get the new lines. Review any alert that matches the old text.

**Why return an error at all?** A [request context](https://go.dev/src/net/http/request.go#L354) can end while a client can still read. In trials both a client closing only its sending side and one connected through canceling middleware received the 500. Returning success instead left the latter with an empty 200. After a write, keep the original status and bytes. No cancellation line establishes whether the write committed.

**Require both signals.** During a wait for the only database connection, disconnecting gave us `context.Canceled` on both engines. Check the original request too. An action can cancel a child while the request stays healthy. [Follow single wrappers](https://pkg.go.dev/errors#Unwrap). A joined error could include a failed query. On an executing PostgreSQL read both a disconnect and a deadline gave us [57014](https://www.postgresql.org/docs/current/errcodes-appendix.html), with neither Go sentinel. Keep the controller error in ambiguous cases.

**An open stream has its own lifetime.** [Rails Live](https://github.com/rails/rails/blob/main/actionpack/lib/action_controller/metal/live.rb) distinguishes a disconnected consumer. In Tram, cleanup cancels the action context even after a healthy connection encounters a broken query. Check for closure during a [per-reader snapshot](app/stream.go) before teardown. [A shared refresh](#d152-share-a-public-refresh-on-one-router) can fail for everyone. In our first version two readers logged the same failure differently when one request ended just before returning. [Keep the failure visible](app/stream_test.go) to both.

## D165. Queue work for one record

**Confirmed on SQLite and PostgreSQL.** A [Fizzy job](https://github.com/basecamp/fizzy/blob/b48257ff4c19dd80aaabcb7fc7921fe263fad0ba/app/jobs/card/reindex_comments_job.rb) reindexes comments for one card. What would a new maintainer do in Tram? To refresh a discussion after a reply, one built a second queue with a table, sweep, savepoint and retry clock. Given the same task and a prototype, another found [`DefineWithID`](jobs/id.go) through `go doc` and wrote `RefreshDiscussion.PerformLater(tx, post.ID)`. A failed refresh rolled back. The next story finished. After restart the first got its edited title.

**Keep one input.** The [blog example](blog/app/jobs/discussion_digest_test.go) sends an editor a summary of one discussion. Save only its ID. The handler decides what to read and what a deletion means. Go checks the type, including named types based on `int64` or [`uint64`](#d161-keep-the-original-invoice-number). Keep the typed function in the definition. With a common untyped representation Go allowed an explicit conversion between signed and unsigned jobs. One ID cannot describe every task. No argument lists, job snapshots or new schedule per record.

**Restart the old worker.** [GitLab stages changes to job arguments across releases](https://docs.gitlab.com/development/sidekiq/compatibility_across_updates/#changing-the-arguments-for-a-worker). A test added an ID column and changed the schedule expression. Restarting a real worker from `76d83ab` overwrote the expression, ran the old handler and acknowledged work for 9007199254740993 without passing it the number.

[Use different durable names](jobs/id_test.go) for plain, signed and unsigned jobs. An old worker cannot register the `:i64` and `:u64` endings. Its old runs still work. Require a new name for a new meaning. Keep the number in a nullable text column to preserve the whole range on both engines. Accept only the decimal spelling produced by Go. A missing ID, `01` and `+1` all fail before calling the handler.

**Ordering still belongs to the app.** On PostgreSQL one handler read a title and a count of one, then paused. A second run saved the edited title and a count of two. The first overwrote both and left the queue empty. A committed job tells us its own work succeeded. It says nothing about the order of two writes. [Locking the post](blog/app/models/reply_settings.go) before counting replies in a separate query kept the new values. The title edit and normal guest reply each waited behind the refresh. A direct insert could still commit. Each change requested a new refresh.

**Can [River](#d154-choose-what-tram-must-maintain) take over?** On `f09ba72` both [prototypes](DEV_LOOP.md#refreshing-one-discussion-in-a-worker) kept the same app call. River v0.51.2 could own claims and retries. [`JobCompleteTx`](https://github.com/riverqueue/river/blob/v0.51.2/job_complete_tx.go) rolled back the summary when a database trigger refused completion. One River client also handled the existing digest. Its [periodic schedule](https://riverqueue.com/docs/periodic-jobs) missed a deadline during downtime. With `RunOnStart`, two boots queued two emails before the same 08:00 deadline. The two-job adapter took 123 lines before restoring the durable clock, schedule changes and drain. We identified at most 158 lines of claim and retry code it could replace immediately. Existing pending work still needs the old queue or a migration.

**Stop one copy.** Stall a handler after its write, start another prepared worker and kill the first process after five seconds. Check committed inserts as well as the final values. Both prototypes committed one summary per story on both databases. Both let the other story through on PostgreSQL and missed the five-second target for it on SQLite. Tram recovered the interrupted work in 18 ms on PostgreSQL and 43 ms on SQLite. With a 30-second timeout and a [31-second rescue threshold](https://github.com/riverqueue/river/blob/v0.51.2/client.go#L349-L367), River took 52 and 43 seconds respectively. The first SQLite attempt failed at startup with a busy database. The unchanged repeat recovered. The default River run was still waiting after ten seconds. These were individual trials. Neither worker prevents repeat attempts or duplicate external delivery.

Keep [the claim, handler and acknowledgement](jobs/worker.go) in one transaction for short database work. Revisit River for workloads that need a claim to outlive that transaction. See [D53](#d53-commit-a-comment-and-its-notification-together), [D148](#d148-accept-a-job-without-a-recurring-schedule), sections 6 and 13 and invariants 4, 6 and 7.

## D166. Start another copy during a job

**Confirmed for matching registrations.** A replacement blog opened its socket promptly but two guest requests timed out before the response headers. A digest on the old process held a title change and its queued mail for seven seconds. On `51b2e6a` the new SQLite worker stopped after five seconds with a busy database. PostgreSQL started serving only after the digest committed. The same router without schedules served each page in under four milliseconds on both engines.

**Skip an unnecessary write.** [PostgreSQL can lock a row even when the update condition is false](https://www.postgresql.org/docs/current/sql-insert.html). [SQLite reserves its writer](#d145-start-a-sqlite-write-before-the-first-read) at the start of our transaction. Read the queue's matching names and expressions together with the clock. Keep the existing registration if all match. At 1, 2 and 128 jobs [installation](jobs/cron.go) previously made 2, 3 and 129 query or execution calls plus a transaction. We measured two calls and no explicit transaction for all three unchanged restarts on both engines. New or changed registrations still take the original sorted transaction. [Claims](jobs/worker.go), clock advances and enqueues must still check for later changes.

**A count alone accepted a broken restore.** Check [the actual insert](jobs/install_test.go) with `EXPLAIN` without executing it or interpreting the plan. Both databases rejected a missing unique key. PostgreSQL planned the insert with a [deferrable key](https://www.postgresql.org/docs/current/sql-insert.html) and then rejected it at execution. If a [unique index defers enforcement](https://www.postgresql.org/docs/current/catalog-pg-index.html), use the original transaction. In an early trial, a connection opened by [`OpenReader`](db/reader.go) could even appear ready on SQLite while work failed repeatedly. Check the connection’s read-only setting too. This cannot verify all constraints, grants or storage.

**A ready worker can still leave a guest waiting.** In a separate trial we used two processes, one post, memory cache, no mail sender and the same daily schedule. Request the article twice about 200 ms apart on fresh HTTP connections. Require the old heading, body and reply form within two seconds each. Submit a reply while the first process holds the write and repeat the reads. After release, require the new heading, a single revision, the receipt, reply and mail, including after resubmission.

PostgreSQL returned all four pages in under four milliseconds each. On a local SQLite file in the default journal mode, a worker trying to claim the same job held the only connection. Both pairs missed. [Solid Queue budgets connections for worker threads and polling](https://github.com/rails/solid_queue/blob/b9c646a8486ef3e76f70919568cac070276da0e1/README.md#L253-L254). [Fizzy's SQLite configuration](https://github.com/basecamp/fizzy/blob/b48257ff4c19dd80aaabcb7fc7921fe263fad0ba/config/database.sqlite.yml) puts production jobs in a separate file. Keep the post and job in one transaction. [Five connections to the same file](REFERENCE.md#start-another-copy-during-a-job) passed with one waiting reply but missed with four. A separate one-connection pool for workers freed the first two reads in another trial. A single waiting reply then occupied the web pool.

**Keep the limit local to the app.** [Go already has this control](https://go.dev/doc/database/manage-connections). Raising a shared limit cannot reserve capacity for readers. Rebuild for the registration change. No migration. Keep [drain](#d124-retire-a-schedule-after-the-last-accepted-run) coordinated. See sections 4, 6 and 13 and invariants 4, 5 and 6.

## D167. Keep two pages readable while replies wait

**Confirmed for the blog.** The [replacement worker](#d166-start-another-copy-during-a-job) can start without writing. Its next job and four pending replies can still take every connection. [Reproduce the overlap](REFERENCE.md#read-a-story-while-replies-wait) on SQLite and PostgreSQL. The [check](blog/testdata/pressure/queued_test.go) observes the queue before and after the reads. It failed on one shared connection at the first article request. It now runs with `go run ./internal/check test`.

**Who should wait?** [PocketBase separates concurrent reads from a single writer](https://github.com/pocketbase/pocketbase/blob/adf4eb822fbdd33e059fccaaceb35513e9cd8987/core/base.go). In a private trial, letting just one writable [SQLite transaction](https://www.sqlite.org/lang_transaction.html) start at a time kept both guests reading with three connections. A separate bookmark write bypassed that limit. Serializing submissions in the controller missed a session write on a GET. Moving the limit to HTTP required listing those routes and could make every writer wait for a request body.

**Give the two reads their own pool.** Put only the story and index on [a read-only connection](db/reader.go). Use the generated patterns and a [Go mux](blog/testdata/pressure/service_test.go). All other traffic stays on the original router. The second router and its own memory cache cost space. A cold database cache blocked both article requests in the HTTP trial. On the reader the pages loaded but the cache fill failed. Recheck the route list as the app grows.

In a separate two-process trial a digest held a title change and mail for seven seconds. Submit four replies with about four seconds left. On a local SQLite file the replacement used just two connections. From a cold memory cache the articles took 2.27 and 1.20 ms and the list 1.93 ms. Sign-in waited 4.18 seconds. Canceling a fifth reply left no receipt, comment or mail for it. All accepted forms kept their original rows on retry. A subsequent live reply reached the open discussion.

A separate review included signed-in readers and HEAD requests. PostgreSQL with its ordinary pool also served the pages without the split. With a one-connection cap on a shared pool, both missed two seconds. Live comments on that router could still wait over four seconds. One PostgreSQL socket failed before the first update. The cause is unresolved. In a separate test on each database a local proxy cut the first connection before its first message. Chrome reconnected, showed all four replies without reloading and kept the unsent draft. The heading kept its old title until a fresh GET.

This reserves a connection for two routes. Database locks can still delay them. No SMTP, sustained load or production latency claim. Keep the default one-connection SQLite app. Opt in at boot with an explicit file. Rebuild to switch back. See sections 4, 5, 6 and 13.

## D168. Show the size of a list

A fresh author working from a generated Diary wanted the comment count in a partial on two pages. A Rails developer reading [Fizzy’s card preview](https://github.com/basecamp/fizzy/blob/b48257ff4c19dd80aaabcb7fc7921fe263fad0ba/app/views/cards/display/preview/_comments.html.erb) sees `comments.count`. In Go the comments were already a slice. The first maintainer found [the view package](view/view.go) through the app README, checked its type restriction and wrote `{{ int64(len(items)) }}`. The Go length was already the right number.

**Accept an exact `int`.** Keep [D79](#d79-let-an-editor-supply-a-reading-time)’s `int64` and strings. Format an `int` in base ten with [strconv](https://pkg.go.dev/strconv#Itoa) and apply the existing contextual escaping. This also accepts a bare integer like `{{ 7 }}` because [Go infers `int`](https://go.dev/ref/spec#Constants). Keep explicit conversions for distinct defined types. [Compile the actual HTML](internal/generate/views_test.go) and check the errors against the source lines.

**[Try the count](REFERENCE.md#show-how-many-comments-are-on-this-page).** A fresh maintainer followed the generated README to `go doc github.com/tramhq/tram/view`. One save to `app/views/comments/list.html` changed the post and its comments page. The empty message, “1 comment” and “2 comments” appeared on both. A rejected reply returned 422 with the count intact. A misspelling pointed to line 12 of the HTML. Both pages stayed available and recovered on save. This trial used HTTP and SQLite.

The [reference blog](blog/app/views/comments/replies.html) labels the latest 25 comments only on the first page when older replies exist. The [request tests](blog/app/controllers/discussion_pages_test.go) check the change from 25 to 26 comments. The [live check](internal/check/live_rollover.go) follows two open pages through 25, 26 and 27. No extra database query is needed to count the comments on the page.

**Changing versions.** [Upgrade the tool and runtime together](REFERENCE.md#upgrade-an-installed-app). The generated call to `view.Text` stays the same. In a downgrade the old drift check passed, but the old runtime still rejected `int` on the original HTML line. Regeneration alone could not fix it. Before going back, restore `{{ int64(len(items)) }}`, regenerate and test. Conditions already accepted `len`. In a trial we left the old server up through the failed build. It accepted a second reply on its last good page. After the upgrade and downgrade all four distinct submissions had their original IDs in SQLite.

### Could a library take over the view compiler?

**Yes for this small app.** [Translating existing HTML](#d154-choose-what-tram-must-maintain) added work. This time we used [native components](https://templ.guide/core-concepts/components/) in all six views of a Post and Comment app. The [templ generator](https://pkg.go.dev/github.com/a-h/templ@v0.3.1118/generator) took over parsing expressions, loops and conditions and emitting HTML. Its private imports stayed in generated code. Controllers, routes and Go helpers stayed byte for byte the same. The layout changed from receiving a finished body to receiving children at render time. We kept the wrapper, error reporting, source ownership and the old runtime for other uses.

The trial cut the 344-line compiler to 217 lines, added 33 runtime lines and one net line to watch the new inputs. That saves 93 lines **before** porting scaffolds, upgrade checks, guides and the blog. The six editable files grew from 108 to 150 lines. Their generated Go grew from 8,529 to 33,082 bytes. The executable shrank. [All 40 saves](DEV_LOOP.md#editing-a-shared-form-in-two-apps) were under a second.

**What did an inheritor have to learn?** A second maintainer changed one native component. A separate check used `{ len(items) }` [directly](https://github.com/a-h/templ/blob/v0.3.1118/runtime.go#L601-L621) with no extra imports. Both versions showed zero, one and two comments on both pages. In the first handoff, saving the native file alone left the running server stale until a Go edit. Our watcher missed the new extension. After the fix a template-only save updated both pages, a typo pointed to the editable line and a second save repaired both. Four different errors in a separate view also pointed to the right lines. Our first attempt to preserve locations had inserted a Go line directive into a multiline string. Literal braces around a name became an expression, and three welcome commands ran together until we supplied line breaks.

**Keep the HTML files.** Restoring the previous tool needed all six old handwritten views and both module files. A later view edit would have to be ported back. A private dependency can still change the language an app owns. [Upstream publishes fixes](https://github.com/a-h/templ/releases) and [editor tools](https://templ.guide/developer-tools/ide-support/). We would own upgrades across the [pre-v1](https://go.dev/doc/modules/version-numbers) parser, source maps and runtime. Recheck escaping and diagnostics together on every update. Revisit if a harder view feature warrants changing the source language or if we can retire the compiler behind the existing files. Keep the [boundary trial](#d154-choose-what-tram-must-maintain) open to private generated imports. See sections 1, 3, 5, 6 and 13.

## D169. Leave a large app open

**What does it cost to keep `go tool tram dev` running?** [Discourse](https://github.com/discourse/discourse/blob/f6daea608207440aa23b9d230be5623b73ffeda0/config/environments/development.rb#L10) uses [Rails file notifications](https://github.com/rails/rails/blob/v8.1.4.1/activesupport/lib/active_support/evented_file_update_checker.rb) in development. Tram read all the inputs about 40 times a second. With [128 resources](DEV_LOOP.md#leaving-a-large-app-open), that cost about a third of one CPU even between saves. On both apps, slowing down only after two seconds left that cost in place for brief pauses and added 51 to 60 ms to the median save after a longer pause.

**Use [fsnotify](https://pkg.go.dev/github.com/fsnotify/fsnotify@v1.10.1) in the dev tool.** It handles Linux subscriptions and delivery, including [fixes for directories with a common prefix](https://github.com/fsnotify/fsnotify/blob/v1.10.1/CHANGELOG.md). Tram decides which inputs matter and whether they have changed. A file event can wake a read. A read still compares the bytes and a second read confirms a change. Keep the [checks during a build](#keep-overlapping-saves-out-of-a-running-app). The trial brought idle use down to about 7% in both short and long pauses. Median saves stayed within 13 ms of the original. Revisit this if the library stops working with our Go versions or adds deployment code. The periodic scan gives us a way back.

**Keep looking for lost edits.** [Directory watches](https://github.com/fsnotify/fsnotify/blob/v1.10.1/README.md) cost a registration per directory and [can lose events](https://man7.org/linux/man-pages/man7/inotify.7.html). A moved tree needs new watches. Without a hint we read every fifth 25 ms tick while idle. When setup or delivery reports failure we go back to reading every tick. No machine settings to change. A build can delay those checks. [Tests](internal/dev/events_test.go) cover quiet intervals, ignored output, a missed edit and an overflow. A [Linux test](internal/dev/events_linux_test.go) moves in a populated directory, checks the new subscriptions and replaces a source without changing its length or timestamp. Removing the subscriptions from the running loop passed our first tests. The new check fails both there and when only the second subscription is missing. An independent trial also reached the new page after a write through a hard link outside the tree.

**Changing versions.** [Upgrade the pinned tool](REFERENCE.md#upgrade-an-installed-app). Changing only a local replacement first failed with missing checksums. `go mod tidy` added an indirect requirement and two sums in the app. The deployed blog’s package list stayed identical. Switching back and tidying restored the two original module files in a generated app. Continue running the [vulnerability check](.github/workflows/reference.yml) on both modules, including the CLI. See sections 4, 5, 6, 9 and 13.

**Keep the minute for recovery.** The [watcher tests](internal/dev/dev_test.go) build a starter’s router before testing recovery and [overlapping edits](internal/dev/overlap_linux_test.go). Even under the race detector the dev server builds the app without race instrumentation or cgo. Recompiling SQLite’s dependencies from scratch [took longer than the minute](DEV_LOOP.md#waiting-for-the-first-compiler-error) the tests allow. Keep both deadlines. The [first browser visit](#d128-open-the-first-page-when-the-address-appears) still waits up to 30 seconds.

### Recover after saving a test

On `5bd99b4`, create an empty `noise_test.go` in [a new app](REFERENCE.md#save-and-refresh) and change its welcome heading. Go [reads test package declarations](https://go.dev/src/go/build/build.go) even when the [build skips compiling tests](https://go.dev/src/cmd/go/internal/work/build.go). It reports `expected 'package', found 'EOF'`. Saving `package main` left the old page in place. A failed first build returned HTTP 503.

**Keep the real build.** Removing tests from Go’s overlay broke a valid `//go:embed`. A wrong package in `aaa_test.go` could put `main.go` in Go's list of invalid files. A separate `go list` after failure loaded the packages again. A test created and removed during that check could still leave the app stuck.

[Remember test metadata](internal/dev/watch.go) just before the build. After failure, include any new tests and look for a stable change or deletion. Check [Linux change time](internal/dev/testfiles_linux.go) too. A file can keep its size, identity and modification time. On `_test.go` notifications, check sooner while broken. A second event restarts confirmation for just that test. Confirm a change on the next tick even if a scan found it without an event. After success, ignore ordinary test edits. See [the cost with 4,225 tests](DEV_LOOP.md#fixing-one-test-in-a-large-app).

**A second failure matters.** [A test](internal/dev/dev_test.go) keeps a good page until a test repair brings back a pending controller edit. The first fix passed that check. Start instead with an empty test, delete it and recreate it empty as Go starts the retry. A later save left the first page at HTTP 503. [Collecting new names after each failure](internal/dev/overlap_linux_test.go) brought it back.

A change to the package directory can mean a test appeared and vanished during the build. Try once more. A SQLite journal can cause that retry too. A second fleeting file during that retry or a save with indistinguishable metadata can still escape detection. [Restart](REFERENCE.md#save-and-refresh) in that case. No app change.

## D170. Stop before the next migration

**A second writer could no longer publish “Station”.** On `5bd99b4`, two processes read the same migration history. One then required unique titles per author and committed. The other added a different version requiring unique titles across the whole site. It reported a history error but its index was already in place. Neither release could retry. The column dump stayed identical.

**Check before calling the migration.** When [checking a pending version](db/migrate.go) in its transaction, count the records in the same statement. Include framework versions. Skip a step already recorded. Compare the visible total to the initial count plus the pending steps already accounted for. Stop if they differ. Keep `db.Apply` separate. [Try both cases](db/migrate_test.go) on SQLite and PostgreSQL.

```sh
go test -count=1 -v ./db -run '^TestMigrate(AfterAnotherCommit|ChangedHistory|ReplacedVersion|DeletedVersion)$'
```

On both engines the second author could publish again. When version 03 disappeared during 02, [02 still committed](#d126-use-the-checked-migration-history) but 04 never ran. After we restored the fixture’s history and retried, 04 ran once and the saved post survived. In a separate trial, replacing one record kept the count unchanged and 04 committed before the final check refused the result. Keep that check of the actual app versions. A later commit can still slip through.

**Cost.** With 1,000 new versions, reading back the history at every step returned 500,500 rows in a driver trial. Checking the count returned 2,000 including final verification, the same as before. PostgreSQL still has to count a total of 499,500 visible rows across those steps. We also timed three fresh installs per version of Tram. The first migration created posts and saved a title, the last added reading time and 998 only recorded their versions. Median time in `db.Migrate` went from 3,014 to 3,003 ms on SQLite and 1,220 to 1,256 ms on PostgreSQL 18.7. Each PostgreSQL run took longer with the check. These local runs exclude installers and dump writes.

**Keep [one migration process](REFERENCE.md#check-merged-migrations) for the entire deployment.** [GitLab designates a migration node](https://docs.gitlab.com/update/with_downtime/). A [PostgreSQL table lock](https://www.postgresql.org/docs/18/sql-lock.html) in our trial stopped a valid upgrade with only `SELECT` and `INSERT` on the tracker. The count check accepted the same PostgreSQL 18.7 upgrade with those grants. All 15 original tables kept their rows, including pending mail. Only the tracker gained a row.

[Goose v3.30.2](https://github.com/pressly/goose/blob/v3.30.2/lock/postgres.go) handled the advisory lock. In a trial with a separate locking session we stopped the process while a final installer waited on a row. A new process got the lock. Releasing the row let the old write commit. Both Goose and direct SQL kept the second process out when we pinned the work to the locking connection. Tram would still own that connection through all installers and need a separate SQLite solution. Reconsider [the handoff](#d154-choose-what-tram-must-maintain) if we need to coordinate migration owners. Rebuild to get the earlier refusal. No change to the history format. See sections 5, 6 and 13.

## D171. Try the next write on each installation

**Keep [status](cmd/tram/status.go) about recorded versions.** [Rails records versions too](https://guides.rubyonrails.org/active_record_migrations.html#changing-existing-migrations). After an index was dropped too early at GitLab, deleting projects could involve scanning the deployments table. [Reordering the steps](https://gitlab.com/gitlab-org/gitlab/-/merge_requests/251142) corrected the order for other installations. The same four versions were already recorded on the live site.

[Try two releases](REFERENCE.md#compare-two-installations). In a blog trial each used the same version. One made titles unique per author, the other across the site. Upgrading to the first release, even with one migrator at a time, left all 14 app versions applied, identical dumps and generated models, and different rules. A new writer posting “Morning train” received HTTP 303 on one and 500 on the other. Ordinary app tests used isolated databases. A fresh maintainer used a test that rolled back its writes. The first step outside the app guide was looking up the actual SQLite indexes.

**Can [Atlas](#d154-choose-what-tram-must-maintain) catch it?** The default SQL directory omitted Go files. Giving [v1.4.0](https://pkg.go.dev/ariga.io/atlas@v1.4.0/sql/migrate#NewHashFile) all 14 migration files caught both the index edit and harmless whitespace. Changing an imported helper left the hashes identical and the saves different.

[Inspecting](https://pkg.go.dev/ariga.io/atlas@v1.4.0/sql/schema#InspectOptions) just the posts table against a fresh installation identified the wrong key on SQLite and PostgreSQL. A full SQLite comparison also found differences on three tables against themselves, another [automatic index naming case](#d162-save-a-second-story-after-a-restore). Comparing the pair with a SQLite index using `title COLLATE NOCASE` reported no changes. Only one accepted “MORNING TRAIN” from the original author.

**Keep the repair with the app.** Atlas drafted both statements. A partial key produced the same plan. A separate 198-line Go command handled both catalogs, checking the rows and creating the pair before removing the global index. A later foreign key referring to the title blocked the drop on PostgreSQL. On SQLite an explicit foreign key check before commit caught it. Exact index text alone missed the column’s own comparison rule.

On stopped copies, both approaches survived a forced exit and retry, preserving posts, replies, bookmarks, pending mail and history. The [Atlas plan](https://pkg.go.dev/ariga.io/atlas@v1.4.0/sql/migrate#Plan) included reverse commands. Once two authors shared a title both engines rejected the reversal.

Revisit Atlas when comparing varied schemas. For this known difference, review the two statements directly. A generic drop command would still leave all these checks to the app. No new schema format, automatic repair or runtime dependency. Update the pinned CLI for [the help](cmd/tram/help.go). See sections 5, 6 and 13.

## D172. Change one model in a large app

See [D224](#d224-add-a-calendar-without-moving-the-news) for starting a new feature in its own packages.

**Confirmed.** Time [a date and a validation rule](REFERENCE.md#change-a-date-and-a-validation-rule) separately. Both are ordinary Go methods in `app/models/post.go`. Neither changes a signature. On a 128-resource app [the date edit](DEV_LOOP.md#changing-one-model) compiled all 128 resource views, the controllers and the router. Changing a controller heading took 869 ms and recompiled two packages. A quick page edit tells us little about changing a model.

**Try [controller aliases](#d142-keep-the-router-when-only-a-controller-body-changes) on models.** In a private trial two generated packages supplied type aliases for the views and the router. The app kept all its editable code. Go reused 96 child views and the router. The 32 parent views still used models directly in 96 editable helpers. The model, controller and link steps alone took [over a second](DEV_LOOP.md#which-packages-rebuilt).

**Try one family.** [Shopify found that a useful boundary depends on how the code runs](https://shopify.engineering/a-packwerk-retrospective). Our generated methods on a post return queries for its comments, reviews and bookmarks. Go [requires these methods to be in the type’s package](https://go.dev/ref/spec#Method_declarations). We moved all four models into `app/models/publishing` and taught a private generator that one destination. The caller wrote `publishing.Posts().Find(ctx, id)`. Four model files moved and 20 more editable files changed. The date edit passed once. The rule still missed twice. Generating another child stopped at the changed signature of the parent’s Show view.

A regional edition compared a proposed title with a `publishing.Post`. Even a distant bookmark view then depended on the publishing package. Passing just the title removed that dependency. A reference in the other direction made a Go import cycle. Check [actual imports](https://pkg.go.dev/cmd/go#hdr-List_packages_or_modules) before prescribing a folder.

**Move the controllers too.** Split the generated route registrations and preserve their order. This time 27 editable files changed in total. Both edits passed once. When the regional controller read the lead story the rule [missed twice](DEV_LOOP.md#reading-the-lead-from-another-edition).

The scaffold first looked for the controller in its old location. After teaching it to follow the parent, we gave two new maintainers the original and split apps, one each. Both used the same command from the app guide.

```sh
go tool tram generate scaffold Citation post:references caption:string url:string
```

Both kept the typed URL after a rejected caption, saved citations against the right post, preserved regional pages and passed the SQLite upgrade and app tests. In the split app the maintainer had to hunt for the controller. The route list omitted its package. Both noticed “Url” on the form.

**Keep the default.** The original tool could report clean output on the moved app while the build failed on missing validation methods. Even after reversing the editable changes, two generated registration files still broke the build. Restoring the whole snapshot worked. Any move needs a safe return path and a way to find a controller. [D201](#d201-test-one-controller-package) addresses these for controllers. Keep the one-second limit. The model layout remains open. See sections 2, 5, 6 and 13.

### Can sqlc take over model queries?

On `322d4a4` a private [sqlc v1.31.1](https://github.com/sqlc-dev/sqlc/releases/tag/v1.31.1) package handled seven generated Post and Comment operations. We derived PostgreSQL declarations from the app dump and ran the same bindings on SQLite and PostgreSQL. The public models, transactions and handwritten code stayed intact. No new runtime library. Eight checks passed per engine, including [holding the post until commit](blog/app/models/reply_settings_test.go). Adding a subtitle left stale bindings that failed to build. Regenerating only the private package recovered the build. Reversing two text columns still returned the right fields. Restoring our generator recovered the original app.

This removed placeholder numbering and delegated scanning. [FindForReply](blog/app/models/reply_settings.go) still needed the projection and scanner. The [generator](internal/generate/models.go) and template grew from 182 lines to 193, plus a 22-line executor adapter and ten lines of configuration, before integrating the CLI. We still owned association rules, SQL, schema conversion, mapping records back and retiring obsolete files. With a SQLite overflow on row two, [Collect](db/db.go) returned a row and an error. The binding returned only the error. Both released the connection.

Keep the current generator. [Try sqlc again](#d154-choose-what-tram-must-maintain) for reports with several distinct result shapes where it could replace entire scanners. See sections 5 and 6.

### Editing a model across desks

**Keep the layout open.** [D211](#d211-edit-a-form-on-one-desk) helps a controller edit. Changing the model still took [more than two seconds](DEV_LOOP.md#changing-one-form-in-a-large-journal) at 128 resources. In a private trial we moved Post and its three children to one package and moved the regional controller that reads the lead story. Both model edits then took under a second with the ordered registrations. The move touched 27 editable files. The old tool could still regenerate, report clean output and leave a broken build.

**Which package owns a link?** In [Gitea](https://github.com/go-gitea/gitea/pull/32506) moving a repository transfer required breaking a dependency from Team back to Repository. On a smaller journal our [citation file](internal/project/testdata/journal/app/models/citation.go) mixed methods on Post and Source parameters. Moving it whole left both packages broken. We kept the source validator with its type and the citation reader with `Post.Cite`. Publishing still checked approval with a broken Source model. It still needed the real `sources` table. [GitLab describes this difference](https://handbook.gitlab.com/handbook/engineering/architecture/design-documents/modular_monolith/domain_layer/) between code and data dependencies. The trial used fixed names and destinations. No new convention.

## D173. Find a model left behind after a restore

[D224](#d224-add-a-calendar-without-moving-the-news) extends this check to named model packages.

**Confirmed.** Extend [the check before regeneration](#d86-check-the-submitted-app-before-repairing-it). In a new Post app we tried the [Citation scaffold](#d172-change-one-model-in-a-large-app) on a separate SQLite copy. We put back the Post files and database, then set aside the new sources printed by the scaffold. Migration had generated more files. The old check listed two obsolete views. After regeneration it passed. The build then stopped inside `citation_gen.go` at `params.Validate`.

Keeping just the editable validation method made generation, tests and build pass. The same applied Post migration appeared in status. An outside caller could now compile `post.Citations().All(ctx)` and hit a missing table. A fully restored app rejected that call at compile time. This was a partial restore. A complete switch between two tracked sets of files needs no special handling.

**Stop before writing.** [Look for the extra model](internal/generate/models.go) in the same preflight for checks, regeneration, tests and development. It takes one directory listing. For an unexpected regular `*_gen.go` file directly under `app/models`, read just enough for the Tram header and `package models`. A first attempt matched the type to the filename. Renaming it to `old_citation_gen.go` or changing line endings restored the false success. [Both now stop generation](internal/generate/stale_test.go). Recognition grants no permission to overwrite. Leave other generators’ files alone. The [standard Go marker](https://pkg.go.dev/go/ast#IsGenerated) by itself does not identify the owner.

**Who removes the file?** [templ](https://github.com/a-h/templ/blob/v0.3.1118/cmd/templ/generatecmd/eventhandler.go) checks for the paired template. [Ent](https://github.com/ent/ent/blob/v0.14.5/entc/gen/graph.go#L1043-L1077) uses its node layout. [sqlc diff](https://github.com/sqlc-dev/sqlc/blob/v1.31.1/internal/cmd/diff.go) compared expected files and passed with an extra one in our [trial](#d154-choose-what-tram-must-maintain). A missing table in the saved dump could mean the wrong revision is open. Let the maintainer [restore the matching set](REFERENCE.md#recover-a-model-after-a-partial-restore) or set the file aside. Rebuild the pinned CLI for the diagnostic. No change to the app files it generates. See sections 2, 5, 6 and 13.

## D174. Count replies for one author

**Confirmed for the blog.** On [Manage replies](blog/app/views/reply_settings/index.html), show the current title and the total across all pages. A fresh maintainer found the action with `go tool tram routes` and reused the [digest query](blog/app/jobs/discussion_digest_test.go) after `ownedPost`. That took three calls including the session and fetched the whole article. In a model test we transferred the post between reads. The former owner’s second query returned the new owner’s settings.

After the session check, [read the owner, title, setting and count together](blog/app/models/reply_settings.go). Keep `Post.OwnedBy` in charge. Filtering on the author in `WHERE` would turn a 403 into a 404. [`CASE`](https://www.postgresql.org/docs/18/functions-conditional.html) skips the count for other authors. If the policy changes and we skip an eligible reader, return an error instead of zero. For a 28 KB article on PostgreSQL, Go allocations per request fell from 92 KB to 33 KB on average over 32 test requests, including the harness.

**Why on demand?** A [Rails counter cache](https://guides.rubyonrails.org/association_basics.html#counter-cache) needs a plan for existing records and every writer. The [guest page](blog/app/models/reply.go) only needs 25 replies. Its cache revision can stay the same through a title correction. Keep the exact count off that page.

With 100,000 replies, does the next guest on another story have to wait? Median submission times for seven warm requests alone and seven during the count rose from 3.64 to 8.38 ms on file SQLite and from 2.20 to 2.33 ms on PostgreSQL 18.7. With two SQLite connections the median during the count rose to 12.91 ms. Capping PostgreSQL at one raised it to 7.20 ms. All four stayed within our [25 ms allowance](#count-posts-still-waiting-for-a-first-reply) for extra delay. Including one first request per case, all 32 submissions overlapped the read and left matching replies, receipts and queued mail. This trial used one in-process reader and one guest with normal triggers and memory cache, without workers or a network round trip.

**Why skip the summary job?** In a [PostgreSQL trial](#d165-queue-work-for-one-record), the first worker paused after reading the old title and one reply. A correction and 16 replies committed. The second worker published the new title and 17. The first overwrote them with the old values, leaving the queue empty. Tracking pending changes in another row per post cut 18 reads to two and kept the result current. On SQLite another story’s reply still waited over two seconds.

[River v0.51.2](https://riverqueue.com/docs/unique-jobs) with `ByArgs` skipped every duplicate during the pause on both databases. Excluding completed jobs helped only with later changes. In a separate trial we excluded completed jobs, called [`JobCompleteTx`](https://github.com/riverqueue/river/blob/v0.51.2/job_complete_tx.go) and read again in the same transaction before publishing. On both databases completion saved the new title and 17. A reply racing completion waited to commit. Its new job raised the count to 18. That puts the count back in a write transaction. For an occasional read we can drop the job and table entirely. Keep mail delivery separate.

### Ask for the quiet story sixth

[Look at the work](REFERENCE.md#count-a-quiet-story-after-five-busy-reads) as well as the answer. A PostgreSQL trial used two posts with 26 and 100,000 replies. In a count under `WHERE posts.id = $1`, using `post_id = posts.id` visited all 100,026 rows for the quiet post. Reusing `post_id = $1` let the planner use the distribution for that value. The quiet read visited just 26 index entries. The busy read still scanned the table.

[Active Record can keep prepared statements per connection](https://guides.rubyonrails.org/v8.1/configuring.html#configuring-a-postgresql-database). Check [when PostgreSQL starts sharing a plan](https://www.postgresql.org/docs/18/sql-prepare.html) across values before changing a driver or generating a prepared query. We tried five busy reads and a quiet one twice on PostgreSQL 18.7 with automatic plan choice. Each run used fresh synthetic tables and the same index, without the cache triggers.

| `database/sql` on one connection | Rows or index entries for the last read |
| --- | ---: |
| [lib/pq v1.12.3](https://github.com/lib/pq/blob/v1.12.3/conn.go), as in Tram | 26 |
| Same driver, reusing a prepared statement | 100,026 |
| [pgx v5.11.0](https://pkg.go.dev/github.com/jackc/pgx/v5@v5.11.0#QueryExecMode), default statement cache | 100,026 |
| Same pgx driver, `QueryExecModeExec` | 26 |

Every answer was right. The two cached statements switched to a generic plan. Starting with a quiet read kept custom plans through seven calls in the blog and eight in the driver trial with one extra busy read. After `VACUUM ANALYZE`, even the generic plan read 26 entries. These results depend on connection history, statistics and page visibility. Keep the current driver. Repeat the workload for a new one. See [D154](#d154-choose-what-tram-must-maintain) and sections 4, 6 and 13.

## D175. Check what a cache group can track

**Confirmed for PostgreSQL.** [GitLab’s Rails guide](https://docs.gitlab.com/development/database/partitioning/) describes splitting large tables into partitions. That can change what a trigger sees. In a trial on PostgreSQL 18.7 both stores kept showing a deleted reply after setup passed twice.

* With `history () INHERITS (comments)`, put the only reply in `history`. Warm the parent page, then `DELETE FROM comments WHERE post_id = 1`. By [default](https://www.postgresql.org/docs/18/ddl-inherit.html) the delete includes the child. The row trigger on the parent missed the change.
* Make `history` a partition instead. Inserting there directly worked. [PostgreSQL copies row triggers](https://www.postgresql.org/docs/18/sql-createtrigger.html) to partitions. But `TRUNCATE history` skipped the parent’s statement trigger, even at read committed with full visibility. Both stores still returned the only reply with revision zero.

[Check the layout](cache/schema.go) during installation and on every recheck. Reject a partitioned root even before it has partitions. Reject an ordinary table with children, including those in other schemas. [Look for current children](https://www.postgresql.org/docs/18/catalog-pg-inherits.html). [`relhassubclass`](https://www.postgresql.org/docs/18/catalog-pg-class.html) remained true after a child left. An ordinary leaf can still track its own list. The [regression test](cache/schema_test.go) checks the leaf through a parent insert and truncate.

Removing a child with `NO INHERIT` left one parent row and a cached count of two. Rechecking the current layout cannot discover that history. Coordinate layout changes, [recover both stores](REFERENCE.md#check-the-table-before-caching-replies) and reload existing pages. Avoid per-request catalog checks. A previous binary can pass setup on the same unsupported table.

**What survives recovery?** PostgreSQL can [empty an unlogged table](https://www.postgresql.org/docs/18/sql-createtable.html) without firing these triggers. In an isolated cluster we cached a reply at revision zero, changed its text and cached the new reply at one. A clean restart preserved every result. We closed connections, forced [crash recovery](https://www.postgresql.org/docs/18/app-pg-ctl.html) and rechecked the old installer. It accepted every table below. In both stale cases even a new process reading the SQL store gave the same result as the warm memory store.

| Only unlogged table | After recovery | What readers got |
| --- | --- | --- |
| None | New text at revision 1 | New text |
| Comments | No reply, revision 1 | Text of the missing reply |
| `_tram_cache_revisions` | New text at revision 0 | Old text |
| `_tram_cache_entries` | New text at revision 1 | New text after a miss |

Require logged storage for tracked tables and revisions. This adds one catalog lookup per PostgreSQL cache setup for the revision table. The group check reuses the schema lookup. Tram still creates a logged entries table. Losing just the entries cost a miss. In the trial we restored the missing source rows from known inputs, used logged tables, discarded all entries and started fresh readers. When the revision was lost the database still reported zero. A browser holding revision one could ignore a repair until a fresh page load.

See [D67](#d67-share-public-replies-across-readers) and sections 5, 6 and 13.

## D176. Import a discussion in batches

[D232](#d232-move-only-the-imported-replies) measures an atomic correction when batching commits would leave two stories wrong.

**Confirmed. Keep the row triggers.** [Rails can insert a batch without callbacks](https://api.rubyonrails.org/classes/ActiveRecord/Relation.html#method-i-insert_all-21). [Try the same kind of write](REFERENCE.md#import-replies-while-two-readers-are-watching) on a table the Tram app owns. Both readers saw the committed page without any help from the controller. Neither freshness nor the [total](#d174-count-replies-for-one-author) says that a backdated reply belongs on the first page. Choose how readers reach older conversations before importing them.

**What does one commit buy?** In a PostgreSQL trial we stopped a 30-reply import with a foreign key error in the last group of three. A single transaction left only the original live reply. With ten transactions, 27 imported replies stayed visible too. Retrying just the missing work reached the same 31 bodies in order. The last IDs were 63 and 36. Preserve source identities for retries. [GitLab’s background migrations](https://docs.gitlab.com/development/database/batched_background_migrations/) also have to balance progress and database load.

On WSL2, Go 1.27.5, insert 10,000 short numbered replies for one post. One run per case in fresh app tables. Time in milliseconds from the first begin through the last commit. Checks and setup are outside the interval.

| Database | One statement, no tracking | One with tracking | Ten tracked, one commit | Ten tracked, ten commits |
| --- | ---: | ---: | ---: | ---: |
| In-memory SQLite | 13 | 25 | 25 | 25 |
| Local PostgreSQL 18.7 | 64 | 791 | 826 | 288 |

Changing statement size alone left most of the work. In a separate PostgreSQL trial `EXPLAIN ANALYZE` attributed 711 of 817 ms to the cache trigger, including one revision insert and 9,999 updates. Doubling the replies to 20,000 took 2,920 ms including the app insert. These are observations for one shape of data. An actual guest submission includes more work.

**Could PostgreSQL combine the updates?** A [statement trigger](https://www.postgresql.org/docs/18/sql-createtrigger.html) counted the inserted rows for each post. In a separate trial on one post, one insert of 10,000 replies fell from 1,094 ms to 74 ms. In the plans, 10,000 calls to the cache trigger took 769 ms and the single call took 1.4 ms. A loop of 10,000 individual statements in one transaction took 3.65 s before and 4.06 s after. Single reply results overlapped. The change took an exclusive table lock, the previous installer rejected the new triggers and a direct write to a partition escaped the parent trigger. The current installer rejects partitioned parents. [Restoring the old triggers](#d175-check-what-a-cache-group-can-track) left a stale entry intact. Reconsider for repeated large atomic writes on ordinary tables.

**Did the test read a warm page?** Before [D177](#d177-keep-two-discussions-in-memory), the first two posts with one reply each used the same [cache slot](cache/store.go) in a fresh blog. Reading the quiet post last evicted the busy one in both stores. A trial returning the old entry at revision 11 then passed. [Read Busy again](blog/testdata/pressure/import_test.go) before the next write and first after it. The same change failed on both databases. Replacing one earlier reply with a duplicate preserved the total and the visible 25. Checking every body caught it. Requiring 15 inserted rows before rollback caught a trial that rolled back nothing. See sections 5, 6 and 13.

## D177. Keep two discussions in memory

[D203](#d203-keep-stories-and-replies-in-the-same-edition) covers switching databases with a warm store.

**Confirmed for the [blog’s memory cache](REFERENCE.md#alternate-between-two-discussions).** In a separate trial on `9f6a331` we alternated between two stories with one reply each, three times apiece. All six guest reads loaded replies from the table. Both names hashed to slot 209. For [D67’s memory store](#d67-share-public-replies-across-readers), [look up](cache/store.go) the complete name, including revision, format and whether we verified the fill. Four hits cut 24 SQL calls to 16. No app code change.

**What happens at 257?** Read the same range three times from an empty cache, evicting the least recently used entry (LRU) when full. For the last row, warm post 1 and revisit it after each of 1,024 other posts. Count only the returns. These trials used the blog’s comments endpoint on SQLite and PostgreSQL.

| Posts | Reads counted | Loads before | Loads with LRU |
| --- | ---: | ---: | ---: |
| 1 to 64 | 192 | 88 | 64 |
| 1 to 256 | 768 | 600 | 256 |
| 1 to 257 | 771 | 603 | 771 |
| One popular story | 1,024 | 11 | 0 |

At 257 each reader wanted the entry just evicted. Dropping an arbitrary key from a Go map took only 259 to 262 loads in ten SQLite runs. But fill the map with expired entries first and read 256 new keys in order. In 37 of 40 store trials every pass through the 128th had a miss. [Two queues](https://github.com/hashicorp/golang-lru/blob/v2.0.7/2q.go) protected popular stories in a scan but missed all 768 reads after switching from the first 256 stories to the next 256. Reconsider for repeated scans over capacity.

**Delegate eviction, locking and lookup.** Use [HashiCorp’s library](https://pkg.go.dev/github.com/hashicorp/golang-lru/v2@v2.0.7) without callbacks or background workers. Tram [checks revisions and expiry](cache/fetch.go). [Elastic](https://pkg.go.dev/github.com/elastic/go-freelru@v0.16.0) matched the hits but required a hash function and new checksums. With tiny shared values, estimated overhead per store after 64 and 512 writes was 11 and 43 KB with HashiCorp, 26 KB both times with Elastic. A full store can hold 32 MiB of JSON.

In the trial the stripped blog grew by 52 KiB. The CLI could still repair stale code. The app build needed [`go mod tidy`](REFERENCE.md#upgrade-an-installed-app). Swapping back and tidying restored the old tree. Check [releases](https://github.com/hashicorp/golang-lru/releases), [advisories](https://github.com/hashicorp/golang-lru/security) and [distribution terms](https://github.com/hashicorp/golang-lru/blob/v2.0.7/LICENSE) when shipping.

**Keep the [SQL slots](#avoid-rewriting-a-live-cache-entry).** As in [Solid Cache](https://github.com/rails/solid_cache#implementation), avoid writing on a hit. Trying two slots per entry cut eight alternating cache writes to two. But the old writer could duplicate a live entry, extending its visible lifetime by a minute in a direct test. Evicting one copy exposed an earlier value. We saw no wrong versioned blog response. See sections 5, 6 and 13.

## D178. Read replies after a commenter leaves

**Confirmed in the [MySQL handoff](internal/check/testdata/mysql/#read-replies-after-a-commenter-leaves).** Keep Rails in charge of its schema [during adoption](#d147-keep-mysql-in-production). For each request read the public view directly from the primary, outside any earlier [snapshot](https://dev.mysql.com/doc/refman/8.4/en/innodb-consistent-read.html). Give up cache hits and revision-based updates until the writer can account for every relevant change. In a separate trial two Go readers with a simulated cache still displayed a deleted reply. An uncached read saw it gone at the same revision. A repeatable-read transaction kept the old text even without a cache.

**Why did [tracking comments](#d67-share-public-replies-across-readers) miss a deletion on MySQL?** On MySQL 8.4.13, [foreign key actions](https://dev.mysql.com/doc/refman/8.4/en/create-table-foreign-keys.html) bypassed the comment triggers. So did [truncation](https://dev.mysql.com/doc/refman/8.4/en/truncate-table.html) in a separate trial. [Active Record](https://api.rubyonrails.org/classes/ActiveRecord/ConnectionAdapters/SchemaStatements.html#method-i-add_foreign_key) can request the delete rule when creating the key. Only the owner saw that rule in the [catalog](https://dev.mysql.com/doc/refman/8.4/en/information-schema-introduction.html) in the two-role check. A driver or schema inspector looking through the reader’s connection cannot certify that a table is safe to cache.

**If the owner controls every writer**, a restrictive foreign key forced the application to handle the comments first. An explicit `delete_all` or `update_all` in the same transaction advanced the affected revision on commit. Rollback restored it. The test administrator [installed the triggers](https://dev.mysql.com/doc/refman/8.4/en/create-trigger.html). A database-level grant alone failed with binary logging enabled in a separate trial. No claim here about simultaneous writers, replicas or Aurora MySQL. See sections 5, 9 and 13.

## D179. Give a form its own fields

**Confirmed.** A [controller form](REFERENCE.md#give-a-form-its-own-fields) can have the name of a table. This extends [D59](#d59-let-an-author-sign-in-and-publish). A [Rails form](https://api.rubyonrails.org/classes/ActionView/Helpers/FormHelper.html#method-i-form_with) can point at an existing URL with its own fields. In Go let `Form: true` choose a controller parameter type explicitly. A matching table tells us nothing about which inputs the action needs. Keep [the default](internal/generate/router.go) tied to writable model columns and both paths tied to `Permit`. No new API, reflection or dependency.

**Why change a tested rule?** [Test Track’s U11](https://github.com/tramhq/test-track/blob/abe5ee901f0f67d7910eb211297fe9976927580899eb3ab94a22483e24ec10cb/findings/upstream.md#requests) records two name conflicts, for pins and invitations. With the old blog, a fresh maintainer also chose `bookmarks` first. The generator refused. A second resource with `Segment: "bookmarks"` kept the URL at the cost of another controller and path helper. That workaround passed the app tests. Then a new table named after the second resource let a SQLite migration commit and blocked generation afterward.

On the changed blog another maintainer used the README to accept a post link at `POST /bookmarks` on the first generation. The feature stayed in the trial. On SQLite and PostgreSQL, two post links went to the right saved lists even with extra fields. In a separate trial, adding an integer column named `position` left two form values, `+000015` and `top shelf`, unchanged. The model route parsed the first as 15 and rejected the second. [Generate before and after adding a table](internal/generate/forms_test.go). This replaces the blanket refusal in `TestDifferentResources`. Installing [account forms](internal/generate/auth.go) still reserves those names.

**Keep the pieces together.** In an interrupted change the old controller and router could still pass tests. An older generator refuses the new declaration. Update the app pin or restore the declaration and controller together before regenerating. If a migration already committed, check `db:status` and the saved schema. Fix the form or the CLI and run `go tool tram generate`. Never edit a recorded version.

A distinct controller type made a stale model call fail to compile. An alias kept it compiling. Even without a controller form, narrowing `Permit` alone left old bindings in a plain Go build. [Check generation](REFERENCE.md#check-a-change-before-testing-it) before testing or building a clean copy. See sections 2, 5, 6 and 13.

## D180. Read back what the scaffold saved

**Choice.** Read each submitted string and text field from the row the test already fetched, just as for [integers](#d80-scaffold-an-invoice-with-an-amount-in-cents). Keep the redirect, parent and page assertions. A [Rails scaffold test](https://github.com/rails/rails/blob/main/railties/lib/rails/generators/test_unit/scaffold/templates/functional_test.rb.tt) checks creation and redirect. Go can also name the saved fields directly. Prefer an ordinary comparison beside the request to a new assertion helper or a loop over a second list of fields. Give failures a field name and leave the whole record out of the log.

**Why pay three lines per text field?** With a post’s summary and body swapped in the controller, the old test passed. The two values were in the wrong columns on SQLite and PostgreSQL. Under a post, swapping a comment’s heading and body kept the heading somewhere on the page. Even one text field could gain a newline unnoticed.

Direct comparisons and a table of checks both caught all three. In the [post example](REFERENCE.md#check-what-the-scaffold-saved) the test grew from 26 lines to 35 either way. The direct version was shorter for a single field. A fresh maintainer inherited the direct version with the post values crossed. The failing summary check helped them fix the mix-up, trim a pasted summary, reject a blank one and keep the body’s spaces and line breaks on SQLite. This was an app exercise. Normalization belongs to the app.

**Upgrade.** The [test template](internal/generate/seed/controller_test.tmpl) seeds an editable file once. Add checks by hand to an existing test and change the expected values when the app starts transforming input. Neither regeneration nor a change of pin rewrites that test. [Check the router](#d86-check-the-submitted-app-before-repairing-it) too. See sections 3, 4, 6 and 13.

## D181. Notice a save from another device

[D233](#d233-check-a-saved-search-while-typing) lets a reader check for changes while the page stays visible.

**Open.** Keep [D157](#d157-refresh-a-private-list-in-another-tab) for the blog’s tabs. Before giving a private page a way to follow other writers, prove the reader knows when to refresh. A notification can prompt a fresh read of the reader’s own URL. It cannot decide who may see that result.

**Two tempting shortcuts.** [Test Track](https://github.com/tramhq/test-track/blob/9286c126ca2c6f8c93d1db6466ce36277f766fbcb2364d2cb125296706173177/findings/003-quiet-list.md) got two servers talking on SQLite and raised a question about late commits on PostgreSQL. [Fizzy](https://github.com/basecamp/fizzy/blob/64df0b6fdd348923989161c127be383ab020779c/config/cable.yml) uses [Solid Cable](https://github.com/rails/solid_cable) to poll a database. Try the smallest version of our own problem [in the blog](REFERENCE.md#notice-a-save-from-another-device). Those projects informed this question. The failures below are from our trial.

* On PostgreSQL keeping the largest bookmark ID missed an earlier save that committed later. Writing a separate numbered notice in the same transaction failed the same way in a trial. Polling again above the same ID found nothing.
* Counting each change to a reader’s list caught the two saves. Counting a title change for everyone who had saved the story missed a reader who joined during the correction. Even an empty search result now needed a refresh. Locking the story before saving and retrying conflicts worked in both tested orders on PostgreSQL. That adds a read, contention and a rule for every writer.

**What can we reuse?** With Tram’s existing [PostgreSQL driver](https://github.com/lib/pq/blob/v1.12.3/notify.go), two listeners saw the higher ID commit first. Three statements sending the same notice in one transaction delivered one notice per listener. With a trigger per statement on one channel, even a delete affecting zero rows notified both listeners. Dropping one connection during a correction produced a reconnect signal and no replay of the lost notice. Subscribing after reading missed a save. [Listen first](https://www.postgresql.org/docs/18/sql-listen.html), take a new snapshot and refresh again after a reconnect. This needs a connection per listening process and a way to [notify on writes](https://www.postgresql.org/docs/18/sql-notify.html).

[SQLite’s data version](https://www.sqlite.org/pragma.html#pragma_data_version) caught outside writes to a local file. Two fresh connections both reported 1 across a save. We had to compare on one dedicated connection, which missed its own writes and changed even for writes to unrelated tables. Holding the app’s only connection would block the app.

**Would an ordered log do better?** On PostgreSQL 18.7 two groups in [Watermill SQL v4.1.5](https://github.com/ThreeDotsLabs/watermill-sql/releases/tag/v4.1.5) received A then B even though B committed first. Its default [query](https://github.com/ThreeDotsLabs/watermill-sql/blob/v4.1.5/pkg/sql/schema_adapter_postgresql.go) waits for older transactions with assigned IDs. While an unrelated comment write stayed open, the page showed the save but three polls found nothing. Rolling back that write made the save available. An older read without a transaction ID let the save through. A slow acknowledgement in one group also delayed delivery to the other after the save had committed. The [queue variant](https://github.com/ThreeDotsLabs/watermill-sql/blob/v4.1.5/pkg/sql/queue_schema_adapter_postgresql.go) delivered the same save during the older write but lacks independent groups.

The log handled ordering and replay. One topic added two tables and a decision about how long to keep old messages. The old schema dump failed on an unsupported column until we registered both as system tables.

On MySQL 8.4.13 two established groups following one topic could delay a new save. With the default batch size of 100 and one group, the number of messages mattered. With 99 ready, the publisher waited at the end of the index at both the first and last deliveries. With 100 ready, the save committed before the first acknowledgement. With [a batch size of one](https://pkg.go.dev/github.com/ThreeDotsLabs/watermill-sql/v4@v4.1.5/pkg/sql#DefaultMySQLSchema), both groups waited for A to commit and received A then B even though B committed first. A later save committed while one group still owed an acknowledgement for B and the other for A. That costs one transaction per message per group.

**Decision for this page.** Keep the fresh read independent of a log. A page can skip intermediate states. Compare Watermill again when a reader needs replay. The trials used synthetic data and independent connections in one process. They establish no browser delivery, throughput or failover guarantee. See sections 4, 5, 6 and 13.

## D182. Read a saved title during a Rails correction

**Keep the primary read.** The [MySQL exercise](internal/check/testdata/mysql/#read-a-saved-title-during-a-rails-correction) checks the same [membership and title](#d181-notice-a-save-from-another-device) with a different order of writers. A foreign key made the title editor wait until a new reader finished saving the story. The edit committed. The reader’s saved list now showed the new title at the revision that had identified the old one.

**Why did a second run work?** The same `Post.lock.find` in [Active Record](internal/check/testdata/mysql/saved_title.rb) produced a different sequence of SQL when the model’s metadata was already loaded. With [repeatable read](https://dev.mysql.com/doc/refman/8.4/en/innodb-consistent-read.html), the first consistent read establishes a snapshot. The [locking read](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking-reads.html) of the post could wait for the save while the later ordinary lookup of readers still saw the earlier membership.

On MySQL 8.4.13, running `SHOW FULL FIELDS FROM posts` before the write reproduced the miss in SQL alone. A constant `SELECT 1` did not. Even with a warm model, a plain `Post.find` before the update missed the new reader. Keep correctness independent of when Rails loaded the schema.

Locking the affected bookmarks too worked in this overlap. It adds contention and leaves other write orders and retries unproved. During shared ownership use a fresh statement on the primary for each list request. Revisit reuse once every writer can account for the whole result. See [D178](#d178-read-replies-after-a-commenter-leaves) for deletes and sections 5 and 13.

## D183. Return to a saved search

[D233](#d233-check-a-saved-search-while-typing) lets a reader check for changes while the page stays visible.

**Refresh on return.** An author using a second server changed a title so it matched a reader’s search. Switching back to [the blog](REFERENCE.md#keep-a-saved-list-open) showed nothing. Reloading found the story but lost what the reader had just typed. Reuse [the same read as another tab](#d157-refresh-a-private-list-in-another-tab) when the page [becomes visible](https://developer.mozilla.org/en-US/docs/Web/API/Document/visibilitychange_event). A continuously visible tab can still miss an edit elsewhere. Keep the [signals for other writers](#d181-notice-a-save-from-another-device) out of the framework.

**Count visits.** Opening the list, filtering and searching still cost three GETs. A return costs another GET even without a write. Another tab may already have asked the hidden page to refresh. Keeping that read lets a removal supersede an older response before the reader comes back. The browser can show the last result until the new one arrives. No timer checks the page.

**Which result wins?** We held a completed read and returned twice, correcting the title in between. Skipping a read while busy left the old title in place. Delaying the new read until the first finished briefly brought back that old title. D157 already lets the new response win. The reader kept the same input, focus and backward selection. On HTTP 503 hide the stale results. **Try again** or switch away and back. If the retry button has focus when the editor returns, put focus back in the search box.

**Back and tab switching can overlap.** A page restored from [browser history](https://developer.mozilla.org/en-US/docs/Web/API/Window/pageshow_event) could become visible before its `pageshow` event. Reading on both events sent two GETs. Chrome’s resource list showed one. Count at the server.

Waiting until the old list was on screen avoided the duplicate but exposed a race. We restored a page in a hidden tab and held its completed response. An author changed a title to match the search. Switching back started no read. The held response left the list empty. On leaving the page, pause ordinary refreshes until the history check starts. Once it starts, a tab switch can supersede that read.

**Which events did we test?** In Chrome 159 two windows both stayed visible. [Open a tab in the same window](internal/check/saved_tabs.go), check that the list is hidden and save a matching story from another client. Return to the empty search and expect the story. Keep the real visibility changes. Simulate the history events in both orders. Delay one response across a removal. Check that an ordinary Back adds just one read. In a separate trial Chrome actually restored the page from its back/forward cache. No guarantee for other browsers or long suspensions. See sections 4, 6 and 13.

## D184. Check the revision when the title changes

**Keep the [HTTP checks](blog/app/controllers/corrections_test.go) and add one [model test](blog/app/models/correction_test.go).** The author’s two tabs both start at revision 0. On the second POST the controller reads the post again. Moving the revision check out of the [update](blog/app/models/post.go) into Go passed every correction controller test. So did a separate `SELECT` just before an unconditional write.

**Force the order that matters.** [Test Track](https://github.com/tramhq/test-track/blob/f4509ebc346b8d6b13f22e1b6c2faf1f2282240d0809f557d775700e335da892/findings/upstream.md#read-in-trams-source-and-waiting-for-a-run) asked what an app team would need to test a save through two copies. A fresh blog maintainer wrote a 163-line test using two routers on one SQLite file. It caught an incorrect title in the database and a lost proposal on the conflict page. Releasing both requests together gives no guarantee about when the database sees each read. [Rails](https://guides.rubyonrails.org/testing.html#testing-parallel-transactions) also has to account for the test’s transaction when exercising simultaneous writes.

In a trial we paused both requests after their last reads. With either faulty update both requests could win. Calling the method on two old Go values caught the first fault but missed the extra `SELECT`. Instead, use the real test database and the [db.Executor](db/db.go) interface. Just before forwarding the write, make the competing correction through the original session. Both faulty versions overwrote the winner on both databases. Check the actual title and revision even if the method reports failure. Revisit the test if the model stops using one `ExecContext` call.

**Do we need two test servers?** A private helper cut the test to 49 lines. It added 90 lines of framework and app wiring, decisions about which test fixtures, caches and queues to share, and a new way to submit two forms. It still took a separate step to force that order. Keep [two browsers](#d114-keep-two-people-signed-in-to-one-test-app) for requests made in turn. Revisit a shared helper when the failure needs separate routers, pools or processes.

[httpexpect v2.17.0](https://pkg.go.dev/github.com/gavv/httpexpect/v2@v2.17.0#NewBinder) handled HTTP in a separate SQLite trial. With the app’s own setup the test went from 163 lines to 154. A failed body assertion included the title, so the trial needed its own reporter. It added 24 module requirements for testing and left the service’s package list unchanged. Restoring the standard library test caught the same missing proposal. This decision covers one ordering in the blog. It adds no concurrency guarantee. See sections 4, 5, 6 and 13.

## D185. Read one edition of the journal

**Keep the editor’s totals and latest title in [one statement](blog/app/models/activity.go).** The [job](blog/app/jobs/digest.go) already runs in a transaction. At [Read Committed](https://www.postgresql.org/docs/18/transaction-iso.html#XACT-READ-COMMITTED), a second query can see a new commit. In a PostgreSQL trial a job counted one post but named the second. [Publish during the read](REFERENCE.md#publish-while-the-editor-digest-runs) to check what the editor sees. Counting SQL calls can spot the extra query but cannot show the inconsistent values.

**What if the editor wants three popular stories?** [Discourse](https://github.com/discourse/discourse/blob/29ad4b4a1dbac046590a58b896eab30ee56469a0/app/mailers/user_notifications.rb#L266-L338) selects topics for its digest. We tried ranking the blog’s stories by reply count. A fresh maintainer changed the model, mailer and test. Group replies by post, order by count then ID descending and join up to three rows to the totals, all in one statement. A separate ranking query let the worker report one reply to a story and zero in the whole journal. Neither extension ships.

We compared two correct versions on 150,001 posts with 180,000 replies. Across 150,000 discussions, a window sum over all the groups saved one scan on PostgreSQL 18.7 but added temporary writes. The median of five warm reads rose from 75 to 99 ms there and from 51 to 149 ms on in-memory SQLite. With three discussions the window saved 6 ms on PostgreSQL. Check the distribution before adding a ranking. These figures exclude queueing and delivery.

**Could [sqlc](#can-sqlc-take-over-model-queries) own the scanners?** Yes. A private package from v1.31.1 handled that ranking and a second report on unanswered stories on both engines. The service still built without the tool. With mapping and the executor adapter, 96 lines of Go including SQL became 74 Go and 33 SQL plus configuration and schema conversion. A renamed column failed compilation in sqlc. A typo in a join passed generation and failed both database tests. Keep the short app query. Revisit when a family of reports can consume the generated rows directly. See sections 4, 6 and 13.

## D186. Lock the post before a Rails import

**Keep one reply writer during a handoff.** [Tram locks the post](#d133-keep-guest-replies-out-of-the-post-history) before it allocates a reply ID. A second app can still reverse that order. In [the import exercise](REFERENCE.md#reply-during-a-rails-import), PostgreSQL assigned the guest’s ID before the discussion trigger could advance the revision. The importer already held the revision and took the next 25 IDs. The guest committed last. Refreshing the page still showed the importer’s replies. The guest’s text was on the earlier page.

**What if the comment updates its parent?** [Fizzy](https://github.com/basecamp/fizzy/blob/64df0b6fdd348923989161c127be383ab020779c/app/models/comment.rb#L4) uses `touch: true`. In a separate trial on PostgreSQL 18.7 we added that association to an Active Record 8.1.4.1 model on the blog’s tables. Pause after creating a comment. Submit a guest reply and wait for it to block in the insert. Let Rails finish. Its timestamp update needed the post held by Tram. [PostgreSQL broke the cycle](https://www.postgresql.org/docs/18/explicit-locking.html#LOCKING-DEADLOCKS). In our run the guest got 500 with no reply, receipt or mail. [Resubmitting the same form](REFERENCE.md#retry-a-guest-reply) twice saved one reply and queued one message. When Tram held the post first, PostgreSQL aborted Rails instead.

**Changing the order helped.** In Rails, [lock and reload](https://api.rubyonrails.org/v8.1.4.1/classes/ActiveRecord/Locking/Pessimistic.html#method-i-with_lock) before the first insert. Check `replies_closed` inside `post.with_lock`. Checking just before the block admitted a reply after the author closed the discussion. The locked check saw the closure. With the parent locked first, both orders of the single-reply trial completed and a guest following the import landed on the current page.

Ordering alone leaves decisions about timestamps, receipts, retries and mail. Drain the old writer before switching and before switching back. A later [import](#d176-import-a-discussion-in-batches) can still move an accepted reply into history. See sections 4, 5 and 13.

## D187. Check app migrations in the deployed blog

**Give the operator a command before sending traffic.** [Test Track](https://github.com/tramhq/test-track/blob/c53c960a32ced7de708101a3701bcdfd22136cdcdf3f8a6d213118bc7afe4d98/findings/upstream.md#friction-with-no-request-yet) saw builds start with a migration missing. A fresh maintainer deployed the blog on a SQLite database from just before reply receipts. Opening a story returned 200. Submitting its form gave 500 and saved no comment. The task allowed only the deployed binary and data at runtime. As with [Rails’ pending migration task](https://github.com/rails/rails/blob/v8.1.4.1/activerecord/lib/active_record/railties/databases.rake#L305-L321), give deployment a failing exit code.

**Keep [startup](#d107-stop-an-older-build-before-it-migrates) independent.** A strict check before writing blocked a working rollback after adding a title index. The maintainer read the tracker directly to accept a later additive migration. On SQLite and PostgreSQL we tried an index that required unique titles instead. That looser check passed. Another author could no longer publish *Station*. Removing just the record on a disposable copy fooled even an exact history comparison.

Use [`./blog migrate --check`](REFERENCE.md#check-the-deployed-blogs-migration-records) explicitly for a forward deployment. Reuse [the existing reader](#d111-inspect-migration-status-in-a-broken-app). It refuses extra app versions and returns the pending registrations in order. An interrupted installer left all app versions recorded but the jobs table absent on both engines. Rerunning the migration restored it. Require a successful migration. Rehearse a real write before relying on a rollback.

**Could Goose do this?** In a separate trial on SQLite and PostgreSQL, [Goose v3.30.2](https://pkg.go.dev/github.com/pressly/goose/v3@v3.30.2#Provider.HasPending) handled its own numeric history. On an empty writable database `Provider.Status` installed version zero. With 11 and 12 applied and only 11 registered, `HasPending` returned false. The lower-level store read existing Goose records without that setup. Keep that option for a team adopting Tram from Goose. Tram already has the string comparison and target checks this command needs. See sections 4, 6 and 13.

## D188. Check the app in the Go workspace

**One migration went missing.** From a disposable checkout of [an earlier CLI](https://github.com/tramhq/tram/commit/9c17d6c287c3a678082311da640486ad6b70396c), copy `blog` to `old`. Move `old/db/migrate/2026121401_reply_receipts.go` out of the copy. Unset `GOWORK` in this shell. Create a workspace with `go work init ./old` at the repository root. Run `export DATABASE_URL="$PWD/empty.sqlite3"` and `touch "$DATABASE_URL"` to make a new empty SQLite file. Both copies use the module name `example.com/blog`.

`go -C blog env GOMOD` named the right file. `go -C blog tool tram db:status` exited successfully and reported 12 pending migrations. It [imported](cmd/tram/status.go) the other copy’s registrations. `GOWORK=off go -C blog tool tram db:status` reported all 13. In a separate test, Go rejected `db:migrate` before either migration program ran.

**Ask Go about [the active workspace](https://go.dev/ref/mod#workspaces).** Extend the [app root check](#d163-run-app-commands-from-the-module-root). Match the folder and the module path Tram reads from `go.mod` on one line of [the main module list](https://pkg.go.dev/cmd/go#hdr-List_packages_or_modules). Comparing files through a symlink could accept a folder Go rejected. Parsing `go.work` with [x/mod](https://pkg.go.dev/golang.org/x/mod/modfile#ParseWork) missed an overlay. Matching just the directory let an [overlay on the module name](cmd/tram/main_test.go) bring back the wrong 12 migrations.

**Check once at startup.** Keep help, routes and app creation independent. With `GOWORK=off`, skip both lookups. Otherwise ask `go env GOWORK` first. Outside a workspace the installed CLI could still regenerate with an unfinished `go.mod`. Always running `go list` lost that recovery. [Trying the alternatives](DEV_LOOP.md#checking-the-active-go-workspace) cost time at startup. A workspace can still deliberately change versions or select an older CLI without this check. Go can update `go.work.sum` before Tram even starts.

**What about typing just `tram`?** A [previous executable](https://github.com/tramhq/tram/commit/7ecde694adb97a70bc272eeed1f4463cb93c98f6) regenerated an [upgraded app](https://github.com/tramhq/tram/commit/2e1068e14aad26b5dee1f8030b589a84601d62c6) without error. The app built. A controller test could no longer find `NewWithSQLCounts`. The pinned tool detected and repaired the change. We tried handing off from the installed CLI to Go. Two commands named `tram` competed for the same install path. Looking up the running executable on `PATH` could loop through a symlink. Comparing it with `go tool -n` silently overrode an explicit `go tool -modfile` choice. Keep [app commands pinned](REFERENCE.md#start-from-an-empty-directory) while the installation question stays open.

## D189. Leave room for the replacement

**Budget for every process alive at once.** A blog with two [one-connection pools](#d167-keep-two-pages-readable-while-replies-wait) needs room for up to eight connections during a three-to-four rollout. Four old copies plus their replacement can need ten. Include workers, other applications and operators in the count. [GitLab](https://docs.gitlab.com/administration/postgresql/tune/) counts connection demand across its processes and pools even when the pools go to the same database.

**Try to exceed the budget.** In a separate trial on PostgreSQL 18.7 we gave the blog eight slots. Twelve connections minus three [reserved](https://www.postgresql.org/docs/18/runtime-config-connection.html) and one editor left eight for the application role. We checked that its ninth connection failed. Keep the digest enabled, SMTP off, and hold a title correction open. Submit eight replies to that story across one, two or four copies. With the usual blog, requests for the other story returned 500 on every copy. A replacement exited before serving. Even after the replies finished, four copies could keep eight idle connections. Retiring one let the next start.

**Separate the reads.** On three old copies with [two shared connections](https://go.dev/doc/database/manage-connections) each, requests on all three missed two seconds. The fourth started and served its pages. Reserving one of the two for story and list pages let all four serve them. An unrelated write still timed out. Limiting each copy to one waiting writer per discussion in Go let that write through until a second story was locked. Using `NOWAIT` rejected seven of eight replies in a burst **without** an editor.

**Where the write lands matters.** With one reader and one writer per process, each original writer waits on Busy. The fourth writer is free. [Submit to Quiet on that copy](REFERENCE.md#start-a-fourth-copy-while-replies-wait) and check its reply, receipt and queued mail before the editor commits. Reading a page proves less, and checking only after the edit would hide the wait. This says nothing about a request sent to a random copy.

Keep this an [app exercise](REFERENCE.md#start-a-fourth-copy-while-replies-wait). A pool limit applies separately in every process. Neither the number of requests nor a sample of idle connections tells you the maximum demand. No new server setting. See sections 4, 5 and 13.

## D190. Take a ready job past a busy schedule

**A worker reported an empty queue with a reply waiting.** On PostgreSQL 18.7 one process ran a digest. A second added a weekly review. Its [installer](jobs/cron.go) locked an earlier archive schedule before waiting on the digest. The first process had a spare worker, an archive ready to run and a later reply notification. Three polls found the archive, failed to lock its schedule and stopped. Canceling the installer let both jobs finish while the digest was still running.

**The job row and its schedule can block separately.** [Solid Queue](https://github.com/rails/solid_queue/blob/b9c646a8486ef3e76f70919568cac070276da0e1/app/models/solid_queue/ready_execution.rb#L27-L37) locks ready executions in order. Tram also checks [which version can run the job](#d124-retire-a-schedule-after-the-last-accepted-run). Keep the [ordered claim](#d125-leave-another-versions-jobs-in-place) and transaction. If the schedule check finds no available matching row on PostgreSQL, roll back before looking for another job. Other database errors still stop the poll. A single skipped name can account for thousands of earlier jobs.

**Check the other registrations together.** Repeating the claim once per busy name took 715 ms for three polls with 128 schedules held. The [worker](jobs/worker.go) now checks which schedules it can share with [`SKIP LOCKED`](https://www.postgresql.org/docs/18/sql-select.html#SQL-FOR-UPDATE-SHARE), then releases those locks. Exclude unavailable names for this poll only. Recheck the winner inside the next transaction under the original deadline. The three polls took 12 ms. With 25,001 runs on the first held schedule and 35 other locked job rows, a free worker reached the next job in 15 ms in each of two trials. The reply in the deployment trial committed on the first spare poll.

**Cost.** The extra query can briefly delay an installer or make a clock skip a turn. A newly released name can wait for the next poll. No extra query on ordinary claims or idle polls. SQLite keeps its single writer. [Run both cases](REFERENCE.md#keep-unrelated-schedules-moving). Rebuild the workers. No migration. An old worker can still stop early and a new installation can still wait. See sections 4, 5 and 13.

## D191. Add a weekly report during the digest

**A new job kept the next copy from serving.** In two blog executables on PostgreSQL 18.7 we paused the old digest after queuing its email, before commit. The replacement added one registration.

```go
jobs.Cron("0 9 * * 1", blogjobs.WeeklyReport)
```

TCP connected. Opening a story and posting a comment to another story each timed out after two seconds without headers. The blog printed `Listening` only after we released the digest. [A spare worker](#d190-take-a-ready-job-past-a-busy-schedule) can do other work but cannot start that server.

**Keep one ordered transaction.** For an [unchanged restart](#d166-start-another-copy-during-a-job) keep the single snapshot. When even one registration changed, PostgreSQL [locked the matching rows too](https://www.postgresql.org/docs/18/sql-insert.html). On a partial match the [installer](jobs/cron.go) now takes a [shared lock](https://www.postgresql.org/docs/18/explicit-locking.html#LOCKING-ROWS) on each matching registration in name order. Running handlers can share the row. Use the original insert or update for the others.

**Why lock a match?** Start with two daily jobs. One deployment changes the first to hourly, another changes the second. Each requests that the other stay daily. Skipping matches without locking them let both jobs end up hourly. Protecting just the key did too. The [test](jobs/install_test.go) tries to take the lock needed to edit an earlier registration before installing the weekly report.

**Check a real response.** With shared locks the new process served the story in 5 ms and redirected the post in 4 ms during the digest. Stopping an installer before commit left the weekly job absent. After restart and replay we found one reply and one receipt. These were separate local trials with no SMTP delivery.

**Limits.** A shared lock can still delay an unrelated clock while a different registration waits. Rechecking every name at the end and retrying conflicts avoided that delay in one trial at the cost of a second installation path. Keep the simpler transaction. An actual edit to the running job can still wait. SQLite still needs its writer for additions.

**Test the restored jobs too.** An installation can now add a job even when an extra PostgreSQL `NOT VALID` constraint on an existing digest would reject its next clock update. Unchanged restarts already missed that case. Both versions also accepted a damaged table with a null expression and left the digest unable to run. Keep [the original constraints](jobs/schema.go) and test a real deadline. Rebuild without a migration. [Repeat the check](REFERENCE.md#start-another-copy-during-a-job). See sections 4, 5 and 13.

## D192. Keep the promise made to a queued job

**Which label did the press print?** Print 7 is *Moon*. Folio 7 is *Tides*. On SQLite and PostgreSQL an old app accepted a request for print 7. A new executable picked it up and printed *Tides*. It committed the label and cleared the job. Switching back left *Moon* missing.

**Keep the name for the same work.** [Go checks the call](jobs/id.go) to `PerformLater`. Switching from `PrintID` to `FolioID` caught an unchanged caller. Updating the caller let both versions store `make_label:i64` and `7`. Mixing producers left two indistinguishable runs. One worker printed *Moon* twice. In another trial the other printed *Tides* twice. Once mixed, those rows alone cannot tell us how to repair the labels.

**Test the result.** Keeping the lookup and renaming `PrintID` to `ImpressionID` worked. Changing only the lookup printed the wrong label. Storing the Go type name would object to the first change and miss the second. [Rails’ GlobalID](https://github.com/rails/globalid/blob/8b494c0a9119550b07ce6065519828162ea43214/README.md#naming-models-by-polymorphic_name) can use a stable record name across a class rename. Tram already has a stable name for the work. Keep [D165’s representation](#d165-queue-work-for-one-record). Add [an example that checks the label](REFERENCE.md#check-a-job-left-by-the-previous-version) and explain the limit on [the durable name](jobs/job.go). No new app configuration, runtime query or migration.

[D230](#d230-test-the-worker-the-app-registers) adds a check against the app’s schedules.

Even one binary had a print producer and a folio handler under the same name. [The test helper](apptest/jobs.go) ran the handler the test supplied and produced *Moon*. The registered worker produced *Tides*. Use one definition in both places. Keep an independent example of old work in the app tests and try a real worker before retiring the old one.

**Switch back.** With a separate name a failed folio run still counted during drain. The old build left it pending. Restarting the folio drain finished it. On PostgreSQL a producer paused before commit let a drain report zero. The job arrived afterward. [Finish open transactions first](REFERENCE.md#retire-the-daily-digest). Restarting with `OnDemand` accepts new runs again. See sections 2, 5 and 13.

## D193. Keep an open form from deciding for the user

[Try the same fields with a different question](#d219-keep-the-number-of-seats-in-an-open-reservation).

**Zero can be a choice.** A musician enters a signed shift in beats. Zero means play on the beat. An earlier app took only a cue’s label. A new table used `t.Integer("beats").Null(false)`. An existing table gained `m.AddInteger("cues", "beats")`. On both engines the first model route rejected missing and blank inputs with 400. The second saved zero and redirected. Both accepted `0`, `+12` and `-3`. An inherited label-only test still passed while the page called an old submission a confirmed zero. Generation was current.

**Keep [the optional estimate](#d79-let-an-editor-supply-a-reading-time).** A blank reading time should still hide the estimate. Tram knows the column default. Only the app knows whether absence means “no estimate” or “no decision yet”. A test derived from the default would miss the lost decision. [Submit the old form](REFERENCE.md#check-a-form-across-a-deployment) and compare the saved record and the page with what the user chose.

**Keep old writers working.** In a two-build trial on SQLite and PostgreSQL, a required field in the new action stopped an old tab confirming zero. It still left earlier rows and writes by the old server indistinguishable from a confirmed zero. Add a false-by-default flag before the first confirmation. Set it only in the action that sees one valid answer. No flag is needed if the stored distinction never matters. A later migration cannot tell which past zeros were deliberate.

**Also try the other direction.** After a rollback a new tab sent `9` to the old address. The server redirected and saved zero. A separate submission address got 404 and saved nothing there. An old tab reaching the new server got its label back with a 422 and a prompt. Resubmitting to the new address saved a single confirmed −8. The [checked example](internal/project/open_form_test.go) keeps the earlier address open for unconfirmed cues instead. Route the new address to compatible builds for as long as someone can submit the new form. An error avoids a false success but can still cost a draft.

**Check the effect after each request.** In a [print shop](#d192-keep-the-promise-made-to-a-queued-job) we gave folios a separate job name but kept `POST /queue/8`. The print drain reached zero. An open *Label Sun* form then got 202 and printed *Dunes*. The folio drain reached zero. After rollback, *Label Dunes* got 202 and printed *Sun*. Giving folios their own URL returned 404 on the wrong server and queued nothing. We resubmitted each form once to its intended server. Both trials ended with exactly the same four labels. A final inventory would have missed both mistakes.

**Keep accepting the old form until you retire it.** With two servers running, a print request reached the right server and still got 409. The other server had already started draining the print job. Keeping both jobs `OnDemand` let each form queue the right label. [Start the drain](REFERENCE.md#retire-the-daily-digest) once the old producers have stopped and their transactions have finished.

**Keep the change in the app.** An independent maintainer found the separate [controller form](#d179-give-a-form-its-own-fields) and the flag from a scaffold, the app guide and Go docs. Parsing just the first string in another trial let `0` followed by `9` count as zero. Use [FormInt64](app/http.go) with the full body. Explain the choice at [AddInteger](db/table.go) and [in the starter](internal/project/starter/README.md.tmpl). A first example named the migration `timing`. It passed but blocked the next generated migration. Using [the app’s CLI](#d119-add-a-column-after-the-migrations-the-app-registered) let a later addition work. Keep the default and the public API. See sections 2, 5 and 13.

## D194. Find out why a reply is waiting

**Confirmed in the blog.** The [oldest transaction](REFERENCE.md#find-out-why-a-reply-is-waiting) is innocent. The reader gets a reply while it stays open. [Counting calls](#d149-count-sql-calls-for-the-whole-request) misses a long pause between two short updates. Check the actual [blocking sessions](https://www.postgresql.org/docs/18/functions-info.html#FUNCTIONS-INFO-SESSION) for that reader on PostgreSQL. On SQLite a job can occupy the only connection. To reproduce a misleading sample, start a ping on that pool and pause the POST for 1.5 seconds just after setting `posting` in [the test server](blog/testdata/pressure/job_wait_test.go). The pool shows a wait while the POST is still outside the router.

**Keep three times separate.** A caller can wait for a pool connection, the driver can wait to start a transaction, and an open transaction can sit idle. In a separate two-second trial each observed job update took under a millisecond. SQLite’s [pool counters](https://pkg.go.dev/database/sql#DBStats) added up to four seconds across two waiters. The reply spent about 4 ms in its transaction. Another SQLite writer spent 107 ms starting a transaction it held for 30 µs. On PostgreSQL the reply spent about two seconds inside its transaction. These figures come from a single local run.

**One diagnostic for the SQLite ambiguity.** In a separate Go 1.27.5 trial, [label the POST](https://pkg.go.dev/runtime/pprof#Do) and take one goroutine profile in memory during the wait. The ping inherited the same label. In the real submission the connection request came through the comments controller and `BeginTx` on the same stack. In the control it came through `PingContext`. Capturing and checking one profile took 0.56 ms for the reply and 0.49 ms for the ping. A cold replay took 2.20 ms and 0.61 ms. Keep profiles out of the output. Function names, inlining and sampling time can change. A missing match means unknown. Do not build a monitoring contract on stack text.

**Follow the transaction to its end.** Rails exposes [start and finish events](https://guides.rubyonrails.org/active_support_instrumentation.html#start-transaction-active-record). In a disposable blog, [sqlmw](https://pkg.go.dev/github.com/ngrok/sqlmw@v0.0.0-20261207193949-5f8ca90b7d7e) carried a start time from a successful `ConnBeginTx` through `TxCommit` or `TxRollback`. The [worker](jobs/worker.go) undid a failed handler’s changes at a savepoint and committed the retry. Report those outcomes separately. After a simulated lost acknowledgement the outcome was unknown to the caller. Another connection found the committed change.

**Check the scope.** The job did not receive the library’s transaction context. Our trial matched calls by driver connection and used fixed labels. Removing one label preserved both writes but lost an observation. Compare events with independent effects. Keep SQL, arguments and raw errors out of the output. With observation off and on, five cache reads ran the loader three times. Both reads in the transaction bypassed the warm entry. Rollback kept the private change out.

**Open before stabilizing database setup.** [D202](#observe-a-transaction-in-progress) tests cancellation, a reused statement and reconnect. The trial here replaced the pool before use, repeated SQLite settings and looked up the session before each PostgreSQL transaction. PostgreSQL array conversion worked. SQLite’s [connection limit lookup](apptest/sql_test.go) broke. Before committing to an API, show how a team can install and remove an observer at startup, keep the real Go pool and transaction types and preserve driver behavior. Carry the identity of the work from the request for a connection through the final outcome. Keep the rule out of generated files. No new dependency, hook or setup step for a new app.

**How to evaluate a read adapter.** [Apply these checks to a delayed standby](#d200-see-the-reply-on-the-first-page). [Two routers](#d167-keep-two-pages-readable-while-replies-wait) can use the same database. Test permission, destination and freshness separately. Try a forbidden write. Identify the actual destination of a cold read using distinct records or an independent session check. Delay copying a new reply and follow the redirect through another server with cold and warm caches. Can the reader see what they just saved? Switch back, delete the adapter and rerun the same checks with the same controllers and models. See sections 1, 4, 6 and 13 and invariants 2, 5, 6 and 9.

## D195. Share one title rule with an importer

**Keep the small app simple.** [Two desks](REFERENCE.md#share-a-rule-with-an-import-preview) needed the same check. A maintainer used one private Go function in `app/models`. Both forms worked. In the 128-resource journal that edit also rebuilt all 128 resource views. [More than two seconds](DEV_LOOP.md#editing-a-shared-title-rule) passed before the new error appeared.

**A second program changes the choice.** The importer needs a reason to reject a story, independent of the web framework. Let [`press.Problem`](internal/check/testdata/editions/blog/app/models/press/validation.go) choose the first problem. Keep the title rule private. Both model methods use [one adapter](internal/check/testdata/editions/blog/app/models/internal/editorial/story.go) to return `db.Invalid`. The preview builds without the web or database packages. The check uses [Go’s package list](https://pkg.go.dev/cmd/go#hdr-List_packages_or_modules) to verify that boundary and compares each program’s answers with expected results. A change reaches each executable when it is rebuilt.

**Do not generate the extra packages.** The measured app grew from three files to six for the rule, date formatting and their callers. Putting the explanation on the public function still led Go to compile all 128 views. [Go includes imported package output in the build key](https://go.dev/src/cmd/go/internal/work/exec.go). This layout gives us a smaller place to work, with no guarantee that future edits will stay there. [D172](#d172-change-one-model-in-a-large-app) remains open. See sections 2, 5, 6 and 13 and invariants 2, 8 and 9.

## D196. Run the app’s command by name

**Update [D57](#start-without-a-checkout) and [D188](#d188-check-the-app-in-the-go-workspace).** Use one install path. `tram new blog` starts an app with the installed version. In that app, `tram generate` asks Go to run `github.com/tramhq/tram/cmd/tram`. A maintainer with just Go can still run `go tool tram generate`. Creation and help work without reading the app. Use `go tool tram --help` to see the app’s commands.

The difference matters after an upgrade. On [7fcfbdc](https://github.com/tramhq/tram/commit/7fcfbdc5a30a718ea5f36817724093830586ec2d) an [older generator](https://github.com/tramhq/tram/commit/7ecde694adb97a70bc272eeed1f4463cb93c98f6) silently removed `NewWithSQLCounts`. In a disposable copy, keep that older generator in the installation and put the new one in the app. The [new command](cmd/tram/main.go) restored the helper by name. An explicit path to the installed generator removed it again.

**Keep explicit choices.** The [Rails launcher](https://github.com/rails/rails/blob/main/railties/lib/rails/app_loader.rb) can find an app in a parent folder. Tram keeps the current folder, including the meaning of a relative database path. On Linux, a program called with the name `tram` in [its first argument](https://pkg.go.dev/os#Args) asks Go to choose. This worked in Bash and Dash. A path already chooses a program. [Go runs the tool by path](https://go.dev/src/cmd/go/internal/tool/tool.go), so the app avoids a second lookup. A wrapper that expands the name into a path will run that exact binary. In automation, prefer `go tool tram`.

**Require the app to opt in.** [Go shares tool declarations across a workspace](https://go.dev/ref/mod#go-mod-file-tool). Remove the local directive and a sibling can still supply the tool. In a workspace with an older replacement this silently removed the helper again. Use the [module parser](https://pkg.go.dev/golang.org/x/mod/modfile) already in the CLI to check for the local declaration. Go still selects the version, including replacements. If it cannot run the tool, stop. Never retry with the installation. A local directive cannot protect against an outdated workspace. [Check what Go selected](REFERENCE.md#check-which-copy-go-selected) before regenerating.

The [test](cmd/tram/tool_test.go) makes the two tools write different Dockerfiles. It would catch a stale write, an ignored `go tool -modfile` choice or a borrowed directive. [Compare startup costs](DEV_LOOP.md#choosing-the-apps-command). See sections 3, 5 and 13 and invariant 3.

## D197. Add payments after paging invoices

**Update [D143](#d143-keep-a-child-form-with-its-own-page).** A maintainer passed `models.InvoicePage` to the account view in place of `[]models.Invoice`. The next scaffold refused to add payments. Temporarily restoring the old type and changing it back afterwards worked, but left the app broken between steps.

The [scaffold](internal/generate/connect.go) needs to know where to append the next argument. Keep the parent and call checks. For each existing collection, accept its original slice or a single exported name from `models`. Preserve those arguments byte for byte. This uses Go’s identifier checks and leaves grouped parameters, pointers and other custom declarations alone. The [generator tests](internal/generate/scaffold_test.go) add a third child and verify refusals leave the app unchanged. The tool checks the shape of the call. Go checks the types. [Try it in the shop](REFERENCE.md#add-payments-after-paging-invoices).

**Why change the type?** In a generated [billing app](REFERENCE.md#scaffold-an-invoice), one account had five invoices and another had 4,995. Opening the busy account, reading its invoices and submitting an invalid status all took two SQL calls each. Every response still included 4,995 invoices. On SQLite the account page weighed 631,200 bytes.

A maintainer used [an app query](#d160-read-one-page-of-invoices) to return up to 21 rows. A Go value carried 20 invoices and the number for the older link. The same account page fell to 5,591 bytes. The other account grew from 3,557 to 3,617 bytes. These are uncompressed response sizes for the sampled text. The query count stayed the same.

**Keep the window in the app.** The save redirected to a list starting at the saved invoice. It remained visible after another 21 inserts. Using the spare row as the upper bound of the next page still [skipped an invoice](#d160-read-one-page-of-invoices) that joined between reads. The shop used positive integer IDs. The older link included IDs up to the last displayed number minus one. A financial list and a discussion can need different behavior. [Fizzy renders a conversation in order](https://github.com/basecamp/fizzy/blob/e1768522fab84f73d1c5877b3a0ad9667f9f7175/app/views/cards/_messages.html.erb) and [inserts the new comment before its form](https://github.com/basecamp/fizzy/blob/e1768522fab84f73d1c5877b3a0ad9667f9f7175/app/views/cards/comments/create.turbo_stream.erb). Keep the [starter](internal/generate/seed/controller.tmpl) simple. It still reads all rows. See sections 3, 5 and 13 and invariants 2 and 3.

## D198. Read one receipt during two MySQL retries

**Extend [the handoff trial](#retry-the-same-form-in-the-other-application).** A guest submitted one reply. While the first writer held the receipt, two Go writers tried the same form number. One repeated the text and one changed it. After the first writer committed, both inserts reported a duplicate. Asking for `FOR UPDATE` to compare the inputs deadlocked one reader in 20 of 20 trials on MySQL 8.4.13. This also happened without a prior snapshot. No reply was lost.

**Read the winner under a shared lock.** InnoDB [takes a shared lock on a duplicate record](https://dev.mysql.com/doc/refman/8.4/en/innodb-locks-set.html). Both writers can keep that lock. Neither needs to update the receipt. A plain read missed it in both older snapshots. [`FOR SHARE`](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking-reads.html) saw the commit and let both compare the original values in all 20 trials. [A Rails report](https://github.com/rails/rails/issues/54281) led us here. [Active Record 8.1.4.1](https://github.com/rails/rails/blob/v8.1.4.1/activerecord/lib/active_record/connection_adapters/abstract_mysql_adapter.rb#L202-L210) already uses this read for `create_or_find_by!` on MySQL 8.4.

[Run the check](internal/check/testdata/mysql/#retry-a-guest-reply-across-the-handoff). It holds both duplicate transactions open and checks the reads in turn. It needs no particular deadlock victim. When the first writer **rolled back** in a separate trial, one of two matching retries could deadlock at the insert itself. Changing the read cannot help there. Keep this choice local to the experiment. It has no earlier lock on the post, no automatic retry and no Aurora result. See sections 9 and 13 and invariant 6.

## D199. Retry each field the form accepts

**Extend [the guest receipt](#d150-keep-one-guest-reply-when-the-redirect-is-lost).** In a trial a maintainer added a signature field to guest replies. The form accepted it, the database saved it and the discussion showed it. The existing retry tests still passed. A guest signed “Lark” and retried as “Finch” with the same words and form ID. The blog redirected as if it had accepted the change. The receipt still compared only the body.

**Use the app’s own [list of accepted fields](blog/config/routes.go).** The [controller test](blog/app/controllers/reply_receipt_test.go) uses two distinct nonempty values per field. It repeats a submission, changes one value at a time and checks each edit on a fresh form. A maintainer can [try the failure](REFERENCE.md#check-a-new-reply-field) before changing the receipt. The path and the form ID are checked separately. Fields read directly through `ctx.Form()` still need their own cases.

**Why two nonempty values?** Our first test changed an unsigned reply to a signed one. A receipt that compared only the presence of a signature passed. An independent maintainer changed “Ada” to “Grace” and the server silently kept “Ada” on both databases. Refusing every signed retry failed on the second submission of the same value.

**Why check the form?** In a [billing app](REFERENCE.md#wait-for-an-invoice-to-appear), an optional memo changed how the shop recognized an invoice. A [Go struct conversion](https://go.dev/ref/spec#Conversions) caught the extra field in `InvoiceParams` at compile time, before the form accepted it. Encoding the whole value as JSON preserved the new field but automatically retained every future field too. An older decoder ignored the memo. Checking `Permit` let the column land first. When we accepted memos, it caught both the missing example and the lost change on SQLite and PostgreSQL.

**Keep the decision in the app.** Compare the exact submitted text for the blog. In the shop `+0001250` and `1250` meant the same amount. When we ran the old shop against the upgraded PostgreSQL database, it accepted a changed memo with a redirect and ignored the change. [Plan for earlier writers](#d193-keep-an-open-form-from-deciding-for-the-user) before accepting new values. No new generated code, dependency or runtime work. See sections 2, 4 and 13 and invariants 2 and 9.

## D200. See the reply on the first page

**Use the same primary for the two pools.** [D167](#d167-keep-two-pages-readable-while-replies-wait) reserves a connection for the story and index. [D194](#d194-find-out-why-a-reply-is-waiting) asks whether we can change the source of those pages. A guest sent a reply to one copy of the blog. Another copy returned HTTP 200 without it, even with an empty cache. The first live message from the writer supplied the reply but left a corrected heading out of date. We checked the HTML and WebSocket message separately.

**Try the wrong source.** In a disposable PostgreSQL 18.7 pair we gave the page reader only SELECT on the app tables. On the physical standby [pause replay](https://www.postgresql.org/docs/18/functions-admin.html#FUNCTIONS-RECOVERY-CONTROL), wait for `pg_get_wal_replay_pause_state()` to say `paused`, then accept a new reply on the primary. Sample `pg_current_wal_insert_lsn()` there. Wait for `pg_last_wal_receive_lsn()` on the standby to reach that position and check that replay is still behind. Identify the serving connection from each server’s statement log. Neither the first visit nor a return visit showed the reply. Resume replay and wait for the standby to apply the change. Both pages recovered without clearing the cache.

**Select a role when connecting.** On the [reader URL](REFERENCE.md#read-a-story-while-replies-wait) use [`target_session_attrs=primary`](https://pkg.go.dev/github.com/lib/pq@v1.12.3#TargetSessionAttrs). We pointed the same local socket path at the standby while holding a connection to the primary. The pool refused a second connection there. With `read-only` or no constraint it opened the new connection and returned old data. With `read-write` even the intended reader failed. An unrelated primary with the same database name passed the role check. Verify the destination separately. [Check the constraint and read-only default](db/reader_test.go) on a writable server.

**Cost of the alternative.** [Rails](https://guides.rubyonrails.org/active_record_multiple_databases.html#activating-automatic-role-switching) lets a session keep reading from the writer for a time. A pause can outlast the delay. [GitLab](https://docs.gitlab.com/development/database/load_balancing/) tracks when replicas catch up. A trial comparing log positions before every GET and using the primary during lag showed the reply. It took another pool, router and cache. SQL statements rose from five to seven on a changed story and three to five on a repeat. Stopping the standby after the comparison produced a 500. Removing the extra router and returning to one primary kept the reply visible with the original query counts. No automatic fallback, failover or replica guarantee. See sections 4, 6 and 13 and invariants 4 and 9.

## D201. Test one controller package

See [D211](#d211-edit-a-form-on-one-desk) for a save that still recompiled the full router.

**Extend [the export exercise](#d134-test-the-monthly-export-in-isolation) to HTTP.** A draft edit stopped the test of a public archive that needed just three columns. Moving the archive action to a package and leaving a Go alias in `app/controllers` still built drafts through the app’s `apptest`. [Shopify found dependencies by running tests in isolation](https://shopify.engineering/a-packwerk-retrospective). [A Rails engine can have its own test application](https://guides.rubyonrails.org/engines.html#testing-an-engine). We can run one registration with the existing Go test helper.

**Keep the controller choice with the route.** In the [earlier split](#d172-change-one-model-in-a-large-app) a maintainer had to search for the new location. `tram routes` now lists `app/controllers/history.ArchivesController.Show`. A test using the right URL pattern on its own router still expected 404 for `.html` after the real action started serving it. A generated callback shared the parsing but required an exact method type and broke [a working variadic action](internal/generate/export_test.go). The test also picked the right method while a production wrapper exchanged year and month. The first real request returned 404.

**[Name the controller package](REFERENCE.md#test-the-archive-page-while-another-controller-is-broken) when a feature needs it.** Both routers now call the same Go function to choose the controller and register the action. Keep [the full check](blog/internal/router/routes_test.go) for other routes and how they fit together. On a prototype a fresh maintainer used the app guide and route list to serve `/archive/2024/02` with or without `.html` and a trailing slash. With drafts broken, they found `HTMLAliases` via `go doc github.com/tramhq/tram/route.Resource` and added `Cache-Control: no-store`. Updating the full router’s count of registrations still took a look at the generated Go. After repairing drafts, we checked edits and withdrawals at all four addresses through both routers on SQLite and PostgreSQL. The blog still serves just the original archive address.

**[Keep the aliases](#d142-keep-the-router-when-only-a-controller-body-changes) for each package.** With one direct import of 128 related controllers, [all five heading edits](DEV_LOOP.md#timing-controller-packages) missed a second. Go recompiled the registration even though its calls hadn’t changed. One [generated alias file](blog/internal/router/history/internal/controllers/aliases_gen.go) alongside each package’s registration kept all five under a second. The registration still calls the real Go method.

**An old test can pass.** When the archive moved again, a leftover registration still served the old page in a test. The real app returned 404. An earlier generator rejected the new field, but accepted the old route map and left the new file in place. Check generated output first. After generation, a router that names a package or resource absent from the generated paths must fail to compile. No extra registration file or declaration in a new app. See sections 2, 4, 6 and 13 and invariants 1, 3, 8 and 9.

## D202. Keep one connection configuration per pool

**A successful read of the wrong story.** Open a pool with [`PGOPTIONS`](https://www.postgresql.org/docs/18/libpq-envars.html) setting the [schema search path](https://www.postgresql.org/docs/18/ddl-schemas.html#DDL-SCHEMAS-PATH). Two schemas each have story 1. In the same process change the default to the second schema. On [the old build](https://github.com/tramhq/tram/commit/ddb27f2fae4364e31bc93b50263f485d5b8666b9) one connection could still see the first title while another in the same pool saw the second. After closing the idle connections we got the second title again. Both ordinary and counted tests did this. An explicit `search_path` in the URL kept both reads on the first story.

**Choose at open.** [The driver](https://github.com/lib/pq/blob/v1.12.3/conn.go) parsed connection defaults for each new physical connection. [The reader](db/reader.go) already held on to the configuration. Give [the writer](db/db.go) and [the test counter](apptest/sql_driver.go) the same setup. Use [Go’s connector](https://pkg.go.dev/database/sql#OpenDB) with [pq](https://pkg.go.dev/github.com/lib/pq@v1.12.3#NewConnector) and [SQLite](https://pkg.go.dev/modernc.org/sqlite@v1.64.0#NewConnector). Wrap the configured connector only for counted tests. This removes an empty lookup pool and the counter’s rejection of drivers with `OpenConnector`. The [MySQL exercise](internal/check/testdata/mysql/reply_test.go) also uses a connector. MySQL remains unsupported.

**Upgrade.** Rebuild. A process that changes `PGOPTIONS` for future connections must [open a new pool](REFERENCE.md#keep-the-same-startup-options-on-reconnect). The connector also passes the connection context to the driver. A canceled PostgreSQL dial in a private trial stopped before connecting. This says nothing about the server behind a hostname or a later `SET`. Keep [destination, permissions and freshness](#d200-see-the-reply-on-the-first-page) separate.

### Observe a transaction in progress

[Continues the waiting reply](#d194-find-out-why-a-reply-is-waiting). In a private [blog trial](https://github.com/tramhq/tram/commit/f6da08577db68ebfba1fe49ab0a48db56067b0c1), SQLite pool statistics added up to two seconds of wait across two callers during a one-second pause. The guest spent about one second getting a connection. On PostgreSQL the guest’s transaction had already started. We checked the job’s session among its blockers. Time before the driver begins includes opening and resetting a connection and retries. A label like “acquiring” alone cannot prove a queue delay.

[otelsql v0.44.0](https://pkg.go.dev/github.com/XSAM/otelsql@v0.44.0) observed a known call on each database. With every span sampled, canceling a transaction request while the only connection was occupied produced no span. The wrapper also hid the connection needed by [SQLite’s limit check](https://pkg.go.dev/modernc.org/sqlite@v1.64.0#Limit). A private recorder starting at `Database.BeginTx` saw the cancellation and a retry on a bad connection. It missed direct calls on `*sql.DB` and `*sql.Conn`, including the path used for [a SQLite snapshot](app/transaction.go). It repeated about 130 lines of driver adaptation and kept every attempt. Keep both approaches out of production defaults.

**Prepare once, use twice.** Prepare the second job update on the pool before either transaction. [Go can reuse the statement](https://pkg.go.dev/database/sql#Tx.StmtContext). Taking the current transaction at prepare time counted one update when both writes landed. Looking it up on execution counted two in each job. The second handler failed. Its updates rolled back while the worker committed the retry. Check [attempts](apptest/sql_test.go) and stored results separately. Dropping the prepared count and doubling the direct count fooled this test on both engines. The transaction and request checks each caught it. The private recorders kept SQL, values and raw errors out of observations. With measurement off and on, five cache reads each ran the loader three times, including two reads in a transaction.

[Like Rails](https://guides.rubyonrails.org/active_support_instrumentation.html#transaction-active-record), allow an incomplete outcome. When the caller lost a commit acknowledgement, another connection saw the write. On cancellation, all 12 attempted writes per engine were absent after the connection returned to the pool. Six PostgreSQL rollbacks lacked a successful acknowledgement in that run. A freed connection cannot tell the caller how a transaction ended. See sections 2, 6 and 13.

## D203. Keep stories and replies in the same edition

**One server, two editions.** [Shopify](https://shopify.engineering/mysql-database-shard-balancing-terabyte-scale) groups a MySQL shard and its caches together when routing shops. We tried a smaller move. [Serve two editions](blog/internal/router/edition_test.go) with different pools behind one Go mux. Each has story 1 at reply revision 1. Carry one memory store across the move. On [the old build](https://github.com/tramhq/tram/commit/fd4f71467a4a9da909ad9b70b92058a0a553656e), South’s title appeared over North’s reply in the page. The first stream message also had North’s reply. Edit both databases and visit South first. North then showed South’s reply. SQLite and PostgreSQL agreed.

**Keep a fresh store per router.** That worked. So did the database store. But wrapping each router in `WithStore` still failed if both used the same memory store. Allocating a cache per installation would miss the single mux case and lose [hits on the same pool](cache/fetch_test.go).

**Use Go’s [weak pointer](https://pkg.go.dev/weak#Pointer) as part of the [memory key](cache/store.go).** A weak reference to the underlying `*sql.DB` identifies the pool without keeping it alive. Reusing its address cannot revive the old key. Both editions now take four SQL calls on their first visit and two on a warm visit. Even two pools on the same database warm separately. All entries still share [one limit](#d177-keep-two-discussions-in-memory). This cannot distinguish two histories behind the same pool. The app must keep its database stable through a read. See sections 5, 6 and 13.

## D204. Start an upgrade test before one migration

[Use the same checks as deployment](#d206-test-the-migration-that-will-run-on-deployment) for the remaining migrations.

**Confirmed for the [old story](blog/app/models/replies_upgrade_test.go).** The author can close replies after an upgrade. An earlier story should still accept them. Every final assertion passed when we deliberately started with all 13 migrations applied. The test now proves the old column list first. Changing the default to closed broke the read after the upgrade on both engines.

**Start from an empty test database.** [Test Track noticed](https://github.com/tramhq/test-track/blob/f6e0837b23c0da83fb50965a3b1f2973e28a9e7381917ceafc464720ab07a53c/findings/upstream.md#friction-with-no-request-yet) that [an upgrade test](https://github.com/tramhq/test-track/blob/f6e0837b23c0da83fb50965a3b1f2973e28a9e7381917ceafc464720ab07a53c/board/app/controllers/invitations_live_test.go#L212-L244) had to mark an absent migration as applied and remove the mark later. [GitLab’s Rails tests](https://docs.gitlab.com/development/testing_guide/testing_migrations_guide/) can migrate back to the previous version. Tram already starts each test in [isolation](#d18-test-isolation). Run the current steps in order up to the exact name and stop before it. No reverse steps or global switch. [Check the order and records](db/before_test.go) even when the steps registered out of order.

[Use the test helper](apptest/database.go) for an isolated database. A test that supplies its own pool can call [`db.ApplyBefore`](db/migrate.go). Require a fresh pool for an empty database or schema. A temporary table took all seven migration records on both engines. A temporary SQLite view that returned the first version made the call succeed without creating the first table. Reject temporary objects visible on the current connection. Other sessions can have their own state.

**Compare two builds.** On SQLite and PostgreSQL, [the older blog](https://github.com/tramhq/tram/commit/fdb0213af5d4407f8f70e704d58c66370dc9250e) installed seven app migrations and recorded seven framework versions. Its seven migration files still matched [the newer build](https://github.com/tramhq/tram/commit/b00cea78d8732228ea439e75b13874f2e15eb074). After the upgrade and again after a second run we saw 13 app versions and nine framework versions. The original post and reply kept their IDs and content. A second reply advanced the discussion revision from 1 to 2. Using the newer framework installers from the start gave nine framework versions before the upgrade. Test the deployed versions separately.

**Try [Goose v3.30.2](https://github.com/pressly/goose/blob/v3.30.2/provider.go#L347-L373).** With numbered migrations, `UpTo` reached the previous schema. The next Tram installer refused it because Goose kept different records. With Goose’s version tracking disabled, `UpTo(7)` ran all 13 callbacks. Giving Goose just the first seven and recording their Tram names in each transaction worked. A failing callback rolled back its table and the next run could finish. The adapter took 50 lines plus extracting the callbacks. Tram still had to choose the steps and record each success. Reuse the existing runner. See sections 4, 6 and 13.

## D205. Scaffold a child beside its parent controller

**One form, two results.** In the [large journal](REFERENCE.md#edit-a-post-with-three-child-collections), the publishing desk moved its four controllers into [one package](#d201-test-one-controller-package) and added citations. On [the previous generator](https://github.com/tramhq/tram/commit/98c859a5cac89161bdb0b549f83483cbda44ff56) the full application rejected a blank caption with 422. Through the desk’s router the same form got 404. The scaffold had edited the post page in the new package but put the citations controller back in the old one.

**Follow the parent once.** Copy its `ControllerPackage` into the new route. Give the new Go file the same package clause as the parent. The developer can move either controller later. Regeneration still reads the routes and leaves editable files alone. For an existing child, [move the controller and change its route together](REFERENCE.md#add-citations-while-another-controller-is-broken).

**Keep the whole-site test.** Putting a copy of the ordinary creation test in the smaller package pulled in 130 view packages and the unfinished controller through the app’s fixtures. [Shopify](https://shopify.engineering/a-packwerk-retrospective) also found dependencies in routes and fixtures when running one part of a Rails app alone. Leave the scaffold’s test in `app/controllers`. [Test the desk separately](internal/project/testdata/publishing/citation_test.go) with Tram’s test package and the same generated registration. The [workflow](internal/project/publishing_test.go) checks both.

**What the app needs to say.** A new maintainer found the controller with `routes`, added citations and checked two posts while the regional edit stayed broken. Moving the new test into the desk cost the app its full test. Explain where both live in the test itself. The maintainer also changed the controller to refill the URL for a caption containing NUL. [Clear all fields for malformed text](#correct-the-invoice-in-its-frame). Show the difference from a blank caption in the app guide.

**Where the split stops.** The regional controller compared a proposed title with the lead story. Breaking the comparison left both publishing tests working. Breaking `Post01Params.Validate` stopped both. The publishing views, controller package, registration and test still imported `app/models`. Moving the regional rule into its own package failed too when `Validate` imported it. [Large model edits](DEV_LOOP.md#rechecking-edits-after-controller-packages) still miss a second.

**Try a second link.** In [Fizzy](https://github.com/basecamp/fizzy/blob/e1768522fab84f73d1c5877b3a0ad9667f9f7175/app/models/tagging.rb#L1-L5) a tag assignment connects a card to a [reusable tag](https://github.com/basecamp/fizzy/blob/e1768522fab84f73d1c5877b3a0ad9667f9f7175/app/models/card/taggable.rb) and an account. Before adding citations, scaffold and migrate `Source title:string url:string`. Then try `go tool tram generate scaffold Citation post:references source:references caption:string`. It stopped at one parent, leaving all 1,540 files unchanged. The [schema checker at the time](https://github.com/tramhq/tram/blob/7ff24322967eb45ef27839c38023f0737928e84d/internal/schema/fields.go) also allowed only one. [D207](#d207-link-two-records-without-choosing-a-parent) revisits the migration. A database relationship need not decide which Go package owns a type. Keep [model placement](#d172-change-one-model-in-a-large-app) open. See sections 2, 4, 6 and 13 and invariants 1–3 and 9.

## D206. Test the migration that will run on deployment

**Confirmed on SQLite and PostgreSQL.** [A journal on the previous version](https://github.com/tramhq/tram/commit/fb031c7c561782913ce1433339aca770c8387c1b) linked a post to a reusable source. A handwritten migration required both foreign keys. In an ordinary app test we saved the citation, joined it to post 1 and source 2 and checked that each key rejected a missing record. The pinned CLI and the compiled app both refused the migration. Tram [only generates one parent association](#d205-scaffold-a-child-beside-its-parent-controller). [D207](#d207-link-two-records-without-choosing-a-parent) now accepts this migration. The pre-existing post, source and four versions survived. A draft with a nullable title gave us the same split without any associations.

**Share the checks.** [Rails test setup](https://guides.rubyonrails.org/testing.html#maintaining-the-test-database-schema) checks for pending migrations. Tram already runs the app migrations for each isolated test. [Run the same checks](apptest/database.go) on the target, pending fields, names and version records as [deployment](db/migrate.go) before installing framework tables. The nullable field now fails during setup with the version and column. Keep the same connection pool for in-memory SQLite and for tests counting SQL. [A second migration runner](#d204-start-an-upgrade-test-before-one-migration) would still need these checks.

**Try an upgrade too.** [Seed the old story](blog/app/models/replies_upgrade_test.go) and call `d.Migrate(t.Context())` on that isolated database. It checks the pending work. It does not rerun previously recorded steps, including the ones used to set up the earlier schema. Keep a fresh install test as well. The lower-level `db.Apply` and `db.ApplyBefore` let a caller own tables outside the model rules.

**Check the session.** On a private prototype, a temporary view standing in for migration history let the method report success after skipping a step. [Reject temporary objects and SQLite attachments](db/pool_migrate_test.go) on the current connection. A pool may have other sessions. Start with a new dedicated pool and keep all connections on the same schema. If the build lacks a recorded version, check the supplied database. The method ignores `DATABASE_URL`.

**Cost.** In a four-migration trial app, the median of 12 warm test setups went from 1.41 to 1.69 ms on SQLite and 25.97 to 27.65 ms on local PostgreSQL 18.7. [The exercise](REFERENCE.md#test-a-migration-with-existing-rows) covers one build’s migration sequence. It skips dumping, generation and existing deployment data. A test binary compiled before the migration still passed. Run `go test` from the changed source. Keep the real two-build rehearsal. See sections 4, 6 and 13 and invariants 2, 5, 6 and 9.

## D207. Link two records without choosing a parent

**Why allow a second reference?** The [journal](REFERENCE.md#cite-one-source-from-two-posts) needs one correction to reach every post that cites a source. Copying the address into each post makes that a data repair. Rails [join models](https://guides.rubyonrails.org/association_basics.html#has-many-through) can own fields and behavior. [Discourse’s topic tags](https://github.com/discourse/discourse/blob/05e8f0b18b9ddd83e0c2d12f3cac09642bd1cfd0/app/models/topic_tag.rb#L51-L63) need only the two IDs beyond the key and timestamps. [Fizzy’s tagging](#d205-scaffold-a-child-beside-its-parent-controller) also has an account. A foreign key alone cannot tell Tram which collection should handle a write.

**Keep the rule in one operation.** On SQLite and PostgreSQL a prototype with `models.Citations().Create` passed field validation and saved an unapproved source immediately after `post.Cite` refused it. A validator could block every call, leaving a generated method that always failed. Instead, with two or more distinct non-self references, [generate the record, projection and scanner](internal/generate/model.go.tmpl). No collection, query type, parameters or fixture store. [The app](internal/project/testdata/journal/app/models/citation.go) checks text and approval even for a Go caller. An early draft let a blank caption through from Go. [The test](internal/project/testdata/journal/app/controllers/citations_test.go) checks both callers. The database enforces the keys and unique pair. One source on two posts passed even with an extra unique index on the post ID. A second source on one post caught that mistake. Direct SQL can still bypass approval.

**Costs.** The developer writes the migration and SQL, chooses the nested route and defines the form. [Scaffold](internal/generate/scaffold.go) still takes at most one parent. Keep [D15](#d15-model-output-and-associations) for zero or one reference. A link may have no other writable fields. Two roles for the same table and a self reference alongside another reference remain unsupported. A fresh maintainer built the feature using the app guide and `go doc`. The generated comment explained what to do only after migration. Explain it [beforehand](blog/README.md#add-a-feature) too. Their `post.Cite` returned only an error and their joined read needed neither the record nor the scanner. Keep both for callers returning the saved row, including [named fixtures](internal/project/testdata/journal/app/controllers/citations_test.go). The generated IDs add no imports of parent types. Breaking a regional model still stopped the publishing test because both use `app/models`.

**Could sqlc own the queries?** We tried [sqlc 1.31.1](https://github.com/sqlc-dev/sqlc/releases/tag/v1.31.1) on three journal queries on both engines. It removed scanning code. Renaming a result column left tests green and failed `sqlc diff --no-remote`. Separate generated types meant copying results or giving up local methods on aliases. Generating into `app/models` allowed methods and cut the adapter to 26 lines against 33 handwritten. Adding a legitimate `Cite` scaffold then declared `CiteParams` twice. Both drift checks passed and Go stopped the build. Renaming could fix that case. For these queries keep one schema and generator. [Revisit](#d154-choose-what-tram-must-maintain) when more complex reads repay managing names, a second schema input and another tool.

**Recover the data.** A separate installer on the [previous version](https://github.com/tramhq/tram/commit/7ff24322967eb45ef27839c38023f0737928e84d) hid the table from `db:status`. After losing the table it recreated an empty one. With a registered migration we saw the pending version and its completion. An older app still served posts and accepted a new one. Its migration command refused the unknown history. Dropping the table still left the version applied. [Recover from a trusted copy](REFERENCE.md#recover-a-model-after-a-partial-restore) before regenerating. The old tool refuses this schema. See sections 4, 6 and 13 and invariants 1, 2, 5 and 6.

## D208. Finish a reply on another server

**Two correct redirects, two replies.** One server ran [the blog before receipts](https://github.com/tramhq/tram/commit/66078f0f41913f84fa3109ad52ae29d35a852d7c), the other [a newer build](https://github.com/tramhq/tram/commit/3d9b95917c0df4c09b4a5f6997980bb4dd02af39). We took a form from the newer copy, ignored the redirect on success and retried through the other server. Either order left two replies, two pending notifications and one receipt on SQLite and PostgreSQL. Two newer copies kept one of each. [Every writer needs to recognize a retry](#d150-keep-one-guest-reply-when-the-redirect-is-lost). Check the response too. In a [resolved Mastodon report](https://github.com/mastodon/mastodon/issues/40399), the service recognized the duplicate but the caller got a 500.

**Which test?** [Two browsers](#d114-keep-two-people-signed-in-to-one-test-app) check two logins. [Interrupt a write](#d184-check-the-revision-when-the-title-changes) to expose a stale edit. [Test Track’s I5](https://github.com/tramhq/test-track/blob/f6e0837b23c0da83fb50965a3b1f2973e28a9e7381917ceafc464720ab07a53c/findings/upstream.md#read-in-trams-source-and-waiting-for-a-run) describes testing two servers in one process. Checking a rollout needs both programs. Two new maintainers wrote 211 and 187 lines of Go. One found the listener announcement and mail table in the blog’s [pressure tests](blog/testdata/pressure/service_test.go). Without them the other inspected SQLite’s schema and released a reserved port before starting the app.

**What should Tram know?** [Share a disposable database](apptest/deployment.go) and let the app migrate it. In a fresh scaffold the second copy could not find a newly created post when we gave it a separate database. [Rails](https://api.rubyonrails.org/classes/ActionMailer/TestHelper.html#method-i-assert_enqueued_email_with) checks mail through Active Job’s test adapter. Tram’s [session assertions](apptest/mail.go) watch a test queue too. A separate process writes to the real one. Before starting delivery, compare the pending entries. Counting messages and checking every field missed an identical replacement. Comparing the private identity caught it. A snapshot cannot establish delivery or detect a restore with the same IDs and contents.

**Keep startup in the [exercise](blog/testdata/retry/).** A launcher saved 61 app lines and added 74 to Tram. It would commit us to the startup message, process lifetime and handling of app settings. [gexec v1.44.0](https://pkg.go.dev/github.com/onsi/gomega/gexec@v1.44.0) handled waiting and exit status. It retained both 64 KiB streams with a discard writer. The test still owned readiness and shutdown deadlines.

[httpexpect v2.17.0](https://pkg.go.dev/github.com/gavv/httpexpect/v2@v2.17.0) handled HTTP and assertions on SQLite. With startup, cookies, hidden inputs, a reporter that omitted private values and the queue checks, 229 lines became 233 with 24 more module requirements. Switching back to `net/http` still caught the duplicate. See sections 4, 6 and 13 and invariants 4, 6 and 7.

## D209. Read the new record before committing

**One error, two replies.** On the [previous generator](https://github.com/tramhq/tram/commit/dae7f992cd9c7488aa5107df2993f7ab67473db9), a [driver that lost the returned row](blog/app/models/create_test.go) left one reply after the error and two after a retry. A second pool checked the rows on each database. Canceling a query before [Scan](https://pkg.go.dev/database/sql#Row.Scan) reproduced this with both ordinary drivers. See also the [interrupted mail claim](#retry-mail-after-an-interrupted-read).

**Keep `post.Comments().Create(ctx, params)`.** [Active Record wraps a save](https://github.com/rails/rails/blob/v8.1.4.1/activerecord/lib/active_record/transactions.rb#L383-L389). A transaction in the action protected the browser but missed direct callers and took a transaction for a blank post. Instead [validate first](#d40-validate-create-parameters-in-the-model-package) and [read before committing](db/insert.go). [Inside a transaction](#d54-pass-the-transaction-to-the-same-model-methods) ignoring the read error committed the reply. Return it. If [commit itself fails](https://go.dev/doc/database/execute-transactions), the same error can mean a rollback or a lost acknowledgment after success. [Keep a receipt](#d150-keep-one-guest-reply-when-the-redirect-is-lost) for retries.

**Preserve the app’s rules.** A recorder embedded a pool. Starting a transaction through its promoted `BeginTx` method saved a post without recording the query. [Bind the rule explicitly](REFERENCE.md#check-a-generated-create). An optional method on a wrapper could bypass the next rule in the same way. An adapter for transactions alone excluded pool writes. Trying to start a second transaction on a reserved `*sql.Conn` disrupted the first caller’s rollback on PostgreSQL.

**Cost.** A standalone insert adds a begin and commit. [SQLCalls](#d149-count-sql-calls-for-the-whole-request) still counts one query. We timed three batches of 100 replies on one warm local connection. The table shows the median batch average in milliseconds per write.

| Call | SQLite before → after | PostgreSQL before → after |
| --- | --- | --- |
| Standalone | 3.14 → 3.02 | 0.81 → 0.98 |
| Inside a transaction | 3.06 → 3.21 | 0.98 → 1.00 |

The second case kept one begin, query and commit. The sample cannot establish a speedup or the cost over a remote connection.

### Read a reply with a second statement

[Repeat the experiment](#d210-read-the-reply-that-this-writer-saved) with the original controller tests and two new fields.

In a private [MySQL 8.4.13 trial](#d147-keep-mysql-in-production) a changed template regenerated Post and Comment. The original controller tests passed with precreated tables and a replacement test setup. We used the [inserted ID](https://github.com/go-sql-driver/mysql/blob/v1.11.0/result.go#L38-L40) to read the row in the same transaction. Disabling [date conversion](https://github.com/go-sql-driver/mysql/blob/v1.11.0/README.md#L411-L420) broke the read. Both a standalone write and a caller returning the error left no row.

[sqlc v1.31.1](https://docs.sqlc.dev/en/v1.31.1/howto/insert.html) generated parameters, execution and scanning. We still supplied four queries and the schema, carried the ID between statements, converted the results and chose [who owns the transaction](https://docs.sqlc.dev/en/v1.31.1/howto/transactions.html). Switching back kept fourteen write cases passing. A caption added in SQLite and matched by hand on MySQL survived regeneration. Keep this experiment separate. MySQL migrations, deployment and Aurora remain unproved. See sections 4, 6 and 13 and invariants 1, 2 and 6.

## D210. Read the reply that this writer saved

**Repeat [D209](#read-a-reply-with-a-second-statement) from a fresh scaffold.** On MySQL 8.4.13 a second writer committed a higher ID on the same post between the insert and the read. Looking up the newest reply returned the other writer’s text, even inside a transaction. [Read by the inserted ID](internal/check/testdata/mysql/#regenerate-a-reply). The same model call worked with a pool and with the caller’s transaction. The caller still has to return a read error to roll back.

**Give each test app an empty database.** Sharing one on the private server failed when the second app created its queue. Clearing the queue and running tests one at a time made the controllers pass. A fresh app still saw the first app’s post. [Rails can separate parallel workers](https://guides.rubyonrails.org/testing.html#parallel-testing). [Tram promises isolation](#d18-test-isolation) even between two `apptest.New(t)` calls in one test. Creating a database per app works here. It needs [permission to create databases](https://dev.mysql.com/doc/refman/8.4/en/create-database.html).

**Keep the experiment optional.** A different pool alone failed on generated SQL. Even after changing the placeholders, leaving [`rank` unquoted](https://dev.mysql.com/doc/refman/8.4/en/keywords.html) broke the form. The test changes three temporary source files and replaces test setup. Changes to those inputs may require updating the experiment. The application keeps its tests and dependencies. We supplied MySQL tables and alterations by hand. [Migrations, deployment and Aurora MySQL](#d147-keep-mysql-in-production) remain open. See sections 4 and 13 and invariants 2 and 6.

## D211. Edit a form on one desk

**Keep the small app as it is.** The publishing desk moved four controllers into its own package. We tried a form change in that [192-resource journal](REFERENCE.md#explain-a-rejected-story-on-one-desk). Adding a method before `Create` still made Go compile the root router. In one trace the root took 511 ms by itself. Changing the [model location](#d172-change-one-model-in-a-large-app) was unnecessary to reproduce this delay.

**Keep the same registration functions.** With [controller packages](#d201-test-one-controller-package) the root now calls them in order from a local array while building the router. The [same edit with the array](DEV_LOOP.md#changing-one-form-in-a-large-journal) took 169 ms in the root. The compiler still rebuilt it. Each application pays for the loop when it creates a router, including in tests. Requests still reach the same typed actions. Keep the [controller aliases](#d142-keep-the-router-when-only-a-controller-body-changes).

**Why the array?** Grouping consecutive calls also helped in a private trial. It needed another generated package and had to split a group when a different desk appeared between two of its routes. The array kept each registration visible in [declaration order](blog/internal/router/router_gen.go) without new files. The blog’s test used to sort the two route lists. Swap two declarations without regenerating and the [order check](blog/internal/router/routes_test.go) now fails. Regenerate after switching tools in either direction. No routing or schema change. See sections 2, 4 and 13 and invariants 1, 3 and 8.

## D212. Prepare a fresh database for each test

**What was slow?** Run one controller test in [a journal with 192 migrations](REFERENCE.md#explain-a-rejected-story-on-one-desk). Each migration checked every table again. On SQLite, setting up the database took about half a second. Submitting the form and reading the story took less than a millisecond.

**Why replay the migrations?** [Rails can prepare a fresh database from a schema](https://guides.rubyonrails.org/active_record_migrations.html#what-are-schema-files-for). We tried [serializing](https://sqlite.org/c3ref/serialize.html) an empty journal after applying its migrations with [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite@v1.64.0). Then we let one callback declare a nullable name. We restored the image twice in memory. Each copy kept its own records and enforced foreign keys. Both passed setup in about 2 ms because their histories skipped that callback. [Fresh setup](#d206-test-the-migration-that-will-run-on-deployment) rejected `desks.name`.

**Reuse the description of a table within one run.** Start with the actual column definitions from SQLite. If the next migration adds fields to just one table, reread that table. Check fields, references, [model names](#d93-reserve-generated-package-names-before-recording-a-new-table) and [associations](#d207-link-two-records-without-choosing-a-parent) before recording that version. Any new migration operation that changes columns or references must identify those tables or discard the list. Each fresh test runs every callback on its own database. A [schema dump](db/schema.go) still reads all the tables.

**Read the catalog once for a group of changes.** We also tried a journal with two migrations. The first created `stories`. The second added 192 tables together. One query per table nearly doubled setup time, from 14.79 to 28.09 ms. Use a single full read when several tables gain fields. A parent gaining only a collection method still uses its existing column descriptions.

**What if another connection changes a table?** A second connection created `desk_params` between two versions. Reusing the old list let `desks` claim the same Go name. Read [SQLite’s schema version](https://sqlite.org/pragma.html#pragma_schema_version) inside the next migration transaction. If the version changed, forget the list. An index created in a separate step can cause another full read too. The [test](db/catalog_test.go) now sees the conflict on `models.DeskParams` and keeps the earlier version. Use a dedicated pool and one migrator. This assumes the file stays in place and no one sets the schema version by hand.

**Cost.** The [large journal](DEV_LOOP.md#preparing-a-journal-database) read fewer columns at the cost of checking the schema version. Each run holds one description of the schema in memory. On PostgreSQL and in the lower-level `db.Apply` and `db.ApplyBefore` we still read the full catalog when checking changes. See sections 2, 6 and 13 and invariants 3, 6 and 9.

## D213. Keep a delivery key with queued mail

**Confirmed.** A guest retries a saved reply and then posts a second, identical reply on purpose. A scheduled job sends a digest. If a worker disappears after the service accepts a message, how can its replacement tell a retry from a fresh message? [D56](#when-the-sender-stops-after-acceptance) preserves the work. [D150](#d150-keep-one-guest-reply-when-the-redirect-is-lost) protects the submission. Neither tells the service what it already accepted.

**Change delivery in one place.** [Rails](https://guides.rubyonrails.org/action_mailer_basics.html#sending-emails-with-dynamic-delivery-options) lets apps choose how to deliver. We tried a request override with `app.WithMailQueue`. It saved the comment and an app-owned message together but missed the scheduled digest. A [mail.Sender](mail/) sees only the message. Identical text can represent two deliveries. Keep the existing transaction and [supply one function at startup](REFERENCE.md#change-the-mail-service) for requests and jobs. The app chooses the client and decides what proves acceptance.

**When does a key become durable?** On [enqueue](jobs/queue.go), in the same transaction. Use a fresh random key. Restoring a row saved before the first attempt defeated assigning every key on claim. Requiring an empty backlog at startup missed a write by the old binary after startup. Keep the [extra column](jobs/schema.go) optional. Set a missing key on the existing conditional update that reserves the message. This keeps old writers working without triggers, an extra round trip per message or a rewrite of waiting mail. An older row restored without its key can still repeat.

**What the client buys.** In a disposable blog we used [resend-go v4.16.1](https://github.com/resend/resend-go/blob/v4.16.1/emails.go#L521-L539) for the request, key header and response handling. The app checked the returned ID and owned timeouts and service settings. The adapter and local test guard added one compiled package and about 594 KB to a Linux build. The unchanged blog grew about 12 KB with no new package, migration or service required.

**What can repeat?** We held the response from a local substitute using [Resend’s 24-hour rule](https://resend.com/docs/dashboard/emails/idempotency-keys). We stopped the worker and let another reclaim the message. On SQLite and PostgreSQL, four calls produced three distinct acceptances and left nothing pending. Replaying a saved queue row with the key added no acceptance until we advanced the substitute to hour 25. This tested neither a real provider nor a full restore. With an older SMTP worker still running, two replies produced three acceptances across services. After draining, the previous binary delivered the next reply over SMTP.

**Keep at-least-once delivery.** A slow sender can outlive the lease. The service must recognize the key, account and payload. [Tests](jobs/delivery_test.go) check the stored key before a worker can run, a late acknowledgement, retries and upgrades. See sections 2, 6 and 13 and invariants 4–7 and 9.

## D214. Keep a notice when the writer changes

[D216](#d216-keep-a-reason-for-a-title-correction) supersedes the conflict handling in the last paragraph. It can silently lose a notice after an index change.

**Confirmed in the editor fixture.** [The Rails callback and Go transaction](#d108-keep-the-title-and-its-history-together) both save a correction and its history. We wanted an editor to see each change once in a shared inbox until they marked it read. Stop the writer immediately after commit. The title and history survived on SQLite and PostgreSQL. A separate insert meant to notify the editor never ran. [Shopify describes this gap](https://shopify.engineering/high-availability-background-jobs).

**Why keep separate keys?** Reading history directly can work for an immutable log of accepted changes. We seeded a table of read receipts to exclude old history. To find that the inbox was empty, PostgreSQL visited 10,001 history rows and 10,001 receipts. The fixture also [inserts a history key to force a conflict](internal/check/testdata/rails/editor/posts.rb). That artificial entry appeared as a correction. Reading it hid the real edit when we freed the key and retried.

**Use the transaction both writers already have.** Prefer inserting the pending key alongside the history if every writer can change before the feature goes live. Our previous Rails writer saved the title without adding the key. During the handoff, a Rails migration installed a table of pending keys and a trigger on title updates. No worker needed. The [same SQL in a Go test](REFERENCE.md#keep-notices-when-the-writer-changes) keeps post ID and revision together. Marking one correction read clears only that pair. [Mastodon faced a related question](https://github.com/mastodon/mastodon/pull/31325) about what a person had seen when more notifications arrived.

**What if the job really has to run?** In a separate trial, the [River client for Ruby](https://riverqueue.com/docs/ruby#inserting-in-a-transaction) and Active Record driver 0.16.1 shared a queue with Go v0.51.2. A rollback removed the job along with the correction. After the Ruby process died following a commit, a Go worker read the original revision and filled the inbox. Ruby also read a job queued by Go. We did not try executing that job in Ruby. Each database needed eight River migrations. The old Rails writer could still undo the correction without enqueuing anything. A worker could recover only the work a writer had sent it.

[Two Test Track maintainers](https://github.com/tramhq/test-track/blob/f6e0837b23c0da83fb50965a3b1f2973e28a9e7381917ceafc464720ab07a53c/trials/quiet/observations.md#L282-L295) considered a trigger to commit a cross-process signal with a change. Here the reason to carry two dialects of trigger SQL is the writer we cannot change. Keep it in the migration owned by that app.

**A schema change can break this silently.** Active Record 8.1.4.1 [changed the default](internal/check/testdata/rails/#change-a-default-during-the-handoff) for `posts.published`. On SQLite the rebuild lost the trigger. The old writer saved both titles in history and the foreign key check passed. The inbox missed the correction. PostgreSQL kept the trigger. On both engines the Ruby schema dump included the table and [omitted the trigger](https://guides.rubyonrails.org/active_record_migrations.html#schema-dumping-and-you). Check a real correction after migrations and restores. An absent key could mean someone already read the notice. Only replay work known to be missing.

**Remove the trigger.** First deploy a writer that inserts the same key in its transaction with `ON CONFLICT DO NOTHING`. Stop old writers and finish outstanding edits. Only then drop the trigger and the PostgreSQL function. The next Go change filtered by author with a `WHERE` clause. To go back to an original writer, restore capture before accepting edits. This proves one fixture with two writers that always advance the revision on a changed title. See sections 1, 2, 6 and 13 and invariants 4, 6 and 9.

## D215. Check the first app migration after installing jobs

We installed jobs and sign-in in a new app. We then restored a `books` table and its row without any app migrations. The six `tram:` versions were still present. On [fd5c31d](https://github.com/tramhq/tram/commit/fd5c31d12607d079065576df70e42b66ab0ac7e8), both migration commands added an unrelated `labels` table. On SQLite, `db:migrate` also generated a Book model. `generate --check` passed and the app failed to build because no one had written `BookParams.Validate`. With a numeric column in the original table the dump failed after commit. The deployed binary needs no dump.

**Check before making a change.** Narrow the rule in [D61](#protect-the-existing-database-on-first-migration). An ordinary table needs at least one recorded app migration. Pending migrations do not count. Keep refusing any existing tables without history, including private ones. With framework versions alone, allow private tables whose names start with `_`. This lets a new app install jobs, run setup again and add its first scaffold. [Status and migration](db/target.go) use the same catalog query and version check.

**Why draw the line there?** On SQLite and PostgreSQL, [Atlas v1.4.0](https://pkg.go.dev/ariga.io/atlas@v1.4.0/sql/migrate#CleanChecker) accepted an empty database with just the designated tracker. It rejected both the working queue and the queue with a restored book. Listing the tables and versions of every Tram installer in `db` would tie it to their upgrades and still miss a [custom installer](db/model_test.go). Calling an installer to ask for its table names can create the very tables we are trying to avoid. Recording each name on return missed an interrupted installation.

**Try it.** Run `go test -count=1 -run '^TestFrameworkOnlyHistory$' ./db` on each engine. The [test](db/target_test.go) saves a post, removes its migration record and tries to add labels. Verify that the post survives recovery and that labels arrive only after restoring the matching history.

**Limits.** A restored private table alongside framework history can still pass. So can another app’s matching version. Use [a dedicated target and a verified backup](REFERENCE.md#choose-a-migration-target). The check cannot prove where a table came from. Lower-level callers of `db.Apply` still choose and verify their own targets. See sections 4 and 13 and invariant 10.

## D216. Keep a reason for a title correction

**Supersedes the last step of [D214](#d214-keep-a-notice-when-the-writer-changes).** With one unread correction, we added a unique index on `pending_titles(post_id)` on a restored copy. The final Rails versions and both composite keys still matched. Two more edits returned success. The history recorded both. Neither notice arrived. [SQLite](https://www.sqlite.org/lang_upsert.html) and [PostgreSQL](https://www.postgresql.org/docs/18/sql-insert.html) both let an unqualified `ON CONFLICT DO NOTHING` hide the new conflict.

**Which duplicate do we expect?** Only the pair just inserted by the trigger. [Target that pair during the overlap](internal/check/testdata/rails/#change-a-default-during-the-handoff). The PostgreSQL editor could insert both keys. The new clause failed with no read access or with permission to read only one key. It worked with both. After removing the trigger even a matching key without history went unnoticed with that clause. Use a plain insert so the whole edit rolls back.

**Change the next field.** [Try the correction](REFERENCE.md#record-why-a-title-changed). On a native journal, `go tool tram generate migration add title_changes reason:string` and `go tool tram db:migrate` changed the migration, dump and generated type. Two application files handled the input, write and readback. Both writers could save on the new schema. Starting the new writer early failed without advancing the post. The previous writer could come back and leave the new reasons intact. An early test passed when history said Rain but the post still said Noon. Read the actual post and count all pending keys too.

**Keep the inherited database.** On real Rails 8.1.4.1 fixtures we used the same `m.AddString("title_changes", "reason")`. Keep [the refusal](#d215-check-the-first-app-migration-after-installing-jobs) on an untracked database. In a separate one-time command the app checked its chosen copy, the final five Rails versions, key columns and trigger removal before calling `db.Apply` with that one step. Killing it after the column change and before commit left only an empty tracker. Repeating those checks and the handoff worked. For fresh copies the app embedded SQL for its starting tables. [GitLab also keeps a starting schema](https://docs.gitlab.com/development/database/migration_squashing/). The checks cannot prove ownership or rule out extra indexes.

**What did a library remove?** [Goose v3.30.2](https://pkg.go.dev/github.com/pressly/goose/v3@v3.30.2#Provider) ran two embedded SQL migrations and resumed after a failed index. It added about 508 KB to this Linux editor. Switching back to the previous writer worked. Switching migration runners tried to add the column twice. With a recording store, [Atlas v1.4.0](https://www.atlasgo.io/versioned/apply) requested a baseline record even with the wrong primary key. The app still has to check its starting point.

**Where parity ends.** With handwritten queries the reader could add an index and use `db:status`. Then the first Label scaffold committed its table. The empty dump lacked Label. A full dump stopped on `ar_internal_metadata.key`. Excluding seven tables let generation finish. The new test failed because an empty database had no `title_changes`. Splitting registrations made the test pass and broke status. Maintaining two histories worked for unrelated models but never tested them against the inherited tables. The remaining problem is [starting a fresh test with the old schema](NEXT.md#evidence-and-open-choices). See sections 1, 4, 6 and 13 and invariants 3, 4 and 10.

## D217. Start a transaction on a reader

**Two failures from one call.** [D77](#d77-open-an-existing-database-for-one-read) set a read-only default on every PostgreSQL connection. A reader on a writable primary could then call `Begin()` and change a book ID from 1 to 2. Another connection saw the change. On a real [standby](https://www.postgresql.org/docs/18/hot-standby.html), the same reader connected and read the table but could not start that transaction. [Our driver](https://github.com/lib/pq/blob/v1.12.3/conn_go18.go#L53-L75) sends `READ WRITE` for a zero value, even when the caller supplies no options.

**Why fix it below `database/sql`?** On PostgreSQL 18.7 with an owner account, [Goose v3.30.2](https://github.com/pressly/goose/blob/v3.30.2/provider.go#L609-L611) ran `Provider.Status` on the reader’s `*sql.DB` and [created a version table](https://github.com/pressly/goose/blob/v3.30.2/provider_run.go#L328-L339). Adding a method to `*db.Database` would miss that call and transactions on a reserved connection. [Tram’s status check](db/status.go) already requests a read-only snapshot.

**Decision.** Ask the existing driver for read-only transactions on PostgreSQL readers. Keep the caller’s isolation level, [one configuration per pool](#d202-keep-one-connection-configuration-per-pool), the SQLite file mode and the normal writer. [Check the transaction](REFERENCE.md#read-in-a-transaction). Goose now gets a read-only error with no new table. A plain read in a transaction works on the standby.

**What would a library remove?** [sqlmw](https://github.com/ngrok/sqlmw/blob/5f8ca90b7d7e/conn.go) forwarded the driver calls, but we still adapted the configured connector and supplied the transaction rule. It also wrapped every statement and result. [pgx v5.11.0](https://github.com/jackc/pgx/blob/v5.11.0/stdlib/sql.go) honored the session default. We had to change `+` to `%20` [in the URL query](https://github.com/jackc/pgx/blob/v5.11.0/pgconn/parse_url.go) for an existing options value. A URL with pq’s `binary_parameters=yes` still failed. In a stripped Linux command that counted books through a reader, the original and final builds each used 10,035,360 bytes and 210 packages. The sqlmw trial added 340 KiB and one package. Introducing pgx alongside pq added about 4.3 MiB and 34 packages.

**Upgrade.** Rebuild and keep using `database/sql`. For writes switch to `db.Open`. All three trials changed the concrete value in [`Conn.Raw`](https://pkg.go.dev/database/sql#Conn.Raw). Calling [`pq.NoticeHandler`](https://github.com/lib/pq/blob/v1.12.3/notice.go#L8-L24) directly there panicked. For an app already tied to pq, unwrap the reader connection inside the callback first. The wrapper also leaves `driver.Tx` on the underlying pq connection. The same code received a notice with both Tram versions.

```go
c := raw.(driver.Conn)
if wrapped, ok := c.(interface{ Unwrap() driver.Conn }); ok {
    c = wrapped.Unwrap()
}
```

**Still separate.** A `SELECT`-only role already refused the writes on the primary. Keep [testing the grants](internal/check/testdata/rails/permissions_test.go) through an ordinary connection. Explicit SQL can [change the transaction](https://www.postgresql.org/docs/18/sql-set-transaction.html). A successful read proves neither the [destination nor the age of the result](#d200-see-the-reply-on-the-first-page). See sections 4 and 13 and invariants 6 and 10.

## D218. Check for a new dump before generation

**A successful command left out a field.** [The inherited archive](#d216-keep-a-reason-for-a-title-correction) added Label. Its migration command copied the empty dump path from deployment. The table committed, generation failed and the CLI said the schema was saved. In a new Tram app we made the same mistake after saving the first label. We added `labels.color`. Migration, status, `generate --check` and the scaffold test all passed. An existing row had `color = ''` in the database. The Go type lacked `Color`.

**Decision.** Enforce [D17](#d17-migration-and-schema-handoff) in [the development command](cmd/tram/main.go). Wait for `cmd/migrate` to finish. Require a new regular `db/schema.json` before generation, even when the bytes are identical. Hold the old file open through the [identity check](https://pkg.go.dev/os#SameFile). Running `db.Migrate` twice reused the original file number on our Linux filesystem. A separate trial reproduced that in 64 of 64 double replacements. With the file open, none reused its number.

[Generation](internal/generate/generate.go) also refused a linked `db` after migration committed, even with the target inside the app. Check the directory before starting. Linking the whole app still works.

**Why this check?** A requirement passed through the environment let `db.Migrate` reject the empty path before applying a change. It missed a custom program that staged the dump elsewhere and never delivered it. Checking timestamps accepted a stale dump after `touch`. Replacing the file also keeps [the watcher](internal/dev/watch.go) from reading a half-written dump when the program uses [Tram’s rename](db/schema.go). Holding the old file open needs read access. The old command could replace a three-byte dump with no read permission. The new command stopped with the version still pending. Restoring read access let the retry finish. This check assumes a single writer with stable paths. Replacement alone cannot verify the contents or the target.

**Upgrade.** [Try the repair](REFERENCE.md#check-what-the-migration-program-saved). The starter and deployed app stay unchanged. Custom programs that wrote in place must switch to replacement. We switched between a custom writer using rename and the standard program without changing the app or its migrations. See sections 4 and 13 and invariants 2 and 3.

### Labels on inherited posts

We returned to [the archive](#d216-keep-a-reason-for-a-title-correction) with one migration history. A test helper that loaded the old tables and ran `db.Apply` let a nullable name pass where [deployment would refuse](#d206-test-the-migration-that-will-run-on-deployment). A private alternative loaded SQL inside the first migration. It let the unchanged Label test pass, but an embedded `COMMIT` left tables without a version. A missing author also went unnoticed until we read that row. [Discourse needed data beyond a schema dump too](https://github.com/discourse/discourse/pull/39788).

On both databases, adding `post_labels` with references to `posts` and `labels` committed. Generation then rejected the reference to `posts` because the dump excluded that table. The next question is how to test a real link while keeping the inherited tables out of model generation.

## D219. Keep the number of seats in an open reservation

**A successful request can change a decision.** An independent app went from [an earlier Tram build](https://github.com/tramhq/tram/commit/9aafafde0df6f85e70ec15ead82f69b855245ea7) to [a later one](https://github.com/tramhq/tram/commit/0df530c25c114142af33ee66484cf1eb226bfb26). Both passed their own tests. The first asked “How many people, including you?” The next asked “How many guests are you bringing?” and added one in the action. Chrome sent the same `POST /reservations` with `seats=2` from both number fields. On upgrade the old form booked three seats. On rollback the new one booked two. Both redirected and displayed the saved answer. A final headcount of five hid both mistakes.

**Keep one unit.** A table has one to four seats. Change which question and labels a person sees in [the form](internal/project/testdata/rsvp/app/views/reservations/index.html). [As in Rails](https://api.rubyonrails.org/classes/ActionView/Helpers/FormOptionsHelper.html#method-i-options_for_select), keep the submitted values separate from the labels. Both servers accept total seats and [validate the range](internal/project/testdata/rsvp/app/models/reservation.go). The servers need no conversion, session marker or schema change. In Chrome on SQLite and PostgreSQL 18.7 the two submissions now saved two then three. Both tab orders worked on either server. Zero guests booked one seat, even after rollback.

**Test both sides separately.** [The app tests](internal/project/testdata/rsvp/app/controllers/) check what a person can choose and what a prior submission saves. We changed both sides to send guests and add one. A test that selected an option and checked the resulting total still passed. The two independent tests caught the change. A wording change to the heading, help and button kept the old meaning.

**Leave the choice open.** The first check passed when an option had `selected`. Submitting without an answer booked four seats. Disabling just the [empty first option](https://html.spec.whatwg.org/multipage/form-elements.html#placeholder-label-option) also passed. Chrome picked zero guests and booked one. Check that the menu requires a choice, the prompt is enabled and no count is selected in advance.

**Cost.** Searching the response for a fragment missed an earlier duplicate choice offering 2 but submitting the wrong value. Our first traversal with [x/net/html](https://pkg.go.dev/golang.org/x/net/html) missed a disabled option and a [label overriding its text](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/option#label). [goquery](https://pkg.go.dev/github.com/PuerkitoBio/goquery@v1.14.0) and Cascadia are dependencies of this example’s tests. They let us check one named control and its enabled options, including a case where an extra hidden control changed the submission. They do not test CSS or browser behavior. The direct submission test also ran without either dependency. No change to the starter or deployed binary is required for the tests. The team owns the question, expected pairs and old submissions. It still needs a real [two-build rehearsal](internal/project/testdata/rsvp/) for browser behavior.

**Limit.** For free entry with identical submissions there is no way to infer the question a person saw. Keep asking for a total or arrange [a distinct submission](#d193-keep-an-open-form-from-deciding-for-the-user) that every receiving build can interpret or refuse. The trial used installed, untagged versions on loopback. [Release acceptance](#rehearse-an-upgrade-and-restore) remains open. See sections 2, 4, 6 and 13.

## D220. Run one migration on inherited tables

**Where does Tram history start?** The [archive](#d216-keep-a-reason-for-a-title-correction) is ready for Tram to own the schema. Five Rails versions stay in place. The first Tram migration adds `title_changes.reason`. A second creates labels and a third links them to old posts. A fresh install starts with the same old tables and essential data. [Ordinary migration](#protect-the-existing-database-on-first-migration) still refuses those tables without recorded history.

**One program knew too little.** A handoff command importing just the first change could use `db.Apply`. Then a branch added a version that sorted earlier. On SQLite and PostgreSQL the command added the reason anyway. Status showed the earlier version pending. Migration applied it second. Importing the whole package exposed that earlier version. On the original three migrations, `db.Apply` ran all three and accepted a nullable label that [deployment would refuse](#d206-test-the-migration-that-will-run-on-deployment).

**Keep the complete registrations.** [Name the first version](REFERENCE.md#start-tram-history-on-an-inherited-database) and require a check written by the app. Run just that version with the same field and history checks as migration. Exiting after the column change but before commit left an empty tracker on both engines. On retry the app checks the archive again. [Change the check’s answer](db/adopt_test.go) between attempts to catch a skipped check. The first change and its record commit together. The remaining work goes through normal migration, status and generation. There is no automatic handoff during startup. The team maintains one extra command and the check. The starter stays unchanged.

**Why keep the app check?** [Goose resumed its own history. Atlas accepted a baseline with a different primary key](#d216-keep-a-reason-for-a-title-correction). Neither can decide what the team approved. The archive checked its chosen target, the old versions, key columns and removal of the capture trigger. It cannot rule out later drift. After handoff we added an extra unique index on the copy. The previous writer failed to queue another correction. Its title rolled back and the four original notices survived. Removing the index let both writers save again.

**Where to start a test.** A backup taken just after handoff let a changed first migration pass. It already contained `reason`. It also hid a missing author in the starting data. Starting just before the change caught both when the test read the author and the new column. [Check the old rows](db/adopt_test.go) as well as the registration. An existing record does not prove that the column still exists. See sections 2, 4, 6 and 13 and invariants 3, 5 and 6.

## D221. Test a new feature on inherited tables

**Confirmed.** Link a Label to an old post and add a Topic scaffold in the [archive](#d220-run-one-migration-on-inherited-tables). Both scaffold tests should pass as written. On a fresh database, the first migration stopped at the missing `title_changes` table. Skipping it would leave a test app unable to link a label to a post.

**Start where the original application stopped.** [Rails can load a schema](https://guides.rubyonrails.org/active_record_migrations.html#what-are-schema-files-for). [Mastodon found that a fresh installation could include changes its history left out](https://github.com/mastodon/mastodon/pull/34089). The next migration tried to apply them again. We also saw the reverse. A copy taken after handoff let a changed migration pass because its version was already recorded.

[Describe the starting database](REFERENCE.md#test-an-inherited-database) in the app’s `apptest/inherited_database.go`. Load just the original schema and required data. Share the first version and check with the handoff command. Require that [adoption](db/adopt.go) actually runs that check. Apply the remaining migrations with [deployment checks](#d206-test-the-migration-that-will-run-on-deployment), then install the app’s systems. [Count SQL calls](REFERENCE.md#count-sql-calls-on-a-page) on that pool when requested. Reader sessions and apps without this file keep their previous behavior.

**Why so specific?** A single function that could prepare any database took less app code. Tests of the link and its SQL count passed after `db.Apply` accepted a nullable Topic. A restored copy hid a nullable Label. A recorded first version hid a change to the migration that adds a reason. Replaying the handoff and the checked migrations caught all three with the app’s tests. Adding a valid field with the wrong name still passed the Topic test. Both the archive’s link test and its upgrade test tried to read `reason` and failed. A [Go overlay](https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies) worked with the old tool but took over an entire Tram file and required a different test command. We still use one for the [optional MySQL experiment](#d210-read-the-reply-that-this-writer-saved). We had to update it to follow this change.

**When does a missing setup file matter?** We let the previous tool regenerate a smaller app. Its first migration created labels without touching the old tables. The old tool reported clean output and the Label test passed without the original stories. Define `InheritedDatabase` as an alias in [the generated adapter](internal/generate/adapter.go) when the app opts in. Now the same rewrite leaves an undefined type in the handwritten file. This also saves the app an import. Deleting the file completely can still leave a scaffold test green. Keep [an assertion on the old data](internal/project/testdata/inherited/app/controllers/archive_test.go).

**What stays in SQL?** The archive excluded `post_labels` from generation along with the old tables. The database still enforced both keys and the unique pair. [sqlc v1.31.1](https://github.com/sqlc-dev/sqlc/releases/tag/v1.31.1) could generate bindings from a complete SQL dump. The starting schema alone lacked the two new tables. Maintaining an updated dump or two extra declarations, a type override and 59 lines of Go to adapt the results cost more than 37 lines using `db.Collect`. Both approaches survived a swap. Renaming a result column passed stale tests and Tram’s drift check. [`sqlc diff`](https://docs.sqlc.dev/en/v1.31.1/howto/ci-cd.html) caught it, and regeneration broke the adapter build. Reconsider for an app that already maintains that input and checks it.

**Independent change.** A maintainer added Topic to a second newspaper from the app’s README and CLI help. The only additional handwritten file was a test. It set a byline on Crossing, submitted a topic and checked all three values. Changing Crossing to Lost in the fixture still passed the new scaffold test. The byline test and the paper’s existing edition test caught it on both databases.

The app team keeps the starting schema for each engine, required data and queries for inherited records. [Check an upgrade with existing rows](#d220-run-one-migration-on-inherited-tables) separately. See sections 2, 4, 6 and 13 and invariants 2, 3 and 6.

## D222. Keep PostgreSQL options unambiguous

**Confirmed.** [D202](#d202-keep-one-connection-configuration-per-pool) fixes the settings at pool creation. One fixed set could still give different answers. In the blog, a report reading one post held up a migration. The waiting migration blocked a GET of a second post. We tried adding a shorter `lock_timeout`. In a separate PostgreSQL 18.7 check we supplied 900 ms and 500 ms under two spellings of that name. All six writer pools and all six reader pools used both values as we replaced connections.

**The same problem can change a story.** Two disposable editions each had post 1 and the same app history. With `search_path` and `SEARCH_PATH` set to different schemas, a single pool limited to one connection read East 24 times and West 16 times over 40 reads with reconnects. A reader pool also saw both. A target check saw East. The next update committed in West. In a separate trial we traced [the migration itself](db/migrate.go). With no idle connections, it checked West’s tables and history, added a field in East, checked East’s history and reported success. Only East had the field and the new version. Other attempts reported a changed history after committing.

[The driver](https://github.com/lib/pq/blob/v1.12.3/connector.go#L1150-L1153) takes the first value of each key. Case variants survive as distinct keys. It [sends runtime settings](https://github.com/lib/pq/blob/v1.12.3/conn.go#L1244-L1247) from a Go map at each connection. [Go leaves the order open](https://go.dev/ref/spec#For_range) and [PostgreSQL ignores case in parameter names](https://www.postgresql.org/docs/18/config-setting.html). Sorting keys or choosing the last value would give a repeatable answer without telling us which edition the team intended.

**Refuse the ambiguous input.** [Check decoded names and values](db/db.go) before calling pq. [Malformed query pairs](https://pkg.go.dev/net/url#URL.Query) can otherwise disappear. Allow identical repeats, including the two read-only settings in the [reader test](db/reader_test.go). Keep one spelling in new URLs. The [pgx URL parser](https://github.com/jackc/pgx/blob/v5.11.0/pgconn/parse_url.go#L248-L281) also assigns query values by key. Switching drivers would leave the choice of edition unresolved. Leave environment defaults, configuration files and the contents of `options` with the driver and server.

[The regression](db/db_test.go) checks refusal directly. Waiting for an unlucky connection order would make it unreliable. The [repair](REFERENCE.md#choose-one-edition) applies to both pools and migration commands. Later session changes, permissions, server routing and freshness still need separate checks. See sections 2, 5, 6 and 13 and invariants 5, 9 and 10.

## D223. Restore a story while a migration waits

**A report on post 1 held up post 2.** The [index trial](#d122-keep-a-long-discussion-readable) held up a writer. This time an open read transaction blocked adding a column to `posts`. A new read queued behind that request. We confirmed [both waits](https://www.postgresql.org/docs/18/functions-info.html#FUNCTIONS-INFO-SESSION) in the blog on PostgreSQL 18.7. Another connection could read comments. The web pool had no waits. Interrupting the migration let the second story load with the report still open. [The regression](db/migration_wait_test.go) waits for both blockers before canceling just the migrator.

**Check the cause.** The first test passed with cancellation removed and a 500 ms statement timeout. [PostgreSQL uses the same code](https://github.com/postgres/postgres/blob/REL_18_7/src/backend/tcop/postgres.c#L3441-L3470) for that timeout and a user cancellation. The test [disables the statement timer](https://www.postgresql.org/docs/18/sql-set.html) inside just the waiting migration’s transaction. Now leaving out cancellation should fail at the outer deadline. A lock timeout also fails this test.

**Choose a wait per deployment.** [GitLab](https://docs.gitlab.com/development/migration_style_guide/#lock-retry-methodology-at-the-sql-level) retries some migrations. [Goose v3.30.2](https://pressly.github.io/goose/databases/postgres/#set-a-lock-timeout) let us use `SET LOCAL` for one SQL migration. We saw the same queue and timeout. Its session’s limit returned to zero after rollback. Goose tracked that step in its own history. Tram’s [Go migration](db/migrate.go) would need a way to request a transaction setting or hand the step over. The [blog command](REFERENCE.md#restore-a-story-while-a-migration-waits) already takes PostgreSQL startup settings. Those apply across the session. One attempt waited about 600 ms for bookmarks and then [a full second](https://www.postgresql.org/docs/18/runtime-config-client.html#GUC-LOCK-TIMEOUT) for posts with a one-second limit.

**Leave the retry to the operator.** The first change to bookmarks had committed. The old build could serve a post but refused migration. The new build named the next pending version. After retry we found both stories, the reply, its receipt and one pending notification. An append to a file in the interrupted callback ran on every attempt. The version was recorded once. Automatic retries could repeat work outside the transaction.

On SQLite with a rollback journal even the [first commit](https://www.sqlite.org/lang_transaction.html) failed with a busy database. Nothing new was recorded.

**MySQL 8.4.13 with InnoDB.** Try the same report, ALTER and second read in three sessions on a disposable database. We kept `innodb_lock_wait_timeout=1` on the ALTER session. Changing its [metadata lock wait](https://dev.mysql.com/doc/refman/8.4/en/metadata-locking.html) with [`lock_wait_timeout`](https://dev.mysql.com/doc/refman/8.4/en/server-system-variables.html#sysvar_lock_wait_timeout) from three seconds to one cut the wait for post 2 from three seconds to one. Both times the ALTER failed with 1205. `performance_schema.metadata_locks` showed both the pending exclusive lock and a waiting reader. Retrying after the report ended kept both stories. Direct SQL only. MySQL and Aurora MySQL remain unsupported. No change to app defaults. See sections 5, 6 and 13.

## D224. Add a calendar without moving the news

**Confirmed for a new feature.** [Moving existing models](#editing-a-model-across-desks) touched 27 editable files. Instead, [start with `calendar.Event`](REFERENCE.md#start-a-calendar-beside-the-news). A [Rails namespace](https://github.com/rails/rails/blob/v8.1.4.1/railties/lib/rails/generators/named_base.rb#L86-L90) can change the table name. Here the table stays `events` and the path stays `/events`. Keep `event.Reservations()` and its types together under [Go’s method rules](https://go.dev/ref/spec#Method_declarations). Ordinary `Post` keeps its files and imports. [Time the two layouts](DEV_LOOP.md#adding-a-calendar-to-the-journal). One story using a typed event can still cost a second.

**Who owns a table?** A route can disappear. We retired the two resources and a job still booked four seats. Keep a literal map beside the routes. This costs a line per grouped table plus a controller choice on each resource. A separate file or directory convention let an older tool rewrite eight files, report clean output and leave a broken app. It rejects the new declaration in `config/routes.go`. A migration can still commit first.

**One leftover folder.** Before the fix an importer compiled after a partial restore. The older drift check and app tests passed. “Visiting quartet” and three seats went to editorial tables despite the current title rule. The intended `performances` table stayed empty. Extend [D173](#d173-find-a-model-left-behind-after-a-restore) to the new paths. As in [D201](#d201-test-one-controller-package), [require the named model to compile](internal/project/calendar_test.go) against its package and table in the generated paths. The older tool can miss a leftover folder. Now the stale writer fails to compile. [Stop watchers](REFERENCE.md#recover-a-model-after-a-partial-restore) before a switch. A watcher that saw the config last had already changed 12 files.

**Use the Go names in the app.** A list of reserved variables missed `input.Style`, `message.Letter` and `int.Number`. All three passed generation and failed compilation. Check the identifiers in each scaffolded Go file before dropping an import alias. In an existing controller directory, read the package clause. Adding `calendar.Venue` beside `package desk` used to create two packages in one directory.

**Respect the app’s module.** The journal passed its tests with another project in `app/models/legacy`. Scaffolding `legacy.Holiday` wrote a model there. Migration and the drift check passed. Go could not import the new type from the journal. Look for a nested `go.mod` on the way to a file Tram would write or remove. Check again after the scaffold inspects the migrations. An imported controller in a separate module still works until a scaffold would write into it.

**Cost for existing apps.** Even an explicit local replacement can hide a test. On [the older tool](https://github.com/tramhq/tram/commit/2f377935961d704a9f5cc0ce4caa07ecb4f89529), `go tool tram test` passed. Naming the replaced `app/models` package directly failed `TestHeadline`. After the [module change](REFERENCE.md#upgrade-an-installed-app) the same app command caught it. The original post and a new one both used the same custom method.

**Check a running tool too.** Only a view signature using the package should import it. An unrelated `calendar.Style()` can be an app helper. Copying the watcher’s state meant the new package list never survived an edit. [Removing the last package](internal/generate/model_packages_test.go) left an import that a fresh run removed.

**Try the next change.** [Shopify found dependencies by running tests in isolation](https://shopify.engineering/a-packwerk-retrospective). A new maintainer added speakers to an edited event page with one command and wrote one test. Two festivals with the same title kept their own dates, bookings and speakers. A rejected topic kept the name. With news broken, the test took 0.535 s including compilation. The whole app failed on the news edit. The maintainer needed a previous test for the imports. Include [an example](blog/README.md#grow-a-feature-in-its-own-go-packages). This trial used SQLite and a local tool replacement.

**Try [sqlc](https://github.com/sqlc-dev/sqlc/releases/tag/v1.31.1) on two reads.** In the same journal it removed scanners for the latest event and a list with counts and seat totals. It needed SQL, schema, configuration and an adapter. Reversing the sort in SQL left the app tests green on stale results. `sqlc diff` caught it. Using the existing `Last` with one app query took 23 Go lines. Neither report moved the generated writes or validation out of the shared package. Keep [the current generator](#can-sqlc-take-over-model-queries). See sections 2, 4, 5, 6 and 13.

## D225. Recover a MySQL migration after a disconnect

**Prove two things.** Did this change finish on this database? Does the application still own the result? On MySQL 8.4.13, [creating an InnoDB table](https://dev.mysql.com/doc/refman/8.4/en/implicit-commit.html) committed it before the program could record the version. In the [newspaper exercise](internal/check/testdata/mysql/#recover-the-editors-notes) an editor could still change another story. Restoring yesterday’s database would lose that edit.

**Check the interruption.** Removing `SetMaxIdleConns(0)` left both the [earlier check](internal/check/testdata/mysql/native_test.go) and the new one green. [Closing the Go connection](https://pkg.go.dev/database/sql#Conn.Close) returned the same session to the editor. Verify that MySQL saw the connection end before continuing. Compare each version separately too. Joining with commas let one row stand in for two.

**A matching table.** After a successful creation another owner copied the table using [`LIKE`](https://dev.mysql.com/doc/refman/8.4/en/create-table-like.html). It kept the identifying comment. Restoring the missing foreign key and the same row gave us identical `SHOW CREATE TABLE`, version records and app data. Recording success on a copy with another owner let the editor overwrite that owner’s note. The [InnoDB table ID](https://dev.mysql.com/doc/refman/8.4/en/information-schema-innodb-tables-table.html) changed on replacement and also on a legitimate rebuild.

**What justified recovery?** In a separate trial we controlled who could change the schema. We knew the [log positions](https://dev.mysql.com/doc/refman/8.4/en/show-binary-log-status.html) before the change and after disconnect. We checked the [recorded statements](https://dev.mysql.com/doc/refman/8.4/en/show-binlog-events.html) through the editor’s next write. That required extra privileges and an unbroken record. Keep those out of the app. Without independent evidence stop before claiming the table.

**Would a library help?** We closed the Go connection or exited [Active Record 8.1.4.1](https://github.com/rails/rails/blob/v8.1.4.1/activerecord/lib/active_record/migration.rb#L1537-L1547) immediately before or after one `CREATE`. [golang-migrate v4.20.1](https://github.com/golang-migrate/migrate/blob/v4.20.1/migrate.go#L738-L750) handled locking and left version 3 dirty in both cases. Its [default history](https://github.com/golang-migrate/migrate/blob/v4.20.1/database/mysql/mysql.go#L30) expected a `dirty` column in Rails’ `schema_migrations`. A separate table preserved both Rails versions. The [manual repair](https://github.com/golang-migrate/migrate/blob/v4.20.1/FAQ.md#what-does-dirty-database-mean) still needs judgment. Forcing version 3 on a missing table made the next run report no change. The first note failed because the table was missing. We would also need to map Tram’s Go registrations to one numeric position and supply the SQL.

**Create the key with the table.** The [blog’s receipt migration](blog/db/migrate/2026121401_reply_receipts.go) adds a unique index second, within one transaction on SQLite and PostgreSQL. On MySQL two notes reused a request number between statements. The index then failed. Declaring the key in `CREATE TABLE` stopped the second use. This closes one gap for new tables. It leaves [version recording](#d147-keep-mysql-in-production), multi-step changes and Aurora MySQL open. See sections 4, 6 and 13 and invariant 6.

## D226. Test what the button sends

**Confirmed in the blog.** We disabled the hidden input behind **Close replies**. The controller tests still passed. They supplied `closed=true` themselves. [Chrome](internal/check/live_replies.go) clicked the button and received HTTP 400. Now [check the intact input and button](blog/app/controllers/reply_settings_test.go) and post the value independently. Do the same for [saved posts](blog/app/controllers/saves_test.go). This small check also flags an attribute edit. A disabled fieldset around the button can still stop a click.

**Keep the hidden field.** We moved each answer to the clicked button, for example `name="closed" value="true"`. Closing, reopening, saving and removing worked on all 32 clicks across two versions in both tab orders. It broke [the two-server rehearsal](blog/testdata/retry/retry_test.go). That client reads a hidden field. A [button sends its value only when it submits the form](https://html.spec.whatwg.org/multipage/form-elements.html#the-button-element). No markup or client change is needed to strengthen these tests.

**Which question?** [Redmine](https://github.com/redmine/redmine/blob/467937a6ca2966da803ae5646fa228a7db08f440/test/functional/issues_controller_test.rb#L3656-L3675) checks project names and IDs together. [Check the reservation question and guest counts](internal/project/testdata/rsvp/app/controllers/choices_test.go) against expected seat totals. The menu could still say “guests” while its [accessible name](https://www.w3.org/WAI/ARIA/apg/practices/names-and-descriptions/) asked about everyone. Chrome exposed the different question with `aria-label`. With `inert` the menu disappeared from its accessibility tree and the button received no click. The earlier test stayed green in both cases.

**Who maintains the check?** An input outside the form used its ID to add a second value. Chrome sent `seats=4&seats=3`. A button with its own action sent the booking elsewhere. A 28-line check of the exact form caught both. It missed an enclosing disabled fieldset and failed on harmless help text. A shared assertion shortened the app file from 46 lines to 14 but took 204 lines with [x/net/html](https://pkg.go.dev/golang.org/x/net/html) before tests. [Cascadia](https://pkg.go.dev/github.com/andybalholm/cascadia@v1.3.5) saved six of those. The assertion passed when another input’s `dirname="seats"` added `seats=ltr`.

Keep the check specific to this small form. Revisit when another app needs the same rules. Keep [earlier submissions](internal/project/testdata/rsvp/app/controllers/reservations_test.go) and [the real browser rehearsal](internal/project/testdata/rsvp/) separate. See sections 3, 6 and 13.

## D227. Give a reader a way back

**The failure.** In Chrome we opened **Save for later**, removed the story from a disposable blog database and clicked. The database had no bookmark. The only text on screen was `404 page not found`. The [app test](blog/app/controllers/saves_test.go) keeps the old form token, checks the result and tries three stale links.

**Start inside the action.** [One view](blog/app/views/errors/missing_post.html) and three checks for `sql.ErrNoRows` worked for both Save actions and for a missing story number. Prefer [an explicit response](blog/app/controllers/corrections.go) when one action needs to preserve a draft or explain the outcome. But `/posts/old-slug` reached no action. [The generated adapter](blog/internal/router/router_gen.go) read the ID first. This is a test of a missing link. [Keep existing links](REFERENCE.md#keep-an-existing-link) when taking over a route.

**Who can tell which page to send?** [Returning an error in Go](https://go.dev/blog/error-handling-and-go) lets Tram decide before writing. A `net/http` wrapper watching the status also replaced a deliberate text 404. A shared page for every mapped 404 turned missing files into HTML and broke [the archive test](blog/app/controllers/archives_test.go). [Rails](https://github.com/rails/rails/blob/v8.1.4.1/actionpack/lib/action_dispatch/middleware/public_exceptions.rb#L53-L58) looks for a file by status. [Redmine](https://github.com/redmine/redmine/blob/467937a6ca2966da803ae5646fa228a7db08f440/app/controllers/application_controller.rb#L622-L646) distinguishes HTML from other formats. [chi’s NotFound](https://pkg.go.dev/github.com/go-chi/chi/v5#Mux.NotFound) is for unmatched paths. The paths in this case matched.

**Select the page where the app declares the resource.** [Posts and saves](blog/config/routes.go) each name `MissingPost`. One declaration covers every action of a resource, including future ones. Existing controllers and test setup stay the same. Keep [the existing 404 mapping](app/http.go). The generated router passes a typed function to call on a miss. The generated import goes only into the package registering the resource. A broken view there can stop every router using the package from building. The starter selects none. The [route declaration](internal/generate/routes.go) already requires field names. If other Go code constructs `route.Resource` by position, name the fields before upgrading.

**Try another feature.** With just [the guide](REFERENCE.md#give-a-reader-a-way-back) and the app, a second maintainer gave missing archive months their own page. Only the history router and view changed in generated code. The history test still passed with a broken main controller. Removing the choice made the new assertion fail.

**Recovery.** Discovering a page by filename risked changing older apps and let the old tool remove the behavior on regeneration. The previous generator stops on the explicit field before writing. Use [the app’s tool](REFERENCE.md#give-a-reader-a-way-back). A typo, a deleted source or a view needing arguments stops generation. Fix the declaration or restore the view, regenerate and run the test. Drop the selection and regenerate before switching back to an older tool. See sections 3, 6 and 13 and [D21](#d21-route-and-form-conventions).

## D228. Test the starter from this checkout

**A passing test of the wrong app.** In a disposable copy of [this revision](https://github.com/tramhq/tram/commit/f19172dbdb0c5fa5542f76c6429f4196c8d259a5), install `./cmd/tram` into a private directory. Remove the database argument from `router.New` in [the starter](internal/project/starter/main.go.tmpl). Install again in another directory. Put the first one earlier on `PATH` and run `go run ./internal/check benchmark`. We got a browser reply in 8.104 s and the check passed. The second executable created an app that failed to compile at `router.New()`.

**The first command matters.** The old executable supplied the embedded files for `tram new`. Both generated apps pointed to the same source directory. [The app’s commands](#d196-run-the-apps-command-by-name) used the same tool. Even `go version -m` reported the same development version for both installations. [templ](https://github.com/a-h/templ/blob/v0.3.1118/cmd/templ/generatecmd/modcheck/modcheck.go#L46-L74) compares the generator version with the app’s requirement. Comparing those versions would miss this change.

**Install for the check.** Use [Go’s installer](https://go.dev/ref/mod#go-install) and [path lookup](https://pkg.go.dev/os/exec#LookPath) in the [benchmark](internal/check/benchmark.go). [The workflow](.github/workflows/gaps.yml) also runs `go install` on the runner. That step alone left the direct command exposed. Calling an absolute path bypassed app tool selection. Keep the bare `tram` calls. Use a separate directory for the installation and start the clock with the empty directory. A colon in a temporary directory name split the search path and let the earlier executable win again. Stop before creation if the directory cannot be used. Restore the caller’s path before continuing to the next check. [The package check](internal/check/consumer.go) still exercises a versioned install.

**Make it fail.** [A tiny checkout](internal/check/benchmark_test.go) records the name used to start its command, then exits. With the earlier check the record was missing. With the change, the [workflow command](.github/workflows/gaps.yml) also caught the broken starter at `tram test`, even with a working installation first on the original path. This shows how a local check could pass by mistake. We found no evidence that it happened on GitHub. See sections 3, 6 and 10.

## D229. Count the calls in a model transaction

**A reader moves one story.** Keep the [original list](#d105-keep-older-links-stable-after-a-list-is-cleared) in save order. Give tonight’s list its own positions. [Fizzy](https://github.com/basecamp/fizzy/blob/e1768522fab84f73d1c5877b3a0ad9667f9f7175/app/models/column/positioned.rb#L10-L24) swaps neighbors. [Redmine](https://github.com/redmine/redmine/blob/467937a6ca2966da803ae5646fa228a7db08f440/lib/redmine/acts/positioned.rb#L103-L116) shifts a range. In a blog trial, rewriting each position took 32 calls for 30 stories and 202 for 200, even to move one place.

**Keep the old writer.** In [the exercise](blog/testdata/readingorder/order.go) each save starts with its own ID as its position. The new column defaults to zero, which means use that ID. Move the positions among existing saves, including across gaps. A previous app can keep inserting and deleting. With a stale position alone, removing save 4 and saving it again as 5 let an old tab change `5 3 2 1` to `5 1 3 2` on both engines. Check both save IDs for this reader inside the transaction.

[Keep the cursor open](blog/testdata/readingorder/order_test.go) through the migration, move, removal and re-save. On PostgreSQL serialize moves for one reader and hold both endpoints against deletion. A hash collision can make unrelated readers wait. SQLite reserves the writer. This is a live list. On PostgreSQL an earlier allocation committed after a move and turned `1 3` into `1 2 3`.

**Calls, writes and reads differ.** Three calls changed two neighbors or all 200 saves. PostgreSQL scanned 200 rows twice in one plan for two neighbors. In a separate trial, splitting the bounds for moved and unmoved saves and adding a reader, position and ID index helped at 5,000 saves. It slowed a run of 60 adjacent moves at 200 and at 30 among 20,000 other saves. We used one warm transaction per run and rolled it back. Keep the simpler query here. The list reads every save. This is a model exercise, with no new blog screen or capacity claim.

**What does the maintainer write?** [sqlc v1.31.1](https://github.com/sqlc-dev/sqlc/tree/v1.31.1) generated one Go package for the longer query on both engines. Use PostgreSQL generation, named arguments, a boolean cast and separate locking and ordinary reads. Its SQLite parser rejected the update. The generated scanner handles the rows. Its [database interface](https://github.com/sqlc-dev/sqlc/blob/v1.31.1/internal/codegen/golang/templates/stdlib/dbCode.tmpl#L1-L14) requires `PrepareContext`, so we had to check that the transaction supplied it. We saved 11 lines of Go and added 35 lines of schema, queries and configuration plus 164 generated lines. A misspelled result column survived generation and default vet. [Preparing against a migrated PostgreSQL database](https://docs.sqlc.dev/en/latest/howto/vet.html#sqlc-db-prepare) caught it. So did the app test on both engines. We switched back to ordinary SQL and reran the same tests. Revisit when several writes can share the generation setup.

**Keep the test independent.** A broken export controller stopped the model test from compiling. An 11-line helper could capture the database from a dummy router factory. [Another maintainer](#d123-test-a-job-while-a-page-is-broken) had already needed an unused HTTP handler. Reuse [the counter](#d149-count-sql-calls-for-the-whole-request) directly on a [test database](REFERENCE.md#count-calls-in-a-model-transaction). Keep the real transaction and verify the committed order. No generator change. See sections 4, 6 and 13.

## D230. Test the worker the app registers

**Extend [D192](#d192-keep-the-promise-made-to-a-queued-job).** Two people booked two seats. The next worker confirmed three. On rollback two guests plus their host booked three seats and the earlier worker confirmed four. Both queues emptied. [The form](#d219-keep-the-number-of-seats-in-an-open-reservation) and the stored count were right. The tests passed because they supplied the right function. The servers had a different function under the same job name.

**Keep the list in the app.** The [blog](blog/main.go) uses the local variable `schedules` just once, in `jobs.Serve`. Dropping just the last argument leaves an unused variable. Building the list with `append` at the call site hid that error. A new list type with a serving method still allowed a different list at startup. A callback that captured the final arguments had to repeat the server signature.

**What must the next maintainer know?** A list of signed ID jobs needed a second path for a plain job. It missed a change to drain. [Select the worker](REFERENCE.md#check-which-worker-will-run) from the same schedules the server uses. Check whether it accepts new work. A drain still handles an [earlier run](apptest/jobs_test.go). Check the result too. Only the app knows that three seats is wrong. Keep direct handler tests. No change to the starter, generation, database or queue format.

**Why here?** [Active Job](https://github.com/rails/rails/blob/v8.1.4.1/activejob/lib/active_job/test_helper.rb#L724-L730) instantiates a job from the test queue. In the same reservation app [River v0.51.2’s test worker](https://github.com/riverqueue/river/blob/v0.51.2/rivertest/worker.go#L66-L82) confirmed two. We rolled back the test transaction and started the client with the [registered worker](https://github.com/riverqueue/river/blob/v0.51.2/worker.go#L133-L176). The same job confirmed three and finished. River handled persistence and worker shutdown. Moving to its migrations, drivers and argument type would still leave the selection to test. Keep [Tram’s queue](#d165-queue-work-for-one-record) and share its registration checks.

**Start both versions too.** We handed a pending booking between an [earlier](https://github.com/tramhq/tram/commit/9aafafde0df6f85e70ec15ead82f69b855245ea7) and a [later](https://github.com/tramhq/tram/commit/65960528d1b100cfa7675d6aa2557ae958b9452b) installed build in both directions on SQLite and PostgreSQL. Renaming a Go function worked. A server missing the worker still served pages and left one job pending. Restarting with the right worker finished it once. These trials read a confirmation row on a disposable database. They did not deliver mail. The [blog server check](internal/check/scheduled.go) also distinguishes a clock from an on-demand registration. See sections 2, 4, 6 and 13.

## D231. Choose a discussion on My posts

**Read the replies when the author opens the list.** [Redmine shows the count and last reply](https://github.com/redmine/redmine/blob/467937a6ca2966da803ae5646fa228a7db08f440/app/views/boards/show.html.erb#L50-L54). A new blog maintainer found the route and followed the shared view’s `IndexData` through regeneration. With separate reads we got a count of 31 beside reply 32. Fetching both together still allowed an old title beside a reply committed with the new title. A [snapshot](blog/app/controllers/history/archives.go) worked. [One statement](blog/app/models/discussions.go) keeps the session and page at two calls.

**How much precision?** Like [GitLab’s counters](https://docs.gitlab.com/development/merge_request_concepts/performance/#badge-counters), show a lower bound for large discussions. Compare counts through 1,000. Keep the exact total [one click away](REFERENCE.md#check-a-busy-discussion-on-my-posts). In two short trials, requesting one author’s list 200 times a second with 100,000 replies on one post pushed a quiet guest’s 95th percentile for posting a reply to 781 and 785 ms on SQLite. A prototype counting up to 1,001 matches gave 8 and 9 ms on that machine.

**Check the misses too.** Even with the limit, PostgreSQL 18.7 using equality read the whole discussion for stories with no replies. [Use the one-key range](#d158-count-the-work-behind-one-readers-page) on the paired index. The quiet page went from 42,903 shared block accesses to 123. Keep the 21st story for the link alone. Plans depend on data and statistics.

**A limit on matches can still miss the budget.** A reviewer interleaved 10,000 replies to each of 20 stories. PostgreSQL built a [bitmap](https://www.postgresql.org/docs/18/indexes-bitmap-scans.html) first. With previews, the list visited 200,020 entries. The older story alone needed 100,001 visits but passed the block check. [Order the sample like the index](https://www.postgresql.org/docs/18/indexes-ordering.html). On 17 and 18 the [test](blog/app/models/discussions_test.go) then saw 20,040 and 1,002. The full page still touched over 3,500 blocks.

**What about [MySQL](#d147-keep-mysql-in-production)?** The same shape worked on InnoDB 8.4.13 with `?` bindings and `utf8mb4_0900_bin` author IDs. With all 100,000 replies on one story, [the plan](https://dev.mysql.com/doc/refman/8.4/en/explain.html) scanned 100,000 index entries backwards for each of 20 empty previews. With `MAX(id)` the quiet page took under a millisecond. The busy page then read all 100,000 entries three times. Repeat both cases before supporting MySQL.

**Why skip a stored summary?** On PostgreSQL one [worker](#d165-queue-work-for-one-record) finished last with the original text after a second had saved a correction. Count and ID matched. The queue emptied. Rejecting ties lost a valid edit on both engines. Rebuilding under a lock recovered after interruption. A [counter updated with each write](https://guides.rubyonrails.org/association_basics.html#counter-cache) also made reads cheaper. Both needed every writer to participate, including imports and older servers. [Unique jobs](#d174-count-replies-for-one-author) cannot help with a change nobody enqueued.

**Try sqlc again.** In the snapshot version [sqlc v1.31.1](https://docs.sqlc.dev/en/v1.31.1/howto/select.html#passing-a-slice-as-a-parameter-to-a-query) handled binding and scanning in two private packages. Using SQLite’s slice syntax in PostgreSQL mode passed generation, default vet and a one-story check. Two stories lost one excerpt on SQLite and returned 500 on PostgreSQL. With separate dialects the adapter alone took 60 lines against 48 for the original model code. Switching back kept the app tests. Keep shared filters in Go. See [D154](#d154-choose-what-tram-must-maintain) and sections 4, 6 and 13.

## D232. Move only the imported replies

**Keep the row triggers.** [Discourse](https://github.com/discourse/discourse/blob/3bf7421445dc3d4dd98fc205015bbc2819070add/app/models/post_mover.rb#L32-L47) can move posts to an existing topic in a transaction. Our [narrower correction](REFERENCE.md#move-an-imported-discussion) covers an import with known IDs and no notices of its own. The guest in the middle has a receipt and a queued message. Moving the first 26 replies left the right totals on both stories and moved that guest instead of the last imported reply.

**One commit, several statements.** Use the [blog’s reply lock](#d186-lock-the-post-before-a-rails-import) on both stories in ID order. Update groups of 500 by source story and imported ID. Compare every returned row with the approved list by ID. [SQLite](https://www.sqlite.org/lang_returning.html) can return them in any order. Here only the story number changes. Check the body and dates before committing. The [Go exercise](blog/testdata/pressure/move_test.go) uses the existing driver and scanner. A temporary table and one joined update also worked, at the cost of holding one connection through setup and cleanup and matching timestamp types. Neither design needs a new bulk API. A team without the original list needs another way to establish membership.

**[On MySQL 8.4.13](internal/check/testdata/mysql/#move-just-the-approved-replies)** the [update](https://dev.mysql.com/doc/refman/8.4/en/update.html) could not return the rows this way. An editor changed `Cafe` to `CAFÉ` at the same timestamps. A guard on every original value still moved the new text under `utf8mb4_0900_ai_ci`. An ordinary [repeatable read](https://dev.mysql.com/doc/refman/8.4/en/innodb-consistent-read.html) could also miss the edit. Read each row back by ID **after** moving it, still in the same transaction. Comparing in Go caught the edit and rolled back both moves. This assumes the move itself leaves the body and dates alone. [MySQL remains unsupported](#d147-keep-mysql-in-production).

**Who waits?** In a local Linux trial, start two guests on separate connections after 500 updates. We allowed a second for the move and the affected guest, 100 ms for a guest on a third story. Times in ms for 10,000 replies, including time spent observing the wait.

| Database | Move | Guest on Busy | Other guest |
| --- | ---: | ---: | ---: |
| SQLite file | 109 | 110 | 137 |
| PostgreSQL 18.7 | 1,711 | 1,680 | 4.6 |

Both SQLite guests waited to start their transactions. PostgreSQL identified the mover [blocking the guest](#d194-find-out-why-a-reply-is-waiting) inside a transaction. A separate run also missed both the SQLite limit for the other guest and the PostgreSQL limits for the move and the affected guest. Schedule large corrections with room for the wait. [Committing each part](#d176-import-a-discussion-in-batches) would expose a partial move. These observations do not establish capacity.

**Could we group the work?** On the temporary table version, grouping PostgreSQL revision changes by story cut one move from 1,647 to 135 ms. A [statement trigger](https://www.postgresql.org/docs/18/sql-createtrigger.html) took the larger count of old and new rows for each story. A swap plus an edit advanced both revisions by less than before. Replacing the triggers waited for an exclusive lock and the previous installer rejected the change.

More importantly, an update through an inheritance parent left both warm caches stale for a [supported leaf](#d175-check-what-a-cache-group-can-track). Run `go test -count=1 ./cache -run '^TestGroupPostgresInheritanceLeaf$'` on [PostgreSQL](REFERENCE.md#checks). The [test](cache/schema_test.go) registers the child alone. Both story revisions should advance on a move through the parent and return to zero on rollback. With the grouped trigger both stayed at zero during the move. Revisit for sustained bulk writes with a way to preserve leaf tracking and restore the previous installation.

**An open tab needs a signal.** A new GET saw the correction. Without [polling](REFERENCE.md#keep-a-discussion-current-on-two-servers), the existing stream stayed quiet for 3.1 seconds until a local broadcast. With polling, both discussions caught up in about a second. Separate requests can still straddle the commit. See sections 4, 5 and 13.

## D233. Check a saved search while typing

**Confirmed for the blog.** Keep [notices between tabs](#d157-refresh-a-private-list-in-another-tab) and [the read on return](#d183-return-to-a-saved-search). On a second screen both windows can stay visible. Gaining focus alone sent no request. Reloading found the corrected title but lost the search in progress. Give the reader [Refresh results](REFERENCE.md#keep-a-saved-list-open) for the submitted search. Keep the actual input for that account. Let a later read supersede the first.

When `BroadcastChannel` was unavailable the script stopped before installing the handlers for return and Back. Keep [those reads](blog/app/views/partials/saved_updates.html) independent of tab notices.

**Why ask the reader?** A deliberate refresh needed a session check and one list query. It made no idle requests. In a [trial on the earlier blog](https://github.com/tramhq/tram/commit/3ba53b01d12b7ee8e9cd99df67ee01ab98d5ec3c) a timer found a save and a correction within 2.6 seconds of the write response. One quiet minute cost 24 list GETs and 48 database calls. Try calling `refresh()` every 2,500 ms while the page stays visible. Count reads at the server. A slow response can lose to the next request every time.

**Could the servers share the work?** [Test Track](https://github.com/tramhq/test-track/blob/9286c126ca2c6f8c93d1db6466ce36277f766fbcb2364d2cb125296706173177/findings/003-quiet-list.md) got a private list to follow another server. We tried two counters together in the blog. Saves and removals advanced a reader’s counter. Title and reply setting changes advanced a shared counter. On a change or a new subscription the browser received a hint over EventSource and requested its own URL. Even a reader who [saved during a correction](#d181-notice-a-save-from-another-device) got the new title.

Both trials used Chrome 159 with three stories and two servers with separate pools in one process on SQLite and PostgreSQL 18.7. The temporary subscription checked both counters in one query per active server per second. One browser took 60 checks per quiet minute after startup. Adding three HTTP clients across both servers took that to 120. Neither case needed a list read while idle. Four unrelated corrections, one per check, then caused 16 list reads. Even sign-out left a subscription open. The next read cleared the list.

**With nobody watching** two PostgreSQL transactions updated different posts. The second edit took under a millisecond. Making both increment the same counter row before commit held the second up to its 250 ms lock timeout. To repeat, set `lock_timeout` locally in the second transaction. Keep the first open through the second increment. Roll both back and try without the increments.

[GitLab’s cached ETags](https://docs.gitlab.com/development/polling/) also require knowing which paths a write affects. Keep the counters and subscription out of the app. Continuous following remains open. See sections 4, 6 and 13.
