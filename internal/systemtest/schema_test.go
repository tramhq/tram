// Keep these app migrations out of the installer packages' own tests.
package systemtest

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/schema"
	"github.com/tramhq/tram/internal/testdb"
	"github.com/tramhq/tram/jobs"
	"github.com/tramhq/tram/storage"
)

func init() {
	db.Migration("create_posts_and_comments", func(m *db.Migrator) error {
		if err := m.CreateTable("posts", func(*db.Table) {}); err != nil {
			return err
		}
		return m.CreateTable("comments", func(t *db.Table) { t.References("post").Null(false).ForeignKey(true) })
	})
}

// Installers may omit only their own tables from the generated schema.
func TestSystemSchemaDump(t *testing.T) {
	ctx := t.Context()
	url := testdb.URL(t)
	if url == ":memory:" {
		url = filepath.Join(t.TempDir(), "app.sqlite3")
	}
	t.Setenv("DATABASE_URL", url)
	d, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	// Start with a jobs-only installation, then add the first app migration.
	if err := db.ApplyBefore(ctx, d, "create_posts_and_comments"); err != nil {
		t.Fatal(err)
	}
	if _, err := jobs.Schema(ctx, d); err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx, jobs.Schema); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tram_mail", "tram_mail_archive", "attachments", "_tram_attachments", "_tram_cache_notes"} {
		if _, err := d.ExecContext(ctx, "CREATE TABLE "+name+" (id INTEGER PRIMARY KEY)"); err != nil {
			t.Fatal(err)
		}
	}
	dump := filepath.Join(t.TempDir(), "schema.json")
	group := cache.Group{Table: "comments", By: "post_id"}
	for range 2 {
		if err := db.Migrate(ctx, dump, jobs.Schema, storage.Schema("posts"), cache.Schema(group)); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(dump)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := schema.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"_tram_attachments", "_tram_cache_notes", "attachments", "comments", "posts", "tram_mail", "tram_mail_archive"}
	if got := slices.Sorted(maps.Keys(tables)); !slices.Equal(got, want) {
		t.Fatalf("dumped tables %v, want %v", got, want)
	}
}
