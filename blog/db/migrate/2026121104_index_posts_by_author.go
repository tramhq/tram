package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121104_index_posts_by_author", func(m *db.Migrator) error {
		return m.AddIndex("posts", "author_id", "id")
	})
}
