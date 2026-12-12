// Package jobs runs scheduled work and mail delivery in the application process.
package jobs

import (
	"context"
	"errors"
	"fmt"

	"github.com/tramhq/tram/db"
)

const (
	installed = "tram:jobs:mail:v1"
	scheduled = "tram:jobs:cron:v1"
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
	if err := checkSchema(ctx, tx); err != nil {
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
