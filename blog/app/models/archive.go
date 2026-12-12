package models

import (
	"time"

	"github.com/tramhq/tram/db"
)

func PostsInMonth(ctx db.Context, date time.Time) ([]PostSummary, error) {
	start := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	// SQLite sorts timestamps as text. Allow a day for offsets and a
	// spare day for differing midnight formats, then compare instants in Go.
	query := selectSummaries + " WHERE created_at >= $1"
	args := []any{start.AddDate(0, 0, -2)}
	if end.Year() <= 9999 { // A five-digit year sorts before 9999 in SQLite.
		query += " AND created_at < $2"
		args = append(args, end.AddDate(0, 0, 2))
	}
	rows, err := ctx.DB().QueryContext(ctx, query+" ORDER BY id DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []PostSummary
	for rows.Next() {
		p, err := scanSummary(rows)
		if err != nil {
			return nil, err
		}
		if !p.CreatedAt.Before(start) && p.CreatedAt.Before(end) {
			entries = append(entries, p)
		}
	}
	return entries, rows.Err()
}
