package apptest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestSQLCallsInTransactions(t *testing.T) {
	t.Parallel()
	s := NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		r := app.NewRouter(d)
		r.Handle("GET /tx", func(c *app.Context) error {
			if _, ok := c.DB().(*sql.DB); !ok {
				t.Fatal("wrapped pool")
			}
			var n int
			if err := c.DB().QueryRowContext(c, "SELECT 1").Scan(&n); err != nil {
				return err
			}
			rollback := errors.New("rollback")
			err := c.Transaction(func(tx *app.Tx) error {
				if _, ok := tx.DB().(*sql.Tx); !ok || tx.DB() != c.DB() {
					t.Fatal("wrapped transaction")
				}
				if _, err := tx.DB().ExecContext(tx, "INSERT INTO example VALUES (123)"); err != nil {
					return err
				}
				if err := c.DB().QueryRowContext(c, "SELECT COUNT(*) FROM example").Scan(&n); err != nil {
					return err
				}
				if n != 1 {
					t.Fatal("uncommitted insert missed")
				}
				return rollback
			})
			if err != rollback {
				return err
			}
			return c.Transaction(func(tx *app.Tx) error {
				if err := tx.DB().QueryRowContext(tx, "SELECT COUNT(*) FROM example").Scan(&n); err != nil {
					return err
				}
				if n != 0 {
					t.Fatal("insert not rolled back")
				}
				return nil
			})
		})
		return r
	})
	if _, err := s.DB().ExecContext(s, "CREATE TABLE example(n INTEGER)"); err != nil {
		t.Fatal("could not create test table")
	}
	if got := s.Get("/tx").SQLCalls(); got != 4 {
		t.Fatalf("got %d driver calls across rollback and commit, want 4", got)
	}
}

func TestSQLCallsByRequest(t *testing.T) {
	t.Parallel()
	s := NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		r := app.NewRouter(d)
		r.Handle("GET /prepared", func(c *app.Context) error {
			stmt, err := d.PrepareContext(c, "SELECT 1")
			if err != nil {
				return err
			}
			defer stmt.Close()
			var n int
			for range 2 {
				if err := stmt.QueryRowContext(c).Scan(&n); err != nil {
					return err
				}
			}
			_, err = stmt.ExecContext(c)
			return err
		})
		r.Handle("GET /fail", func(c *app.Context) error {
			if _, err := c.DB().ExecContext(c, "no such SQL"); err == nil {
				t.Fatal("expected failure")
			}
			return c.TextStatus(422, "private")
		})

		r.Handle("POST /", func(c *app.Context) error { return nil })
		return r
	})
	s.UseFormToken(func(c *app.Context) (string, error) {
		var n int
		return "token", c.DB().QueryRowContext(c, "SELECT 1").Scan(&n)
	})
	first := s.Get("/prepared")
	if got := s.Post("/", nil).SQLCalls(); got != 0 {
		t.Errorf("token lookup charged to POST: got %d", got)
	}
	failed := s.NewBrowser().GetWithHeader("/fail", "Accept", "text/html").AssertStatus(422)
	if got := failed.SQLCalls(); got != 1 {
		t.Errorf("failed execution count = %d, want 1", got)
	}
	if got := first.SQLCalls(); got != 3 {
		t.Errorf("prepared execution count = %d, want 3", got)
	}
}

func TestSQLDriverDefaults(t *testing.T) {
	t.Parallel()
	s := NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		r := app.NewRouter(d)
		r.Handle("GET /settings", func(c *app.Context) error {
			if d.IsPostgres() {
				var count int
				if err := d.QueryRowContext(c, "SELECT cardinality($1::bigint[])", []int64{1, 2}).Scan(&count); err != nil {
					return err
				}
				if count != 2 {
					t.Fatal("lost array conversion")
				}
			} else {
				conn, err := d.Conn(c)
				if err != nil {
					return err
				}
				limit, err := sqlite.Limit(conn, sqlite3.SQLITE_LIMIT_VARIABLE_NUMBER, -1)
				conn.Close()
				if err != nil || limit < 1 {
					t.Fatalf("SQLite bind parameter limit = %d, err = %v", limit, err)
				}
				var fk, timeout int
				if err := d.QueryRowContext(c, "PRAGMA foreign_keys").Scan(&fk); err != nil {
					return err
				}
				if err := d.QueryRowContext(c, "PRAGMA busy_timeout").Scan(&timeout); err != nil {
					return err
				}
				if fk != 1 || timeout != 5000 || d.Stats().MaxOpenConnections != 1 {
					t.Fatal("changed SQLite defaults")
				}
			}
			return nil
		})
		return r
	})

	want := int64(2)
	if s.database.IsPostgres() {
		want = 1
	}
	if got := s.Get("/settings").SQLCalls(); got != want {
		t.Errorf("got %d calls, want %d", got, want)
	}
}

