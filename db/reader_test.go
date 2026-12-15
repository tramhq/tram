package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lib/pq"
	"github.com/tramhq/tram/internal/testdb"
)

func TestOpenReader(t *testing.T) {
	ctx := t.Context()
	name := testdb.URL(t)
	if name == ":memory:" {
		name = filepath.Join(t.TempDir(), "source.sqlite3")
	}
	writer, err := Open(ctx, name)
	if err != nil {
		t.Fatal("open test writer")
	}
	defer writer.Close()
	if _, err := writer.ExecContext(ctx, "CREATE TABLE stories (id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if writer.postgres {
		u, err := url.Parse(name)
		if err != nil {
			t.Fatal("parse test URL")
		}
		q := u.Query()
		q.Set("default_transaction_read_only", "off")
		q.Set("Default_Transaction_Read_Only", "off")
		q.Set("options", "-c default_transaction_read_only=off")
		// A read-only session on this writable server is still on the primary.
		q.Set("target_session_attrs", "standby")
		u.RawQuery = q.Encode()
		if reader, err := OpenReader(ctx, u.String()); err == nil {
			reader.Close()
			t.Fatal("accepted the primary when the reader requested a standby")
		}
		q.Set("target_session_attrs", "primary")
		u.RawQuery = q.Encode()
		name = u.String()
	}

	reader, err := OpenReader(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if reader.postgres != writer.postgres {
		t.Fatal("wrong database engine")
	}
	// Hold two physical connections, then force their replacements.
	reader.SetMaxOpenConns(2)
	reader.SetMaxIdleConns(0)
	for want := 1; want <= 2; want++ {
		if _, err := writer.ExecContext(ctx, "INSERT INTO stories VALUES (1)"); err != nil {
			t.Fatal("insert story")
		}
		t.Run("pool", func(t *testing.T) {
			tx, err := reader.DB.Begin()
			if err != nil {
				t.Fatal("begin reader transaction")
			}
			defer tx.Rollback()
			checkReader(t, tx, reader.postgres, want)
		})
		t.Run("pair", func(t *testing.T) {
			for i := range 2 {
				conn, err := reader.Conn(ctx)
				if err != nil {
					t.Fatal("connect reader")
				}
				defer conn.Close()
				checkReader(t, conn, reader.postgres, want)
				_, err = conn.ExecContext(ctx, "CREATE TABLE extra (id INTEGER)")
				checkReadOnly(t, reader.postgres, err)
				if reader.postgres {
					checkReaderDriver(t, conn)
				}

				var opts *sql.TxOptions
				if reader.postgres && i == 1 {
					opts = &sql.TxOptions{Isolation: sql.LevelRepeatableRead}
				}
				tx, err := conn.BeginTx(ctx, opts)
				if err != nil {
					t.Fatal("begin on reader connection")
				}
				defer tx.Rollback()
				if opts != nil {
					var isolation string
					if err := tx.QueryRowContext(ctx, "SHOW transaction_isolation").Scan(&isolation); err != nil || isolation != "repeatable read" {
						t.Fatal("lost repeatable read")
					}
				}
				checkReader(t, tx, reader.postgres, want)
			}
		})
	}
}

func checkReaderDriver(t *testing.T, conn *sql.Conn) {
	t.Helper()
	if err := conn.Raw(func(raw any) error {
		c := raw.(driver.Conn)
		if u, ok := c.(interface{ Unwrap() driver.Conn }); ok {
			c = u.Unwrap()
		}
		// pq requires its own connection here.
		_ = pq.NoticeHandler(c)
		return nil
	}); err != nil {
		t.Fatal("access PostgreSQL reader connection")
	}
}

func checkReader(t *testing.T, r Executor, postgres bool, want int) {
	t.Helper()
	query := "SELECT COUNT(*) FROM stories WHERE id = ?"
	var id any = 1
	if postgres {
		// Preserve pq's implicit array conversion.
		query = "SELECT COUNT(*) FROM stories WHERE id = ANY($1::bigint[])"
		id = []int64{1}
	}
	var n int
	if err := r.QueryRowContext(t.Context(), query, id).Scan(&n); err != nil || n != want {
		t.Fatalf("read %d stories, want %d", n, want)
	}

	_, err := r.ExecContext(t.Context(), "UPDATE stories SET id = 2")
	checkReadOnly(t, postgres, err)
}

func checkReadOnly(t *testing.T, postgres bool, err error) {
	t.Helper()
	if postgres {
		if state, ok := err.(interface{ SQLState() string }); !ok || state.SQLState() != "25006" {
			t.Fatal(testdb.Diagnostic("expected a read-only transaction", err))
		}
	} else if code, ok := err.(interface{ Code() int }); !ok || code.Code() != 8 { // SQLITE_READONLY
		t.Fatal(testdb.Diagnostic("expected a read-only SQLite database", err))
	}
}

func TestReaderSource(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx := t.Context()
	for _, name := range []string{
		"", " ", ":memory:", "file::memory:?cache=shared", "missing", "missing?mode=rwc", "postgres://",
		"postgres://user:sentinel@%zz/db",
		"postgres://user:sentinel@localhost/db?password=%zz",
		"postgres://user:sentinel@localhost/db#fragment",
		"postgres://user:sentinel@localhost/db%00other",
	} {
		if reader, err := OpenReader(ctx, name); err == nil {
			reader.Close()
			t.Fatal("accepted invalid or missing source")
		} else if strings.Contains(err.Error(), "sentinel") {
			t.Fatal("error exposed credentials")
		}
	}
	if entries, err := os.ReadDir("."); err != nil || len(entries) != 0 {
		t.Fatal("reader left files behind")
	}
	name := "news #1 %23 é.sqlite3"
	if runtime.GOOS != "windows" {
		name += "?mode=rwc"
	}
	if err := os.WriteFile(name, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if reader, err := OpenReader(ctx, name+"\x00other"); err == nil {
		reader.Close()
		t.Fatal("accepted NUL in filename")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := OpenReader(cancelled, name); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	reader, err := OpenReader(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if _, err := reader.ExecContext(ctx, "CREATE TABLE stories (id INTEGER)"); err == nil {
		t.Fatal("literal filename opened writable")
	}
}

func TestReaderParentPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows resolves .. before following directory links")
	}
	t.Chdir(t.TempDir())
	ctx := t.Context()
	if err := os.MkdirAll("public/release", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("public/release", "current"); err != nil {
		t.Fatal(err)
	}
	const file = "news #1 %23.sqlite3"
	for path, title := range map[string]string{file: "private", "public/" + file: "public"} {
		writer, err := Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		_, err = writer.ExecContext(ctx, "CREATE TABLE posts AS SELECT ? AS title", title)
		writer.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	if reader, err := OpenReader(ctx, "sentinel/../"+file); err == nil {
		reader.Close()
		t.Error("accepted a missing directory before ..")
	} else if strings.Contains(err.Error(), "sentinel") {
		t.Error("error exposed the filename")
	}
	reader, err := OpenReader(ctx, "current/../"+file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var title string
	if err := reader.QueryRowContext(ctx, "SELECT title FROM posts").Scan(&title); err != nil || title != "public" {
		t.Fatalf("read %q, want public (%v)", title, err)
	}
}

func TestReaderUnsearchableParent(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("news.sqlite3", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("private", 0400); err != nil {
		t.Fatal(err)
	}
	const path = "private/../news.sqlite3"
	if _, err := os.Stat(path); err == nil {
		t.Skip("the OS permits this traversal")
	} else if !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
	if reader, err := OpenReader(t.Context(), path); err == nil {
		reader.Close()
		t.Error("accepted a path through an unsearchable directory")
	} else if strings.Contains(err.Error(), "private") {
		t.Error("error exposed the filename")
	}
}
