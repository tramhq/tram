package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121102_add_byline", func(m *db.Migrator) error {
		return m.AddString("posts", "byline")
	})
}
