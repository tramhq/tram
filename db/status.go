package db

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"slices"
	"strings"
)

// MigrationVersion describes one registered app migration.
type MigrationVersion struct {
	Version string
	Applied bool
}

// RegisteredMigrationVersions returns the app's validated versions in
// migration order without connecting to a database or running migrations.
func RegisteredMigrationVersions() ([]string, error) {
	steps := slices.Clone(migrations)
	if err := validateSteps(steps); err != nil {
		return nil, err
	}
	names := make([]string, len(steps))
	for i, step := range steps {
		names[i] = step.version
	}
	return names, nil
}

// MigrationStatus lists app versions in migration order without running them.
// DATABASE_URL must name an existing database (default tram.sqlite3). As with
// OpenReader, SQLite may create WAL side files. Run in a separate process
// from SQLite writers and keep paths and schema stable during inspection.
// PostgreSQL needs access to the target schema and SELECT on tram_migrations
// if present. It applies the same target history checks as [Migrate].
// The result describes recorded versions only.
func MigrationStatus(ctx context.Context) ([]MigrationVersion, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	name := os.Getenv("DATABASE_URL")
	if name == "" {
		name = defaultDatabase
	}
	driver, err := databaseDriver(name)
	if err != nil {
		return nil, err
	}
	if driver == "sqlite" {
		if name == ":memory:" || strings.Contains(name, "?") {
			return nil, errors.New("expected an existing SQLite filename or PostgreSQL URL")
		}
		if err := checkMigrationPaths("", name); err != nil {
			return nil, err
		}
	}
	d, err := OpenReader(ctx, name)
	if err != nil {
		return nil, err
	}
	defer d.Close()

	// Read the catalog and versions from one snapshot.
	var opts sql.TxOptions
	if d.postgres {
		opts.Isolation = sql.LevelRepeatableRead
		opts.ReadOnly = true
	}
	tx, err := d.BeginTx(ctx, &opts)
	if err != nil {
		return nil, statusError(ctx, err)
	}
	defer tx.Rollback()
	applied, err := checkTarget(ctx, tx, d.postgres)
	if err != nil {
		return nil, statusError(ctx, err)
	}
	names, err := RegisteredMigrationVersions()
	if err != nil {
		return nil, err
	}
	versions := make([]MigrationVersion, len(names))
	for i, name := range names {
		versions[i] = MigrationVersion{Version: name, Applied: applied[name]}
	}
	return versions, nil
}

// Only return known diagnostics. Driver errors can contain connection details.
func statusError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	switch err {
	case customHistory, invalidHistory, ambiguousTarget, untrackedTables, frameworkOnly, missingMigration:
		return err
	}
	return errors.New("cannot read migration history. Check DATABASE_URL and read permissions")
}
