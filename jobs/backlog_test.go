package jobs

import (
	"database/sql"
	"errors"
	"flag"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

var jobBacklog = flag.Bool("job-backlog", false, "leave 50,000 older runs pending while timing job claims and idle polls")

func TestJobsAcrossVersions(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, mailQueue}

	var ran string
	var holder *sql.Tx
	job := func(name string) Job {
		return Define(name, func(*app.Tx) error {
			ran = name
			if holder != nil {
				// While this handler owns A2, another worker must still be able to take B.
				var id int64
				must(t, holder.QueryRowContext(ctx, "SELECT id FROM _tram_jobs WHERE name='B' FOR UPDATE NOWAIT").Scan(&id))
			}
			return nil
		})
	}
	current := start(t, q, Cron("@weekly", job("A")), Cron("@daily", job("B")), Cron("@daily", job("changed")))
	// A previous binary restarts last, restoring its expression for changed.
	previous := start(t, q, Cron("@daily", job("removed")), Cron("@weekly", job("changed")))

	older := int64(2)
	if *jobBacklog {
		older = 50_000
	}
	// In this fresh queue IDs 1 and 2 are the oldest removed and changed runs.
	_, err := database.ExecContext(ctx, `WITH RECURSIVE runs(i) AS (
		SELECT 1 UNION ALL SELECT i+1 FROM runs WHERE i < $1
	) INSERT INTO _tram_jobs (queue,name,available_at)
		SELECT 'smtp', CASE WHEN i%2=1 THEN 'removed' ELSE 'changed' END, 0 FROM runs ORDER BY i`, older)
	must(t, err)
	// B has the smallest current ID but is due after A1 and A2. It wins the tie with A3.
	exec(t, database, `INSERT INTO _tram_jobs (queue,name,available_at) VALUES
		('smtp','B',3), ('smtp','A',1), ('smtp','A',2), ('smtp','A',3), ('smtp','A',9000000000)`)
	exec(t, database, "ANALYZE _tram_jobs")
	exec(t, database, "ANALYZE _tram_schedules")

	perform := func(p *pool, want string) {
		t.Helper()
		ran = ""
		before := time.Now()
		must(t, p.perform(ctx))
		if ran != want {
			t.Fatalf("ran %q, want %q", ran, want)
		}
		t.Logf("performed %s in %v", ran, time.Since(before))
	}
	if *jobBacklog {
		explainPoll(t, current)
	}
	first := int64(1)
	if database.IsPostgres() {
		holder, err = database.BeginTx(ctx, nil)
		must(t, err)
		defer holder.Rollback()
		var id int64
		must(t, holder.QueryRowContext(ctx, "SELECT id FROM _tram_jobs WHERE available_at=1 FOR UPDATE").Scan(&id))
		first = 2
	}
	perform(current, "A")
	if holder != nil {
		must(t, holder.Rollback())
		holder = nil
	}
	var left int
	must(t, database.QueryRowContext(ctx, "SELECT count(*) FROM _tram_jobs WHERE available_at=$1", first).Scan(&left))
	if left != 0 {
		t.Fatalf("skipped A%d", first)
	}
	perform(current, "A")
	perform(current, "B")
	perform(current, "A")

	before := time.Now()
	for range 10 {
		if err := current.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("idle poll returned %v", err)
		}
	}
	t.Logf("10 idle polls with %d older runs pending took %v", older, time.Since(before))
	if *jobBacklog {
		explainPoll(t, current)
	}
	if integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE available_at=0 AND attempts=0 AND NOT scheduled AND name='removed'") != older/2 ||
		integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE available_at=0 AND attempts=0 AND NOT scheduled AND name='changed'") != older/2 ||
		integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE name='A' AND available_at=9000000000 AND attempts=0") != 1 {
		t.Fatal("worker changed older or delayed work")
	}
	perform(previous, "removed")
	perform(previous, "changed")
	if integer(t, database, "SELECT count(*) FROM _tram_jobs WHERE id IN (1,2)") != 0 {
		t.Fatal("previous worker skipped one of the two oldest runs")
	}
	if got := integer(t, database, "SELECT count(*) FROM _tram_jobs"); got != older-1 {
		t.Fatalf("after recovery %d jobs remain, want %d", got, older-1)
	}
}

// Observe an uncontended poll without requiring a particular plan.
func explainPoll(t *testing.T, p *pool) {
	t.Helper()
	query, args := "EXPLAIN QUERY PLAN "+p.candidate, p.args
	if p.database.IsPostgres() {
		query = "EXPLAIN (ANALYZE, BUFFERS, TIMING OFF) " + p.candidate
		args = p.initialArgs()
	}
	rows, err := p.database.QueryContext(t.Context(), query, args...)
	must(t, err)
	defer rows.Close()
	for rows.Next() {
		var line string
		if p.database.IsPostgres() {
			must(t, rows.Scan(&line))
		} else {
			var id, parent, unused int
			must(t, rows.Scan(&id, &parent, &unused, &line))
		}
		t.Log(line)
	}
	must(t, rows.Err())
}
