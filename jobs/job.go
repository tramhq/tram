package jobs

import (
	"context"
	"errors"
	"go/token"

	"github.com/tramhq/tram/app"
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
