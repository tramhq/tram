package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121105_add_reading_minutes", func(m *db.Migrator) error {
		return m.AddInteger("posts", "reading_minutes")
	})
}
