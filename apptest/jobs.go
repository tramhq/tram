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
	if q.failJobs.Load() {
		return errors.New("apptest: simulated job queue failure")
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO _tram_test_jobs (name) VALUES ($1)", name)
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

// AssertJobEnqueued expects exactly one pending job in this session.
func (s *Session) AssertJobEnqueued(job jobs.Job) {
	s.t.Helper()
	if err := job.Validate(); err != nil {
		s.t.Fatal(err)
	}
	if err := s.checkJobs(job.Name()); err != nil {
		s.t.Fatal(err)
	}
}

// AssertNoJobEnqueued expects no pending jobs in this session.
func (s *Session) AssertNoJobEnqueued() {
	s.t.Helper()
	if err := s.checkJobs(""); err != nil {
		s.t.Fatal(err)
	}
}

func (s *Session) checkJobs(name string) error {
	var count int
	var got string
	err := s.DB().QueryRowContext(s, "SELECT COUNT(*), COALESCE(MIN(name), '') FROM _tram_test_jobs").Scan(&count, &got)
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
	return nil
}

// PerformEnqueued requires exactly one pending job with this name and runs
// the supplied handler with the session's database and mail queue. A failed
// job stays pending and its writes roll back.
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
		result, err := tx.DB().ExecContext(tx, "DELETE FROM _tram_test_jobs WHERE name = $1", job.Name())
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
