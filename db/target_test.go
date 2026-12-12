package db

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/testdb"
)

func migrationTarget(t *testing.T) *Database {
	t.Helper()
	name := testdb.URL(t)
	if name == ":memory:" {
		name = filepath.Join(t.TempDir(), "app.sqlite3")
	}
	t.Setenv("DATABASE_URL", name)
	d, err := Open(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func runSQL(t *testing.T, d *Database, statements ...string) {
	t.Helper()
	for _, statement := range statements {
		if _, err := d.ExecContext(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
}

func wantRefusal(t *testing.T, reason string) {
	t.Helper()
	original := migrations
	defer func() { migrations = original }()
	Migration("pending", func(*Migrator) error {
		t.Fatal("ran app migration")
		return nil
	})
	if got, err := MigrationStatus(t.Context()); got != nil || err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("expected status refusal for %s, got %v, %v", reason, got, err)
	}
	err := Migrate(t.Context(), "", func(context.Context, *Database) ([]string, error) {
		t.Fatal("installed system tables")
		return nil, nil
	})
	if err == nil || !strings.Contains(err.Error(), reason) || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("expected refusal with recovery instructions, got %v", err)
	}
}

func TestUntrackedTables(t *testing.T) {
	for _, name := range []string{"labels", "_tram_mail", "tram_archives"} {
		t.Run(name, func(t *testing.T) {
			d := migrationTarget(t)
			runSQL(t, d, "CREATE TABLE "+name+" (id INTEGER PRIMARY KEY)")
			wantRefusal(t, "no Tram migration history")
			if _, err := d.ExecContext(t.Context(), "SELECT version FROM tram_migrations"); err == nil {
				t.Fatal("created migration tracker")
			}
			if err := Apply(t.Context(), d); err != nil {
				t.Fatal(err)
			}
			wantRefusal(t, "no Tram migration history")
		})
	}
}

func TestInvalidHistory(t *testing.T) {
	for name, setup := range map[string][]string{
		"view":         {"CREATE VIEW tram_migrations AS SELECT '01' AS version"},
		"wrong column": {"CREATE TABLE tram_migrations (id INTEGER PRIMARY KEY)"},
		"wrong type":   {"CREATE TABLE tram_migrations (version INTEGER PRIMARY KEY)", "INSERT INTO tram_migrations VALUES (1)"},
		"no key":       {"CREATE TABLE tram_migrations (version TEXT)", "INSERT INTO tram_migrations VALUES ('01')"},
		"extra column": {"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY, other TEXT)"},
		"blank":        {"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)", "INSERT INTO tram_migrations VALUES ('01'), ('  ')"},
	} {
		t.Run(name, func(t *testing.T) {
			d := migrationTarget(t)
			runSQL(t, d, "CREATE TABLE posts (id INTEGER PRIMARY KEY)")
			runSQL(t, d, setup...)
			wantRefusal(t, "invalid Tram migration history")
		})
	}
}

func TestInvalidVersionStorage(t *testing.T) {
	d := migrationTarget(t)
	runSQL(t, d, "CREATE TABLE posts (id INTEGER PRIMARY KEY)", "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)")
	if d.IsPostgres() {
		runSQL(t, d, "CREATE TABLE child () INHERITS (tram_migrations)", "INSERT INTO child VALUES ('01')")
	} else {
		runSQL(t, d, "INSERT INTO tram_migrations VALUES (NULL)")
		wantRefusal(t, "invalid Tram migration history")
		runSQL(t, d, "DELETE FROM tram_migrations", "INSERT INTO tram_migrations VALUES (x'3031')")
	}
	wantRefusal(t, "invalid Tram migration history")
}

func TestMigrationRetry(t *testing.T) {
	d := migrationTarget(t)
	ctx := t.Context()
	original := migrations
	defer func() { migrations = original }()
	fail := true
	Migration("01", func(m *Migrator) error {
		if fail {
			return context.Canceled
		}
		return m.CreateTable("posts", func(*Table) {})
	})
	if Migrate(ctx, "") == nil {
		t.Fatal("expected failed first migration")
	}
	fail = false
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	Migration("02", func(m *Migrator) error { return m.AddString("posts", "title") })
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO posts (title) VALUES ('retried')")
}

func TestPostgresTarget(t *testing.T) {
	d := migrationTarget(t)
	if !d.IsPostgres() {
		t.Skip("PostgreSQL search path")
	}
	other := migrationTarget(t)
	runSQL(t, other, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)", "INSERT INTO tram_migrations VALUES ('01')")
	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal("invalid test database URL")
	}
	var local string
	if err := d.QueryRowContext(t.Context(), "SELECT current_schema()").Scan(&local); err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	setPath := func(path string) {
		q.Set("search_path", path)
		u.RawQuery = q.Encode()
		t.Setenv("DATABASE_URL", u.String())
	}
	for _, path := range []string{local + "," + q.Get("search_path"), "pg_catalog", "information_schema", "pg_temp", "pg_temp," + local, `"pg_temp",` + local} {
		setPath(path)
		if got, err := MigrationStatus(t.Context()); got != nil || err == nil || !strings.Contains(err.Error(), "ambiguous PostgreSQL") {
			t.Errorf("expected ambiguous status for %q, got %v, %v", path, got, err)
		}
		// Never attempt a write to a system schema, even on a regression.
		target, err := Open(t.Context(), u.String())
		if err != nil {
			t.Fatal(err)
		}
		_, err = checkTarget(t.Context(), target, target.postgres)
		target.Close()
		if err == nil || !strings.Contains(err.Error(), "ambiguous PostgreSQL") {
			t.Errorf("expected ambiguous target for %q, got %v", path, err)
		}
	}
	setPath(local + ",pg_catalog,information_schema")
	if err := Migrate(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := d.QueryRowContext(t.Context(), "SELECT count(*) FROM tram_migrations").Scan(&n); err != nil || n != 0 {
		t.Fatalf("expected a fresh local tracker, got %d versions, %v", n, err)
	}
}

func TestMigrateMissingAppVersion(t *testing.T) {
	for _, mode := range []string{"deployment", "dump"} {
		t.Run(mode, func(t *testing.T) {
			ctx, d := t.Context(), migrationTarget(t)
			original := migrations
			defer func() { migrations = original }()
			const missing = "02_private_value"
			runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
				"INSERT INTO tram_migrations VALUES ('"+missing+"'), ('tram:future:v1')")
			dump := ""
			if mode == "dump" {
				dump = filepath.Join(t.TempDir(), "schema.json")
				if err := os.WriteFile(dump, []byte("previous dump"), 0600); err != nil {
					t.Fatal(err)
				}
				Migration("03", func(m *Migrator) error {
					return m.CreateTable("posts", func(*Table) {})
				})
			}
			installed := false
			err := Migrate(ctx, dump, func(context.Context, *Database) ([]string, error) {
				installed = true
				return nil, nil
			})
			if err == nil || !strings.Contains(err.Error(), "applied migration") ||
				!strings.Contains(err.Error(), "DATABASE_URL") || strings.Contains(err.Error(), missing) {
				t.Errorf("expected safe recovery instructions, got %v", err)
			}
			if installed {
				t.Error("ran installer")
			}
			var n int
			if err := d.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&n); err != nil || n != 2 {
				t.Errorf("expected two original versions, got %d, %v", n, err)
			}
			if dump != "" {
				if got, err := os.ReadFile(dump); err != nil || string(got) != "previous dump" {
					t.Errorf("changed dump: %q, %v", got, err)
				}
			}

			// Apply accepts caller-owned history. Restoring the missing
			// registration also lets Migrate run an earlier pending version.
			if err := Apply(ctx, d); err != nil {
				t.Fatal(err)
			}
			Migration(missing, alreadyApplied)
			Migration("01", func(m *Migrator) error { return m.CreateTable("notes", func(*Table) {}) })
			if err := Migrate(ctx, dump); err != nil {
				t.Fatal(err)
			}
			runSQL(t, d, "INSERT INTO notes DEFAULT VALUES")
		})
	}
}

