package jobs

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"math"
	"slices"
	"time"

	"github.com/tramhq/tram/app"
)

func (p *pool) run(ctx context.Context, schedule bool) {
	for ctx.Err() == nil {
		var err error
		if schedule {
			err = p.tick(ctx)
		} else {
			err = p.perform(ctx)
			if err == nil {
				continue
			}
		}
		if !errors.Is(err, sql.ErrNoRows) && err != nil && ctx.Err() == nil {
			log.Print("jobs: database error, will retry")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// Keep the claim in the same transaction as the handler and acknowledgement.
// A crash or cancellation releases the row with all effects rolled back.
func (p *pool) perform(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	// Don't start an idle SQLite writer, or upgrade a read transaction.
	// PostgreSQL can skip rows already being processed by other workers.
	var id int64
	if !p.database.IsPostgres() {
		if err := p.database.QueryRowContext(ctx, p.candidate, p.args...).Scan(&id); err != nil {
			return err
		}
	}
	tx, err := p.database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if p.database.IsPostgres() {
		id, err = p.lockNext(ctx, tx)
		if err != nil {
			return err
		}
	}
	var name string
	var attempts int64
	if err := tx.QueryRowContext(ctx, `UPDATE _tram_jobs SET attempts = attempts + 1
		WHERE id = $1 AND available_at <= `+p.now()+` RETURNING name, attempts`, id).Scan(&name, &attempts); err != nil {
		return err
	}
	// A schedule edit may have committed while the candidate waited for
	// the write lock. Recheck under that lock. PostgreSQL needs a separate
	// row lock to keep an edit from racing the start of the handler.
	e := p.entries[name]
	check := "SELECT 1 FROM _tram_schedules WHERE queue = $1 AND name = $2 AND expression = $3"
	if p.database.IsPostgres() {
		check += " FOR SHARE SKIP LOCKED"
	}
	var current int
	if err := tx.QueryRowContext(ctx, check, p.name, name, e.expression).Scan(&current); err != nil {
		return err
	}
	err = p.commit(ctx, tx, id, attempts, e.job)
	if err != nil && parent.Err() == nil {
		// A timeout or a deferred constraint can roll back even our claim.
		// Release the connection before trying to record the failure.
		tx.Rollback()
		return errors.Join(err, p.retry(parent, id, attempts))
	}
	return err
}

// Start before any generated ID and keep each worker's cursor private.
func (p *pool) initialArgs() []any {
	return slices.Concat(p.args, []any{int64(math.MinInt64), int64(0), 1})
}

// Look for one job first. After a collision, skip up to 16 locked runs
// per round trip under the original deadline. The cursor advances only
// when no row in the batch was available.
func (p *pool) lockNext(ctx context.Context, tx *sql.Tx) (int64, error) {
	args := p.initialArgs()
	for {
		var at, id int64
		var locked bool
		if err := tx.QueryRowContext(ctx, p.candidate, args...).Scan(&at, &id, &locked); err != nil {
			return 0, err
		}
		if locked {
			return id, nil
		}
		args = append(args[:len(p.args)], at, id, 16)
	}
}

// On an ambiguous commit a successful job is gone. Never recreate it or
// delay a later attempt whose counter has already advanced.
func (p *pool) retry(ctx context.Context, id, attempts int64) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := p.database.ExecContext(ctx, `UPDATE _tram_jobs SET available_at = `+p.now()+` + $1,
		attempts = attempts + 1 WHERE id = $2 AND attempts = $3`, 1<<min(attempts, 10), id, attempts-1)
	return err
}

func (p *pool) commit(ctx context.Context, tx *sql.Tx, id, attempts int64, job Job) error {
	// A failed SQL statement aborts a PostgreSQL transaction. Roll back
	// just the handler's work to keep the claim while recording backoff.
	if _, err := tx.ExecContext(ctx, "SAVEPOINT tram_job"); err != nil {
		return err
	}
	var err error
	if execute(job, app.NewTx(ctx, tx, p)) {
		_, err = tx.ExecContext(ctx, "DELETE FROM _tram_jobs WHERE id = $1", id)
	} else {
		if _, err := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT tram_job"); err != nil {
			return err
		}
		log.Print("jobs: job failed, will retry")
		_, err = tx.ExecContext(ctx, "UPDATE _tram_jobs SET available_at = "+p.now()+" + $1 WHERE id = $2", 1<<min(attempts, 10), id)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// A panic has the same rollback and retry policy as a handler error. Neither
// the panic value nor the handler error is safe to include in logs.
func execute(job Job, tx *app.Tx) bool {
	defer func() { recover() }()
	return job.Perform(tx) == nil
}
