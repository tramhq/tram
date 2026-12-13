package testdb

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"github.com/tramhq/tram/db"
)

// Read records the last query so tests can inspect its columns, row count and plan.
type Read struct {
	context.Context
	db.Executor
	query string
	args  []any
}

func (r *Read) DB() db.Executor { return r }

func (r *Read) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	r.query, r.args = query, args
	return r.Executor.QueryContext(ctx, query, args...)
}

func (r *Read) SummaryCount(t *testing.T, extra ...string) int {
	t.Helper()
	return r.RowCount(t, append([]string{"id", "title", "created_at"}, extra...))
}

func (r *Read) RowCount(t *testing.T, want []string) int {
	t.Helper()
	rows, err := r.Executor.QueryContext(r, r.query, r.args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(columns, want) {
		t.Errorf("unexpected columns %v, want %v", columns, want)
	}
	n := 0
	for rows.Next() {
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return n
}

func (r *Read) Explain(t *testing.T, postgres bool) {
	t.Helper()
	prefix := "EXPLAIN QUERY PLAN "
	if postgres {
		prefix = "EXPLAIN (ANALYZE, BUFFERS, TIMING OFF) "
	}
	rows, err := r.Executor.QueryContext(r, prefix+r.query, r.args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var line string
		if postgres {
			err = rows.Scan(&line)
		} else {
			var id, parent, unused int
			err = rows.Scan(&id, &parent, &unused, &line)
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Log(line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
