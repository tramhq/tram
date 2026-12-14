package db

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/testdb"
)

func isolated(t *testing.T) *Database {
	t.Helper()
	database, err := Open(t.Context(), testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Error(err)
		}
	})
	return database
}

func TestApplyPending(t *testing.T) {
	t.Parallel()
	ctx, d := t.Context(), isolated(t)
	// Put the old versions only in the preflight result. A redundant query
	// would find them absent and run a callback that fails the test.
	applied := make(map[string]bool)
	var steps []migration
	for i := range 1000 {
		version := strconv.Itoa(i)
		applied[version] = true
		steps = append(steps, migration{version, alreadyApplied})
	}
	// A version pending at preflight may already exist by its transaction.
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('later')")
	applied["later"] = false
	steps = append(steps, migration{"later", alreadyApplied})
	if err := applySteps(ctx, d, steps, applied, true); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateAfterAnotherCommit(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	runSQL(t, d,
		"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('01'), ('tram:future:v1')",
		"CREATE TABLE posts (id INTEGER PRIMARY KEY, author_id TEXT NOT NULL, title TEXT NOT NULL)",
		"INSERT INTO posts VALUES (1, 'Jane', 'Station')")
	Migration("01", alreadyApplied)
	var calls int
	Migration("03", func(m *Migrator) error {
		calls++
		return m.AddUniqueIndex("posts", "title")
	})
	applied, err := checkTarget(ctx, d, d.postgres)
	if err != nil {
		t.Fatal(err)
	}

	// Another build commits a different rule between preflight and step 03.
	other := migration{"02_per_author", func(m *Migrator) error {
		return m.AddUniqueIndex("posts", "author_id", "title")
	}}
	if err := apply(ctx, d, []migration{other}); err != nil {
		t.Fatal(err)
	}
	err = applySteps(ctx, d, migrations, applied, true)
	if calls != 0 || !errors.Is(err, changedHistory) || strings.Contains(err.Error(), other.version) {
		t.Errorf("expected refusal before step 03, got %d calls and %v", calls, err)
	}
	runSQL(t, d, "INSERT INTO posts VALUES (2, 'Sam', 'Station')")
	if _, err := d.ExecContext(ctx, "INSERT INTO posts VALUES (3, 'Jane', 'Station')"); err == nil {
		t.Fatal("lost the original post or the per-author constraint")
	}
}

func TestMigrateAlreadyApplied(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('01')")
	Migration("01", nil)
	if err := Migrate(ctx, ""); err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("accepted nil callback on a recorded version: %v", err)
	}
	migrations[len(migrations)-1].up = alreadyApplied
	dump := filepath.Join(t.TempDir(), "schema.json")
	installed := false
	if err := Migrate(ctx, dump, func(context.Context, *Database) ([]string, error) {
		installed = true
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(dump); !installed || err != nil || string(got) != "{}\n" {
		t.Fatalf("installed = %v, dump = %q, %v", installed, got, err)
	}
}

func TestMigrationRollbackAndRetry(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	first := migration{"01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
	}}
	second := migration{"02", func(m *Migrator) error {
		return m.CreateTable("comments", func(t *Table) {
			t.References("post").Null(false).ForeignKey(true)
		})
	}}
	abort := errors.New("abort after CREATE TABLE")
	broken := migration{second.version, func(m *Migrator) error {
		if err := second.up(m); err != nil {
			return err
		}
		return abort
	}}
	if err := apply(ctx, database, []migration{broken, first}); !errors.Is(err, abort) {
		t.Fatalf("expected original error, got %v", err)
	}
	dump, err := schema(ctx, database)
	if err != nil || !strings.Contains(string(dump), `"posts"`) || strings.Contains(string(dump), `"comments"`) {
		t.Fatalf("only version 01 should be visible: %s %v", dump, err)
	}
	for range 2 {
		if err := apply(ctx, database, []migration{second, first}); err != nil {
			t.Fatal(err)
		}
	}
	var versions int
	if err := database.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&versions); err != nil || versions != 2 {
		t.Fatalf("expected two versions, got %d: %v", versions, err)
	}
	var id int64
	if err := database.QueryRowContext(ctx, "INSERT INTO posts (title) VALUES ($1) RETURNING id", "Example").Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO comments (post_id) VALUES ($1)", id); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO comments (post_id) VALUES ($1)", id+1); err == nil {
		t.Fatal("orphan comment was accepted")
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts (title) VALUES (NULL)"); err == nil {
		t.Fatal("NULL title was accepted")
	}
}

