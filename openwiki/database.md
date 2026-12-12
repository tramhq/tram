---
type: Reference
title: "Migrate and read data"
description: "Trace database selection, migrations, transaction ownership and read paths. Explain how to avoid choosing the wrong SQLite file."
verified:
  - by: openwiki/0.9.0
    at: 2026-12-12T23:12:04.493Z
sources:
  - id: openwiki-source-38d434f9195f8c5e031a8bdc
    resource: repo://app/transaction.go
  - id: openwiki-source-612205a7927a5391c622baa4
    resource: repo://blog/cmd/migrate/main.go
  - id: openwiki-source-970cb741b78f4fb38bb2be64
    resource: repo://blog/db/setup/setup.go
  - id: openwiki-source-312f0ef83610d66e15668538
    resource: repo://db/db.go
  - id: openwiki-source-9756f977903642583d743186
    resource: repo://db/migrate.go
  - id: openwiki-source-38651a062ee82e68f0226d0f
    resource: repo://db/reader_test.go
  - id: openwiki-source-1b2f2ceb443bc4a551231157
    resource: repo://db/reader.go
  - id: openwiki-source-77e99eae88472a5ea884da9b
    resource: repo://db/target.go
generated: { by: "tram-batch", at: "2026-12-12T23:12:04.493Z" }
---

# Migrate and read data

## Where the database name comes from

Tram opens a writable database through `db.Open` in `db/db.go`. The name is either a SQLite filename or a PostgreSQL URL. Only `postgres://` and `postgresql://` prefixes select PostgreSQL. Any other name containing `://` or `?` is rejected.

A **blank name falls back to `tram.sqlite3`**, so a deployed binary works in an empty directory. This convenience is the main way to pick the wrong file. `db.Migrate` in `db/migrate.go` reads the target only from the `DATABASE_URL` environment variable. If that variable is unset, migrations run against `tram.sqlite3` in the current working directory.

For SQLite, `sqliteFile` accepts an existing regular file. It also accepts a missing file, but only if the parent directory exists. It rejects dangling symlinks and paths it cannot traverse. A typo or a run from the wrong directory can therefore create a fresh, empty database instead of failing. `Open` appends `foreign_keys(1)` and `busy_timeout(5000)` pragmas and limits SQLite to one open connection.

## Avoiding the wrong SQLite file

- Always set `DATABASE_URL` explicitly when migrating. Relative names resolve against the working directory.
- `blog/cmd/migrate/main.go` passes the relative dump path `db/schema.json`, so that path also depends on where the process starts. The comment on `Migrate` asks you to keep paths stable during migration.
- Keep the schema dump separate from the SQLite database and its journal, WAL and shared-memory files. Pass an empty dump path for deployment. In `db/output.go`, `checkMigrationPaths` checks paths before opening the database. For SQLite with a dump path, `checkOpenedSQLite` checks the actual database path before migration. `checkDumpFile` runs again before writing the dump.
- Pay attention to the target errors in `db/target.go`:
  - `untrackedTables`: the database has tables but no Tram history.
  - `missingMigration`: the history contains a version this build does not register. Its message explicitly says to check `DATABASE_URL`.
  - `invalidHistory`: the tracker table or its recorded versions are malformed.
- To inspect migration history in a schema-owning app, point `DATABASE_URL` at an existing development copy and run `go tool tram db:status` from the app directory. This builds and initializes the trusted migration package without applying pending versions. A successful check alone cannot identify the intended database. For read-only application queries, see `OpenReader` below.

## How migrations run

Apps register migrations from `init` functions with `db.Migration`. For example, `blog/db/migrate/2026121204_create_bookmarks.go` registers `2026121204_create_bookmarks`. The migration creates a `bookmarks` table and adds a unique index on `reader_id, post_id`. The migrate command only sees these migrations because `blog/cmd/migrate/main.go` blank-imports `example.com/blog/db/migrate`.

`Migrate` then runs these steps:

1. Calls `checkTarget`. On PostgreSQL, the search path must contain exactly one application schema, otherwise it returns `ambiguousTarget`. On both engines it validates the `tram_migrations` shape and its collation.
2. Sorts the steps by version string. It rejects the reserved `tram:` prefix, duplicate versions and blank versions.
3. Runs each step in its own transaction (`migration.run`). If the version is already recorded, the step is skipped. Otherwise the step's `up` function runs, the new model fields are checked, the version is inserted into `tram_migrations` and the transaction commits. A failed version rolls back and can be corrected and retried.
4. Runs system installers after the pending migrations. In the blog these come from `blog/db/setup/setup.go`: `jobs.Schema`, `auth.Schema`, `storage.Schema("posts")` and `cache.Schema(Discussion)`.
5. Writes the dump if `dumpPath` is non-empty.

`db.Apply` skips the target check and the model-field checks. With `Apply`, the caller owns the target. For SQLite, the doc comment says to stop writers and run `Migrate` in a separate process. Closing inspected files can release POSIX locks held by other connections in the same process.

## Transaction ownership in requests

`app.Context.Transaction` in `app/transaction.go` begins a transaction. It commits only when `work` returns nil and the request context is still active, and otherwise always rolls back. Some rules apply:

- Nested transactions return an error.
- Pass `tx` to every query and enqueue call.
- `c.DB()` queries made during `work` join the same transaction.
- Write the HTTP response after `Transaction` returns.

`tx.EnqueueMail` and `tx.EnqueueJob` use the same `*sql.Tx`, so queued work commits atomically with your writes. For background work, `app.NewTx` wraps an existing `*sql.Tx`. In that case the caller owns commit and rollback.

## Read paths

Typed queries use `db.Context`, which exposes `DB() db.Executor`. That interface is shared by `*sql.DB` and `*sql.Tx`. `db.Collect` scans and closes `*sql.Rows`.

For read-only access, `db.OpenReader` in `db/reader.go` differs from `Open` in several ways:

- **No default.** A blank name is an error.
- **SQLite** must be an existing regular file. `:memory:`, `file:` and URIs are rejected. The file opens with `mode=ro` and `query_only(1)`. On Unix the path is resolved with `EvalSymlinks`. In `TestReaderParentPath`, `current/../file` follows the `current` symlink and reads the `public` copy.
- **PostgreSQL** forces `default_transaction_read_only=on`. It first removes any case variants supplied in the URL. It requires a database name, and its errors avoid echoing credentials. SQL can still override the default, so use a role with only the required `SELECT` grants.

`db/reader_test.go` expects writes through a reader to fail. SQLite should return `SQLITE_READONLY` (code 8) and PostgreSQL should return SQLSTATE `25006`.

## In this guide

- [Run the reference blog](quickstart.md)
