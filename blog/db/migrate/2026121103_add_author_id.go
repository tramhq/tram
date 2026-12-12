package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121103_add_author_id", func(m *db.Migrator) error {
		return m.AddString("posts", "author_id")
	})
}
