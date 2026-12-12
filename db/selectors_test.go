package db

import (
	"bytes"
	"strings"
	"testing"
)

func TestSelectorRetry(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	editors := migration{"01", func(m *Migrator) error {
		return m.CreateTable("editors", func(t *Table) {
			t.String("name").Null(false)
			t.Integer("id_count").Null(false)
			t.String("reviews").Null(false)
		})
	}}
	child := func(name string) migration {
		return migration{"02", func(m *Migrator) error {
			return m.CreateTable(name, func(t *Table) {
				t.References("editor").Null(false).ForeignKey(true)
				t.String("title").Null(false)
			})
		}}
	}
	if err := apply(ctx, database, []migration{editors}); err != nil {
		t.Fatal(err)
	}
	runSQL(t, database, "INSERT INTO editors (name, id_count, reviews) VALUES ('Pat', 8, 'daily')")

	reject := func(step migration, names ...string) {
		t.Helper()
		before, err := schema(ctx, database)
		if err != nil {
			t.Fatal(err)
		}
		err = apply(ctx, database, []migration{step})
		for _, name := range names {
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("expected conflict naming %q, got %v", name, err)
			}
		}
		after, err := schema(ctx, database)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("schema changed on rejection: %s, %v", after, err)
		}
		var recorded bool
		err = database.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version = $1)", step.version).Scan(&recorded)
		if err != nil || recorded {
			t.Fatalf("recorded rejected version %s: %v, %v", step.version, recorded, err)
		}
	}
	reject(child("reviews"), "editors.reviews", "Reviews", "reviews.editor_id")
	posts := child("posts")
	if err := apply(ctx, database, []migration{posts}); err != nil {
		t.Fatal(err)
	}
	for _, add := range []func(*Migrator, string, string) error{(*Migrator).AddInteger, (*Migrator).AddString} {
		reject(migration{"03", func(m *Migrator) error {
			return add(m, "editors", "posts")
		}}, "editors.posts", "Posts", "posts.editor_id")
		reject(migration{"03", func(m *Migrator) error {
			return add(m, "editors", "i_d_count")
		}}, "editors.id_count", "editors.i_d_count", "IDCount")
	}
	fixed := migration{"03", func(m *Migrator) error { return m.AddInteger("editors", "post_count") }}
	if err := apply(ctx, database, []migration{editors, posts, fixed}); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err := database.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM tram_migrations WHERE version IN ('01', '02', '03')) = 3 AND
		EXISTS (SELECT 1 FROM editors WHERE name = 'Pat' AND id_count = 8 AND reviews = 'daily' AND post_count = 0)`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("expected the original editor and all three versions after retry: %v, %v", ok, err)
	}
}

func TestSelectorScope(t *testing.T) {
	t.Parallel()
	database := isolated(t)
	runSQL(t, database,
		"CREATE TABLE _tram_system (id_count REAL, i_d_count REAL)",
		"CREATE TABLE others (id INTEGER PRIMARY KEY, id_count REAL, i_d_count REAL)")
	create := migration{"01", func(m *Migrator) error {
		return m.CreateTable("editors", func(t *Table) {
			t.Integer("id_count").Null(false)
			t.String("others").Null(false)
		})
	}}
	if err := apply(t.Context(), database, []migration{create}); err != nil {
		t.Fatal(err)
	}
	// A raw table without a model ID contributes no collection method.
	runSQL(t, database, "CREATE TABLE reports (editor_id BIGINT REFERENCES editors(id))")
	add := migration{"02", func(m *Migrator) error { return m.AddString("editors", "reports") }}
	if err := apply(t.Context(), database, []migration{add}); err != nil {
		t.Fatal(err)
	}
}
