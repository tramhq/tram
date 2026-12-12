package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121202_create_drafts", func(m *db.Migrator) error {
		if err := m.CreateTable("drafts", func(t *db.Table) {
			t.String("author_id").Null(false)
			t.String("title").Null(false)
			t.Text("body").Null(false)
			t.Integer("revision").Null(false)
			t.Timestamps()
		}); err != nil {
			return err
		}
		return m.AddUniqueIndex("drafts", "author_id")
	})
}
