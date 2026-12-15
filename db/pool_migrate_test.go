package db

import (
	"context"
	"strings"
	"testing"
)

func TestPoolMigration(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	ctx, d := t.Context(), isolated(t)
	nullable := true
	name := "drafts"
	migrations = []migration{
		{"01", func(m *Migrator) error {
			return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
		}},
		{"02", func(m *Migrator) error {
			return m.CreateTable(name, func(t *Table) { t.String("title").Null(nullable) })
		}},
	}
	if err := ApplyBefore(ctx, d, "02"); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO posts (title) VALUES ('Kept')")
	var calls int
	install := func(ctx context.Context, got *Database) ([]string, error) {
		calls++
		if got != d {
			t.Fatal("installer received a different pool")
		}
		checkVersions(t, got, []string{"01", "02"})
		return nil, nil
	}
	refuse := func(want string) {
		t.Helper()
		if err := d.Migrate(ctx, install); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected %s, got %v", want, err)
		}
		checkVersions(t, d, []string{"01"})
		if calls != 0 {
			t.Fatal("ran installer after failed app migration")
		}
	}
	refuse("drafts.title")
	nullable = false
	name = "post_params"
	refuse("models.PostParams")
	name = "drafts"
	if err := d.Migrate(ctx, install); err != nil {
		t.Fatal(err)
	}
	var title string
	if err := d.QueryRowContext(ctx, "SELECT title FROM posts").Scan(&title); err != nil || title != "Kept" || calls != 1 {
		t.Fatal("expected one install and the old post on the same pool")
	}
}

func TestPoolMigrationSession(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	migrations = []migration{{"01", func(m *Migrator) error { return m.CreateTable("posts", func(*Table) {}) }}}
	ctx, d := t.Context(), isolated(t)
	d.SetMaxOpenConns(1)
	refuse := func(want string) {
		t.Helper()
		if err := d.Migrate(ctx); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("expected %s, got %v", want, err)
		}
		found, err := inspectTarget(ctx, d, d.postgres)
		if err != nil || found.tables || found.tracker {
			t.Fatal("wrote to the wrong target")
		}
	}
	runSQL(t, d, "CREATE TEMP VIEW tram_migrations AS SELECT '01' AS version")
	refuse("temporary objects")
	runSQL(t, d, "DROP VIEW tram_migrations")
	if !d.IsPostgres() {
		runSQL(t, d, "ATTACH DATABASE ':memory:' AS other", "CREATE TABLE other.posts (id INTEGER)")
		refuse("attached databases")
		runSQL(t, d, "DETACH DATABASE other")
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	checkVersions(t, d, []string{"01"})
}

func TestPoolMigrationMissingAppVersion(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	ctx, d := t.Context(), isolated(t)
	const missing = "02_private_value"
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('"+missing+"')")
	Migration("03", func(*Migrator) error {
		t.Error("ran pending migration")
		return nil
	})
	err := d.Migrate(ctx, func(context.Context, *Database) ([]string, error) {
		t.Error("ran installer")
		return nil, nil
	})
	if err == nil || err.Error() != "this build lacks an applied migration. Check the supplied database and retry with an app build that includes all applied migrations." {
		t.Errorf("expected recovery instructions for the supplied database, got %v", err)
	}
	checkVersions(t, d, []string{missing})
}
