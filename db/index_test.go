package db

import (
	"errors"
	"strings"
	"testing"
)

func TestIndexMigration(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	create := migration{"01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("author_id") })
	}}
	if err := apply(ctx, database, []migration{create}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts (author_id) VALUES ('original')"); err != nil {
		t.Fatal(err)
	}
	add := migration{"02", func(m *Migrator) error { return m.AddIndex("posts", "author_id", "id") }}
	abort := errors.New("abort after CREATE INDEX")
	broken := migration{add.version, func(m *Migrator) error {
		if err := add.up(m); err != nil {
			return err
		}
		return abort
	}}
	if err := apply(ctx, database, []migration{broken}); !errors.Is(err, abort) {
		t.Fatalf("expected rollback after index creation, got %v", err)
	}
	var applied bool
	if err := database.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version = $1)", add.version).Scan(&applied); err != nil || applied {
		t.Fatalf("failed migration recorded: %v, %v", applied, err)
	}
	for range 2 {
		if err := apply(ctx, database, []migration{add}); err != nil {
			t.Fatal(err)
		}
	}
	if err := apply(ctx, database, []migration{{"03", add.up}}); err == nil {
		t.Fatal("duplicate index accepted")
	}
	var owner string
	if err := database.QueryRowContext(ctx, "SELECT author_id FROM posts").Scan(&owner); err != nil || owner != "original" {
		t.Fatalf("existing post changed: %q, %v", owner, err)
	}
}

func TestInvalidIndexes(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	long := strings.Repeat("x", 63-len("index_posts_on_"))
	create := migration{"01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) {
			t.String(long)
			t.String(long + "x")
		})
	}}
	if err := apply(ctx, database, []migration{create}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		table   string
		columns []string
	}{
		{"bad table", []string{"id"}},
		{"nonexistent", []string{"id"}},
		{"posts", nil},
		{"posts", []string{""}},
		{"posts", []string{"bad name"}},
		{"posts", []string{"id", "missing"}},
		{"posts", []string{"id", "id"}},
		{"posts", []string{long + "x"}},
	} {
		step := migration{"02", func(m *Migrator) error { return m.AddIndex(tc.table, tc.columns...) }}
		if err := apply(ctx, database, []migration{step}); err == nil {
			t.Fatalf("accepted index on %q %q", tc.table, tc.columns)
		}
	}
	valid := migration{"02", func(m *Migrator) error { return m.AddIndex("posts", long) }}
	if err := apply(ctx, database, []migration{valid}); err != nil {
		t.Fatal(err)
	}
}
