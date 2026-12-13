package db

import (
	"flag"
	"fmt"
	"strings"
	"testing"
	"time"
)

var migrationHistory = flag.Bool("migration-history", false, "seed 1,000 recorded versions and time migration checks")

func TestMigrationHistory(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()

	n := 2
	if *migrationHistory {
		n = 1000
	}
	// Seed the tracker in one statement. Replaying a fresh app is a different cost.
	values := make([]string, n)
	for i := range n {
		version := fmt.Sprintf("%04d", i+1)
		Migration(version, alreadyApplied)
		values[i] = "('" + version + "')"
	}
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES "+strings.Join(values, ","),
		"CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT NOT NULL)",
		"INSERT INTO posts VALUES (1, 'Saved')")

	// Even a completely applied build must validate every registration.
	registered := migrations
	Migration("0001", alreadyApplied)
	if err := Migrate(ctx, ""); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate applied registration: %v", err)
	}
	migrations = registered[1:]
	if err := Migrate(ctx, ""); err != missingMigration {
		t.Fatalf("missing applied registration: %v", err)
	}
	migrations = registered

	run := func(stored int, change string) {
		t.Helper()
		start := time.Now()
		if err := Migrate(ctx, ""); err != nil {
			t.Fatal(err)
		}
		if *migrationHistory {
			t.Logf("%d stored, %s: %v", stored, change, time.Since(start))
		}
	}
	run(n, "no change")
	// A branch can land after an app has already applied a later version.
	Migration("0001a", func(m *Migrator) error { return m.AddInteger("posts", "reading_minutes") })
	run(n, "one pending before 0002")
	Migration("later", func(m *Migrator) error { return m.AddString("posts", "byline") })
	run(n+1, "one pending at end")

	var title, byline string
	var minutes int
	err := d.QueryRowContext(ctx, "SELECT title, reading_minutes, byline FROM posts WHERE id = 1").Scan(&title, &minutes, &byline)
	if err != nil || title != "Saved" || minutes != 0 || byline != "" {
		t.Fatalf("upgraded post = %q, %d, %q, %v", title, minutes, byline, err)
	}
	versions, err := MigrationStatus(ctx)
	if err != nil || len(versions) != n+2 {
		t.Fatalf("got %d versions, want %d: %v", len(versions), n+2, err)
	}
	for _, v := range versions {
		if !v.Applied {
			t.Errorf("still pending: %s", v.Version)
		}
	}
}
