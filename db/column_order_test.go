package db

import (
	"bytes"
	"testing"
)

func TestIndependentColumnMigrations(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	create := migration{"01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
	}}
	subject := migration{"02", func(m *Migrator) error { return m.AddString("posts", "newsletter_subject") }}
	preview := migration{"03", func(m *Migrator) error { return m.AddString("posts", "newsletter_preview") }}

	// Another branch has already shipped the later version.
	upgrade, fresh := isolated(t), isolated(t)
	if err := apply(ctx, upgrade, []migration{create, preview}); err != nil {
		t.Fatal(err)
	}
	runSQL(t, upgrade, "INSERT INTO posts (title, newsletter_preview) VALUES ('saved', 'summary')")
	migrate := func(d *Database) []byte {
		t.Helper()
		if err := apply(ctx, d, []migration{create, subject, preview}); err != nil {
			t.Fatal(err)
		}
		data, err := schema(ctx, d)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if a, b := migrate(upgrade), migrate(fresh); !bytes.Equal(a, b) {
		t.Errorf("different dumps after upgrade and fresh install:\n%s\n%s", a, b)
	}
	var title, summary, headline string
	err := upgrade.QueryRowContext(ctx, "SELECT title, newsletter_preview, newsletter_subject FROM posts").Scan(&title, &summary, &headline)
	if err != nil || title != "saved" || summary != "summary" || headline != "" {
		t.Fatalf("after upgrade got %q, %q, %q, %v", title, summary, headline, err)
	}
}
