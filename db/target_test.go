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

func TestMigrationHistoryTriggers(t *testing.T) {
	if os.Getenv("TRAM_TEST_POSTGRES_URL") == "" {
		t.Run("ignore", func(t *testing.T) {
			checkHistoryTrigger(t, "DROP TRIGGER private_name",
				"CREATE TRIGGER private_name BEFORE INSERT ON TRAM_MIGRATIONS BEGIN SELECT RAISE(IGNORE); END")
		})
		t.Run("inject", func(t *testing.T) {
			checkHistoryTrigger(t, "DROP TRIGGER private_name",
				"CREATE TRIGGER private_name AFTER INSERT ON tram_migrations WHEN NEW.version = '02' BEGIN INSERT INTO tram_migrations VALUES ('03'); END")
		})
		return
	}
	t.Run("rule", func(t *testing.T) {
		checkHistoryTrigger(t, "DROP RULE private_name ON tram_migrations",
			"CREATE RULE private_name AS ON INSERT TO tram_migrations DO INSTEAD NOTHING")
	})
	const drop = "DROP TRIGGER private_name ON tram_migrations"
	t.Run("inject", func(t *testing.T) {
		checkHistoryTrigger(t, drop,
			"CREATE FUNCTION inject() RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN INSERT INTO tram_migrations VALUES ('03'); RETURN NEW; END $$",
			"CREATE TRIGGER private_name AFTER INSERT ON tram_migrations FOR EACH ROW WHEN (NEW.version = '02') EXECUTE PROCEDURE inject()")
	})
	t.Run("deferred", func(t *testing.T) {
		checkHistoryTrigger(t, drop,
			"CREATE FUNCTION untrack() RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN DELETE FROM tram_migrations WHERE version = NEW.version; RETURN NEW; END $$",
			"CREATE CONSTRAINT TRIGGER private_name AFTER INSERT ON tram_migrations DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE PROCEDURE untrack()")
	})
	t.Run("disabled", func(t *testing.T) {
		checkHistoryTrigger(t, drop,
			"CREATE FUNCTION audit() RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$",
			"CREATE TRIGGER private_name AFTER UPDATE ON tram_migrations FOR EACH ROW EXECUTE PROCEDURE audit()",
			"ALTER TABLE tram_migrations DISABLE TRIGGER private_name")
	})
}

func checkHistoryTrigger(t *testing.T, drop string, setup ...string) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	Migration("01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
	})
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO posts (title) VALUES ('original')")
	runSQL(t, d, setup...)
	var ran, installed bool
	Migration("02", func(m *Migrator) error {
		ran = true
		return m.AddIndex("posts", "title")
	})
	Migration("03", func(m *Migrator) error { return m.AddString("posts", "subtitle") })
	check := func(err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), "tram_migrations") || !strings.Contains(err.Error(), "backup") || strings.Contains(err.Error(), "private_name") {
			t.Errorf("expected safe history refusal, got %v", err)
		}
	}
	got, err := MigrationStatus(ctx)
	check(err)
	if got != nil {
		t.Errorf("reported status %v", got)
	}
	dump := filepath.Join(t.TempDir(), "schema.json")
	if err := os.WriteFile(dump, []byte("previous dump"), 0600); err != nil {
		t.Fatal(err)
	}
	check(Migrate(ctx, dump, func(context.Context, *Database) ([]string, error) {
		installed = true
		return nil, nil
	}))
	check(Apply(ctx, d))
	if ran || installed {
		t.Fatalf("ran migration = %v, ran installer = %v", ran, installed)
	}
	if got, err := os.ReadFile(dump); err != nil || string(got) != "previous dump" {
		t.Fatalf("changed dump: %q, %v", got, err)
	}
	runSQL(t, d, drop)
	want := []MigrationVersion{{"01", true}, {"02", false}, {"03", false}}
	if got, err := MigrationStatus(ctx); err != nil || !slices.Equal(got, want) {
		t.Fatalf("history after refusal = %v, %v", got, err)
	}
	if err := Migrate(ctx, dump); err != nil {
		t.Fatal(err)
	}
	want[1].Applied, want[2].Applied = true, true
	if got, err := MigrationStatus(ctx); err != nil || !slices.Equal(got, want) {
		t.Fatalf("history after retry = %v, %v", got, err)
	}
	var title, subtitle string
	if err := d.QueryRowContext(ctx, "SELECT title, subtitle FROM posts").Scan(&title, &subtitle); err != nil || title != "original" || subtitle != "" {
		t.Fatalf("saved post after retry = %q, %q, %v", title, subtitle, err)
	}
}

