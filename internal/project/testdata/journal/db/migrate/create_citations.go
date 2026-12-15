package migrate

import "github.com/tramhq/tram/db"

func init() {
	// Replace the example timestamp with a UTC time after your latest migration.
	db.Migration("20060102150405_create_citations", func(m *db.Migrator) error {
		if err := m.CreateTable("sources", func(t *db.Table) {
			t.NoIDReuse()
			t.String("title").Null(false)
			t.String("url").Null(false)
			t.Boolean("approved").Null(false)
		}); err != nil {
			return err
		}
		if err := m.CreateTable("citations", func(t *db.Table) {
			t.References("post").Null(false).ForeignKey(true)
			t.References("source").Null(false).ForeignKey(true)
			t.String("caption").Null(false)
			t.Timestamps()
		}); err != nil {
			return err
		}
		return m.AddUniqueIndex("citations", "post_id", "source_id")
	})
}
