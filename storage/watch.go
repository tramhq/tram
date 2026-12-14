package storage

import (
	"context"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/watch"
)

type field struct{ record, name string }

// Attach only ever changes a field from absent to present.
func (f field) Check(ctx context.Context, d *db.Database, ids []int64) (map[int64]string, error) {
	table, err := attachmentTable(f.record)
	if err != nil {
		return nil, err
	}
	p, args := watch.IDs(ids, f.name)
	rows, err := d.QueryContext(ctx, `SELECT record_id FROM "`+table+`"
		WHERE field = $1 AND record_id IN (`+p+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make(map[int64]string, len(ids))
	for _, id := range ids {
		values[id] = "false"
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		values[id] = "true"
	}
	return values, rows.Err()
}
