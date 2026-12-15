package db

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	dumpformat "github.com/tramhq/tram/internal/schema"
)

type migration struct {
	version string
	up      func(*Migrator) error
}

var migrations []migration

// Migration registers a version from the migration package's init functions.
// Versions starting with "tram:" are reserved for framework tables.
func Migration(version string, up func(*Migrator) error) {
	migrations = append(migrations, migration{version, up})
}

type Migrator struct {
	ctx      context.Context
	tx       *sql.Tx
	postgres bool
	changed  map[string][]string // new fields per model, empty for a new collection method
	failed   error               // blocks commit even if the callback ignores a partial operation
}

// IsPostgres reports whether this database uses PostgreSQL.
func (database *Database) IsPostgres() bool { return database.postgres }

// SystemSchema installs framework tables and returns their exact names.
// Migrate omits those names from the dump. Start custom table names with
// an underscore (e.g. _myapp_posts) so they cannot reserve model names
// during upgrades. Pending migrations run before installers.
type SystemSchema func(context.Context, *Database) ([]string, error)

// Migrate checks the target before applying migrations. Existing tables
// beyond the tracker require recorded Tram history. Framework versions alone
// suffice only when all those table names begin with an underscore.
// These checks cannot prove ownership. Every applied app version must remain
// registered in this build. Each pending version checks new model fields
// before committing. On success Migrate refreshes the dump, including after
// an interrupted write.
// DATABASE_URL selects a SQLite filename or PostgreSQL URL. Keep SQLite
// databases separate from side files. Use a separate regular file such as
// db/schema.json for generation or an empty dump path for deployment.
// Keep paths stable and run one migrator at a time. Recorded versions
// must remain in place throughout migration. Existing stale dumps are replaced.
//
// For SQLite, stop writers and run Migrate in a separate process from open
// connections. Closing files after inspection can release POSIX locks held
// by other connections in the same process.
func Migrate(ctx context.Context, dumpPath string, systems ...SystemSchema) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name := os.Getenv("DATABASE_URL")
	if err := checkMigrationPaths(dumpPath, name); err != nil {
		return err
	}
	database, err := Open(ctx, name)
	if err != nil {
		return err
	}
	defer database.Close()
	if dumpPath != "" && !database.postgres {
		if err := checkOpenedSQLite(ctx, database, dumpPath); err != nil {
			return err
		}
	}
	return database.migrate(ctx, dumpPath, systems...)
}

// Migrate applies pending app migrations with the deployment checks,
// then runs the system installers. It uses the caller's pool without
// reading DATABASE_URL, writing a schema dump or closing the pool.
//
// Use a dedicated, idle pool opened by Open. Every connection must use the
// same schema with no temporary objects or attached databases. A check on
// one connection cannot detect session changes on other connections.
// Previously committed versions survive a later failure.
func (database *Database) Migrate(ctx context.Context, systems ...SystemSchema) error {
	if err := database.checkPool(ctx, "Migrate"); err != nil {
		return err
	}
	return poolMigrationError(database.migrate(ctx, "", systems...))
}

func (database *Database) checkPool(ctx context.Context, operation string) error {
	temporary, err := database.hasTemporaryObjects(ctx)
	if err != nil {
		return err
	}
	if temporary {
		return errors.New(operation + " requires a dedicated pool without temporary objects")
	}
	if !database.postgres {
		var attached bool
		const query = "SELECT EXISTS (SELECT 1 FROM temp.pragma_database_list() WHERE name NOT IN ('main', 'temp'))"
		if err := database.QueryRowContext(ctx, query).Scan(&attached); err != nil {
			return err
		}
		if attached {
			return errors.New(operation + " requires a dedicated pool without attached databases")
		}
	}
	return nil
}

func poolMigrationError(err error) error {
	if err == missingMigration {
		return errors.New("this build lacks an applied migration. Check the supplied database and retry with an app build that includes all applied migrations.")
	}
	return err
}

func (database *Database) migrate(ctx context.Context, dumpPath string, systems ...SystemSchema) error {
	applied, err := checkTarget(ctx, database, database.postgres)
	if err != nil {
		return err
	}
	steps := slices.Clone(migrations)
	if err := applySteps(ctx, database, steps, applied, true); err != nil {
		return err
	}
	if err := verifyHistory(ctx, database, steps, applied); err != nil {
		return err
	}
	var internal []string
	for _, install := range systems {
		names, err := install(ctx, database)
		if err != nil {
			return err
		}
		internal = append(internal, names...)
	}
	if dumpPath == "" {
		return nil
	}
	// An app migration or installer may itself have created a database.
	if err := checkDumpFile(dumpPath); err != nil {
		return err
	}
	return dump(ctx, database, dumpPath, internal)
}

var changedHistory = errors.New("tram_migrations changed unexpectedly. Migrations may have committed. Verify the schema and history against a trusted backup before retrying.")

// Check once after pending work commits, before installers and the dump.
// A missing version can indicate lost history even if its schema is intact.
func verifyHistory(ctx context.Context, database *Database, steps []migration, applied map[string]bool) error {
	if !slices.ContainsFunc(steps, func(step migration) bool { return !applied[step.version] }) {
		return nil
	}
	recorded := make(map[string]bool, len(steps))
	for _, step := range steps {
		recorded[step.version] = false
	}
	if _, err := hasHistory(ctx, database, recorded); err != nil {
		if err == missingMigration || err == invalidHistory {
			return changedHistory
		}
		return err
	}
	for _, present := range recorded {
		if !present {
			return changedHistory
		}
	}
	return nil
}

