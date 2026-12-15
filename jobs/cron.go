package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

// Schedule registers a recurring, on-demand or draining job.
type Schedule struct {
	expression string
	job        Job
	recurring  bool
}

// Cron registers a five-field UTC schedule or descriptor such as "@every 2s".
// Serve validates schedules together before starting any workers.
func Cron(expression string, job Job) Schedule {
	return Schedule{expression: strings.TrimSpace(expression), job: job, recurring: true}
}

// Keep these values outside the cron grammar to fence workers that
// installed an earlier schedule. Cron must still validate its input.
const (
	drainExpression    = "drain"
	onDemandExpression = "on_demand"
)

// OnDemand accepts PerformLater calls without scheduling recurring runs.
// Workers also finish any runs and retries accepted under an earlier schedule.
func OnDemand(job Job) Schedule {
	return Schedule{expression: onDemandExpression, job: job}
}

// Drain keeps processing committed runs and retries while rejecting new
// PerformLater calls and scheduling no new occurrences. Before switching,
// stop all producers for this job and let their open transactions finish.
// Starting Cron for the same name again resumes scheduling. Queued mail
// continues independently.
func Drain(job Job) Schedule {
	return Schedule{expression: drainExpression, job: job}
}

type entry struct {
	Schedule
	clock cron.Schedule
}

func (e entry) acceptsNew() bool { return e.expression != drainExpression }

func parse(expression string) (cron.Schedule, error) {
	invalid := errors.New("jobs: invalid cron schedule, use five UTC fields or a descriptor such as @every 2s")
	// Keep the same UTC calendar in every binary. The parser also accepts
	// zone prefixes and silently rounds intervals down to whole seconds.
	if strings.HasPrefix(expression, "TZ=") || strings.HasPrefix(expression, "CRON_TZ=") {
		return nil, invalid
	}
	if interval, ok := strings.CutPrefix(expression, "@every "); ok {
		d, err := time.ParseDuration(interval)
		if err != nil || d < time.Second || d%time.Second != 0 {
			return nil, invalid
		}
	}
	// The wrapped parser drops empty list items and ignores a range
	// endpoint after a wildcard. Reject both rather than run too often.
	for _, field := range strings.Fields(expression) {
		for item := range strings.SplitSeq(field, ",") {
			if item == "" || strings.HasPrefix(item, "*-") || strings.HasPrefix(item, "?-") {
				return nil, invalid
			}
		}
	}
	clock, err := cron.ParseStandard(expression)
	if err != nil || clock.Next(time.Now().UTC()).IsZero() {
		return nil, invalid
	}
	return clock, nil
}

type pool struct {
	mailWorker
	entries   map[string]entry
	hasIDs    bool
	candidate string
	dueSQL    string
	pairs     string
	args      []any
}

func registrations(schedules []Schedule) (map[string]entry, error) {
	entries := make(map[string]entry, len(schedules))
	names := make(map[string]bool)
	for _, s := range schedules {
		if err := s.job.Validate(); err != nil {
			return nil, err
		}
		if s.job.id != "" {
			return nil, errors.New("jobs: register the job with OnDemand or Drain without For")
		}
		if names[s.job.name] {
			return nil, errors.New("jobs: duplicate job name")
		}
		names[s.job.name] = true
		e := entry{Schedule: s}
		if s.recurring {
			clock, err := parse(s.expression)
			if err != nil {
				return nil, err
			}
			e.clock = clock
		}
		entries[s.job.Name()] = e
	}
	return entries, nil
}

func (q queue) register(schedules []Schedule) (*pool, error) {
	entries, err := registrations(schedules)
	if err != nil {
		return nil, err
	}
	p := &pool{mailWorker: mailWorker{queue: q}, entries: entries, args: []any{q.name}}
	var params []string
	var hasClock bool
	for _, s := range schedules {
		p.hasIDs = p.hasIDs || s.job.signature != ""
		hasClock = hasClock || s.recurring
		name := s.job.Name()
		p.args = append(p.args, name, s.expression)
		params = append(params, fmt.Sprintf("($%d,$%d)", len(p.args)-1, len(p.args)))
	}
	p.pairs = strings.Join(params, ",")
	p.candidate = q.candidateSQL(p.pairs, len(p.args))
	if hasClock {
		// All registrations can claim work. Only Cron advances a clock.
		p.dueSQL = `SELECT name, next_at FROM _tram_schedules
			WHERE queue = $1 AND (name, expression) IN (VALUES ` + p.pairs + `)
			AND expression NOT IN ('` + drainExpression + `', '` + onDemandExpression + `')
			AND next_at <= ` + q.now() + `
			ORDER BY next_at, name`
	}
	return p, nil
}

