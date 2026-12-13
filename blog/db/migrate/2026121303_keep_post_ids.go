package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121303_keep_post_ids", func(m *db.Migrator) error {
		return m.NoIDReuse("posts")
	})
}
