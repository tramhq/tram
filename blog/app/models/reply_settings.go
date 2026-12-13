package models

import (
	"database/sql"

	"github.com/tramhq/tram/app"
)

// SetRepliesClosed applies an explicit choice to a post owned by the current author.
// Call it first in the transaction. The form's post may already be stale.
func (p Post) SetRepliesClosed(tx *app.Tx, closed bool) error {
	current, err := Posts().FindForReply(tx, p.ID)
	if err != nil {
		return err
	}
	if !current.OwnedBy(p.AuthorID) {
		return sql.ErrNoRows
	}
	if current.RepliesClosed == closed {
		return nil
	}
	result, err := tx.DB().ExecContext(tx, `
		UPDATE posts SET replies_closed = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2 AND author_id = $3 AND author_id <> ''`, closed, p.ID, p.AuthorID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

// FindForReply must be the first operation in the reply transaction.
// Serialize guests on a post before allocating comment IDs. Hold the lock
// through the insert and notification so closing replies cannot race either.
func (q PostQuery) FindForReply(tx *app.Tx, id int64) (Post, error) {
	postgres, err := tx.IsPostgres()
	if err != nil {
		return Post{}, err
	}
	if postgres {
		return readPostProjection(tx.DB().QueryRowContext(tx,
			`SELECT `+postProjection+` FROM posts WHERE id = $1 FOR NO KEY UPDATE`, id))
	}
	// Reserve SQLite's writer before reading. WHERE 0 matches no rows and
	// PostgreSQL rejects it if the database was incorrectly identified.
	if _, err := tx.DB().ExecContext(tx, `UPDATE posts SET replies_closed = replies_closed WHERE 0`); err != nil {
		return Post{}, err
	}
	return q.Find(tx, id)
}
