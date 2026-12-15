package testdb

import (
	"context"
	"database/sql"
	"encoding/json"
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

func (r *Read) DB() db.Executor {
	return db.WrapExecutor(r.Executor, func(ex db.Executor) db.Executor {
		return recording{ex, r}
	})
}

type recording struct {
	db.Executor
	read *Read
}

func (r recording) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	r.read.query, r.read.args = query, args
	return r.Executor.QueryContext(ctx, query, args...)
}

func (r *Read) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return r.DB().QueryContext(ctx, query, args...)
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

// PostgresSharedBlockAccesses replays the last query. The root includes its
// children. A block accessed more than once counts each time.
func (r *Read) PostgresSharedBlockAccesses(t *testing.T) int64 {
	t.Helper()
	const prefix = "EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, FORMAT JSON) "
	var raw []byte
	if err := r.Executor.QueryRowContext(r, prefix+r.query, r.args...).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var result []struct {
		Plan struct {
			Hits  *int64 `json:"Shared Hit Blocks"`
			Reads *int64 `json:"Shared Read Blocks"`
		}
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Plan.Hits == nil || result[0].Plan.Reads == nil {
		t.Fatal("expected one PostgreSQL plan with shared block hit and read counts")
	}
	return *result[0].Plan.Hits + *result[0].Plan.Reads
}
