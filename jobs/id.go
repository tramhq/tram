package jobs

import (
	"context"
	"errors"
	"strconv"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

// IDJob passes one record ID to the handler per invocation.
// Runs for the same ID may overlap. Guard writes against stale reads
// in the handler.
type IDJob[T ~int64 | ~uint64] struct {
	name string
	work func(*app.Tx, T) error
}

// DefineWithID gives work a durable name as in Define. Only the ID is saved.
// Read the record in work and decide what to do if it has gone away.
//
// Use the same definition to enqueue work and register it with Serve.
// Go checks the ID type at the call site. The queue cannot distinguish
// two types based on int64, or two based on uint64. Renaming a Go type
// can keep the job name. If the meaning of the ID or the work promised
// for it changes, give the new job its own name and drain the old one.
func DefineWithID[T ~int64 | ~uint64](name string, work func(*app.Tx, T) error) IDJob[T] {
	return IDJob[T]{name, work}
}

// IDContext is implemented by *app.Context, *app.Tx and *apptest.Session.
type IDContext interface {
	Context
	EnqueueJobID(app.JobRun) error
}

// PerformLater queues an independent run with this ID.
func (j IDJob[T]) PerformLater(ctx IDContext, id T) error {
	return j.For(id).PerformLater(ctx)
}

// For binds an ID for one run. Register refresh.OnDemand() with Serve.
// In an app test, use s.AssertJobEnqueued(refresh.For(post.ID)) and
// s.PerformEnqueued(refresh.For(post.ID)).
func (j IDJob[T]) For(id T) Job {
	run := j.job()
	run.id = formatID(id)
	return run
}

// OnDemand registers the job with Serve for explicit runs only.
func (j IDJob[T]) OnDemand() Schedule { return OnDemand(j.job()) }

// Drain registers the job to finish accepted runs as in Drain.
func (j IDJob[T]) Drain() Schedule { return Drain(j.job()) }

// Remaining counts committed deployment runs across all IDs as in Job.Remaining.
func (j IDJob[T]) Remaining(ctx context.Context, database *db.Database) (int64, error) {
	return j.job().Remaining(ctx, database)
}

// Give each signature a name no earlier worker could register. A schedule
// expression alone would let an old worker take it back on restart.
func (j IDJob[T]) job() Job {
	job := Job{name: j.name, signature: ":u64"}
	if signedID[T]() {
		job.signature = ":i64"
	}
	if j.work != nil {
		job.work = j.perform
	}
	return job
}

func (j IDJob[T]) perform(tx *app.Tx, key string) error {
	var id T
	var err error
	if signedID[T]() {
		n, e := strconv.ParseInt(key, 10, 64)
		id, err = T(n), e
	} else {
		n, e := strconv.ParseUint(key, 10, 64)
		id, err = T(n), e
	}
	if err != nil || formatID(id) != key {
		return errors.New("jobs: invalid record ID")
	}
	return j.work(tx, id)
}

func formatID[T ~int64 | ~uint64](id T) string {
	if signedID[T]() {
		return strconv.FormatInt(int64(id), 10)
	}
	return strconv.FormatUint(uint64(id), 10)
}

// All bits set is -1 for a signed key, even when T is a named type.
func signedID[T ~int64 | ~uint64]() bool { return ^T(0) < 0 }
