package db

import (
	"cmp"
	"context"
	"database/sql"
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
	keyErr   error               // SQLite may already have created a table with an invalid foreign key
}

// IsPostgres reports whether this database uses PostgreSQL.
func (database *Database) IsPostgres() bool { return database.postgres }

// SystemSchema installs framework tables and returns their exact names.
// Migrate omits those names from the dump. Start custom table names with
// an underscore (e.g. _myapp_posts) so they cannot reserve model names
// during upgrades. Pending migrations run before installers.
type SystemSchema func(context.Context, *Database) ([]string, error)

// Migrate checks the target before applying migrations. It refuses existing
// application tables without recorded Tram history and requires every
// applied app version to remain registered in this build. Each pending version
// checks new model fields before committing. On success Migrate refreshes
// the dump, including after an interrupted write.
// DATABASE_URL selects a SQLite filename or PostgreSQL URL. Keep SQLite
// databases separate from side files. Use a separate regular file such as
// db/schema.json for generation or an empty dump path for deployment.
// Keep paths stable during migration. Existing stale dumps are replaced.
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
	if _, err := checkTarget(ctx, database, database.postgres); err != nil {
		return err
	}
	if err := applySteps(ctx, database, slices.Clone(migrations), true); err != nil {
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

// Apply executes each pending migration and records its version in the same
// transaction. A failed version can be corrected and retried. Callers own
// the target database. Use Migrate to check the target and new model fields.
func Apply(ctx context.Context, database *Database) error {
	return apply(ctx, database, slices.Clone(migrations))
}

func apply(ctx context.Context, database *Database, steps []migration) error {
	return applySteps(ctx, database, steps, false)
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

func applySteps(ctx context.Context, database *Database, steps []migration, checkModels bool) error {
	if err := validateSteps(steps); err != nil {
		return err
	}
	if _, err := database.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS tram_migrations (version TEXT PRIMARY KEY)"); err != nil {
		return err
	}
	for _, step := range steps {
		if err := step.run(ctx, database, checkModels); err != nil {
			return fmt.Errorf("migration %s: %w", step.version, err)
		}
	}
	return nil
}

func (step migration) run(ctx context.Context, database *Database, checkModels bool) error {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var done bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version = $1)", step.version).Scan(&done); err != nil || done {
		return err
	}
	m := &Migrator{ctx: ctx, tx: tx, postgres: database.postgres, changed: make(map[string][]string)}
	if err := step.up(m); err != nil {
		return err
	}
	if m.keyErr != nil {
		return m.keyErr
	}
	if len(m.changed) > 0 {
		tables, err := readColumns(ctx, tx, database.postgres)
		if err != nil {
			return err
		}
		if checkModels {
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
