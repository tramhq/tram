// Package readingorder tries a second order for the blog's saved posts.
// The original SavedPage cursor still refers to the immutable bookmark ID.
package readingorder

import (
	"database/sql"

	"example.com/blog/app/models"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

type Save struct {
	BookmarkID, PostID int64
}

// Zero gives existing saves and inserts from the old app their own IDs
// as slots. A move permutes those slots, including any gaps from deletions.
const slot = "COALESCE(NULLIF(reading_slot, 0), id)"

// List reads the whole list for this exercise.
func List(ctx db.Context, reader string) ([]Save, error) {
	if err := (models.BookmarkParams{ReaderID: reader}).Validate(); err != nil {
		return nil, err
	}
	rows, err := ctx.DB().QueryContext(ctx, `
  SELECT id,post_id FROM bookmarks WHERE reader_id=$1 ORDER BY `+slot+" DESC", reader)
	if err != nil {
		return nil, err
	}
	return db.Collect(rows, func(row db.Scanner) (Save, error) {
		var s Save
		err := row.Scan(&s.BookmarkID, &s.PostID)
		return s, err
	})
}

// MoveBefore takes the signed-in reader's ID and two bookmark IDs.
// Call first in the transaction. It returns the number of changed saves.
// Missing or foreign saves and identical endpoints return sql.ErrNoRows.
func MoveBefore(tx *app.Tx, reader string, moving, before int64) (int64, error) {
	if err := (models.BookmarkParams{ReaderID: reader}).Validate(); err != nil {
		return 0, err
	}
	if moving == before {
		return 0, sql.ErrNoRows
	}
	postgres, err := tx.IsPostgres()
	if err != nil {
		return 0, err
	}
	query := "SELECT id, " + slot + " FROM bookmarks WHERE reader_id=$1 AND id IN ($2,$3)"
	// Serialize moves before reading either position. Moves can overlap
	// even with four different endpoints. Older writers don't take the
	// advisory lock, so protect both saves against deletion as well.
	if postgres {
		_, err = tx.DB().ExecContext(tx, "SELECT pg_advisory_xact_lock(18031, hashtext($1))", reader)
		query += " FOR NO KEY UPDATE"
	} else {
		// Reserve the SQLite writer without changing a row.
		_, err = tx.DB().ExecContext(tx, "UPDATE bookmarks SET reading_slot=0 WHERE 0")
	}
	if err != nil {
		return 0, err
	}
	rows, err := tx.DB().QueryContext(tx, query, reader, moving, before)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	positions := map[int64]int64{}
	for rows.Next() {
		var id, pos int64
		if err := rows.Scan(&id, &pos); err != nil {
			return 0, err
		}
		positions[id] = pos
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(positions) != 2 {
		return 0, sql.ErrNoRows
	}
	from, to := positions[moving], positions[before]
	result, err := tx.DB().ExecContext(tx, rotate, reader, min(from, to), max(from, to), from < to)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Higher slots come first. Moving up includes the target in the rotation.
// Moving down leaves it in place. An immediate repeat rotates one slot
// onto itself and writes nothing.
const rotate = `
WITH positions AS (
 SELECT id, ` + slot + ` AS pos FROM bookmarks WHERE reader_id=$1
), rotated AS (
 SELECT id, pos,
   CASE WHEN $4 THEN LAG(pos,1,$3) OVER (ORDER BY pos)
        ELSE COALESCE(LEAD(pos) OVER (ORDER BY pos),MIN(pos) OVER ())
   END AS dest
 FROM positions WHERE pos BETWEEN $2 AND $3 AND ($4 OR pos > $2)
)
UPDATE bookmarks SET reading_slot=rotated.dest FROM rotated
WHERE bookmarks.reader_id=$1 AND bookmarks.id=rotated.id AND rotated.pos<>rotated.dest`
