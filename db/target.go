package db

import (
	"context"
	"errors"
	"strings"
)

// Inspect the tracker before reading from it. A table name alone (or a view
// with the same name) does not establish ownership of a schema.
// SQLite reserves sqlite_ for its internal objects, including sqlite_sequence.
const sqliteTarget = `
SELECT EXISTS (SELECT 1 FROM main.sqlite_schema
               WHERE type = 'table' AND name NOT GLOB 'sqlite_*' AND name <> 'tram_migrations'),
       EXISTS (SELECT 1 FROM main.sqlite_schema WHERE name = 'tram_migrations' COLLATE NOCASE),
       EXISTS (SELECT 1 FROM main.sqlite_schema WHERE name = 'tram_migrations' AND type = 'table')
         AND (SELECT count(*) FROM pragma_table_xinfo('tram_migrations')) = 1
         AND EXISTS (SELECT 1 FROM pragma_table_xinfo('tram_migrations')
                     WHERE name = 'version' AND upper(type) = 'TEXT' AND pk = 1 AND dflt_value IS NULL)`

const postgresTarget = `
WITH local AS (
    SELECT c.* FROM pg_catalog.pg_class c
    JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = current_schema()
)
SELECT EXISTS (SELECT FROM local WHERE relkind IN ('r','p','f') AND relname <> 'tram_migrations'),
       EXISTS (SELECT FROM local WHERE relname = 'tram_migrations'),
       EXISTS (SELECT FROM local t
               JOIN pg_catalog.pg_attribute a ON a.attrelid = t.oid AND a.attnum = 1
               JOIN pg_catalog.pg_constraint p ON p.conrelid = t.oid AND p.contype = 'p'
               WHERE t.relname = 'tram_migrations' AND t.relkind = 'r' AND t.relpersistence = 'p'
                 AND NOT t.relhassubclass AND NOT t.relrowsecurity AND t.relnatts = 1
                 AND a.attname = 'version' AND a.atttypid = 'pg_catalog.text'::regtype
                 AND NOT a.atthasdef AND a.attinhcount = 0)`

const recovery = ". Use a dedicated empty database or schema, or restore the real migration history from backup."

var invalidHistory = errors.New("invalid Tram migration history" + recovery)

func checkTarget(ctx context.Context, d *Database) error {
	query := sqliteTarget
	if d.postgres {
		// Even a local tracker cannot prevent unqualified ALTER TABLE
		// from reaching a missing table further down the search path.
		var dedicated bool
		err := d.QueryRowContext(ctx, `
			SELECT current_schema() IS NOT NULL
			   AND current_schema() !~ '^pg_' AND current_schema() <> 'information_schema'
			   AND NOT EXISTS (SELECT FROM unnest(current_schemas(false)) n
			                   WHERE n NOT IN (current_schema(), 'pg_catalog', 'information_schema'))`).Scan(&dedicated)
		if err != nil {
			return err
		}
		if !dedicated {
			return errors.New("ambiguous PostgreSQL migration target. Set search_path to one application schema before migrating, using an empty schema for a new app.")
		}
		query = postgresTarget
	}
	var tables, tracker, valid bool
	if err := d.QueryRowContext(ctx, query).Scan(&tables, &tracker, &valid); err != nil {
		return err
	}
	if tracker {
		if !valid {
			return invalidHistory
		}
		recorded, err := hasHistory(ctx, d)
		if err != nil || recorded {
			return err
		}
	}
	if tables {
		return errors.New("existing tables have no Tram migration history" + recovery)
	}
	return nil
}

func hasHistory(ctx context.Context, d *Database) (bool, error) {
	rows, err := d.QueryContext(ctx, "SELECT version FROM tram_migrations")
	if err != nil {
		return false, err
	}
	defer rows.Close()
	registered := make(map[string]bool, len(migrations))
	for _, step := range migrations {
		registered[step.version] = true
	}
	var recorded, missing bool
	for rows.Next() {
		// SQLite permits NULL and blobs in a TEXT PRIMARY KEY.
		var value any
		if err := rows.Scan(&value); err != nil {
			return false, err
		}
		version, ok := value.(string)
		if !ok || !validVersion(version) {
			return false, invalidHistory
		}
		recorded = true
		if !strings.HasPrefix(version, "tram:") && !registered[version] {
			// Finish validating the history before diagnosing a missing migration.
			missing = true
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	if missing {
		return false, errors.New("this build lacks an applied migration. Check DATABASE_URL and retry with an app build that includes all applied migrations.")
	}
	return recorded, nil
}

func validVersion(version string) bool {
	return strings.TrimSpace(version) != "" && ValidateText(version) == nil
}
