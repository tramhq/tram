package cache

import (
	"context"
	"database/sql"
	"strconv"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/watch"
)

type revisions Group

// As in Group.revision, missing revisions mean zero only for a group whose
// installation marker still exists. An uninstalled group fails the batch.
func (g revisions) Check(ctx context.Context, d *db.Database, ids []int64) (map[int64]string, error) {
	p, args := watch.IDs(ids, Group(g).name(), Group(g).version())
	rows, err := d.QueryContext(ctx, `SELECT parent_id, revision FROM tram_migrations
		LEFT JOIN _tram_cache_revisions ON group_name = $1 AND parent_id IN (`+p+`)
		WHERE version = $2`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make(map[int64]string, len(ids))
	for _, id := range ids {
		values[id] = "0"
	}
	found := false
	for rows.Next() {
		var id, revision sql.NullInt64
		if err := rows.Scan(&id, &revision); err != nil {
			return nil, err
		}
		found = true
		if id.Valid {
			values[id.Int64] = strconv.FormatInt(revision.Int64, 10)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, sql.ErrNoRows
	}
	return values, nil
}
