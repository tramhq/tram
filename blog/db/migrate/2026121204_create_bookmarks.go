package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121204_create_bookmarks", func(m *db.Migrator) error {
		if err := m.CreateTable("bookmarks", func(t *db.Table) {
			t.NoIDReuse()
			t.References("post").Null(false).ForeignKey(true)
			t.String("reader_id").Null(false)
			t.Timestamps()
		}); err != nil {
			return err
		}
		if err := m.AddUniqueIndex("bookmarks", "reader_id", "post_id"); err != nil {
			return err
		}
		return m.AddIndex("bookmarks", "reader_id", "id")
	})
}
