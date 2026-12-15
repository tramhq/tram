# Blog

Run these commands in the folder with `go.mod`. `go tool tram` uses this app’s version of Tram.

Reviewing a change? Run `go tool tram generate --check` first on a clean copy. If it lists files to create, update or remove, run `go tool tram generate` in the working copy. Review and commit the changes and check the new commit. `go tool tram test` regenerates first and can hide an incomplete submission.

If the saved schema no longer generates a model file, stop old watchers. Restore the matching files together or move the leftover outside the app. Check the model methods and callers too. Run `go tool tram generate` and `go tool tram test` in the working copy.

Check that `DATABASE_URL` points to this app’s development database. If unset, migrations update `tram.sqlite3` here.

For an **existing** database, inspect the recorded app versions before migrating. With trusted app code, run `DATABASE_URL=path/to/copy.sqlite3 go tool tram db:status` or use your PostgreSQL URL. A pending version is normal. If this build lacks an applied migration, stop and check the target and app revision. Restore the missing registration from version control. Never remove a history row to get past the check. This command builds and initializes `db/migrate` and its imports. It skips the rest of the app. See `go tool tram db:status --help` for limits.

Tram’s migration commands stop before writing if the target schema has application tables but no Tram migration history. Leave `db/schema.json` for the generated schema. Use a separate SQLite filename or PostgreSQL URL. A deployed migration passes `""` as the dump path to `db.Migrate`.

```sh
go tool tram test
go tool tram db:migrate
go tool tram dev
```

