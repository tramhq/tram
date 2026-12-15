package models

import (
	"strings"

	"github.com/tramhq/tram/db"
)

// Editors maintain the catalogue. There is no public source route.
func (p SourceParams) Validate() error {
	if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Url) == "" {
		return db.Invalid("Enter a title and URL.")
	}
	return nil
}

// Cite checks approval in the write. An unavailable source or an existing
// citation leaves the post unchanged and returns sql.ErrNoRows.
func (p Post) Cite(ctx db.Context, choice int64, caption string) (Citation, error) {
	if err := db.ValidateText(caption); err != nil {
		return Citation{}, err
	}
	if strings.TrimSpace(caption) == "" {
		return Citation{}, db.Invalid("Caption is required.")
	}
	return readCitationProjection(ctx.DB().QueryRowContext(ctx, `
		INSERT INTO citations (post_id, source_id, caption)
		SELECT $1, $2, $3 WHERE EXISTS (SELECT 1 FROM sources WHERE id = $2 AND approved)
		ON CONFLICT (post_id, source_id) DO NOTHING
		RETURNING `+citationProjection, p.ID, choice, caption))
}

type CitationLine struct{ Caption, Title, URL string }

func (p Post) Citations(ctx db.Context) ([]CitationLine, error) {
	rows, err := ctx.DB().QueryContext(ctx, `
		SELECT c.caption, s.title, s.url
		FROM citations c JOIN sources s ON s.id = c.source_id
		WHERE c.post_id = $1 AND s.approved ORDER BY c.id`, p.ID)
	if err != nil {
		return nil, err
	}
	return db.Collect(rows, func(row db.Scanner) (CitationLine, error) {
		var line CitationLine
		err := row.Scan(&line.Caption, &line.Title, &line.URL)
		return line, err
	})
}
