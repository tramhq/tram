package db

import (
	"context"
	"errors"
	"strings"
)

// Inspect the tracker before reading from it. A table name alone (or a view
// with the same name) does not establish ownership of a schema.
// Unique keys must distinguish the same versions as Go, even in an empty
// tracker. Custom constraints can still reject an insert.
// SQLite reserves sqlite_ for its internal objects, including sqlite_sequence.
const sqliteTarget = `
WITH tables AS (
    SELECT name FROM main.sqlite_schema
    WHERE type = 'table' AND name NOT GLOB 'sqlite_*' AND name <> 'tram_migrations'
)
SELECT EXISTS (SELECT 1 FROM tables),
       EXISTS (SELECT 1 FROM tables WHERE name NOT GLOB '_*'),
       EXISTS (SELECT 1 FROM main.sqlite_schema WHERE type <> 'trigger' AND name = 'tram_migrations' COLLATE NOCASE),
       EXISTS (SELECT 1 FROM main.sqlite_schema WHERE name = 'tram_migrations' AND type = 'table')
         AND (SELECT count(*) FROM pragma_table_xinfo('tram_migrations')) = 1
         AND EXISTS (SELECT 1 FROM pragma_table_xinfo('tram_migrations')
                     WHERE name = 'version' AND upper(type) = 'TEXT' AND pk = 1 AND dflt_value IS NULL)
         AND NOT EXISTS (SELECT 1 FROM pragma_index_list('tram_migrations') i
                         JOIN pragma_index_xinfo(i.name) k
                         WHERE i."unique" AND k."key" AND upper(k.coll) <> 'BINARY')`

// SQLite lookups use the column collation, which can differ from the key.
// UNION takes the leftmost column's collation even when it supplies no rows.
// Check the built-in NOCASE and RTRIM equivalences without reading history.
const sqliteExactVersions = `
SELECT count(*) = 3 FROM (
    SELECT version FROM tram_migrations WHERE 0
    UNION SELECT 'v' UNION SELECT 'V' UNION SELECT 'v '
)`

// Before PostgreSQL 12 every collation was deterministic. Read the optional
// flag through JSON so an older catalog returns NULL for the missing field.
const postgresTarget = `
WITH local AS (
    SELECT c.* FROM pg_catalog.pg_class c
    JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = current_schema()
), tables AS (
    SELECT relname FROM local WHERE relkind IN ('r','p','f') AND relname <> 'tram_migrations'
)
SELECT EXISTS (SELECT FROM tables),
       EXISTS (SELECT FROM tables WHERE left(relname, 1) <> '_'),
       EXISTS (SELECT FROM local WHERE relname = 'tram_migrations'),
       EXISTS (SELECT FROM local t
               JOIN pg_catalog.pg_attribute a ON a.attrelid = t.oid AND a.attnum = 1
               JOIN pg_catalog.pg_constraint p ON p.conrelid = t.oid AND p.contype = 'p'
               WHERE t.relname = 'tram_migrations' AND t.relkind = 'r' AND t.relpersistence = 'p'
                 AND NOT t.relhassubclass AND NOT t.relrowsecurity AND t.relnatts = 1
                 AND a.attname = 'version' AND a.atttypid = 'pg_catalog.text'::regtype
                 AND NOT a.atthasdef AND a.attinhcount = 0
                 AND NOT EXISTS (SELECT FROM pg_catalog.pg_index i
                                 JOIN pg_catalog.pg_collation k ON k.oid = a.attcollation OR k.oid = ANY(i.indcollation)
                                 WHERE i.indrelid = t.oid AND i.indisunique
                                   AND to_jsonb(k)->>'collisdeterministic' = 'false'))`

const recovery = ". Use a dedicated empty database or schema, or restore the real migration history from backup."

var ambiguousTarget = errors.New("ambiguous PostgreSQL migration target. Set search_path to one application schema before migrating, using an empty schema for a new app.")
var untrackedTables = errors.New("existing tables have no Tram migration history" + recovery)
var frameworkOnly = errors.New("existing tables require app migration history, but only framework migrations are recorded" + recovery)
var missingMigration = errors.New("this build lacks an applied migration. Check DATABASE_URL and retry with an app build that includes all applied migrations.")
var invalidHistory = errors.New("invalid Tram migration history" + recovery)
var customHistory = errors.New("tram_migrations has a custom trigger or rule. Verify the schema and migration history against a trusted backup. Retry without custom triggers or rules on tram_migrations.")