func TestInvalidMigrations(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	step := migration{"01", func(m *Migrator) error { return m.CreateTable("posts", func(*Table) {}) }}
	if err := apply(ctx, database, []migration{{"tram:jobs:mail:v1", step.up}}); err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Fatalf("expected reserved migration prefix error, got %v", err)
	}
	for _, version := range []string{"", "  ", "a\x00b", "\xff"} {
		if err := apply(ctx, database, []migration{{version, step.up}}); err == nil {
			t.Errorf("accepted invalid version %q", version)
		}
	}
	if err := apply(ctx, database, []migration{step, step}); err == nil {
		t.Fatal("duplicate version accepted")
	}
	if err := apply(ctx, database, []migration{{"02", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("bad name") })
	}}}); err == nil {
		t.Fatal("bad column name accepted")
	}
	if dump, err := schema(ctx, database); err != nil || string(dump) != "{}" {
		t.Fatalf("invalid migrations changed schema: %s %v", dump, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := apply(cancelled, database, []migration{step}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestAddStringPreservesRows(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	first := migration{"01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
	}}
	if err := apply(ctx, database, []migration{first}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts (title) VALUES ($1)", "An older post"); err != nil {
		t.Fatal(err)
	}
	second := migration{"02", func(m *Migrator) error { return m.AddString("posts", "byline") }}
	for range 2 {
		if err := apply(ctx, database, []migration{first, second}); err != nil {
			t.Fatal(err)
		}
	}
	var title, byline string
	if err := database.QueryRowContext(ctx, "SELECT title, byline FROM posts").Scan(&title, &byline); err != nil {
		t.Fatal(err)
	}
	if title != "An older post" || byline != "" {
		t.Fatalf("old row changed: %q %q", title, byline)
	}
	for _, name := range []string{"bad name", "name\"", ""} {
		if err := apply(ctx, database, []migration{{"03", func(m *Migrator) error { return m.AddString("posts", name) }}}); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}

func TestMigrateChangedHistory(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	Migration("01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
	})
	Migration("03", func(m *Migrator) error { return m.AddString("posts", "author") })
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO posts (title, author) VALUES ('Station', 'Jane')")

	Migration("02", func(m *Migrator) error {
		// Simulate damage after preflight. SQLite has only one writer, so
		// make the same change inside this transaction there.
		var writer Executor = m.tx
		if d.IsPostgres() {
			writer = d
		}
		if _, err := writer.ExecContext(ctx, "DELETE FROM tram_migrations WHERE version = '03'"); err != nil {
			return err
		}
		return m.AddInteger("posts", "minutes")
	})
	var attempts int
	Migration("04", func(m *Migrator) error {
		attempts++
		return m.AddString("posts", "subtitle")
	})
	dump := filepath.Join(t.TempDir(), "schema.json")
	if err := os.WriteFile(dump, []byte("previous dump"), 0600); err != nil {
		t.Fatal(err)
	}
	installed := false
	install := func(context.Context, *Database) ([]string, error) {
		installed = true
		return nil, nil
	}
	if err := Migrate(ctx, dump, install); err == nil || !strings.Contains(err.Error(), "backup") {
		t.Errorf("expected history refusal with recovery guidance, got %v", err)
	}
	if got, err := os.ReadFile(dump); installed || err != nil || string(got) != "previous dump" {
		t.Errorf("installed = %v, dump = %q, %v", installed, got, err)
	}
	want := []MigrationVersion{{"01", true}, {"02", true}, {"03", false}, {"04", false}}
	if got, err := MigrationStatus(ctx); err != nil || !slices.Equal(got, want) {
		t.Fatalf("committed versions after refusal = %v, %v", got, err)
	}
	// Verify the fixture's schema and saved data before restoring its lost record.
	if data, err := schema(ctx, d); attempts != 0 || err != nil || strings.Contains(string(data), "subtitle") {
		t.Fatalf("ran 04 after lost history: calls %d, schema %s, %v", attempts, data, err)
	}
	var title, author, subtitle string
	var minutes int
	err := d.QueryRowContext(ctx, "SELECT title, author, minutes FROM posts").Scan(&title, &author, &minutes)
	if err != nil || title != "Station" || author != "Jane" || minutes != 0 {
		t.Fatalf("post after refusal = %q, %q, %d, %v", title, author, minutes, err)
	}
	runSQL(t, d, "INSERT INTO tram_migrations VALUES ('03')")
	if err := Migrate(ctx, dump, install); err != nil {
		t.Fatal(err)
	}
	err = d.QueryRowContext(ctx, "SELECT title, author, minutes, subtitle FROM posts").Scan(&title, &author, &minutes, &subtitle)
	if attempts != 1 || err != nil || title != "Station" || author != "Jane" || minutes != 0 || subtitle != "" {
		t.Fatalf("retry calls=%d, post=%q %q %d %q, %v", attempts, title, author, minutes, subtitle, err)
	}
	want = []MigrationVersion{{"01", true}, {"02", true}, {"03", true}, {"04", true}}
	if got, err := MigrationStatus(ctx); err != nil || !slices.Equal(got, want) {
		t.Fatalf("committed versions after repair = %v, %v", got, err)
	}
	if got, err := os.ReadFile(dump); !installed || err != nil || !strings.Contains(string(got), "subtitle") {
		t.Fatalf("retry installed = %v, dump = %q, %v", installed, got, err)
	}
}

func TestMigrateReplacedVersion(t *testing.T) {
	// A replacement leaves the total number of records unchanged.
	checkLastStepHistory(t, "UPDATE tram_migrations SET version = 'private_value' WHERE version = '01'")
}

func TestMigrateDeletedVersion(t *testing.T) {
	checkLastStepHistory(t, "DELETE FROM tram_migrations WHERE version = '01'")
}

func checkLastStepHistory(t *testing.T, change string) {
	t.Helper()
	// No more steps will read the tracker before the final verification.
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('01')")
	Migration("01", alreadyApplied)
	Migration("02", func(m *Migrator) error {
		_, err := m.tx.ExecContext(ctx, change)
		return err
	})
	if err := Migrate(ctx, ""); err != changedHistory || strings.Contains(err.Error(), "private_value") {
		t.Fatalf("expected safe refusal after final step, got %v", err)
	}
}
