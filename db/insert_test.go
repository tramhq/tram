package db

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
)

type insertContext struct {
	context.Context
	executor Executor
}

func (c insertContext) DB() Executor { return c.executor }

type checkedQuery struct {
	Executor
	check func() bool
}

func (c checkedQuery) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	if !c.check() {
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		ctx = canceled
	}
	return c.Executor.QueryRowContext(ctx, q, args...)
}

func insertNote(ctx context.Context, ex Executor, body string) (string, error) {
	return InsertReturning(insertContext{ctx, ex}, func(row Scanner) (string, error) {
		var saved string
		err := row.Scan(&saved)
		return saved, err
	}, "INSERT INTO notes(body) VALUES ($1) RETURNING body", body)
}

func TestInsertReturningDiscardsPartialScan(t *testing.T) {
	d := migrationTarget(t)
	runSQL(t, d, "CREATE TABLE notes(body TEXT NOT NULL)")
	var decoded string
	got, err := InsertReturning(insertContext{t.Context(), d.DB}, func(row Scanner) (string, error) {
		var number int
		err := row.Scan(&decoded, &number)
		return decoded, err
	}, "INSERT INTO notes(body) VALUES ($1) RETURNING body, body", "draft")
	if decoded != "draft" || err == nil {
		t.Fatal("expected the first column to scan and the second to fail")
	}
	if got != "" {
		t.Errorf("returned partial value %q", got)
	}
	var count int
	if err := d.QueryRow("SELECT count(*) FROM notes").Scan(&count); err != nil || count != 0 {
		t.Fatal("expected no saved notes after scan failure")
	}
}

func TestWrapExecutor(t *testing.T) {
	d := migrationTarget(t)
	runSQL(t, d, "CREATE TABLE notes(body TEXT NOT NULL)")
	for _, caller := range []bool{false, true} {
		var base Executor = d.DB
		var tx *sql.Tx
		if caller {
			var err error
			tx, err = d.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal("begin caller transaction")
			}
			defer tx.Rollback()
			base = tx
		}
		var calls string
		var bindings int
		allow := false
		checked := WrapExecutor(base, func(ex Executor) Executor {
			bindings++
			return checkedQuery{ex, func() bool { calls += "check "; return allow }}
		})
		logged := WrapExecutor(checked, func(ex Executor) Executor {
			return checkedQuery{ex, func() bool { calls += "log "; return true }}
		})
		var n int
		if err := logged.QueryRowContext(t.Context(), "SELECT 1").Scan(&n); !errors.Is(err, context.Canceled) {
			t.Fatal("direct query bypassed check")
		}
		if _, err := insertNote(t.Context(), logged, "blocked"); !errors.Is(err, context.Canceled) {
			t.Fatal("insert bypassed check")
		}
		allow = true
		if saved, err := insertNote(t.Context(), logged, "allowed"); err != nil || saved != "allowed" {
			t.Fatal("allowed insert failed")
		}
		if calls != "log check log check log check " {
			t.Fatalf("wrong rule order: %q", calls)
		}
		if caller {
			if bindings != 1 {
				t.Fatal("rebound rules on caller transaction")
			}
			if err := tx.Rollback(); err != nil {
				t.Fatal("caller lost rollback authority")
			}
		} else if bindings != 3 {
			t.Fatal("expected original binding plus two transaction bindings")
		}
		if err := d.QueryRow("SELECT count(*) FROM notes").Scan(&n); err != nil || n != 1 {
			t.Fatal("expected only the pool's allowed write")
		}
	}
}

func TestInsertReturningRejectsUnknownExecutor(t *testing.T) {
	d := migrationTarget(t)
	runSQL(t, d, "CREATE TABLE notes(body TEXT NOT NULL)")
	// Promoted BeginTx must not bypass a wrapper's query methods.
	type promoted struct{ *sql.DB }
	type outer struct{ Executor }
	wrapped := WrapExecutor(d, func(ex Executor) Executor { return ex })
	reject := func(ex Executor) {
		t.Helper()
		if _, err := insertNote(t.Context(), ex, "blocked"); err == nil || !strings.Contains(err.Error(), "db.WrapExecutor") {
			t.Fatalf("expected guidance for %T", ex)
		}
	}
	reject(promoted{d.DB})
	reject(outer{wrapped})
	reject(&Database{})
	conn, err := d.Conn(t.Context())
	if err != nil {
		t.Fatal("reserve connection")
	}
	defer conn.Close()
	reject(conn)
	var n int
	if err := conn.QueryRowContext(t.Context(), "SELECT count(*) FROM notes").Scan(&n); err != nil || n != 0 {
		t.Fatal("unexpected insert")
	}
}
