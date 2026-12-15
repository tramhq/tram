// Package fixture creates a disposable archive. The inherited posts are
// only read by the app. PostgreSQL needs explicit IDs for this fixture.
package fixture

import (
	"context"

	"github.com/tramhq/tram/db"
)

func Load(ctx context.Context, d *db.Database) error {
	_, err := d.ExecContext(ctx, `CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT NOT NULL);
		INSERT INTO posts VALUES (1, 'Harbour')`)
	if err != nil {
		return err
	}
	return nil
}
