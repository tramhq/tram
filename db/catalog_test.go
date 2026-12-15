package db

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteCatalogBetweenVersions(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "journal.sqlite3")
	open := func() *Database {
		d, err := Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := d.Close(); err != nil {
				t.Error(err)
			}
		})
		return d
	}
	d, other := open(), open()
	runSQL(t, d, "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)")
	var catalog sqliteCatalog
	first := migration{"01", func(m *Migrator) error { return m.CreateTable("posts", func(*Table) {}) }}
	if err := first.run(ctx, d, true, 0, &catalog); err != nil {
		t.Fatal(err)
	}
	// A different writer changes the schema without changing Tram history.
	runSQL(t, other, "CREATE TABLE desk_params (id INTEGER PRIMARY KEY)")
	next := migration{"02", func(m *Migrator) error { return m.CreateTable("desks", func(*Table) {}) }}
	if err := next.run(ctx, d, true, 1, &catalog); err == nil || !strings.Contains(err.Error(), "models.DeskParams") {
		t.Fatalf("expected name conflict, got %v", err)
	}
	checkVersions(t, d, []string{"01"})
	runSQL(t, d, "CREATE TABLE desks (id INTEGER PRIMARY KEY)")
}

func TestMigrationChecksEarlierChildren(t *testing.T) {
	ctx, d := t.Context(), isolated(t)
	steps := []migration{
		{"01", func(m *Migrator) error { return m.CreateTable("posts", func(*Table) {}) }},
		{"02", func(m *Migrator) error {
			if err := m.CreateTable("comments", func(t *Table) { t.References("post").Null(false).ForeignKey(true) }); err != nil {
				return err
			}
			return m.AddString("posts", "title")
		}},
		{"03", func(m *Migrator) error { return m.AddString("posts", "comments") }},
	}
	if err := applySteps(ctx, d, steps, nil, true); err == nil || !strings.Contains(err.Error(), "comments.post_id") {
		t.Fatalf("expected child selector conflict, got %v", err)
	}
	checkVersions(t, d, []string{"01", "02"})
	runSQL(t, d, "INSERT INTO posts(title) VALUES ('kept')", "ALTER TABLE posts ADD COLUMN comments TEXT")
}

func BenchmarkSQLiteFreshMigrations(b *testing.B) {
	for _, size := range []int{4, 48, 192} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			var steps []migration
			for i := range size {
				name := fmt.Sprintf("post%03ds", i)
				steps = append(steps, migration{name, func(m *Migrator) error {
					return m.CreateTable(name, func(t *Table) {
						t.NoIDReuse()
						t.String("title").Null(false)
						t.Text("body").Null(false)
						t.Timestamps()
					})
				}})
			}
			benchmarkSQLiteSteps(b, steps)
		})
	}
}

func BenchmarkSQLiteBatchMigration(b *testing.B) {
	for _, size := range []int{4, 48, 192} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			steps := []migration{
				{"01", func(m *Migrator) error {
					return m.CreateTable("stories", func(t *Table) { t.String("title").Null(false) })
				}},
				{"02", func(m *Migrator) error {
					for i := range size {
						if err := m.CreateTable(fmt.Sprintf("entry%03ds", i), func(t *Table) {
							t.String("title").Null(false)
							t.Timestamps()
						}); err != nil {
							return err
						}
					}
					return nil
				}},
			}
			benchmarkSQLiteSteps(b, steps)
		})
	}
}

func benchmarkSQLiteSteps(b *testing.B, steps []migration) {
	ctx := b.Context()
	for b.Loop() {
		d, err := Open(ctx, ":memory:")
		if err != nil {
			b.Fatal(err)
		}
		err = applySteps(ctx, d, steps, nil, true)
		if closeErr := d.Close(); closeErr != nil {
			b.Fatal(closeErr)
		}
		if err != nil {
			b.Fatal(err)
		}
	}
}
