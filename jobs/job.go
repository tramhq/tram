package jobs

import (
	"context"
	"database/sql"
	"errors"
	"go/token"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/jobrun"
)

// Job identifies a short transaction by a stable name stored in the queue.
type Job struct {
	name, signature, id string
	work                func(*app.Tx, string) error
}

// Define gives work a durable name. Use a Go identifier. Keep external
// effects out of work, which may be retried. Queue mail with DeliverLater(tx).
func Define(name string, work func(*app.Tx) error) Job {
	j := Job{name: name}
	if work != nil {
		j.work = func(tx *app.Tx, _ string) error { return work(tx) }
	}
	return j
}

// Name returns the durable name. For a record job it includes the suffix
// :i64 or :u64 according to the underlying ID type.
func (j Job) Name() string { return j.name + j.signature }

// RecordID returns the decimal ID bound by For, or "" for a job without one.
func (j Job) RecordID() string { return j.id }

func (j Job) Validate() error {
	if !token.IsIdentifier(j.name) || j.name == "_" || j.work == nil {
		return errors.New("jobs: expected a job name (Go identifier) and handler")
	}
	return nil
}

// RegisteredWorker validates the schedules as [Serve] does and selects the
// handler registered for j's durable name, keeping any ID bound by For.
// In an app test, pass the returned job to PerformEnqueued.
//
// Check acceptsNew when testing a new enqueue. [OnDemand] and [Cron] accept
// new runs. [Drain] can finish previously accepted work only.
//
// This checks only the supplied schedules. It does not start a server, read
// the database, check when a job is due or run either handler.
func (j Job) RegisteredWorker(schedules ...Schedule) (worker Job, acceptsNew bool, err error) {
	if err := j.Validate(); err != nil {
		return Job{}, false, err
	}
	entries, err := registrations(schedules)
	if err != nil {
		return Job{}, false, err
	}
	e, ok := entries[j.Name()]
	if !ok {
		return Job{}, false, errors.New("jobs: no worker registered for this job")
	}
	worker = e.job
	worker.id = j.id
	return worker, e.acceptsNew(), nil
}

// Perform executes the handler in the caller's transaction.
func (j Job) Perform(tx *app.Tx) error {
	if err := j.Validate(); err != nil {
		return err
	}
	if j.signature == "" && j.id != "" {
		return errors.New("jobs: unexpected record ID")
	}
	return j.work(tx, j.id)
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
	if j.signature != "" {
		queue, ok := ctx.(IDContext)
		if !ok {
			return errors.New("jobs: queue does not support record IDs")
		}
		return queue.EnqueueJobID(jobrun.New(j.Name(), j.id))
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
	if j.id != "" {
		return 0, errors.New("jobs: call Remaining on the job without For")
	}
	var n int64
	err := database.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM _tram_jobs WHERE queue = $1 AND name = $2)
		FROM _tram_schedules WHERE queue = $1 AND name = $2 AND expression = $3`,
		mailQueue, j.Name(), drainExpression).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.New("jobs: deployment must be draining this job before checking remaining runs")
	}
	return n, err
}
