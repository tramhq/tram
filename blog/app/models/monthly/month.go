package monthly

import (
	"errors"
	"time"

	"example.com/blog/app/models/published"
	"github.com/tramhq/tram/db"
)

var ErrArchiveTime = errors.New("invalid archive created_at")

func Posts(ctx db.Context, date time.Time) ([]published.Summary, error) {
	start := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	// SQLite sorts timestamps as text. Allow a day for offsets and a
	// spare day for differing midnight formats, then compare instants in Go.
	query := published.SelectSummaries + " WHERE created_at >= $1"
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
	var entries []published.Summary
	for rows.Next() {
		var p published.Summary
		var createdAt any
		if err := rows.Scan(&p.ID, &p.Title, &createdAt); err != nil {
			return nil, err
		}
		p.CreatedAt, err = archiveTime(createdAt)
		if err != nil {
			return nil, err
		}
		if !p.CreatedAt.Before(start) && p.CreatedAt.Before(end) {
			entries = append(entries, p)
		}
	}
	return entries, rows.Err()
}

func archiveTime(value any) (time.Time, error) {
	switch v := value.(type) {
	case time.Time:
		return v, nil
	case string:
		// SQLite returns Rails datetime(6) as UTC text with optional microseconds.
		layout := time.DateTime
		if len(v) != len(layout) {
			layout += ".000000"
		}
		if stamp, err := time.Parse(layout, v); err == nil && stamp.Format(layout) == v {
			return stamp, nil
		}
	}
	return time.Time{}, ErrArchiveTime
}
