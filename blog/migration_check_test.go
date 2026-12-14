package main

import (
	"io"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
)

func TestMigrationCheck(t *testing.T) {
	ctx := t.Context()
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "")
	t.Setenv("BLOG_LIVE", "invalid")
	check := func() error { return run(ctx, []string{"migrate", "--check"}) }
	if err := check(); err == nil || !strings.Contains(err.Error(), "SQLite") {
		t.Fatalf("missing database: %v", err)
	}
	if _, err := os.Stat("tram.sqlite3"); !os.IsNotExist(err) {
		t.Fatal("check created the database")
	}
	if err := run(ctx, []string{"migrate", "--check", "extra"}); err == nil || !strings.Contains(err.Error(), "usage:") {
		t.Fatalf("extra argument: %v", err)
	}

	versions, err := db.RegisteredMigrationVersions()
	if err != nil || len(versions) < 3 {
		t.Fatalf("expected blog migrations: %v", err)
	}
	pending := func(version string) {
		t.Helper()
		err := check()
		if err == nil || !strings.Contains(err.Error(), strconv.Quote(version)) ||
			!strings.Contains(err.Error(), "Verify DATABASE_URL, the build and the migration history") ||
			!strings.Contains(err.Error(), "If this step is expected, run ./blog migrate and retry ./blog migrate --check") {
			t.Fatalf("want pending %q and recovery, got %v", version, err)
		}
	}
	if err := os.WriteFile("tram.sqlite3", nil, 0600); err != nil {
		t.Fatal(err)
	}
	pending(versions[0])
	if err := run(ctx, []string{"migrate"}); err != nil {
		t.Fatal(err)
	}
	if err := check(); err != nil {
		t.Fatal(err)
	}

	// On this disposable copy, simulate a gap before a recorded version.
	middle := versions[len(versions)/2]
	d, err := db.Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.ExecContext(ctx, "DELETE FROM tram_migrations WHERE version = $1", middle)
	d.Close()
	if err != nil {
		t.Fatal(err)
	}
	pending(middle)
}

func TestMigrationCheckOutput(t *testing.T) {
	ctx := t.Context()
	t.Chdir(t.TempDir())
	const name = "private.sqlite3"
	t.Setenv("DATABASE_URL", name)
	var out strings.Builder
	if err := checkMigrations(ctx, &out); err == nil || strings.Contains(err.Error(), "private") || out.Len() != 0 {
		t.Fatalf("missing database: %v, output %q", err, out.String())
	}
	// Stop after the app migrations, before any framework installers.
	if err := db.Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if err := checkMigrations(ctx, &out); err != nil || !strings.Contains(out.String(), "App migration records match") || !strings.Contains(out.String(), "not checked") {
		t.Fatalf("check: %v, output %q", err, out.String())
	}
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	if err := checkMigrations(ctx, w); err == nil {
		t.Fatal("check succeeded with closed output")
	}
	if err := run(ctx, []string{"migrate", "--check"}); err != nil {
		t.Fatal(err)
	}

	checkJobs := func(want bool) {
		t.Helper()
		d, err := db.OpenReader(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		var installed bool
		err = d.QueryRowContext(ctx, `SELECT EXISTS (
			SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = '_tram_jobs'
		)`).Scan(&installed)
		if err != nil || installed != want {
			t.Fatalf("jobs installed: got %t, want %t, error %v", installed, want, err)
		}
	}
	checkJobs(false)
	if err := run(ctx, []string{"migrate"}); err != nil {
		t.Fatal(err)
	}
	checkJobs(true)
}
