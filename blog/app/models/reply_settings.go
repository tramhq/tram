package models

import (
	"database/sql"
	"errors"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

type ReplySettings struct {
	ID            int64
	Title         string
	RepliesClosed bool
	Replies       int64
}

// ReplySettings reads the owner, title, setting and total in one snapshot.
func (PostQuery) ReplySettings(ctx db.Context, id int64, accountID string) (ReplySettings, error) {
	var post Post
	var total sql.NullInt64
	// CASE skips counting for other readers. OwnedBy decides access.
	err := ctx.DB().QueryRowContext(ctx, `
		SELECT id, author_id, title, replies_closed,
		       CASE WHEN author_id = $2 AND author_id <> '' THEN
		           (SELECT COUNT(*) FROM comments WHERE post_id = $1)
		       END
		FROM posts WHERE posts.id = $1`, id, accountID).
		Scan(&post.ID, &post.AuthorID, &post.Title, &post.RepliesClosed, &total)
	if err != nil {
		return ReplySettings{}, err
	}
	if !post.OwnedBy(accountID) {
		return ReplySettings{}, app.Forbidden
	}
	if !total.Valid {
		return ReplySettings{}, errors.New("reply count skipped for the post's owner")
	}
	return ReplySettings{
		ID: post.ID, Title: post.Title, RepliesClosed: post.RepliesClosed, Replies: total.Int64,
	}, nil
}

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
