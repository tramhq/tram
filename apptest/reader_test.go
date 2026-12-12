package apptest_test

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

func TestReader(t *testing.T) {
	name := filepath.Join(t.TempDir(), "app.sqlite3")
	t.Setenv("DATABASE_URL", name)
	reader, source := newArchive(t, "First")
	reader.Get("/archive").AssertBody("First")
	reader.Request("POST", "/archive").AssertStatus(405).AssertBody("")
	t.Run("isolated", func(t *testing.T) {
		other, _ := newArchive(t, "Other")
		other.Get("/archive").AssertBody("Other")
	})
	reader.Get("/archive").AssertBody("First")
	source.Exec("DELETE FROM posts")
	reader.Get("/archive").AssertStatus(404).AssertBody("")
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Error("expected the app database to stay absent")
	}
}

func newArchive(t *testing.T, title string) (*apptest.Reader, *apptest.Source) {
	t.Helper()
	reader, source := apptest.NewReader(t, func(database *db.Database) http.Handler {
		if database.IsPostgres() != (os.Getenv("TRAM_TEST_POSTGRES_URL") != "") {
			t.Fatal("wrong database engine")
		}
		tables := "SELECT count(*) FROM sqlite_schema WHERE type = 'table'"
		if database.IsPostgres() {
			tables = "SELECT count(*) FROM information_schema.tables WHERE table_schema = current_schema()"
		}
		var n int
		if err := database.QueryRowContext(t.Context(), tables).Scan(&n); err != nil || n != 0 {
			t.Fatal("reader must start with an empty schema")
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/archive" || r.ContentLength != 0 {
				t.Error("expected an empty request to /archive")
			}
			if r.Method == http.MethodPost {
				w.WriteHeader(405)
				return
			}
			if r.Method != http.MethodGet {
				t.Fatal("expected GET or POST")
			}
			var value string
			err := database.QueryRowContext(r.Context(), "SELECT title FROM posts").Scan(&value)
			if err == sql.ErrNoRows {
				w.WriteHeader(404)
				return
			}
			if err != nil {
				t.Fatal("could not read source")
			}
			checkReadOnly(t, r.Context(), database)
			w.Write([]byte(value))
		})
	})
	source.Exec("CREATE TABLE posts (title TEXT)")
	source.Exec("INSERT INTO posts VALUES ($1)", title)
	return reader, source
}

func checkReadOnly(t *testing.T, ctx context.Context, database *db.Database) {
	t.Helper()
	// This would leave the data unchanged even with write access.
	_, err := database.ExecContext(ctx, "UPDATE posts SET title = title")
	if database.IsPostgres() {
		if state, ok := err.(interface{ SQLState() string }); !ok || state.SQLState() != "25006" {
			t.Error("expected a read-only transaction")
		}
	} else if code, ok := err.(interface{ Code() int }); !ok || code.Code() != 8 {
		t.Error("expected SQLITE_READONLY")
	}
}

func TestReaderCleanup(t *testing.T) {
	t.Parallel()
	var request context.Context
	var database *db.Database
	ok := t.Run("request", func(t *testing.T) {
		reader, _ := apptest.NewReader(t, func(d *db.Database) http.Handler {
			database = d
			return http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				request = r.Context()
			})
		})
		reader.Get("/").AssertStatus(200)
	})
	if !ok {
		return
	}
	if request == nil || request.Err() == nil {
		t.Error("request context still live after test")
	}
	if database.PingContext(t.Context()) == nil {
		t.Error("reader database still open after test")
	}
}
