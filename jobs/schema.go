// Package jobs runs scheduled work and mail delivery in the application process.
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/tramhq/tram/db"
)

const (
	installed = "tram:jobs:mail:v1"
	scheduled = "tram:jobs:cron:v1"
	indexed   = "tram:jobs:cron:v2"
	recordIDs = "tram:jobs:id:v1"
)

// Schema installs each queue and its ownership record in one transaction.
// Never adopt a pre-existing app table or hide it from model generation.
func Schema(ctx context.Context, database *db.Database) ([]string, error) {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	install := func(version string, statements ...string) error {
		result, err := tx.ExecContext(ctx, "INSERT INTO tram_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING", version)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n == 0 {
			return err
		}
		for _, query := range statements {
			if _, err := tx.ExecContext(ctx, query); err != nil {
				return fmt.Errorf("jobs: install %s: %w", version, err)
			}
		}
		return nil
	}
	// Never reuse an ID while an expired worker might still be running.
	id := "INTEGER PRIMARY KEY AUTOINCREMENT"
	if database.IsPostgres() {
		id = "BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY"
	}
	if err := install(installed, `CREATE TABLE _tram_mail (
			id `+id+`,
			queue TEXT NOT NULL,
			available_at BIGINT NOT NULL,
			attempts BIGINT NOT NULL DEFAULT 0,
			sender TEXT NOT NULL, recipient TEXT NOT NULL,
			subject TEXT NOT NULL, body TEXT NOT NULL
		)`, "CREATE INDEX _tram_mail_due ON _tram_mail (queue, available_at, id)"); err != nil {
		return nil, err
	}
	if err := install(scheduled, `CREATE TABLE _tram_jobs (
			id `+id+`,
			queue TEXT NOT NULL, name TEXT NOT NULL,
			available_at BIGINT NOT NULL,
			attempts BIGINT NOT NULL DEFAULT 0,
			scheduled BOOLEAN NOT NULL DEFAULT false
		)`,
		"CREATE INDEX _tram_jobs_due ON _tram_jobs (queue, available_at, id)",
		"CREATE UNIQUE INDEX _tram_jobs_pending ON _tram_jobs (queue, name) WHERE scheduled",
		`CREATE TABLE _tram_schedules (
			queue TEXT NOT NULL, name TEXT NOT NULL,
			expression TEXT NOT NULL, next_at BIGINT NOT NULL,
			PRIMARY KEY (queue, name)
		)`); err != nil {
		return nil, err
	}
	// Keep the queue-wide index for workers running the previous version.
	if err := install(indexed, "CREATE INDEX _tram_jobs_by_name ON _tram_jobs (queue, name, available_at, id)"); err != nil {
		return nil, err
	}
	if err := install(recordIDs, "ALTER TABLE _tram_jobs ADD COLUMN record_id TEXT"); err != nil {
		return nil, err
	}
	if err := checkSchema(ctx, tx); err != nil {
		return nil, err
	}
	if err := checkClaimIndex(ctx, tx, database.IsPostgres()); err != nil {
		return nil, err
	}
	if err := checkRecordID(ctx, tx, database.IsPostgres()); err != nil {
		return nil, err
	}
	return []string{"_tram_mail", "_tram_jobs", "_tram_schedules"}, tx.Commit()
}

func checkSchema(ctx context.Context, database db.Executor) error {
	var n int
	err := database.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations WHERE version IN ($1, $2)", installed, scheduled).Scan(&n)
	if err != nil || n != 2 {
		return errors.New("jobs: run migrations with jobs.Schema before serving")
	}
	// A marker alone must not hide a missing or incompatible table.
	for _, query := range []string{
		"SELECT id, queue, available_at, attempts, sender, recipient, subject, body FROM _tram_mail WHERE false",
		"SELECT id, queue, name, available_at, attempts, scheduled FROM _tram_jobs WHERE false",
		"SELECT queue, name, expression, next_at FROM _tram_schedules WHERE false",
	} {
		if _, err := database.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("jobs: check installation: %w", err)
		}
	}
	return nil
}

