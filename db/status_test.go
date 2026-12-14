package db

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMigrationStatus(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	for _, version := range []string{"03", "02", "01"} {
		Migration(version, func(*Migrator) error {
			t.Fatal("status ran a migration")
			return nil
		})
	}
	names, err := RegisteredMigrationVersions()
	if err != nil || !slices.Equal(names, []string{"01", "02", "03"}) {
		t.Fatalf("registered versions = %v, %v", names, err)
	}
	want := []MigrationVersion{{"01", false}, {"02", false}, {"03", false}}
	check := func() {
		t.Helper()
		got, err := MigrationStatus(ctx)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("status = %v, %v, want %v", got, err, want)
		}
	}
	check()
	// CREATE fails if status installed the tracker itself.
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)")
	check()
	runSQL(t, d, "INSERT INTO tram_migrations VALUES ('tram:future:v1'), ('02')")
	want[1].Applied = true
	check()
	runSQL(t, d, "INSERT INTO tram_migrations VALUES ('01'), ('03')")
	want[0].Applied, want[2].Applied = true, true
	check()
	runSQL(t, d, "INSERT INTO tram_migrations VALUES ('private_version')")
	got, err := MigrationStatus(ctx)
	if got != nil || err == nil || !strings.Contains(err.Error(), "applied migration") || strings.Contains(err.Error(), "private_version") {
		t.Fatalf("expected safe refusal, got %v, %v", got, err)
	}
	var n int
	if err := d.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&n); err != nil || n != 5 {
		t.Errorf("expected unchanged versions, got %d, %v", n, err)
	}
}

