package db

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAdopt(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	ctx, d := t.Context(), isolated(t)
	runSQL(t, d, "CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT NOT NULL)",
		"INSERT INTO posts VALUES (1, 'Rain')")
	nullable := true
	migrations = []migration{
		{"02", func(m *Migrator) error {
			return m.CreateTable("labels", func(t *Table) { t.String("name") })
		}},
		{"01", func(m *Migrator) error {
			if err := m.AddString("posts", "reason"); err != nil {
				return err
			}
			return m.CreateTable("notes", func(t *Table) { t.String("body").Null(nullable) })
		}},
	}

	if err := d.Migrate(ctx); !errors.Is(err, untrackedTables) {
		t.Fatalf("ordinary migration accepted an untracked target or failed unexpectedly: %v", err)
	}
	if err := d.Adopt(ctx, "01", nil); err == nil {
		t.Fatal("adopted without an app check")
	}
	if err := d.Adopt(ctx, "02", func(context.Context, *Database) error {
		t.Fatal("ran the app check for a later version")
		return nil
	}); err == nil {
		t.Fatal("accepted a later version")
	}
	refused := errors.New("unexpected post")
	check := func(ctx context.Context, got *Database) error {
		if got != d {
			t.Fatal("check received a different pool")
		}
		var title string
		if err := got.QueryRowContext(ctx, "SELECT title FROM posts WHERE id = 1").Scan(&title); err != nil || title != "Rain" {
			t.Fatal("missing inherited post")
		}
		return refused
	}
	if err := d.Adopt(ctx, "01", check); err != refused {
		t.Fatalf("expected check error, got %v", err)
	}
	if found, err := inspectTarget(ctx, d, d.postgres); err != nil || found.tracker {
		t.Fatal("wrote history before approval")
	}
	refused = nil
	if err := d.Adopt(ctx, "01", check); err == nil || !strings.Contains(err.Error(), "notes.body") {
		t.Fatalf("expected first migration field check, got %v", err)
	}
	checkVersions(t, d, nil)
	nullable = false
	refused = errors.New("archive changed")
	if err := d.Adopt(ctx, "01", check); err != refused {
		t.Fatalf("expected check error on retry with empty history, got %v", err)
	}
	checkVersions(t, d, nil)
	refused = nil
	if err := d.Adopt(ctx, "01", check); err != nil {
		t.Fatal(err)
	}
	checkVersions(t, d, []string{"01"})
	refused = errors.New("repeated check")
	if err := d.Adopt(ctx, "01", check); err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err == nil || !strings.Contains(err.Error(), "labels.name") {
		t.Fatalf("expected later migration field check, got %v", err)
	}
	checkVersions(t, d, []string{"01"})
	var reason string
	if err := d.QueryRowContext(ctx, "SELECT reason FROM posts WHERE title = 'Rain'").Scan(&reason); err != nil || reason != "" {
		t.Fatal("expected the inherited row with the new field")
	}
}

func TestAdoptRequiresFirstVersion(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	ctx, d := t.Context(), isolated(t)
	runSQL(t, d, "CREATE TABLE posts (id INTEGER PRIMARY KEY)")
	migrations = []migration{{"02", func(m *Migrator) error { return m.AddString("posts", "title") }}}
	if err := Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	Migration("01", alreadyApplied)
	check := func(context.Context, *Database) error {
		t.Fatal("ran the app check despite conflicting history")
		return nil
	}
	for _, first := range []string{"02", "01"} {
		if err := d.Adopt(ctx, first, check); err == nil {
			t.Fatalf("accepted %s with only 02 recorded", first)
		}
	}
	checkVersions(t, d, []string{"02"})
}
