package storage

import (
	"context"
	"fmt"
	"regexp"

	"github.com/tramhq/tram/db"
)

const prefix = "_tram_attachments_"

var recordName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Both databases must agree on names. SQLite ignores case and PostgreSQL
// truncates identifiers after 63 bytes, even when quoted.
func attachmentTable(record string) (string, error) {
	if len(record) > 63-len(prefix) || !recordName.MatchString(record) {
		return "", fmt.Errorf("storage: invalid record table %q (expected a lowercase Tram table name up to %d bytes)", record, 63-len(prefix))
	}
	return prefix + record, nil
}

// Schema installs a private association table referencing record(id).
// Pass one Schema per app table to db.Migrate, e.g. storage.Schema("posts").
func Schema(record string) db.SystemSchema {
	return func(ctx context.Context, database *db.Database) ([]string, error) {
		table, err := attachmentTable(record)
		if err != nil {
			return nil, err
		}
		if err := install(ctx, database, record, table); err != nil {
			return nil, fmt.Errorf("storage: install for %s: %w", record, err)
		}
		return []string{table}, nil
	}
}

func install(ctx context.Context, database *db.Database, record, table string) error {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Never silently abandon associations from the unpublished shared table.
	var incompatible bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version = $1)", "tram:storage:v1").Scan(&incompatible); err != nil {
		return err
	}
	if incompatible {
		return fmt.Errorf("incompatible shared _tram_attachments installation")
	}

	result, err := tx.ExecContext(ctx, "INSERT INTO tram_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING", "tram:storage:"+record+":v1")
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 0 {
		_, err = tx.ExecContext(ctx, `CREATE TABLE "`+table+`" (
			record_id BIGINT NOT NULL REFERENCES "`+record+`"(id) ON DELETE RESTRICT,
			field TEXT NOT NULL, object_key TEXT UNIQUE NOT NULL,
			filename TEXT NOT NULL, media_type TEXT NOT NULL,
			size_bytes BIGINT NOT NULL, digest TEXT NOT NULL,
			PRIMARY KEY (record_id, field)
		)`)
		if err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `SELECT record_id, field, object_key, filename, media_type, size_bytes, digest
		FROM "`+table+`" WHERE false`); err != nil {
		return err
	}
	// A marker and matching columns alone cannot protect a reused ID.
	// SQLite even accepts a REFERENCES clause targeting a missing table.
	query := sqliteReference
	if database.IsPostgres() {
		query = postgresReference
	}
	var valid bool
	if err := tx.QueryRowContext(ctx, query, table, record).Scan(&valid); err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("expected %s.record_id to reference %s(id) ON DELETE RESTRICT", table, record)
	}
	return tx.Commit()
}

const sqliteReference = `SELECT EXISTS (
	SELECT 1 FROM pragma_foreign_key_list($1) f
	JOIN sqlite_schema t ON t.type = 'table' AND t.name = f."table"
	WHERE f."from" = 'record_id' AND f."table" = $2 AND f."to" = 'id'
	AND f.on_delete = 'RESTRICT'
	AND (SELECT count(*) FROM pragma_table_info($2) WHERE pk > 0) = 1
	AND EXISTS (SELECT 1 FROM pragma_table_info($2) WHERE name = 'id' AND pk = 1)
	AND (SELECT count(*) FROM pragma_foreign_key_list($1) WHERE id = f.id) = 1
)`

const postgresReference = `SELECT EXISTS (
	SELECT 1 FROM pg_constraint f
	JOIN pg_attribute child ON child.attrelid = f.conrelid AND child.attname = 'record_id'
	JOIN pg_attribute parent ON parent.attrelid = f.confrelid AND parent.attname = 'id'
	WHERE f.contype = 'f' AND f.confdeltype = 'r' AND f.convalidated
	AND f.conrelid = to_regclass(quote_ident(current_schema()) || '.' || quote_ident($1))
	AND f.confrelid = to_regclass(quote_ident(current_schema()) || '.' || quote_ident($2))
	AND f.conkey = ARRAY[child.attnum] AND f.confkey = ARRAY[parent.attnum]
)`