func TestSQLCallsRequireMeasuredPool(t *testing.T) {
	t.Parallel()
	router := func(d *db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var work sync.WaitGroup
			for range 3 {
				work.Go(func() {
					var one int
					if err := d.QueryRow("SELECT 1").Scan(&one); err != nil || one != 1 {
						t.Error("worker failed")
					}
				})
			}
			work.Wait()
		})
	}
	plain := New(t, router)
	conn, err := plain.database.Conn(t.Context())
	if err != nil {
		t.Fatal("ordinary test connection failed")
	}
	err = conn.Raw(func(raw any) error {
		if plain.database.IsPostgres() {
			if _, ok := raw.(driver.Tx); !ok {
				t.Error("lost native Postgres transaction")
			}
		} else if _, ok := raw.(interface{ Serialize() ([]byte, error) }); !ok {
			t.Error("lost native SQLite connection")
		}
		return nil
	})
	conn.Close()
	if err != nil {
		t.Fatal("ordinary raw connection failed")
	}
	reject := func(r Response) {
		r.t = captureFailure{t}
		wantFailure(t, "use NewWithSQLCounts and its original database to count SQL calls", func() { r.SQLCalls() })
	}
	reject(plain.Get("/"))
	counted := NewWithSQLCounts(t, router)
	first := counted.Get("/")
	var n int
	if err := counted.DB().QueryRowContext(counted, "SELECT 1").Scan(&n); err != nil {
		t.Fatal("out of band query failed")
	}
	second := counted.NewBrowser().Get("/")
	if first.SQLCalls() != 3 || second.SQLCalls() != 3 {
		t.Error("counter leaked")
	}
	original := counted.database.DB
	counted.database.DB = plain.database.DB
	defer func() { counted.database.DB = original }()
	reject(counted.Get("/"))
}

func TestMeasuredCache(t *testing.T) {
	t.Parallel()
	group := cache.Group{Table: "comments", By: "post_id"}
	schema := func(ctx context.Context, d *db.Database) ([]string, error) {
		_, err := d.ExecContext(ctx, "CREATE TABLE comments(post_id BIGINT NOT NULL)")
		return nil, err
	}
	s := NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		r := app.NewRouter(d)
		r.Handle("GET /", func(c *app.Context) error {
			_, err := cache.Fetch(c, group.Key(1, "count"), time.Hour, func(ctx db.Context) (int, error) {
				var n int
				err := ctx.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM comments").Scan(&n)
				return n, err
			})
			return err
		})
		return r
	}, schema, cache.Schema(group))
	if cold, warm := s.Get("/").SQLCalls(), s.NewBrowser().Get("/").SQLCalls(); cold != 2 || warm != 1 {
		t.Errorf("cache calls %d then %d", cold, warm)
	}
}

func TestMeasuredPostgresCopy(t *testing.T) {
	t.Parallel()
	s := NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		r := app.NewRouter(d)
		r.Handle("GET /", func(c *app.Context) error {
			return c.Transaction(func(tx *app.Tx) error {
				stmt, err := tx.DB().(*sql.Tx).PrepareContext(tx, "COPY examples (n) FROM STDIN")
				if err != nil {
					return err
				}
				defer stmt.Close()
				if _, err := stmt.ExecContext(tx, 1); err != nil {
					return err
				}
				_, err = stmt.ExecContext(tx)
				return err
			})
		})
		return r
	})
	if !s.database.IsPostgres() {
		t.Skip("PostgreSQL COPY")
	}
	if _, err := s.DB().ExecContext(s, "CREATE TABLE examples(n INTEGER)"); err != nil {
		t.Fatal("setup failed")
	}
	if got := s.Get("/").SQLCalls(); got != 2 {
		t.Errorf("COPY calls %d", got)
	}
	var n int
	if err := s.DB().QueryRowContext(s, "SELECT n FROM examples").Scan(&n); err != nil || n != 1 {
		t.Error("COPY failed")
	}
}

func TestSQLCallsStayWithTheirPool(t *testing.T) {
	t.Parallel()
	other := NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var n int
			if err := d.QueryRowContext(r.Context(), "SELECT 1").Scan(&n); err != nil {
				t.Fatal("second session query failed")
			}
		})
	})
	s := NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if other.Get("/").SQLCalls() != 1 {
				t.Fatal("missing second session query")
			}
			conn, err := d.Conn(r.Context())
			if err != nil {
				t.Fatal("connection failed")
			}
			defer conn.Close()
			if err := conn.Raw(func(raw any) error {
				rows, err := raw.(driver.Queryer).Query("SELECT 1", nil)
				if err != nil {
					return err
				}
				return rows.Close()
			}); err != nil {
				t.Fatal("raw query failed")
			}
		})
	})
	if got := s.Get("/").SQLCalls(); got != 1 {
		t.Errorf("got %d calls, want only the raw query", got)
	}
}

