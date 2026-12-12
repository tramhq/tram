package db

import (
	"context"
	"errors"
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
