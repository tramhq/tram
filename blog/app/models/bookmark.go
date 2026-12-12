package models

import "github.com/tramhq/tram/db"

func (p BookmarkParams) Validate() error {
	if p.ReaderID == "" {
		return db.Invalid("A bookmark needs a reader.")
	}
	return db.ValidateText(p.ReaderID)
}

func (p Post) SavedBy(ctx db.Context, readerID string) (bool, error) {
	if err := (BookmarkParams{ReaderID: readerID}).Validate(); err != nil {
		return false, err
	}
	var saved bool
	err := ctx.DB().QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM bookmarks WHERE reader_id = $1 AND post_id = $2)`, readerID, p.ID).Scan(&saved)
	return saved, err
}

// SetSaved keeps the original position when a reader saves a post twice.
func (p Post) SetSaved(ctx db.Context, readerID string, saved bool) error {
	if err := (BookmarkParams{ReaderID: readerID}).Validate(); err != nil {
		return err
	}
	query := "DELETE FROM bookmarks WHERE reader_id = $1 AND post_id = $2"
	if saved {
		query = `INSERT INTO bookmarks (reader_id, post_id) VALUES ($1, $2)
			ON CONFLICT (reader_id, post_id) DO NOTHING`
	}
	_, err := ctx.DB().ExecContext(ctx, query, readerID, p.ID)
	return err
}
