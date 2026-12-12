package db

import (
	"errors"
	"testing"
)

func TestNoIDReuse(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	create := migration{"01", func(m *Migrator) error {
		if err := m.CreateTable("bookmarks", func(t *Table) { t.NoIDReuse() }); err != nil {
			return err
		}
		return m.CreateTable("posts", func(*Table) {})
	}}
	abort := errors.New("abort after creating tables")
	broken := migration{create.version, func(m *Migrator) error {
		if err := create.up(m); err != nil {
			return err
		}
		return abort
	}}
	if err := apply(ctx, database, []migration{broken}); !errors.Is(err, abort) {
		t.Fatalf("expected rollback, got %v", err)
	}
	if err := apply(ctx, database, []migration{create}); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{"bookmarks", "posts"} {
		insert := func() int64 {
			t.Helper()
			var id int64
			if err := database.QueryRowContext(ctx, "INSERT INTO "+table+" DEFAULT VALUES RETURNING id").Scan(&id); err != nil {
				t.Fatal(err)
			}
			return id
		}
		first := insert()
		last := insert()
		if _, err := database.ExecContext(ctx, "DELETE FROM "+table); err != nil {
			t.Fatal(err)
		}
		next := insert()
		if table == "posts" && !database.IsPostgres() {
			if next != first {
				t.Errorf("SQLite default changed, got %d after delete, want %d", next, first)
			}
		} else if next <= last {
			t.Errorf("%s generated %d after deleting through %d", table, next, last)
		}
	}
}