// A restore can bring back the migration record without the index. Running
// migrations again cannot repair that, since the marker skips installation.
// The seek also depends on the comparison rules for each key.
func checkClaimIndex(ctx context.Context, database db.Executor, postgres bool) error {
	index := `SELECT 1 FROM pragma_index_list('_tram_jobs') i
		WHERE i.name = '_tram_jobs_by_name' AND i.partial = 0
		AND (SELECT group_concat(name, ',' ORDER BY seqno)
			FROM pragma_index_xinfo(i.name) WHERE "key"
			HAVING count(*) = 4 AND max("desc") = 0
			AND count(*) FILTER (WHERE upper(coll) = 'BINARY') = 4) = 'queue,name,available_at,id'`
	if postgres {
		index = `SELECT 1 FROM pg_catalog.pg_index i
			JOIN pg_catalog.pg_class c ON c.oid = i.indexrelid
			JOIN pg_catalog.pg_am m ON m.oid = c.relam AND m.amname = 'btree'
			WHERE i.indrelid = '_tram_jobs'::regclass AND c.relname = '_tram_jobs_by_name'
			AND i.indisvalid AND i.indpred IS NULL AND i.indnatts = 4
			AND cardinality(i.indoption) = 4 AND 0 = ALL(i.indoption)
			AND (SELECT string_agg(a.attname, ',' ORDER BY k.pos)
				FROM unnest(i.indkey, i.indcollation, i.indclass) WITH ORDINALITY k(num, coll, op, pos)
				JOIN pg_catalog.pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.num
				JOIN pg_catalog.pg_opclass o ON o.oid = k.op AND o.opcdefault
				WHERE k.coll = a.attcollation
				HAVING count(*) = 4
			) = 'queue,name,available_at,id'`
	}
	var recorded, found bool
	query := "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version = $1), EXISTS (" + index + ")"
	if err := database.QueryRowContext(ctx, query, indexed).Scan(&recorded, &found); err != nil {
		return fmt.Errorf("jobs: check scheduled job index: %w", err)
	}
	if !recorded && !found {
		return errors.New("jobs: missing scheduled job migration, run migrations with jobs.Schema before serving")
	}
	if !recorded {
		return errors.New("jobs: _tram_jobs_by_name has no migration record, check the index and migration history against a trusted backup")
	}
	if !found {
		return errors.New("jobs: migration recorded but _tram_jobs_by_name is missing or invalid, restore the index before serving")
	}
	return nil
}

// A column without its migration record might belong to the app. A marker
// without the original nullable TEXT column can lose precision on enqueue.
func checkRecordID(ctx context.Context, database db.Executor, postgres bool) error {
	column := `SELECT upper(type) = 'TEXT' AND "notnull" = 0 AND dflt_value IS NULL AND hidden = 0
		FROM pragma_table_xinfo('_tram_jobs') WHERE name = 'record_id'`
	if postgres {
		column = `SELECT atttypid = 'text'::regtype AND NOT attnotnull AND NOT atthasdef
			FROM pg_catalog.pg_attribute
			WHERE attrelid = '_tram_jobs'::regclass AND attname = 'record_id' AND NOT attisdropped`
	}
	var recorded bool
	var valid sql.NullBool
	query := "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version = $1), (" + column + ")"
	if err := database.QueryRowContext(ctx, query, recordIDs).Scan(&recorded, &valid); err != nil {
		return fmt.Errorf("jobs: check record ID column: %w", err)
	}
	if !recorded && !valid.Valid {
		return errors.New("jobs: run migrations with jobs.Schema before serving jobs with record IDs")
	}
	if !recorded {
		return errors.New("jobs: _tram_jobs.record_id has no migration record, check the column and migration history against a trusted backup")
	}
	if !valid.Bool {
		return errors.New("jobs: migration recorded but _tram_jobs.record_id is missing or invalid, restore the column and its data before serving")
	}
	return nil
}
