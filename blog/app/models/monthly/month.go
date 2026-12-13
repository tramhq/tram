package monthly

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"example.com/blog/app/models/published"
	"github.com/tramhq/tram/db"
)

var ErrArchiveTime = errors.New("invalid archive created_at")

const pageSize = 20

type Page struct {
	Posts      []published.Summary
	NextBefore *int64
}

type Transaction interface {
	db.Context
	IsPostgres() (bool, error)
}

// Posts reads the entire month for the offline export.
func Posts(ctx db.Context, date time.Time) ([]published.Summary, error) {
	start, end := bounds(date)
	where, args := candidates(start, end)
	return summaries(ctx, start, end, published.SelectSummaries+where+" ORDER BY id DESC", args)
}

// ReadPage uses a single snapshot for SQLite's date and title queries.
// A legacy source can have zero or negative IDs, so nil means the first page.
func ReadPage(tx Transaction, date time.Time, before *int64) (Page, error) {
	postgres, err := tx.IsPostgres()
	if err != nil {
		return Page{}, err
	}
	start, end := bounds(date)
	var query string
	var args []any
	var more bool
	if postgres {
		query = published.SelectSummaries + " WHERE created_at >= $1 AND created_at < $2"
		args = []any{start, end}
		if before != nil {
			query += " AND id < $3"
			args = append(args, *before)
		}
		query += " ORDER BY id DESC LIMIT " + strconv.Itoa(pageSize+1)
	} else {
		ids, err := sqliteIDs(tx, start, end, before)
		if err != nil || len(ids) == 0 {
			return Page{}, err
		}
		more = len(ids) > pageSize
		args = ids[:min(len(ids), pageSize)]
		query = published.SelectSummaries + " WHERE id IN (?" + strings.Repeat(", ?", len(args)-1) + ") ORDER BY id DESC"
	}
	posts, err := summaries(tx, start, end, query, args)
	if err != nil {
		return Page{}, err
	}
	if !postgres && len(posts) != len(args) {
		return Page{}, errors.New("archive IDs did not match selected posts")
	}
	page := Page{Posts: posts}
	if more || len(posts) > pageSize {
		page.Posts = posts[:pageSize]
		page.NextBefore = &posts[pageSize-1].ID
	}
	return page, nil
}

func bounds(date time.Time) (time.Time, time.Time) {
	start := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
	return start, start.AddDate(0, 1, 0)
}

func candidates(start, end time.Time) (string, []any) {
	// SQLite sorts timestamps as text. Allow a day for offsets and a
	// spare day for differing midnight formats, then compare instants in Go.
	where := " WHERE created_at >= $1"
	args := []any{start.AddDate(0, 0, -2)}
	if end.Year() <= 9999 { // A five-digit year sorts before 9999 in SQLite.
		where += " AND created_at < $2"
		args = append(args, end.AddDate(0, 0, 2))
	}
	return where, args
}

// Stream candidates once. A long run of adjacent dates should neither
// fetch their titles nor sort the same candidates for each batch.
func sqliteIDs(tx db.Context, start, end time.Time, before *int64) ([]any, error) {
	where, args := candidates(start, end)
	if before != nil {
		args = append(args, *before)
		where += " AND id < $" + strconv.Itoa(len(args))
	}
	rows, err := tx.DB().QueryContext(tx, "SELECT id, created_at FROM posts"+where+" ORDER BY id DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []any
	for rows.Next() {
		var id int64
		var value any
		if err := rows.Scan(&id, &value); err != nil {
			return nil, err
		}
		stamp, err := archiveTime(value)
		if err != nil {
			return nil, err
		}
		if !stamp.Before(start) && stamp.Before(end) {
			ids = append(ids, id)
			if len(ids) > pageSize {
				return ids, rows.Close()
			}
		}
	}
	return ids, rows.Err()
}

func summaries(ctx db.Context, start, end time.Time, query string, args []any) ([]published.Summary, error) {
	rows, err := ctx.DB().QueryContext(ctx, query, args...)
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