Open [the app](http://127.0.0.1:3000/) when Tram prints the address. The first page waits up to 30 seconds for the initial build. If you see a waiting message, check the terminal. Fix any errors, save, then refresh after `tram dev: app ready`. A later broken edit keeps the last working app available.

If the app needs sign-in, check [main.go](main.go) for the account command. After migrating, add a development account with `go run . account:add --dev` for generated authentication or `go run . author:add --dev` for the reference blog. Use the prompts. For a standalone deployment the same command omits `--dev`. Development accounts and deployed accounts are separate.

## Read another app’s data

Skip migrations on the source. Pass an existing SQLite filename or PostgreSQL URL to `db.OpenReader(ctx, source)`. Write the query against the existing columns and enforce your app’s publication and access rules. See `go doc github.com/tramhq/tram/db.OpenReader` for connection defaults and permissions.

For standard resources you can choose a public URL without renaming the table or Go helpers. For example, add `Segment: "stories"` to an existing `posts` declaration and `Segment: "replies"` to its nested `comments` declaration. Keep `Under: "posts"`. After `go tool tram generate`, `routes.PostCommentsPath(7)` returns `/stories/7/replies`. The previous paths get no automatic redirects. Check links, form submissions and any URLs saved outside the app before switching.

To keep an existing read address, give a `route.Show` resource a `Path` such as `"/{year}/{month}/posts/{id}.md"`. Each name supplies a string to `Show`. Generate the routes and try the exact old link in a test. See `go doc github.com/tramhq/tram/route.Resource`. Use `ctx.Markdown(text)` for the source without rendering it.

## Follow one request

Run `go tool tram --help` for the commands in your pinned version. Add `--help` after a command, as in `go tool tram generate --check --help`, to read about it without changing this app.

1. Run `go tool tram routes` to find the method, URL, action, path helper and permitted body fields declared in [config/routes.go](config/routes.go). It works before migration and while the app is broken. A dash in `PERMIT` means Tram binds no fields for the action. Check the controller for other inputs, including uploads, and for access rules. Test a real request.
2. Find the action and its tests in [app/controllers](app/controllers/). Follow calls into the model and the [HTML view](app/views/). Startup and the HTTP handler live in [main.go](main.go).
3. Add a test for the behavior you want. Run `go tool tram test` to regenerate and test in isolation.

If `routes` lists a subpackage such as `app/controllers/history`, run `go tool tram generate --check` and `go test -count=1 ./app/controllers/history` first. The app’s `apptest` builds all controllers. See the [isolated test example](#grow-a-feature-in-its-own-go-packages).

For a GET form, call `query, err := ctx.Query()`. Return `err` for a malformed query. Check `len(query["q"])` before `query.Get("q")` if your action expects at most one value. Use `net/url` to build links, for example `url.Values{"q": {term}}.Encode()`. That keeps a literal plus sign distinct from a space. Submitted values can appear in shared links and browser history.

For an example of `if`, `else` and `for` in a view, run `go doc github.com/tramhq/tram/view`.

Edit source files. Tram owns `db/schema.json` and files ending in `_gen.go`. For a route or view change, run `go tool tram generate`. For a schema change, add a migration in [db/migrate](db/migrate/) and run `go tool tram db:migrate`. Both commands work while the controller is broken. Review the generated diff with your changes.

## Test two people in one app

In a controller test, import your app’s `apptest` package. Each `apptest.New(t)` creates an isolated app. Use `NewBrowser()` to share its data, fixtures, cache, jobs, mail and uploads. Each new browser starts signed out. With generated sign-in, try this in a test.

```go
author := apptest.New(t)
author.As(author.LoginAccount("first"))
reader := author.NewBrowser()
reader.As(reader.LoginAccount("other"))
```

Make requests in turn with `author.Get(path)` and `reader.Post(path, form)`. Each browser keeps its own cookies. Calling `As` again switches that browser’s account.

After `As`, `Post` supplies the browser’s current token unless you set `_csrf`, so use `FormToken()` only to read a hidden `_csrf` field. `AssertEmailEnqueued(want)` checks that the app queued one matching message and no others.

Two browsers still share one process. To test separate copies of the compiled app, see `go doc github.com/tramhq/tram/apptest.SharedDatabaseURL`. To check pending mail on a test deployment before starting a sender, see `go doc github.com/tramhq/tram/apptest.PendingEmails`.

## Count SQL calls for one request

In a controller test use `s := apptest.NewWithSQLCounts(t)` when you want to check the work behind a page. Use your app’s own `apptest` package. Make a request, check the visible result and read `page.SQLCalls()` from the response. Try one record and a full page. You can create more rows without posting forms. For the [account example](#add-a-feature), pass `s` to `models.Accounts().Create(s, models.AccountParams{Name: "Acme"})` and check the returned error. Adding a lookup for each record should fail the test even if the page looks right.

This counts attempts to query or execute SQL through that test app’s database pool during the request. Make requests one at a time and keep other work off that pool. Setup and the form helper’s separate token request are outside the count. A retry can add calls. One call can still read a whole table. See `go doc github.com/tramhq/tram/apptest.Response.SQLCalls`.

Keep `apptest.New(t)` for ordinary tests. After upgrading Tram, run `go tool tram generate` to refresh the app’s test helpers.

## Check a live update

For a public stream use `next := s.OpenPublicStream(path)`. This guest starts without cookies. Check `next()` once for the initial HTML. After saving a change, check `next()` for the new content. The test closes the connection.

With `s := apptest.NewWithSQLCounts(t)`, put the save and the wait for the update inside `s.CountSQLCalls(func() { … })`. This counts all calls on the pool during that function, including any setup or helper requests. Read the form before you start. See `go doc github.com/tramhq/tram/apptest.Session.OpenPublicStream`.

## Recover from a migration error

Check which version failed. If the command rejected a field before recording its version, correct that migration and rerun `go tool tram db:migrate`. For example, a required title uses `t.String("title").Null(false)`. For deployment, rebuild before retrying `./server migrate`. Earlier successful versions stay applied.

An upgrade skips recorded versions. Editing one will not change an existing database. For a missing writable field, add a new migration. If an old command recorded an invalid field, plan a repair on a copy and preserve later writes. If the app owns its tables, also [try a fresh install](#run-the-compiled-app). Create each parent before the child that references it, even within a single version.

## Run the compiled app

Start in the folder with `go.mod` on a clean copy of a trusted commit. Tests run app code. For CI, run the lines from `set -e` through the build command as one standalone shell script before anything regenerates files. The binary is `server` in the printed directory.

If `--check` reports stale files, run `go tool tram generate` in a separate working copy. Review the changes and submit a new commit.

For an app that owns its tables, try the whole block on Linux. The two `env -i` calls run the binary with a fresh SQLite database and no inherited database, storage or mail settings.

```sh
(
  set -e
  go tool tram generate --check
  go test -count=1 ./...

  demo=$(mktemp -d)
  printf 'Trial directory %s\n' "$demo"
  CGO_ENABLED=0 go build -o "$demo/server" .
  cd "$demo"
  env -i ./server migrate
  env -i ADDR=127.0.0.1:3001 ./server
)
```

Open [the local server](http://127.0.0.1:3001/) and stop it with Ctrl+C. To keep the same data on restart, run the last command in the printed directory. `./server migrate` runs the migrations in the binary. It cannot regenerate source files. Check [main.go](main.go) if this app has customized startup or uses someone else's schema.

If the app requires sign-in, use a new test login for this empty database. In another terminal in the printed directory, run `env -i ./server account:add` for generated sign-in or `env -i ./server author:add` for the reference blog. Enter a test email address and a password of at least 15 characters. Visit [the sign-in page](http://127.0.0.1:3001/sessions) to sign in, check the current identity or sign out.

## Add a feature

A scaffold starts public. Anyone can submit a form and read saved fields. Use the auth generator for credentials. Check access before storing private data. If you take a field out of `Permit`, check the form and the values shown on a validation error too.

For a new resource, try `go tool tram generate scaffold Article title:string body:text`, then migrate and test. Check existing routes and names first. Fields can use `string`, `text` or `integer` for a signed 64-bit whole number. Scaffold the parent first for a field such as `article:references`.

To link two existing records, write a migration with two `t.References` fields such as `t.References("post").Null(false).ForeignKey(true)` and the same for `source`. Give the version a UTC timestamp after the latest one so you can keep generating migrations. Run `go tool tram db:migrate`. For multiple references to different tables, look in `app/models` for the generated record and scanner. Write your queries in a separate Go file beside them. The scaffold accepts at most one parent.

The migration for a new scaffold uses `t.NoIDReuse()`. That keeps a deleted article’s link and reply form from reaching another article when the database assigns the IDs. Earlier tables keep their old rules. Check the parent too when adding replies. Before changing an installed table, read `go doc github.com/tramhq/tram/db.Migrator.NoIDReuse` and try the upgrade on a backup.

Scaffolding builds and initializes [db/migrate](db/migrate/) and its imports to put the new migration after the registered versions. Use trusted code that only registers migrations at startup. The controller can be broken. No database connection is needed.

For example, try these two public scaffolds in a fresh app with test data. Skip the first command if you already have the generated Account resource.

```sh
go tool tram generate scaffold Account name:string
go tool tram generate scaffold Invoice account:references amount_cents:integer status:string
go tool tram db:migrate
go tool tram test
```

Start the server and open `/accounts`. Create an account, then add an invoice on that account’s page. Enter `1250` cents and `draft` for the status. Both fields are required. This account owns invoices. Signing in alone gives no protection to these public forms.

In `app/views/invoices/list.html`, keep the fields, `data-tram-submitting` message and its link inside the form so Turbo can pause edits. If confirmation never arrives, check the linked invoice list before retrying to avoid saving twice.

In [db/migrate](db/migrate/), look for `return m.AddIndex("invoices", "account_id", "id")` in the new scaffold. This helps `account.Invoices().All(ctx)` list invoices in ID order and `Last(ctx)` find the highest ID. `All` still loads every invoice for that account. If an older table lacks the index, add this line in a new migration. See `go doc github.com/tramhq/tram/db.Migrator.AddIndex`.

Need just the latest 20 invoices and a link to older ones? Run `go doc github.com/tramhq/tram/db.Collect` for a query you can add to `app/models` without editing generated files.

If the app has no sign-in yet, `go tool tram generate auth` prints the next steps. Existing actions stay public. Protect the write itself with `auth.Require(ctx)`. See `go doc github.com/tramhq/tram/auth`.

For one private row per signed-in account, set the owner from the session and check it on every read and write. In the migration, make the owner column non-null and add a unique index after creating the table, for example `return m.AddUniqueIndex("drafts", "author_id")`. Two tabs can both see an empty form. Let the database enforce the limit and handle the losing save in the app. See `go doc github.com/tramhq/tram/db.Migrator.AddUniqueIndex`.

For a checkbox, `go tool tram generate migration add invoices recurring:boolean` adds a Go `bool` with a false default. [Review and apply the migration](#add-a-column). Add `recurring` to `Permit` only if visitors may set it. To keep the choice after a rejection, add `Recurring bool` to `invoices.Input` and set `Recurring: submitted.Recurring` on each rejection path. Use `<input type="checkbox" name="recurring" value="true"{{ if input.Recurring }} checked{{ end }}>`. An unchecked box omits the field. For a required yes or no decision, send exactly one `true` or `false`. See `go doc github.com/tramhq/tram/app.Context.FormBool`.

For file uploads, see `go doc github.com/tramhq/tram/storage`. Keep local objects in `var/storage/` and back them up together with the database.

For `Create`, list the accepted body fields in `Permit`. By default they must be writable columns on the model. If the form asks for different inputs, use `Form: true` and give the controller its own parameter type. The form can share a name with a table. For `pairs`, put `PairsController` and `type PairParams struct { DraftID string }` in `app/controllers`. Each permitted field on a controller form is a string. Permit `draft_id` to receive `DraftID`. Adding a column leaves the form alone.

If a field must be a single whole number, call `ctx.Form()` and then `ctx.FormInt64(form, "revision", false)`. Check both errors. Parsing only the first string misses duplicates. For an action that reads a boolean by hand, use `Form: true`, check access and call `ctx.FormBool(form, "saved", false)` on the form. This requires a single `true` or `false`. Leave `Permit` out if the action needs no generated fields. See `go doc github.com/tramhq/tram/app.Context.FormInt64`.

When handing off a change, give the path to try, what a visitor can see or do, the files you edited, the checks you ran and anything still unverified.

### Check a rejected form

In the Article scaffold above, add this case beside the create test. Use the same app imports and add `net/http`.

```go
func TestArticleNeedsTitle(t *testing.T) {
    s := apptest.New(t)
    form := apptest.Form{"title": " ", "body": "Keep my draft"}
    page := s.Post(routes.ArticlesPath(), form).AssertStatus(http.StatusUnprocessableEntity)
    page.AssertContains("Title is required.")
    page.AssertContains("Keep my draft")
}
```

A blank title keeps the draft. If the body contains NUL or invalid UTF-8, the scaffold returns HTTP 422 without refilling any field.

Keep the response **returned by** `AssertStatus`. A content check on the original response expects HTTP 200.

Use `page.Body()` to read the whole response as a string. For example, check `strings.Count(page.Body(), "Keep my draft")` if the draft should appear just once. Report the count on failure. Printing the page can expose private data. See `go doc github.com/tramhq/tram/apptest.Response`.

## Grow a feature in its own Go packages

Most scaffolds put models in `app/models` and controllers in `app/controllers`. For a new feature that needs its own packages, qualify the first model. In a fresh app, try these commands.

```sh
go tool tram generate scaffold calendar.Event title:string starts_on:string
go tool tram generate scaffold Reservation event:references seats:integer
go tool tram db:migrate
go tool tram test
```

Visit `/events`. The tables are `events` and `reservations`. Both models live in `app/models/calendar`. Use `calendar.Events().Find(ctx, id)` and `event.Reservations().All(ctx)`. A child follows its parent's model and controller packages separately, even before migration.

[config/routes.go](config/routes.go) records model packages by table in `ModelPackages`. A generated association puts the parent and child in the same Go package. Keep the table entries when removing public routes. Use `ControllerPackage` on the route to choose where an action lives. In a view signature, use the model package as in `items []calendar.Event`.

The scaffold checks text and integers. Add your own rules in the model's `Validate` method and update the creation test and fixture examples to match. Anyone can submit the scaffold forms.

The child scaffold adds an argument to `events.Show` in `app/controllers/calendar/events.go` and `app/views/events/show.html`. If a custom page no longer matches, compare those files with a fresh scaffold in a separate app.

For all routes, use your app’s `apptest`. To test just this calendar without sign-in, save this as `app/controllers/calendar/calendar_test.go` and run `go test -count=1 ./app/controllers/calendar`.

```go
package calendar_test

import (
	"testing"

	_ "example.com/blog/db/migrate"
	"example.com/blog/internal/router/calendar"
	"github.com/tramhq/tram/apptest"
)

func TestCalendar(t *testing.T) {
	s := apptest.New(t, calendar.New)
	s.Get("/events").AssertStatus(200)
}
```

Stop old watchers before switching versions. Restore the app source, generated files and tool pin together. If an older tool expects only `var Routes` in this file, check the pin before regenerating. A migration can succeed and save the schema even when generation fails.

## Add a column

Try this in a development app with a scaffolded Post whose `posts` table appears in `db/schema.json` without `reading_minutes`. Use the exact table name.

```sh
go tool tram generate migration add posts reading_minutes:integer
```

Tram writes one editable file in [db/migrate](db/migrate/). It builds and initializes that package and its imports without a database connection. Use trusted code that only registers migrations at startup. Review the file and check pending migrations and custom model methods for conflicts the generator can miss.

The version string in `db.Migration` determines the order even if you rename the file. If Tram cannot choose a later timestamp, write a migration by hand with a version that sorts after all registered versions. Never edit an applied migration.

To check the upgrade, point `DATABASE_URL` at a development copy with existing records. Run `go tool tram db:migrate` to apply the migration and regenerate. Check the records and the generated diff. Run `go tool tram test` to check a fresh install in isolation.

Existing rows and old writers that omit the field get zero for `integer`, false for `boolean` or an empty string for `string` and `text`.

For an integer added this way, a model route binds missing and empty inputs to zero even if the HTML field is required. If choosing zero matters, [require one whole number in the action](#add-a-feature) and test an old form without the field, a blank and an explicit `0`. A separate confirmation flag can distinguish an explicit zero from older records and writes. Before showing the new form, check whether an older server could accept it and silently drop the new field.

### Let authors enter optional minutes

The migration leaves forms and permissions alone. If visitors may set this field, add `"reading_minutes"` to the posts route’s `Permit` in `config/routes.go`. For a scaffolded Post, add `ReadingMinutes string` to `app/views/posts/input.go` and put this control inside the form in `app/views/posts/index.html`.

```html
<label>Reading time in minutes (optional)
  <input type="text" name="reading_minutes" inputmode="numeric"
         pattern="[+]?[0-9]+" title="Enter zero or a positive whole number."
         data-tram-integer value="{{ input.ReadingMinutes }}">
</label>
```

The pattern catches `4.0` before the browser sends the form. The starter’s script checks the signed 64-bit range. On the server, missing or blank input binds to zero for this column. A fraction, overflow or repeated value returns 400 before the action runs.

If zero means no estimate, show only positive values. Reject negative minutes in `PostParams.Validate` with `db.Invalid`. The scaffolded controller returns 422 for that error. To keep the original spelling, including a blank or `007`, call `form, err := ctx.Form()` in the validation error branch, check the error and set `ReadingMinutes: form.Get("reading_minutes")` in `posts.Input`. Run `go tool tram test` after the route and view changes.

## Save two changes together

For one write, use the ordinary generated call. With the app’s normal database connection, `Create` waits until it has read the saved record before committing. On error, ignore the returned record. If the database connection failed during commit, the row might already exist. Check what was saved before trying again.

Use `ctx.Transaction` in an action when two database writes must succeed together. Pass `tx` to both model calls. With a Post and a nested Comment, the action can save the first reply along with the post.

```go
err := ctx.Transaction(func(tx *app.Tx) error {
    post, err := models.Posts().Create(tx, postParams)
    if err != nil {
        return err
    }
    _, err = post.Comments().Create(tx, commentParams)
    return err
})
if err != nil {
    return err
}
```

Here `postParams` and `commentParams` contain the permitted values. If the action already declared `err`, use `err = ctx.Transaction(...)`. Return each error from the callback so Tram can roll back both writes. If you ignore an error and return `nil`, Tram will try to commit. Send the response after the transaction finishes. See `go doc github.com/tramhq/tram/app.Context.Transaction`.

## Upgrade Tram

Stop every `tram dev` process watching this checkout before upgrading or switching back. An old watcher can regenerate models with the wrong tool. After testing, restart with `go tool tram dev`.

For a local Tram checkout in `replace`, keep the prior checkout available and point `replace` at the revision you want to test. Skip the `go get` command and continue with `go mod tidy` and regeneration below. For a versioned dependency, set `TRAM_VERSION` to a version or commit. In both cases, back up the database and uploads together and work on a development copy.

```sh
go get "github.com/tramhq/tram@${TRAM_VERSION:?set TRAM_VERSION}"
go mod tidy
```

If you wrap a pool or transaction in `DB()`, use `db.WrapExecutor` on the current executor each time. Test a generated `Create` through the wrapper. An unfamiliar executor now stops the insert before it runs.

Choose the regeneration step by who owns the schema.

* **Tram owns the schema.** Check `DATABASE_URL` points at your development copy, then run `go tool tram db:migrate`.
* **This app only reads another app’s tables.** Leave `DATABASE_URL` and any source connection settings unset. Run `go tool tram generate`. It uses the checked-in schema and does not contact the source.

A new nonempty `db/schema.json` includes `"$tram": 2`. If an older tool reports that it cannot read a number as a column list, keep the marker. Stop the watcher and regenerate with the app’s pinned tool. To switch back, restore the previous tool, schema dump and generated files together. Check any records written while versions were mixed.

In model code, name the fields, for example `PostParams{Title: "June issue", Body: "Plant now"}` for a post with those two fields. Old positional calls can fail to compile after regeneration. Check the old definition before naming each value. If a custom query used `postColumns` or `scanPost`, use `postProjection` and `readPostProjection` together. The generated model shows the pair. Database columns can be in a different order. Avoid `SELECT *` and `RETURNING *` here.

Finish the upgrade and run the app tests.

```sh
go mod tidy
go tool tram test
```

The first `go mod tidy` adds checksums the new CLI may need. The second picks up imports after regeneration. Review the diff and check old links and uploads before deploying.
