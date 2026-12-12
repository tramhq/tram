package db

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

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
			t.Fatal(err)
		}
		t.Run("pair", func(t *testing.T) {
			for range 2 {
				conn, err := reader.Conn(ctx)
				if err != nil {
					t.Fatal("connect reader")
				}
				defer conn.Close()
				var n int
				if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM stories").Scan(&n); err != nil || n != want {
					t.Fatalf("read %d rows, want %d (%v)", n, want, err)
				}
				for _, statement := range []string{"UPDATE stories SET id = 2", "CREATE TABLE extra (id INTEGER)"} {
					_, err := conn.ExecContext(ctx, statement)
					if reader.postgres {
						if state, ok := err.(interface{ SQLState() string }); !ok || state.SQLState() != "25006" {
							t.Fatalf("expected read-only transaction for %s, got %v", statement, err)
						}
					} else if code, ok := err.(interface{ Code() int }); !ok || code.Code() != 8 { // SQLITE_READONLY
						t.Fatalf("expected read-only SQLite error for %s, got %v", statement, err)
					}
				}
			}
		})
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