// A trigger can skip a write, fabricate another version or undo it at commit.
// Check the relation used by unqualified version queries, including SQLite
// TEMP triggers on the caller's connection when using Apply.
func checkHistoryTriggers(ctx context.Context, d Executor, postgres bool) error {
	query := `
		SELECT EXISTS (SELECT 1 FROM main.sqlite_schema
		               WHERE type = 'trigger' AND tbl_name = 'tram_migrations' COLLATE NOCASE)
		    OR EXISTS (SELECT 1 FROM temp.sqlite_schema
		               WHERE type = 'trigger' AND tbl_name = 'tram_migrations' COLLATE NOCASE)`
	if postgres {
		query = `
			SELECT EXISTS (SELECT FROM pg_catalog.pg_trigger
			               WHERE tgrelid = pg_catalog.to_regclass('tram_migrations') AND NOT tgisinternal)
			    OR EXISTS (SELECT FROM pg_catalog.pg_rewrite
			               WHERE ev_class = pg_catalog.to_regclass('tram_migrations'))`
	}
	var custom bool
	if err := d.QueryRowContext(ctx, query).Scan(&custom); err != nil {
		return err
	}
	if custom {
		return customHistory
	}
	return nil
}

type targetTables struct {
	tables, ordinary, tracker, valid bool
}

func inspectTarget(ctx context.Context, d Executor, postgres bool) (targetTables, error) {
	query := sqliteTarget
	if postgres {
		// Even a local tracker cannot prevent unqualified ALTER TABLE
		// from reaching a missing table further down the search path.
		var dedicated bool
		err := d.QueryRowContext(ctx, `
			SELECT current_schema() IS NOT NULL
			   AND current_schema() !~ '^pg_' AND current_schema() <> 'information_schema'
			   AND NOT EXISTS (SELECT FROM unnest(current_schemas(false)) n
			                   WHERE n NOT IN (current_schema(), 'pg_catalog', 'information_schema'))`).Scan(&dedicated)
		if err != nil {
			return targetTables{}, err
		}
		if !dedicated {
			return targetTables{}, ambiguousTarget
		}
		query = postgresTarget
	}
	var found targetTables
	if err := d.QueryRowContext(ctx, query).Scan(&found.tables, &found.ordinary, &found.tracker, &found.valid); err != nil {
		return targetTables{}, err
	}
	return found, nil
}

func checkTarget(ctx context.Context, d Executor, postgres bool) (map[string]bool, error) {
	found, err := inspectTarget(ctx, d, postgres)
	if err != nil {
		return nil, err
	}
	applied, err := found.history(ctx, d, postgres)
	if err == nil && applied == nil && found.tables {
		return nil, untrackedTables
	}
	return applied, err
}

// history returns nil when the tracker is absent or valid and empty.
func (found targetTables) history(ctx context.Context, d Executor, postgres bool) (map[string]bool, error) {
	if found.tracker {
		valid := found.valid
		if valid && !postgres {
			if err := d.QueryRowContext(ctx, sqliteExactVersions).Scan(&valid); err != nil {
				return nil, err
			}
		}
		if !valid {
			return nil, invalidHistory
		}
		if err := checkHistoryTriggers(ctx, d, postgres); err != nil {
			return nil, err
		}
		applied := make(map[string]bool, len(migrations))
		for _, step := range migrations {
			applied[step.version] = false
		}
		recorded, err := hasHistory(ctx, d, applied)
		if err != nil {
			return nil, err
		}
		if recorded {
			if found.ordinary && !hasAppVersion(applied) {
				return nil, frameworkOnly
			}
			return applied, nil
		}
	}
	return nil, nil
}

func hasAppVersion(applied map[string]bool) bool {
	for version, recorded := range applied {
		if recorded && !strings.HasPrefix(version, "tram:") {
			return true
		}
	}
	return false
}

func hasHistory(ctx context.Context, d Executor, applied map[string]bool) (bool, error) {
	rows, err := d.QueryContext(ctx, "SELECT version FROM tram_migrations")
	if err != nil {
		return false, err
	}
	defer rows.Close()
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
		if _, ok := applied[version]; ok || strings.HasPrefix(version, "tram:") {
			applied[version] = true
		} else {
			// Finish validating the history before diagnosing a missing migration.
			missing = true
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	if missing {
		return false, missingMigration
	}
	return recorded, nil
}

func validVersion(version string) bool {
	return strings.TrimSpace(version) != "" && ValidateText(version) == nil
}
