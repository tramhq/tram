package models

import (
	"database/sql"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

// SetRepliesClosed applies an explicit choice to a post owned by the current author.
func (p Post) SetRepliesClosed(ctx db.Context, closed bool) error {
	result, err := ctx.DB().ExecContext(ctx, `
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
// Take the writer lock before reading on SQLite and lock this post until
// commit on PostgreSQL, serializing replies with settings changes.
func (PostQuery) FindForReply(tx *app.Tx, id int64) (Post, error) {
	return readPostProjection(tx.DB().QueryRowContext(tx, `
		UPDATE posts SET replies_closed = replies_closed WHERE id = $1 RETURNING `+postProjection, id))
}