func alreadyApplied(*Migrator) error {
	return errors.New("replayed an applied migration")
}

func TestInvalidVersionKey(t *testing.T) {
	d := migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	Migration("v", alreadyApplied)
	Migration("V", alreadyApplied)
	invalid := func(definition string, extra ...string) {
		t.Helper()
		runSQL(t, d, "CREATE TABLE tram_migrations ("+definition+")")
		runSQL(t, d, extra...)
		wantRefusal(t, "invalid Tram migration history")
		runSQL(t, d, "INSERT INTO tram_migrations VALUES ('v')")
		wantRefusal(t, "invalid Tram migration history")
		runSQL(t, d, "DROP TABLE tram_migrations")
	}
	if d.IsPostgres() {
		var icu bool
		if err := d.QueryRowContext(t.Context(), `
			SELECT current_setting('server_version_num')::int >= 120000
			   AND EXISTS (SELECT FROM pg_catalog.pg_collation WHERE collprovider = 'i')`).Scan(&icu); err != nil {
			t.Fatal(err)
		}
		if !icu {
			t.Skip("needs PostgreSQL 12+ with ICU")
		}
		runSQL(t, d, "CREATE COLLATION folded (provider = icu, locale = 'und-u-ks-level2', deterministic = false)")
		invalid("version TEXT COLLATE folded PRIMARY KEY")
		invalid("version TEXT PRIMARY KEY", "CREATE UNIQUE INDEX folded_key ON tram_migrations (version COLLATE folded)")
		return
	}
	invalid("version TEXT COLLATE NOCASE PRIMARY KEY")
	invalid("version TEXT COLLATE RTRIM PRIMARY KEY")
	invalid("version TEXT, PRIMARY KEY (version COLLATE NOCASE)")
	invalid("version TEXT COLLATE NOCASE, PRIMARY KEY (version COLLATE BINARY)")
	invalid("version TEXT COLLATE RTRIM, PRIMARY KEY (version COLLATE BINARY)")
	invalid("version TEXT PRIMARY KEY", "CREATE UNIQUE INDEX folded_key ON tram_migrations (version COLLATE NOCASE)")
}

func TestExactVersions(t *testing.T) {
	t.Run("standard", func(t *testing.T) {
		migrationTarget(t)
		checkExactVersions(t)
	})
	t.Run("explicit collation and check", func(t *testing.T) {
		d := migrationTarget(t)
		collation := "BINARY"
		if d.IsPostgres() {
			collation = `"C"`
		}
		runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT COLLATE "+collation+" PRIMARY KEY CHECK (version <> ''))")
		checkExactVersions(t)
	})
}

func checkExactVersions(t *testing.T) {
	ctx := t.Context()
	original := migrations
	defer func() { migrations = original }()
	Migration("v", func(*Migrator) error { return nil })
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	Migration("V", func(*Migrator) error { return nil })
	Migration("v ", func(*Migrator) error { return nil })
	want := []MigrationVersion{{"V", false}, {"v", true}, {"v ", false}}
	if got, err := MigrationStatus(ctx); err != nil || !slices.Equal(got, want) {
		t.Fatalf("before migration = %v, %v", got, err)
	}
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	want[0].Applied, want[2].Applied = true, true
	if got, err := MigrationStatus(ctx); err != nil || !slices.Equal(got, want) {
		t.Fatalf("after migration = %v, %v", got, err)
	}
}