func TestApplyTemporaryHistoryTrigger(t *testing.T) {
	d := isolated(t)
	if d.IsPostgres() {
		t.Skip("SQLite connection-local trigger")
	}
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"CREATE TEMP TRIGGER skip BEFORE INSERT ON main.tram_migrations BEGIN SELECT RAISE(IGNORE); END")
	original := migrations
	defer func() { migrations = original }()
	Migration("01", alreadyApplied)
	if err := Apply(t.Context(), d); err == nil || !strings.Contains(err.Error(), "tram_migrations") {
		t.Fatalf("expected refusal, got %v", err)
	}
}

func TestHistoryTriggerScope(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	runSQL(t, d, "CREATE TABLE posts (id INTEGER PRIMARY KEY)", "CREATE TABLE audit (post_id INTEGER)")
	if d.IsPostgres() {
		other := isolated(t)
		runSQL(t, other, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
			"CREATE RULE skip AS ON INSERT TO tram_migrations DO INSTEAD NOTHING")
		runSQL(t, d,
			"CREATE FUNCTION log_post() RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN INSERT INTO audit VALUES (NEW.id); RETURN NEW; END $$",
			"CREATE TRIGGER tram_migrations AFTER INSERT ON posts FOR EACH ROW EXECUTE PROCEDURE log_post()")
	} else {
		runSQL(t, d, "CREATE TRIGGER tram_migrations AFTER INSERT ON posts BEGIN INSERT INTO audit VALUES (NEW.id); END")
	}
	// The trigger name alone establishes neither ownership nor a history table.
	wantRefusal(t, "no Tram migration history")
	original := migrations
	defer func() { migrations = original }()
	Migration("01", func(m *Migrator) error { return m.AddIndex("posts", "id") })
	if err := Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	// PostgreSQL creates internal triggers to enforce this foreign key.
	runSQL(t, d, "CREATE TABLE releases (version TEXT REFERENCES tram_migrations(version))")
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO posts VALUES (42)")
	var id int
	if err := d.QueryRowContext(ctx, "SELECT post_id FROM audit").Scan(&id); err != nil || id != 42 {
		t.Fatalf("post audit = %d, %v", id, err)
	}
}

func TestFrameworkOnlyHistory(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	// An installer from another build has already set up its private table.
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('tram:future:v1')",
		"CREATE TABLE _future_queue (id INTEGER PRIMARY KEY)")
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	Migration("01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
	})
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	// A partial restore leaves a saved post but loses its migration record.
	runSQL(t, d, "INSERT INTO posts (title) VALUES ('saved')", "DELETE FROM tram_migrations WHERE version = '01'")
	dump := filepath.Join(t.TempDir(), "schema.json")
	if err := os.WriteFile(dump, []byte("previous dump"), 0600); err != nil {
		t.Fatal(err)
	}
	refuse := func() {
		t.Helper()
		calls := 0
		install := func(context.Context, *Database) ([]string, error) { calls++; return nil, nil }
		versions, statusErr := MigrationStatus(ctx)
		if versions != nil {
			t.Errorf("reported versions %v", versions)
		}
		for name, err := range map[string]error{
			"status": statusErr,
			"pool":   d.Migrate(ctx, install),
			"dump":   Migrate(ctx, dump, install),
		} {
			if err == nil || !strings.Contains(err.Error(), "only framework migrations") || !strings.Contains(err.Error(), "backup") {
				t.Errorf("%s: expected recovery instructions, got %v", name, err)
			}
		}
		if calls != 0 {
			t.Error("ran an installer")
		}
		if b, err := os.ReadFile(dump); err != nil || string(b) != "previous dump" {
			t.Errorf("changed dump: %q, %v", b, err)
		}
		checkVersions(t, d, []string{"tram:future:v1"})
	}
	migrations = nil
	refuse()
	ran := false
	Migration("02", func(m *Migrator) error {
		ran = true
		return m.CreateTable("labels", func(*Table) {})
	})
	refuse()
	if ran {
		t.Fatal("ran an app migration")
	}
	// Restore the original history and retry with the matching build.
	runSQL(t, d, "INSERT INTO tram_migrations VALUES ('01')")
	Migration("01", alreadyApplied)
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	checkVersions(t, d, []string{"01", "02", "tram:future:v1"})
	var title string
	if err := d.QueryRowContext(ctx, "SELECT title FROM posts").Scan(&title); err != nil || title != "saved" {
		t.Fatalf("saved post: %q, %v", title, err)
	}
}
