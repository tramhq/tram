package apptest

import (
	"errors"
	"net/http"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/jobs"
	"github.com/tramhq/tram/mail"
)

func TestJobIsolationAndCommit(t *testing.T) {
	t.Parallel()
	message := mail.Message{From: "blog@example.test", To: "editor@example.test", Subject: "Digest"}
	digest := jobs.Define("digest", func(tx *app.Tx) error {
		return message.DeliverLater(tx)
	})
	router := func(database *db.Database) http.Handler {
		r := app.NewRouter(database)
		r.Handle("POST /abort", func(c *app.Context) error {
			return c.Transaction(func(tx *app.Tx) error {
				if err := digest.PerformLater(tx); err != nil {
					return err
				}
				return app.Invalid("abort")
			})
		})
		r.Handle("POST /schedule", func(c *app.Context) error {
			return digest.PerformLater(c)
		})
		return r
	}

	first := New(t, router)
	second := New(t, router)
	first.Post("/abort", nil).AssertStatus(http.StatusUnprocessableEntity)
	first.AssertNoJobEnqueued()
	first.Post("/schedule", nil).AssertStatus(http.StatusOK)
	first.AssertJobEnqueued(digest)
	browser := first.NewBrowser()
	browser.AssertJobEnqueued(digest)
	browser.FailJobEnqueues()
	first.Post("/schedule", nil).AssertStatus(http.StatusInternalServerError)
	first.AssertJobEnqueued(digest)
	second.AssertNoJobEnqueued()
	if err := digest.PerformLater(second); err != nil {
		t.Fatal(err)
	}
	first.AssertNoEmailEnqueued()
	first.PerformEnqueued(digest)
	first.AssertNoJobEnqueued()
	first.AssertEmailEnqueued(message)
	second.AssertJobEnqueued(digest)
	second.AssertNoEmailEnqueued()
}

func TestFailedJobLeavesOnlyOriginalWork(t *testing.T) {
	t.Parallel()
	s := New(t, func(database *db.Database) http.Handler { return app.NewRouter(database) })
	failure := errors.New("job failed")
	next := jobs.Define("next", func(*app.Tx) error { return nil })
	job := jobs.Define("first", func(tx *app.Tx) error {
		if pg, err := tx.IsPostgres(); err != nil || pg != s.database.IsPostgres() {
			t.Fatalf("job database: postgres=%v, err=%v", pg, err)
		}
		if err := next.PerformLater(tx); err != nil {
			return err
		}
		message := mail.Message{From: "blog@example.test", To: "editor@example.test", Subject: "Digest"}
		if err := message.DeliverLater(tx); err != nil {
			return err
		}
		return failure
	})
	s.Enqueue(job)
	if err := s.performEnqueued(job); !errors.Is(err, failure) {
		t.Fatalf("want job failure, got %v", err)
	}
	s.AssertJobEnqueued(job)
	s.AssertNoEmailEnqueued()
}

func TestJobAssertionsRejectMissingWrongAndDuplicateJobs(t *testing.T) {
	t.Parallel()
	s := New(t, func(database *db.Database) http.Handler { return app.NewRouter(database) })
	calls := 0
	job := jobs.Define("one", func(*app.Tx) error {
		calls++
		return nil
	})
	other := jobs.Define("other", func(*app.Tx) error { return nil })
	reject := func(j jobs.Job) {
		t.Helper()
		if err := s.checkJobs(j); err == nil {
			t.Errorf("unexpected match for %q", j.Name())
		}
		if err := s.performEnqueued(j); err == nil {
			t.Errorf("unexpected execution of %q", j.Name())
		}
	}
	reject(job)
	s.Enqueue(job)
	reject(other)
	s.Enqueue(other)
	if err := s.checkJobs(job); err == nil {
		t.Error("assertion ignored another queued job")
	}
	s.PerformEnqueued(other)
	s.AssertJobEnqueued(job)
	s.Enqueue(job)
	reject(job)
	if err := s.checkJobs(jobs.Job{}); err == nil {
		t.Error("duplicate jobs disappeared")
	}
	if calls != 0 {
		t.Errorf("ran job %d times", calls)
	}
}

func TestJobFakeRejectsInvalidJob(t *testing.T) {
	t.Parallel()
	s := New(t, func(database *db.Database) http.Handler { return app.NewRouter(database) })
	if err := s.EnqueueJobID(app.JobRun{}); err == nil {
		t.Fatal("queued a missing invocation")
	}
	if err := s.EnqueueJob("invalid name"); err == nil {
		t.Fatal("queued an invalid name")
	}
	if err := jobs.Define("digest", nil).PerformLater(s); err == nil {
		t.Fatal("queued a job without a handler")
	}
	s.AssertNoJobEnqueued()
}

func TestJobForOneRecord(t *testing.T) {
	t.Parallel()
	var got int64
	refresh := jobs.DefineWithID("refresh", func(tx *app.Tx, id int64) error {
		got = id
		return nil
	})
	s := New(t, func(database *db.Database) http.Handler {
		r := app.NewRouter(database)
		r.Handle("POST /refresh", func(c *app.Context) error {
			return refresh.PerformLater(c, 1)
		})
		return r
	})
	// A context that only supports names must never drop a bound ID.
	legacy := struct{ jobs.Context }{s}
	if err := refresh.For(1).PerformLater(legacy); err == nil {
		t.Fatal("queued a record through a name-only context")
	}
	s.AssertNoJobEnqueued()
	s.Post("/refresh", nil).AssertStatus(http.StatusOK)
	s.AssertJobEnqueued(refresh.For(1))
	if s.checkJobs(refresh.For(2)) == nil || s.performEnqueued(refresh.For(2)) == nil || got != 0 {
		t.Fatal("matched a different record")
	}
	s.Enqueue(refresh.For(2))
	s.PerformEnqueued(refresh.For(2))
	if got != 2 {
		t.Fatal("second record did not run first")
	}
	s.AssertJobEnqueued(refresh.For(1))
	s.PerformEnqueued(refresh.For(1))
	if got != 1 {
		t.Fatal("lost the first record")
	}
	s.AssertNoJobEnqueued()
	s.FailJobEnqueues()
	if err := refresh.PerformLater(s, 3); err == nil {
		t.Fatal("ignored a simulated queue failure")
	}
	s.AssertNoJobEnqueued()
}

func TestRegisteredWorkerDrainsEarlierRun(t *testing.T) {
	t.Parallel()
	s := New(t, func(database *db.Database) http.Handler { return app.NewRouter(database) })
	prior := jobs.DefineWithID("label", func(*app.Tx, int64) error {
		t.Fatal("ran earlier handler")
		return nil
	}).For(7)
	other := jobs.Define("other", func(*app.Tx) error { return nil })
	s.Enqueue(prior)
	s.Enqueue(other)
	failure := errors.New("try again")
	var attempts int
	label := jobs.DefineWithID("label", func(tx *app.Tx, id int64) error {
		if id != 7 {
			t.Fatalf("label ID = %d", id)
		}
		attempts++
		if attempts == 1 {
			if err := other.PerformLater(tx); err != nil {
				return err
			}
			return failure
		}
		return nil
	})
	worker, accepts, err := prior.RegisteredWorker(jobs.OnDemand(other), label.Drain())
	if err != nil || accepts {
		t.Fatalf("drain: acceptsNew=%v, error=%v", accepts, err)
	}
	if err := s.performEnqueued(worker); !errors.Is(err, failure) {
		t.Fatalf("want first failure, got %v", err)
	}
	s.PerformEnqueued(worker)
	s.AssertJobEnqueued(other)
}