// Apply executes each pending migration and records its version in the same
// transaction. A failed version can be corrected and retried. Callers own
// the target database. Like [Migrate], Apply refuses custom triggers and
// rules on tram_migrations. To check the target and new model fields, use
// [Database.Migrate] on an existing pool or [Migrate] to open the deployment
// target selected by DATABASE_URL.
func Apply(ctx context.Context, database *Database) error {
	return apply(ctx, database, slices.Clone(migrations))
}

// ApplyBefore prepares a fresh test database by applying the current build's
// app migrations strictly before the exact registered version. It runs those
// migrations as [Apply] does and creates tram_migrations even before the
// first version. Use a newly opened pool on a dedicated empty database or
// schema with no session-local objects or other writers.
// The temporary object check covers only the connection
// that runs it. Earlier versions stay committed on failure.
// Discard the test database after a failure.
//
// ApplyBefore does not recreate a historical build or install framework tables.
// Insert old records using SQL, then call [Database.Migrate] to check and run
// pending migrations on the same pool or [Apply] for low-level execution.
func ApplyBefore(ctx context.Context, database *Database, version string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	steps := slices.Clone(migrations)
	if err := validateSteps(steps); err != nil {
		return err
	}
	i := slices.IndexFunc(steps, func(s migration) bool { return s.version == version })
	if i < 0 {
		return fmt.Errorf("unknown migration %q. Use an exact registered app version", version)
	}
	found, err := inspectTarget(ctx, database, database.postgres)
	if err != nil {
		return err
	}
	temporary, err := database.hasTemporaryObjects(ctx)
	if err != nil {
		return err
	}
	if found.tables || found.tracker || temporary {
		return errors.New("ApplyBefore requires a fresh test database or schema")
	}
	return apply(ctx, database, steps[:i])
}

func (database *Database) hasTemporaryObjects(ctx context.Context) (bool, error) {
	// A temporary table or view can shadow the tracker or an app table.
	query := "SELECT EXISTS (SELECT 1 FROM temp.sqlite_schema)"
	if database.postgres {
		query = "SELECT EXISTS (SELECT FROM pg_catalog.pg_class WHERE relnamespace = pg_catalog.pg_my_temp_schema())"
	}
	var temporary bool
	err := database.QueryRowContext(ctx, query).Scan(&temporary)
	return temporary, err
}

func apply(ctx context.Context, database *Database, steps []migration) error {
	if err := checkHistoryTriggers(ctx, database, database.postgres); err != nil {
		return err
	}
	return applySteps(ctx, database, steps, nil, false)
}

func validateSteps(steps []migration) error {
	slices.SortFunc(steps, func(a, b migration) int { return cmp.Compare(a.version, b.version) })
	for i, step := range steps {
		if strings.HasPrefix(step.version, "tram:") {
			return fmt.Errorf("migration %q: the tram: prefix is reserved for framework tables", step.version)
		}
		if !validVersion(step.version) || step.up == nil || (i > 0 && steps[i-1].version == step.version) {
			return fmt.Errorf("invalid or duplicate migration %q", step.version)
		}
	}
	return nil
}

func applySteps(ctx context.Context, database *Database, steps []migration, applied map[string]bool, checkApp bool) error {
	if err := validateSteps(steps); err != nil {
		return err
	}
	if _, err := database.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS tram_migrations (version TEXT PRIMARY KEY)"); err != nil {
		return err
	}
	// Include framework versions, even though only app steps run here.
	var expected int
	var catalog sqliteCatalog
	for _, present := range applied {
		if present {
			expected++
		}
	}
	// Skip only versions seen during preflight. Each pending version still
	// checks its own transaction before running, as does every step in Apply.
	for _, step := range steps {
		if applied[step.version] {
			continue
		}
		if err := step.run(ctx, database, checkApp, expected, &catalog); err != nil {
			return fmt.Errorf("migration %s: %w", step.version, err)
		}
		expected++
	}
	return nil
}

func (step migration) run(ctx context.Context, database *Database, checkApp bool, expected int, catalog *sqliteCatalog) error {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	const lookup = "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version = $1)"
	var done bool
	if checkApp {
		const withCount = lookup + ", (SELECT count(*) FROM tram_migrations)"
		var recorded int
		if err := tx.QueryRowContext(ctx, withCount, step.version).Scan(&done, &recorded); err != nil || done {
			return err
		}
		// Stop before the callback if history visibly grew or shrank.
		// A replacement or later change still needs the final verification.
		if recorded != expected {
			return changedHistory
		}
	} else if err := tx.QueryRowContext(ctx, lookup, step.version).Scan(&done); err != nil || done {
		return err
	}
	m := &Migrator{ctx: ctx, tx: tx, postgres: database.postgres, changed: make(map[string][]string)}
	if catalog.tables != nil {
		// Check for outside DDL after acquiring SQLite's write lock, before
		// this callback can change the schema version itself.
		var version int
		if err := tx.QueryRowContext(ctx, "PRAGMA main.schema_version").Scan(&version); err != nil {
			return err
		}
		if version != catalog.version {
			catalog.tables = nil
		}
	}
	if err := step.up(m); err != nil {
		return err
	}
	if m.failed != nil {
		return m.failed
	}
	if len(m.changed) > 0 {
		tables, err := catalog.read(m, checkApp)
		if err != nil {
			return err
		}
		if checkApp {
			if err := m.checkFields(tables); err != nil {
				return fmt.Errorf("%w. Correct this migration and retry", err)
			}
			if err := dumpformat.CheckModelNames(tables, m.changed); err != nil {
				return fmt.Errorf("%w. Choose a different table name in this migration", err)
			}
		}
		if err := dumpformat.CheckSelectors(tables, m.changed); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO tram_migrations (version) VALUES ($1)", step.version); err != nil {
		return err
	}
	return tx.Commit()
}
