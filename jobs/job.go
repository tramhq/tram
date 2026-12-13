package jobs

import (
	"context"
	"database/sql"
	"errors"
	"go/token"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

// Job identifies a short transaction by a stable name stored in the queue.
type Job struct {
	name string
	work func(*app.Tx) error
}

// Define gives work a durable name. Use a Go identifier. Keep external
// effects out of work, which may be retried. Queue mail with DeliverLater(tx).
func Define(name string, work func(*app.Tx) error) Job {
	return Job{name, work}
}

func (j Job) Name() string { return j.name }

func (j Job) Validate() error {
	if !token.IsIdentifier(j.name) || j.name == "_" || j.work == nil {
		return errors.New("jobs: expected a job name (Go identifier) and handler")
	}
	return nil
}

// Perform executes the handler in the caller's transaction.
func (j Job) Perform(tx *app.Tx) error {
	if err := j.Validate(); err != nil {
		return err
	}
	return j.work(tx)
}

// Context is implemented by *app.Context and *app.Tx.
type Context interface {
	context.Context
	EnqueueJob(name string) error
}

// PerformLater adds an independent run of a job registered with Serve.
func (j Job) PerformLater(ctx Context) error {
	if err := j.Validate(); err != nil {
		return err
	}
	return ctx.EnqueueJob(j.name)
}

// Remaining counts only committed deployment runs, including delayed retries.
// Stop all producers and finish their transactions before installing Drain.
// Read the primary before removing the handler. The last stored schedule must
// be Drain, even if no worker is running. Preview work and mail are separate.
func (j Job) Remaining(ctx context.Context, database *db.Database) (int64, error) {
	if err := j.Validate(); err != nil {
		return 0, err
	}
	var n int64
	err := database.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM _tram_jobs WHERE queue = $1 AND name = $2)
		FROM _tram_schedules WHERE queue = $1 AND name = $2 AND expression = $3`,
		mailQueue, j.name, drainExpression).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.New("jobs: deployment must be draining this job before checking remaining runs")
	}
	return n, err
}
