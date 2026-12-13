package models

import (
	"database/sql"
	"strings"

	"github.com/tramhq/tram/db"
)

// The publisher makes book titles public, independently of chapter access.
func BookTitle(ctx db.Context, slug string) (string, error) {
	if strings.Contains(slug, ".") {
		return "", sql.ErrNoRows
	}
	var title string
	err := ctx.DB().QueryRowContext(ctx, "SELECT title FROM books WHERE slug = $1", slug).Scan(&title)
	return title, err
}
