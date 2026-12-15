package main

import "strings"

// Match whole topics before opening an app. "tram new help" names an app.
func helpText(args []string) string {
	if len(args) == 0 {
		return ""
	}
	last := args[len(args)-1]
	if last != "--help" && last != "-h" {
		return ""
	}
	topic := args[:len(args)-1]
	for _, word := range topic {
		if word == "" || strings.Contains(word, " ") {
			return "" // A quoted "generate auth" is not two arguments.
		}
	}
	return helpTopics[strings.Join(topic, " ")]
}

const newHelp = `tram new [--reader] NAME

Create a new directory with a lower_case name, then run go tool tram test
inside it. Choose the starter by who owns the schema.

  tram new blog              This app owns its migrations.
  tram new --reader library  The original app owns the schema and writes.

Readers skip db:status, db:migrate, scaffold, migration and auth.
Test without the source first. The welcome page reads no posts.
See README.md to add a route and test which rows visitors can see.

For go tool tram dev, set SOURCE_DATABASE_URL to an existing SQLite copy
or a PostgreSQL URL with read-only access.`

const addColumnHelp = `go tool tram generate migration add table field:type

Write one editable Go migration for a table in db/schema.json.
  go tool tram generate migration add posts reading_minutes:integer

Existing rows and inserts that omit the field get zero for integer,
false for boolean or an empty string for string and text. All are non-null.
Forms and route permissions stay unchanged. Readers skip this command.

Tram builds and initializes db/migrate and its imports to order versions.
Use trusted code that only registers migrations at startup. No database
connection is needed. Review pending changes and check DATABASE_URL before
running go tool tram db:migrate, then run go tool tram test.`

var helpTopics = map[string]string{
	"": `Start a Tram app
  tram new NAME              Create an app that owns its schema.
  tram new --reader NAME     Read an existing database without migrations.

From the app root, tram uses Go's selected tool except for new and help.
Use go tool tram --help to read the app tool's instructions.

Inspect without an app build, database connection or file changes
  go tool tram routes             List declared URLs and actions.
  go tool tram generate --check   Check generated files for drift.

Work from the app root
  go tool tram generate     Refresh generated Go files.
  go tool tram db:status    List applied and pending app migrations. Skip for readers.
  go tool tram db:migrate   Apply migrations and regenerate. Skip for readers.
  go tool tram test         Regenerate and run app tests.
  go tool tram dev          Serve the app and reload changes.

Add --help or -h to a command for details, e.g. go tool tram generate --help.`,
	"new":          newHelp,
	"new --reader": newHelp,
	"routes": `go tool tram routes

List URLs, actions and path helpers from config/routes.go without a build,
schema or database. This does not check live routes or access permissions.

PERMIT lists the body fields Tram binds from the route declaration.
A dash in PERMIT means no generated binding. Check the controller for
other inputs, including uploads.`,
	"generate": `go tool tram generate

Refresh generated Go files without building the app.

  go tool tram generate --check      Report drift without writing files.
  go tool tram generate dockerfile   Add a Dockerfile.

For apps that own their schema
  go tool tram generate scaffold Model field:type ...
  go tool tram generate migration add table field:type
  go tool tram generate auth [--keep-custom-startup]

Add --help after a generator name for details.`,
	"generate --check": `go tool tram generate --check

Compare generated files with the current inputs without writing files.
This needs db/schema.json but no database connection or app build.
Review any differences before running go tool tram generate.`,
	"generate migration":     addColumnHelp,
	"generate migration add": addColumnHelp,
	"generate scaffold": `go tool tram generate scaffold Model field:type ...

Create editable app files and a migration. Scaffold actions are public.
Tram builds and initializes db/migrate and its imports to order migrations.
Use trusted code that only registers migrations at startup. No database
connection or working controllers are needed.

  go tool tram generate scaffold Post title:string body:text
  go tool tram db:migrate
  go tool tram test

For separate Go packages, use package.Model. An unqualified child follows
each parent package independently. Tables and URLs stay the same.
Run db:migrate and test after the last scaffold.

  go tool tram generate scaffold calendar.Event title:string starts_on:string
  go tool tram generate scaffold Reservation event:references seats:integer`,
	"generate auth": `go tool tram generate auth [--keep-custom-startup]

Add sign-in and password reset. Existing actions stay public.
Use --keep-custom-startup to merge startup changes by hand before migrating.`,
	"generate dockerfile": `go tool tram generate dockerfile

Add a Dockerfile without replacing an existing one. Review the build and
run commands at the top of the file.`,
	"db:status": `go tool tram db:status

List applied and pending app migrations on an existing database.
Set DATABASE_URL to a SQLite filename (default tram.sqlite3) or a
PostgreSQL URL. Pending versions are normal. Unrecognized app history
fails the command. Readers skip this command.

Applied means the version was recorded. Editing that migration won't
make it run again. On a disposable upgrade and a fresh install, try
writes the rule should allow and reject. Read back the saved rows.

Tram builds and initializes db/migrate and its imports. Use trusted
code that only registers migrations at startup. Tram does not apply
migrations, refresh the schema dump or regenerate files. SQLite may
create WAL side files. Go uses the app's normal build settings.
Workspaces and custom build flags can update Go module checksums.`,
	"db:migrate": `go tool tram db:migrate

Apply migrations, save db/schema.json and regenerate Go files.
Only run this against a database this app owns. Readers skip this command.

Pass "db/schema.json" to db.Migrate in cmd/migrate. Even with no pending
migrations, a custom command must replace db/schema.json. Write a temporary
file beside it and rename it into place. In-place updates fail this check.`,
	"dev": `go tool tram dev

Serve the app and reload changes. ADDR defaults to 127.0.0.1:3000.
Readers need SOURCE_DATABASE_URL. See go tool tram new --help.`,
	"test": `go tool tram test

Refresh generated files and run go test -count=1 ./...
To check generated files without writing, use go tool tram generate --check.`,
}
