package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121101_create_blog", func(m *db.Migrator) error {
		if err := m.CreateTable("posts", func(t *db.Table) {
			t.String("title").Null(false)
			t.Text("body").Null(false)
			t.Timestamps()
		}); err != nil {
			return err
		}

		return m.CreateTable("comments", func(t *db.Table) {
			t.References("post").Null(false).ForeignKey(true)
			t.Text("body").Null(false)
			t.Timestamps()
		})
	})
}
