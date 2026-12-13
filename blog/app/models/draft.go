package models

import (
	"database/sql"
	"errors"
	"math"
	"strings"

	"github.com/tramhq/tram/db"
)

func (p DraftParams) Validate() error {
	if p.AuthorID == "" {
		return db.Invalid("A draft needs an author.")
	}
	if strings.TrimSpace(p.Title) == "" && strings.TrimSpace(p.Body) == "" {
		return db.Invalid("Enter a title or some text to save your draft.")
	}
	if p.Revision < 1 {
		return db.Invalid("Invalid draft revision.")
	}
	return db.ValidateText(p.AuthorID, p.Title, p.Body)
}

// ForAuthor returns an empty workspace at revision zero before the first save.
func (DraftQuery) ForAuthor(ctx db.Context, authorID string) (Draft, error) {
	draft, err := readDraftProjection(ctx.DB().QueryRowContext(ctx,
		`SELECT `+draftProjection+` FROM drafts WHERE author_id = $1`, authorID))
	if errors.Is(err, sql.ErrNoRows) {
		return Draft{}, nil
	}
	return draft, err
}

// Save returns false if another tab won the first save or changed the draft.
func (DraftQuery) Save(ctx db.Context, p DraftParams) (bool, error) {
	previous := p.Revision
	if previous == math.MaxInt64 {
		return false, db.Invalid("Invalid draft revision.")
	}
	p.Revision++
	if err := p.Validate(); err != nil {
		return false, err
	}
	var result sql.Result
	var err error
	if previous == 0 {
		result, err = ctx.DB().ExecContext(ctx, `
			INSERT INTO drafts (author_id, title, body, revision) VALUES ($1, $2, $3, $4)
			ON CONFLICT (author_id) DO NOTHING`, p.AuthorID, p.Title, p.Body, p.Revision)
	} else {
		result, err = ctx.DB().ExecContext(ctx, `
			UPDATE drafts SET title = $1, body = $2, revision = $3, updated_at = CURRENT_TIMESTAMP
			WHERE author_id = $4 AND revision = $5`, p.Title, p.Body, p.Revision, p.AuthorID, previous)
	}
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// A published draft leaves an empty workspace with a nonzero revision.
func (d Draft) Empty() bool { return d.Title == "" && d.Body == "" }

func (d Draft) PostParams() PostParams {
	return PostParams{AuthorID: d.AuthorID, Title: d.Title, Body: d.Body}
}

// ClearForPublication must run in the transaction that creates the post.
// Keep the row and advance its revision so old tabs cannot match a new draft.
func (d Draft) ClearForPublication(ctx db.Context) (bool, error) {
	result, err := ctx.DB().ExecContext(ctx, `
		UPDATE drafts SET title = '', body = '', revision = revision + 1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND author_id = $2 AND revision = $3`, d.ID, d.AuthorID, d.Revision)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
