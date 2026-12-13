package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121302_index_comments_by_post", func(m *db.Migrator) error {
		return m.AddIndex("comments", "post_id", "id")
	})
}