// Find the earliest due run of each matching schedule, then the earliest
// overall. A queue-wide scan can revisit another version's entire backlog
// on every claim, even when this worker has nothing to do.
func (q queue) candidateSQL(schedules string, nargs int) string {
	if !q.database.IsPostgres() {
		// Keep schedules on the outside of the SQLite join so each one
		// needs just an index lookup and a fetch by primary key.
		return `SELECT j.id FROM _tram_schedules s CROSS JOIN _tram_jobs j
			WHERE s.queue = $1 AND (s.name, s.expression) IN (VALUES ` + schedules + `)
			AND j.id = (
				SELECT id FROM _tram_jobs
				WHERE queue = s.queue AND name = s.name AND available_at <= ` + q.now() + `
				ORDER BY available_at, id LIMIT 1
			)
			ORDER BY j.available_at, j.id LIMIT 1`
	}
	// Seek by the full index key. Testing name equality inside the seek
	// can make PostgreSQL scan the queue-wide index for each schedule.
	// The first row past the cursor may belong to the next name.
	//
	// Take up to the batch size from each name so a busy name can
	// supply every candidate. Lock only the first available row in
	// global order. If all are locked, return the end of the batch.
	limit := nargs + 3
	return fmt.Sprintf(`WITH batch AS (
		SELECT j.available_at, j.id FROM _tram_schedules s
		CROSS JOIN LATERAL (
			SELECT name, available_at, id FROM _tram_jobs
			WHERE queue = $1 AND (name, available_at, id) > (s.name, $%d, $%d)
			ORDER BY name, available_at, id LIMIT $%d
		) j
		WHERE s.queue = $1 AND (s.name, s.expression) IN (VALUES %s)
		AND j.name = s.name AND j.available_at <= %s
		ORDER BY j.available_at, j.id LIMIT $%d
	)
	SELECT coalesce(locked.available_at, tail.available_at),
		coalesce(locked.id, tail.id), locked.id IS NOT NULL
	FROM (SELECT * FROM batch ORDER BY available_at DESC, id DESC LIMIT 1) tail
	LEFT JOIN (
		SELECT b.available_at, b.id FROM batch b JOIN _tram_jobs j ON j.id = b.id
		ORDER BY b.available_at, b.id LIMIT 1 FOR UPDATE OF j SKIP LOCKED
	) locked ON true`, nargs+1, nargs+2, limit, schedules, q.now(), limit)
}

func (p *pool) EnqueueJob(ctx context.Context, tx *sql.Tx, name string) error {
	return p.enqueueJob(ctx, tx, name, "")
}

func (p *pool) EnqueueJobID(ctx context.Context, tx *sql.Tx, run app.JobRun) error {
	name, id := run.Values()
	return p.enqueueJob(ctx, tx, name, id)
}

