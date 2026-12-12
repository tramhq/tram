package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121201_add_title_revision", func(m *db.Migrator) error {
		return m.AddInteger("posts", "title_revision")
	})
}
