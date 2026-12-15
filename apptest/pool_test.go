package apptest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"net/url"
	"sync"
	"testing"

	"github.com/lib/pq"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/dbopen"
	"github.com/tramhq/tram/internal/testdb"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Two schemas hold the same story ID. A pool must not change which story
// it reads when it adds a connection or replaces an idle one.
func TestPostgresPoolDestination(t *testing.T) {
	first := testdb.URL(t)
	if first == ":memory:" {
		t.Skip("requires TRAM_TEST_POSTGRES_URL")
	}
	second := testdb.URL(t)
	ctx := t.Context()
	seed := func(name, title string) *url.URL {
		t.Helper()
		u, err := url.Parse(name)
		if err != nil || u.Query().Get("search_path") == "" {
			t.Fatal("expected isolated test schema")
		}
		d, err := db.Open(ctx, name)
		if err != nil {
			t.Fatal("open isolated writer")
		}
		defer d.Close()
		schema := u.Query().Get("search_path")
		if _, err := d.ExecContext(ctx, "CREATE TABLE "+schema+".stories (id integer PRIMARY KEY, title text)"); err != nil {
			t.Fatal("create stories")
		}
		if _, err := d.ExecContext(ctx, "INSERT INTO "+schema+".stories VALUES (1,$1)", title); err != nil {
			t.Fatal("insert story")
		}
		return u
	}
	u := seed(first, "Morning")
	morning := u.Query().Get("search_path")
	evening := seed(second, "Evening").Query().Get("search_path")
	q := u.Query()
	// A URL options parameter overrides PGOPTIONS. Move the existing
	// options into the test environment before adding our search path.
	cfg, err := pq.NewConfig(first)
	if err != nil {
		t.Fatal("read test connection options")
	}
	options := cfg.Options + " -c search_path="
	q.Del("options")
	q.Del("search_path")
	u.RawQuery = q.Encode()
	read := func(t *testing.T, c *sql.Conn, want string) {
		t.Helper()
		var schema, title string
		if err := c.QueryRowContext(ctx, "SELECT current_schema()").Scan(&schema); err != nil || schema != morning && schema != evening {
			t.Fatal("unexpected schema")
		}
		if err := c.QueryRowContext(ctx, "SELECT title FROM stories WHERE id=1").Scan(&title); err != nil {
			t.Fatal("read story")
		}
		if title != want {
			t.Errorf("read the wrong story, expected %s", want)
		}
	}
	for _, mode := range []string{"ordinary", "counted", "reader"} {
		t.Run(mode, func(t *testing.T) {
			var counter sqlCounter
			open := func(name string) *db.Database {
				t.Helper()
				opener := db.Open
				ctx := t.Context()
				switch mode {
				case "counted":
					ctx = dbopen.Context{Context: ctx, Wrap: counter.wrap}
				case "reader":
					opener = db.OpenReader
				}
				d, err := opener(ctx, name)
				if err != nil {
					t.Fatal("open pool")
				}
				t.Cleanup(func() { d.Close() })
				return d
			}
			borrow := func(d *db.Database) *sql.Conn {
				t.Helper()
				c, err := d.Conn(ctx)
				if err != nil {
					t.Fatal("borrow connection")
				}
				t.Cleanup(func() { c.Close() })
				return c
			}
			t.Setenv("PGOPTIONS", options+morning)
			pool := open(u.String())
			firstConn := borrow(pool)
			t.Setenv("PGOPTIONS", options+evening)
			secondConn := borrow(pool)
			read(t, firstConn, "Morning")
			read(t, secondConn, "Morning")
			pool.SetMaxIdleConns(0)
			firstConn.Close()
			secondConn.Close()
			// With no idle connections, the next read forces a reconnect.
			readPool := func(d *db.Database, want string) {
				t.Helper()
				c := borrow(d)
				defer c.Close()
				read(t, c, want)
			}
			readPool(pool, "Morning")
			readPool(open(u.String()), "Evening")
			readPool(open(first), "Morning")
			if mode == "counted" && counter.total.Load() != 10 {
				t.Error("expected two counted reads on each of five connections")
			}

		})
	}
}

// SQLite registers functions process-wide. Register once even under -count.
var registerPoolFunction = sync.OnceValue(func() error {
	return sqlite.RegisterScalarFunction("pool_test_answer", 0, func(*sqlite.FunctionContext, []driver.Value) (driver.Value, error) { return int64(42), nil })
})

func TestSQLitePoolReconnect(t *testing.T) {
	if err := registerPoolFunction(); err != nil {
		t.Fatal("register SQLite function")
	}
	c := new(sqlCounter)
	for _, ctx := range []context.Context{t.Context(), dbopen.Context{Context: t.Context(), Wrap: c.wrap}} {
		d, err := db.Open(ctx, ":memory:")
		if err != nil {
			t.Fatal("open SQLite")
		}
		defer d.Close()
		d.SetMaxIdleConns(0)
		conn, err := d.Conn(ctx)
		if err != nil {
			t.Fatal("reconnect SQLite")
		}
		defer conn.Close()
		for setting, want := range map[string]int{"foreign_keys": 1, "busy_timeout": 5000} {
			var got int
			if err := conn.QueryRowContext(ctx, "PRAGMA "+setting).Scan(&got); err != nil || got != want {
				t.Errorf("lost SQLite %s on reconnect", setting)
			}
		}
		var answer int
		if err := conn.QueryRowContext(ctx, "SELECT pool_test_answer()").Scan(&answer); err != nil || answer != 42 {
			t.Fatal("lost registered SQLite function")
		}
		if limit, err := sqlite.Limit(conn, sqlite3.SQLITE_LIMIT_VARIABLE_NUMBER, -1); err != nil || limit < 1 {
			t.Fatal("lost SQLite bind limit")
		}
	}
	if c.total.Load() != 3 {
		t.Fatal("expected three counted reads after reconnect")
	}
}
