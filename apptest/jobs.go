package apptest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/jobs"
)

// FailJobEnqueues rejects future jobs for every browser sharing this test app.
// Previously queued runs remain available to assertions and PerformEnqueued.
func (s *Session) FailJobEnqueues() {
	s.queue.failJobs.Store(true)
}

func (q *testQueue) EnqueueJob(ctx context.Context, tx *sql.Tx, name string) error {
	return q.enqueueJob(ctx, tx, name, "")
}

func (q *testQueue) EnqueueJobID(ctx context.Context, tx *sql.Tx, run app.JobRun) error {
	name, id := run.Values()
	return q.enqueueJob(ctx, tx, name, id)
}

func (q *testQueue) enqueueJob(ctx context.Context, tx *sql.Tx, name, id string) error {
	if q.failJobs.Load() {
		return errors.New("apptest: simulated job queue failure")
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO _tram_test_jobs (name, record_id) VALUES ($1, $2)", name, id)
	return err
}

// Enqueue records a job in this session without starting a worker. A test
// supplies the job directly, so it does not check registration with jobs.Serve.
func (s *Session) Enqueue(job jobs.Job) {
	s.t.Helper()
	if err := job.PerformLater(s); err != nil {
		s.t.Fatal(err)
	}
}

// EnqueueJob implements jobs.Context for a direct call to PerformLater.
func (s *Session) EnqueueJob(name string) error {
	return s.jobTransaction(func(tx *app.Tx) error {
		return tx.EnqueueJob(name)
	})
}

// EnqueueJobID implements jobs.IDContext for a direct call to PerformLater.
func (s *Session) EnqueueJobID(run app.JobRun) error {
	return s.jobTransaction(func(tx *app.Tx) error {
		return tx.EnqueueJobID(run)
	})
}

// AssertJobEnqueued expects exactly one pending job, including any bound ID.
func (s *Session) AssertJobEnqueued(job jobs.Job) {
	s.t.Helper()
	if err := job.Validate(); err != nil {
		s.t.Fatal(err)
	}
	if err := s.checkJobs(job); err != nil {
		s.t.Fatal(err)
	}
}

// AssertNoJobEnqueued expects no pending jobs in this session.
func (s *Session) AssertNoJobEnqueued() {
	s.t.Helper()
	if err := s.checkJobs(jobs.Job{}); err != nil {
		s.t.Fatal(err)
	}
}

func (s *Session) checkJobs(job jobs.Job) error {
	name := job.Name()
	var count int
	var got, id string
	err := s.DB().QueryRowContext(s, `SELECT COUNT(*), COALESCE(MIN(name), ''), COALESCE(MIN(record_id), '')
		FROM _tram_test_jobs`).Scan(&count, &got, &id)
	if err != nil {
		return err
	}
	if name == "" {
		if count != 0 {
			return fmt.Errorf("want no queued jobs, got %d", count)
		}
		return nil
	}
	if count != 1 {
		return fmt.Errorf("want one queued job %q, got %d jobs", name, count)
	}
	if got != name {
		return fmt.Errorf("want queued job %q, got %q", name, got)
	}
	if id != job.RecordID() {
		return fmt.Errorf("unexpected record ID for job %q", name)
	}
	return nil
}

// PerformEnqueued requires one job matching the name and any bound ID. It runs
// the supplied handler with the session's database and mail queue. A failed
// job stays pending and its writes roll back.
//
// Use [jobs.Job.RegisteredWorker] to select the handler from your schedules.
// If it queues another job, the test queue skips registration checks for
// that job too. Call RegisteredWorker for it and check both err and acceptsNew.
func (s *Session) PerformEnqueued(job jobs.Job) {
	s.t.Helper()
	if err := s.performEnqueued(job); err != nil {
		s.t.Fatalf("perform %q: %v", job.Name(), err)
	}
}

func (s *Session) performEnqueued(job jobs.Job) error {
	if err := job.Validate(); err != nil {
		return err
	}
	return s.jobTransaction(func(tx *app.Tx) error {
		result, err := tx.DB().ExecContext(tx, "DELETE FROM _tram_test_jobs WHERE name = $1 AND record_id = $2", job.Name(), job.RecordID())
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("want one matching job, got %d", n)
		}
		return job.Perform(tx)
	})
}

func (s *Session) jobTransaction(work func(*app.Tx) error) error {
	transaction, err := app.BeginTx(s, s.database, s.queue)
	if err != nil {
		return err
	}
	defer transaction.Rollback()
	if err := work(transaction.Tx()); err != nil {
		return err
	}
	return transaction.Commit()
}
