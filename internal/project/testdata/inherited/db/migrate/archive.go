package migrate

import (
	"context"
	"errors"

	"github.com/tramhq/tram/db"
)

const First = "01_credit"

func init() {
	db.Migration(First, func(m *db.Migrator) error {
		return m.AddString("posts", "credit")
	})
	db.Migration("link_labels", func(m *db.Migrator) error {
		return m.CreateTable("post_labels", func(t *db.Table) {
			t.References("post").Null(false).ForeignKey(true)
			t.References("label").Null(false).ForeignKey(true)
		})
	})
}

func Check(ctx context.Context, d *db.Database) error {
	var title string
	if err := d.QueryRowContext(ctx, "SELECT title FROM posts WHERE id = 1").Scan(&title); err != nil {
		return err
	}
	if title != "Harbour" {
		return errors.New("expected Harbour in the archive")
	}
	return nil
}
