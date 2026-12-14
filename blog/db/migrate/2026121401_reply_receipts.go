package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("2026121401_reply_receipts", func(m *db.Migrator) error {
		if err := m.CreateTable("reply_receipts", func(t *db.Table) {
			t.String("request_key").Null(false)
			// Keep the receipt independent of later edits and deletions.
			t.Integer("story_number").Null(false)
			t.String("body_hash").Null(false)
		}); err != nil {
			return err
		}
		return m.AddUniqueIndex("reply_receipts", "request_key")
	})
}
