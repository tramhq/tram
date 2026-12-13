package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121301_keep_comment_ids", func(m *db.Migrator) error {
		return m.NoIDReuse("comments")
	})
}
