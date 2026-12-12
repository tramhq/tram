package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121203_add_replies_closed", func(m *db.Migrator) error {
		return m.AddBoolean("posts", "replies_closed")
	})
}
