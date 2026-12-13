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
		for name, add := range map[string]func(*Migrator, string, ...string) error{
			"AddIndex":       (*Migrator).AddIndex,
			"AddUniqueIndex": (*Migrator).AddUniqueIndex,
		} {
			step := migration{"02", func(m *Migrator) error { return add(m, tc.table, tc.columns...) }}
			if err := apply(ctx, database, []migration{step}); err == nil {
				t.Fatalf("%s accepted index on %q %q", name, tc.table, tc.columns)
			}
		}
	}
	valid := migration{"02", func(m *Migrator) error { return m.AddIndex("posts", long) }}
	if err := apply(ctx, database, []migration{valid}); err != nil {
		t.Fatal(err)
	}
}

func TestUniqueIndexPerAuthor(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	create := migration{"01", func(m *Migrator) error {
		if err := m.CreateTable("drafts", func(t *Table) {
			t.References("author").Null(false)
		}); err != nil {
			return err
		}
		return m.AddUniqueIndex("drafts", "author_id")
	}}
	for range 2 {
		if err := apply(ctx, database, []migration{create}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO drafts (author_id) VALUES (1), (2)"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO drafts (author_id) VALUES (1)"); err == nil {
		t.Fatal("accepted a second draft for the same author")
	}
}

func TestUniqueIndexRollbackAndRetry(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	create := migration{"01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) {
			t.References("author").Null(false)
			t.String("slug").Null(false)
		})
	}}
	if err := apply(ctx, database, []migration{create}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts (author_id, slug) VALUES (1, 'a'), (1, 'a'), (2, 'a')"); err != nil {
		t.Fatal(err)
	}
	add := migration{"02", func(m *Migrator) error {
		if err := m.AddString("posts", "title"); err != nil {
			return err
		}
		return m.AddUniqueIndex("posts", "author_id", "slug")
	}}
	if err := apply(ctx, database, []migration{add}); err == nil {
		t.Fatal("accepted duplicate keys in existing rows")
	}
	var versions int
	if err := database.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&versions); err != nil || versions != 1 {
		t.Fatalf("expected only the original migration, got %d: %v", versions, err)
	}
	// Repair one duplicate. Retrying must be able to add title again.
	if _, err := database.ExecContext(ctx, "UPDATE posts SET slug = 'b' WHERE id = 2"); err != nil {
		t.Fatal(err)
	}
	if err := apply(ctx, database, []migration{add}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts (author_id, slug) VALUES (2, 'b')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts (author_id, slug) VALUES (2, 'a')"); err == nil {
		t.Fatal("accepted a duplicate author and slug")
	}
}

func TestUniqueIndexDoesNotReplaceIndex(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	create := migration{"01", func(m *Migrator) error {
		if err := m.CreateTable("posts", func(t *Table) { t.References("author").Null(false) }); err != nil {
			return err
		}
		return m.AddIndex("posts", "author_id")
	}}
	if err := apply(ctx, database, []migration{create}); err != nil {
		t.Fatal(err)
	}
	add := migration{"02", func(m *Migrator) error { return m.AddUniqueIndex("posts", "author_id") }}
	if err := apply(ctx, database, []migration{add}); err == nil || !strings.Contains(err.Error(), "index_posts_on_author_id") {
		t.Fatalf("expected a conflict with the existing index, got %v", err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts (author_id) VALUES (1), (1)"); err != nil {
		t.Fatal(err)
	}
}

func TestNamedIndex(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	const table = "warehouse_delivery_confirmations"
	const column = "international_shipping_customer_id"
	create := migration{"01", func(m *Migrator) error {
		return m.CreateTable(table, func(t *Table) { t.References("international_shipping_customer") })
	}}
	if err := apply(ctx, database, []migration{create}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "bad name", "Invalid", "sqlite_foo", "sqlite_autoindex_posts_1", strings.Repeat("a", 64)} {
		bad := migration{"02", func(m *Migrator) error {
			return m.AddIndexAs(table, name, "id")
		}}
		if err := apply(ctx, database, []migration{bad}); err == nil {
			t.Fatalf("accepted index name %q", name)
		}
	}
	add := func(m *Migrator) error {
		return m.AddIndexAs(table, "index_deliveries", column, "id")
	}
	abort := errors.New("abort after named index")
	broken := migration{"02", func(m *Migrator) error {
		if err := add(m); err != nil {
			return err
		}
		return abort
	}}
	if err := apply(ctx, database, []migration{broken}); !errors.Is(err, abort) {
		t.Fatalf("expected rollback, got %v", err)
	}
	if err := apply(ctx, database, []migration{{"02", add}}); err != nil {
		t.Fatal(err)
	}
	if err := apply(ctx, database, []migration{{"03", add}}); err == nil {
		t.Fatal("duplicate index accepted")
	}
}