func (p *pool) enqueueJob(ctx context.Context, tx *sql.Tx, name, id string) error {
	e, ok := p.entries[name]
	if !ok {
		return errors.New("jobs: register this job with jobs.Serve before enqueueing it")
	}
	if !e.acceptsNew() {
		return errors.New("jobs: cannot enqueue a draining job")
	}
	if (e.job.signature == "") != (id == "") {
		return errors.New("jobs: wrong job signature")
	}
	// Keep ordinary inserts compatible with the previous queue schema.
	column, value := "", ""
	args := []any{p.name, name, e.expression}
	if id != "" {
		column, value = ", record_id", ", $4"
		args = append(args, id)
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO _tram_jobs (queue, name, available_at`+column+`)
		SELECT queue, name, `+p.now()+value+` FROM _tram_schedules
		WHERE queue = $1 AND name = $2 AND expression = $3`, args...)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return errors.New("jobs: schedule changed, restart this worker with the new schedule")
	}
	return nil
}

// An unchanged schedule keeps its deadline across restarts. An edit resets
// the deadline and fences processes still running the old expression.
func (p *pool) install(ctx context.Context) error {
	if len(p.entries) == 0 {
		return nil
	}
	const insert = `INSERT INTO _tram_schedules (queue, name, expression, next_at) `
	const onConflict = ` ON CONFLICT (queue, name)
		DO UPDATE SET expression = excluded.expression, next_at = excluded.next_at
		WHERE _tram_schedules.expression <> excluded.expression`
	upsert := insert + `VALUES ($1, $2, $3, $4)` + onConflict
	readOnlySQL := "(SELECT query_only FROM pragma_query_only)"
	var guard string
	if p.database.IsPostgres() {
		readOnlySQL = "current_setting('transaction_read_only')::boolean"
		// PostgreSQL can plan ON CONFLICT with a deferrable key but
		// rejects it at execution. Leave that check to the real upsert.
		guard = ` AND NOT EXISTS (
			SELECT 1 FROM pg_catalog.pg_index
			WHERE indrelid = '_tram_schedules'::regclass AND indisunique AND NOT indimmediate
		)`
	}
	query := `SELECT ` + p.now() + `, count(DISTINCT name), ` + readOnlySQL + `
		FROM _tram_schedules WHERE queue = $1 AND (name, expression) IN (VALUES ` + p.pairs + `)` + guard
	var now int64
	var matches int
	var readOnly bool
	if err := p.database.QueryRowContext(ctx, query, p.args...).Scan(&now, &matches, &readOnly); err != nil {
		return err
	}
	if readOnly {
		return errors.New("jobs: scheduled workers need a writable database")
	}
	// One snapshot must match every durable name and expression in this
	// queue. Enqueue, tick and claim still guard against later changes.
	// Even an unchanged upsert waits for a running handler. Plan it to
	// catch a lost conflict key after a restore without taking that lock.
	if matches == len(p.entries) {
		_, err := p.database.ExecContext(ctx, "EXPLAIN "+upsert, nil, nil, nil, nil)
		return err
	}
	// Share matching rows with running handlers. Skipping them without
	// a lock could let two installs commit a mix neither requested.
	if p.database.IsPostgres() && matches > 0 {
		upsert = insert + `SELECT $1, $2, $3, $4 WHERE NOT EXISTS (
			SELECT 1 FROM _tram_schedules
			WHERE queue = $1 AND name = $2 AND expression = $3` + guard + ` FOR SHARE
		)` + onConflict
	}
	tx, err := p.database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Acquire rows in the same order on simultaneous boots.
	for _, name := range slices.Sorted(maps.Keys(p.entries)) {
		e := p.entries[name]
		var next int64
		if e.clock != nil {
			next = e.clock.Next(time.Unix(now, 0).UTC()).Unix()
		}
		if _, err := tx.ExecContext(ctx, upsert, p.name, name, e.expression, next); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (p *pool) tick(ctx context.Context) error {
	if p.dueSQL == "" {
		return nil
	}
	// Collect closes the rows before advance needs SQLite's single
	// connection for a write transaction.
	rows, err := p.database.QueryContext(ctx, p.dueSQL, p.args...)
	if err != nil {
		return err
	}
	type deadline struct {
		name string
		due  int64
	}
	deadlines, err := db.Collect(rows, func(s db.Scanner) (deadline, error) {
		var d deadline
		err := s.Scan(&d.name, &d.due)
		return d, err
	})
	if err != nil {
		return err
	}
	// A rejected occurrence must not starve every later schedule.
	var firstErr error
	for _, d := range deadlines {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := p.advance(ctx, p.entries[d.name], d.due); err != nil {
			// SQLite has one writer. Don't wait out the same busy timeout
			// for every due schedule. The low byte is the primary result code.
			var sqlite interface{ Code() int }
			if !p.database.IsPostgres() && errors.As(err, &sqlite) && sqlite.Code()&0xff == 5 { // SQLITE_BUSY
				return err
			}
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// Only the winner of the conditional update can enqueue this occurrence.
// Coalesce downtime into one run, including while a prior run is retrying.
func (p *pool) advance(ctx context.Context, e entry, due int64) error {
	tx, err := p.database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Earlier advances may have taken longer than this job's interval.
	// A table-free clock read keeps SQLite's first table access a write.
	var now int64
	if err := tx.QueryRowContext(ctx, "SELECT "+p.now()).Scan(&now); err != nil {
		return err
	}
	next := e.clock.Next(time.Unix(now, 0).UTC())
	update := `UPDATE _tram_schedules SET next_at = $1
		WHERE queue = $2 AND name = $3 AND expression = $4 AND next_at = $5`
	if p.database.IsPostgres() {
		// A running handler holds a shared lock on its schedule. Leave
		// that deadline for another tick instead of waiting on every name.
		update += ` AND EXISTS (
			SELECT 1 FROM _tram_schedules WHERE queue = $2 AND name = $3
			FOR UPDATE SKIP LOCKED
		)`
	}
	result, err := tx.ExecContext(ctx, update,
		next.Unix(), p.name, e.job.name, e.expression, due)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO _tram_jobs (queue, name, scheduled, available_at)
		VALUES ($1, $2, true, $3) ON CONFLICT (queue, name) WHERE scheduled DO NOTHING`, p.name, e.job.name, now); err != nil {
		return err
	}
	return tx.Commit()
}