func TestCountSQLCalls(t *testing.T) {
	t.Parallel()
	router := func(d *db.Database) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var one int
			if err := d.QueryRowContext(r.Context(), "SELECT 1").Scan(&one); err != nil {
				t.Fatal("request query failed")
			}
		})
	}
	plain, measured := New(t, router), NewWithSQLCounts(t, router)
	got := measured.CountSQLCalls(func() {
		var one int
		if err := measured.DB().QueryRowContext(measured, "SELECT 1").Scan(&one); err != nil {
			t.Fatal("setup query failed")
		}
		plain.Get("/").AssertStatus(200)
		for range 2 {
			if measured.Get("/").SQLCalls() != 1 {
				t.Error("request count included other work")
			}
		}
	})
	if got != 3 {
		t.Errorf("got %d calls, want one setup and two requests", got)
	}

	reject := func(s *Session) {
		s.t = captureFailure{t}
		wantFailure(t, "use NewWithSQLCounts and its original database to count SQL calls", func() {
			s.CountSQLCalls(func() { t.Error("ran without a measured pool") })
		})
	}
	reject(plain)
	original := measured.database.DB
	measured.database.DB = plain.database.DB
	defer func() { measured.database.DB = original }()
	reject(measured)
}

func TestCountWarmStatementAcrossTransactions(t *testing.T) {
	t.Parallel()
	s := NewWithSQLCounts(t, func(d *db.Database) http.Handler { return app.NewRouter(d) })
	d := s.database
	d.SetMaxOpenConns(1)
	if _, err := d.ExecContext(s, "CREATE TABLE stories (id INTEGER PRIMARY KEY, title TEXT, body TEXT)"); err != nil {
		t.Fatal("create story table")
	}
	if _, err := d.ExecContext(s, "INSERT INTO stories (id) VALUES (1)"); err != nil {
		t.Fatal("insert story")
	}

	// Prepare before either transaction. Both executions reuse the statement
	// on the same connection, even though their transaction outcomes differ.
	body, err := d.PrepareContext(s, "UPDATE stories SET body=$1 WHERE id=1")
	if err != nil {
		t.Fatal("prepare body update")
	}
	defer body.Close()
	type story struct{ title, body string }
	saved := story{"Morning", "An early start"}
	discarded := story{"Evening", "A late finish"}
	check := func(q db.Executor, want story) {
		t.Helper()
		var got story
		if err := q.QueryRowContext(s, "SELECT title,body FROM stories WHERE id=1").Scan(&got.title, &got.body); err != nil || got != want {
			t.Fatal("wrong story after updates")
		}
	}
	for _, value := range []story{saved, discarded} {
		tx, err := d.BeginTx(s, nil)
		if err != nil {
			t.Fatal("begin transaction")
		}
		defer tx.Rollback()
		got := s.CountSQLCalls(func() {
			if _, err := tx.ExecContext(s, "UPDATE stories SET title=$1 WHERE id=1", value.title); err != nil {
				t.Fatal("update title")
			}
			if _, err := tx.StmtContext(s, body).ExecContext(s, value.body); err != nil {
				t.Fatal("update body")
			}
		})
		check(tx, value)
		if value == saved {
			err = tx.Commit()
		} else {
			err = tx.Rollback()
		}
		if err != nil {
			t.Fatal("finish transaction")
		}
		check(d, saved)
		if got != 2 {
			t.Errorf("observed %d of two updates", got)
		}
	}
}

func TestNewDatabaseWithSQLCounts(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	install := func(ctx context.Context, d *db.Database) ([]string, error) {
		_, err := d.ExecContext(ctx, "CREATE TABLE counts_test (value INTEGER)")
		return []string{"counts_test"}, err
	}
	d, count := NewDatabaseWithSQLCounts(t, install)
	other, elsewhere := NewDatabaseWithSQLCounts(t)
	got := count(func() {
		if n := elsewhere(func() {
			var one int
			if err := other.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
				t.Fatal("second database query failed")
			}
		}); n != 1 {
			t.Fatalf("second pool counted %d calls", n)
		}
		tr, err := app.BeginTx(ctx, d, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tr.Rollback()
		if _, err = tr.Tx().DB().ExecContext(ctx, "INSERT INTO counts_test VALUES (7)"); err != nil {
			t.Fatal(err)
		}
		if err := tr.Commit(); err != nil {
			t.Fatal(err)
		}
		var saved int
		if err := d.QueryRowContext(ctx, "SELECT value FROM counts_test").Scan(&saved); err != nil || saved != 7 {
			t.Fatal("missing committed value")
		}
	})
	if got != 2 {
		t.Fatalf("counted %d calls, want insert and read", got)
	}
	if got := count(func() {}); got != 0 {
		t.Fatalf("empty block counted %d calls", got)
	}
}

func TestCountRejectsReplacedDatabase(t *testing.T) {
	t.Parallel()
	d, c := countedDatabase(t, nil)
	other := NewDatabase(t)
	original := d.DB
	defer func() { d.DB = original }()
	const message = "use the original test database to count SQL calls"
	wantFailure(t, message, func() {
		c.count(captureFailure{t}, d, func() { d.DB = other.DB }, message)
	})
	wantFailure(t, message, func() {
		c.count(captureFailure{t}, d, func() { t.Error("ran with another pool") }, message)
	})
}