func TestMigrationStatusSource(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"", "missing", ":memory:", "postgres://user:sentinel@%zz/db"} {
		t.Setenv("DATABASE_URL", name)
		if _, err := MigrationStatus(t.Context()); err == nil || strings.Contains(err.Error(), "sentinel") {
			t.Fatalf("expected safe source refusal, got %v", err)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Fatal("status left files behind")
	}
	t.Setenv("DATABASE_URL", "")
	if err := os.WriteFile(defaultDatabase, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := MigrationStatus(t.Context()); err != nil || len(got) != 0 {
		t.Fatalf("empty default status = %v, %v", got, err)
	}
}

func TestMigrationStatusInvalidRegistration(t *testing.T) {
	migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	for _, step := range []migration{
		{"01", alreadyApplied}, {"02", nil}, {" ", alreadyApplied},
		{"bad\x00name", alreadyApplied}, {"bad\xff", alreadyApplied}, {"tram:test", alreadyApplied},
	} {
		migrations = []migration{{"01", alreadyApplied}, step}
		if got, err := RegisteredMigrationVersions(); got != nil || err == nil {
			t.Errorf("listed invalid registration %q", step.version)
		}
		if got, err := MigrationStatus(t.Context()); got != nil || err == nil {
			t.Errorf("accepted invalid registration %q", step.version)
		}
	}
}

func TestMigrationStatusSQLiteLink(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll("real/sub", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real/sub", "alias"); err != nil {
		t.Fatal(err)
	}
	// A second, empty database would incorrectly look safe to migrate
	// if the reader cleaned alias/.. before resolving the link.
	other := filepath.Join(dir, "source")
	before := seedSideFileDatabase(t, other, "PRAGMA journal_mode=WAL")
	const name = "alias/../source"
	seedSideFileDatabase(t, name, "CREATE TABLE posts (id INTEGER PRIMARY KEY)")
	check := func(path string) {
		t.Helper()
		t.Setenv("DATABASE_URL", path)
		if _, err := MigrationStatus(t.Context()); err != untrackedTables {
			t.Fatalf("expected same existing target as Open, got %v", err)
		}
	}
	check(name)
	t.Setenv("DATABASE_URL", "missing/../source")
	if _, err := MigrationStatus(t.Context()); err != errSQLitePath {
		t.Fatalf("expected a missing directory, got %v", err)
	}
	// Unix shells can preserve the symlink in PWD.
	t.Chdir(filepath.Join(dir, "alias"))
	check("../source")

	// Preflight must inspect the same side files as the reader.
	seedSideFileDatabase(t, "../source-wal", "CREATE TABLE reports (id INTEGER PRIMARY KEY)")
	t.Setenv("DATABASE_URL", dir+"/"+name)
	if _, err := MigrationStatus(t.Context()); err != errSQLitePath {
		t.Fatalf("expected refusal for a database in the WAL path, got %v", err)
	}

	// Opening even a read-only WAL database can create side files.
	if after, err := os.ReadFile(other); err != nil || !bytes.Equal(before, after) {
		t.Errorf("other database changed or disappeared: %v", err)
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(other + suffix); !os.IsNotExist(err) {
			t.Errorf("expected other database's %s file to remain absent, got %v", suffix, err)
		}
	}
}

// A reused version can hide different rules even when the dumps match.
func TestMigrationStatusReusedVersion(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	register := func(columns ...string) {
		migrations = nil
		Migration("01_create_posts", func(m *Migrator) error {
			if err := m.CreateTable("authors", func(t *Table) { t.String("name").Null(false) }); err != nil {
				return err
			}
			if err := m.CreateTable("posts", func(t *Table) {
				t.References("author").Null(false).ForeignKey(true)
				t.String("title").Null(false)
			}); err != nil {
				return err
			}
			return m.AddUniqueIndex("posts", columns...)
		})
	}

	var upgradedDump []byte
	for _, upgrade := range []bool{true, false} {
		ctx, d := t.Context(), migrationTarget(t)
		const authors = "INSERT INTO authors (name) VALUES ('Ada'), ('Ben')"
		const first = "INSERT INTO posts (author_id, title) VALUES (1, 'Morning train')"
		if upgrade {
			register("title") // Each title is unique across all authors.
			if err := Migrate(ctx, ""); err != nil {
				t.Fatal(err)
			}
			runSQL(t, d, authors, first)
		}

		register("author_id", "title") // Each author can use a title once.
		path := filepath.Join(t.TempDir(), "schema.json")
		if err := Migrate(ctx, path); err != nil {
			t.Fatal(err)
		}
		got, err := MigrationStatus(ctx)
		if err != nil || !slices.Equal(got, []MigrationVersion{{"01_create_posts", true}}) {
			t.Fatalf("status = %v, %v", got, err)
		}
		dump, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if upgrade {
			upgradedDump = dump
		} else {
			if !bytes.Equal(dump, upgradedDump) {
				t.Fatal("the dump now distinguishes the two indexes")
			}
			runSQL(t, d, authors, first)
		}

		// Only a uniqueness conflict can skip the insert. Other errors fail the test.
		save := func(author int, title string, want int64) {
			t.Helper()
			const insert = "INSERT INTO posts (author_id, title) VALUES ($1, $2) ON CONFLICT DO NOTHING"
			result, err := d.ExecContext(ctx, insert, author, title)
			if err != nil {
				t.Fatal(err)
			}
			if n, err := result.RowsAffected(); err != nil || n != want {
				t.Fatalf("upgrade=%t author=%d title=%q inserted %d, %v, want %d", upgrade, author, title, n, err, want)
			}
		}
		ben := int64(1)
		if upgrade {
			ben = 0
		}
		save(2, "Morning train", ben)
		save(1, "Morning train", 0)
		save(1, "Evening train", 1)

		const saved = `SELECT count(*),
			count(*) FILTER (WHERE id = 1 AND author_id = 1 AND title = 'Morning train'),
			count(*) FILTER (WHERE author_id = 1 AND title = 'Evening train'),
			count(*) FILTER (WHERE author_id = 2 AND title = 'Morning train')
			FROM posts`
		var total, firstPost, secondPost, bensPost int64
		if err := d.QueryRowContext(ctx, saved).Scan(&total, &firstPost, &secondPost, &bensPost); err != nil {
			t.Fatal(err)
		}
		if total != 2+ben || firstPost != 1 || secondPost != 1 || bensPost != ben {
			t.Fatalf("upgrade=%t saved %d posts, Ada %d and %d, Ben %d", upgrade, total, firstPost, secondPost, bensPost)
		}
	}
}
