package db

import (
	"os"
	"path/filepath"
	"runtime"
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
		t.Skip("symlinks unavailable")
	}
	// A second, empty database would incorrectly look safe to migrate
	// if the reader cleaned alias/.. before resolving the link.
	if err := os.WriteFile("source", nil, 0600); err != nil {
		t.Fatal(err)
	}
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
	if runtime.GOOS == "windows" {
		return // Windows resolves .. before following directory links.
	}
	t.Setenv("DATABASE_URL", "missing/../source")
	if _, err := MigrationStatus(t.Context()); err != errSQLitePath {
		t.Fatalf("expected a missing directory, got %v", err)
	}
	// Unix shells can preserve the symlink in PWD.
	t.Chdir(filepath.Join(dir, "alias"))
	check("../source")
}
