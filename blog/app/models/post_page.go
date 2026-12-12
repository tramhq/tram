package models

import (
	"errors"
	"strconv"
	"time"

	"github.com/tramhq/tram/db"
)

type PostSummary struct {
	ID        int64
	Title     string
	CreatedAt time.Time
}

const selectSummaries = "SELECT id, title, created_at FROM posts"

func scanSummary(row db.Scanner) (PostSummary, error) {
	var p PostSummary
	err := row.Scan(&p.ID, &p.Title, &p.CreatedAt)
	return p, err
}

type PostPage struct {
	Posts      []PostSummary
	NextBefore int64 // Zero on the last page.
}

// IndexPage lists public posts newest first. Pass zero for the first page.
func (PostQuery) IndexPage(ctx db.Context, before int64) (PostPage, error) {
	return postPage(ctx, "", before)
}

func (PostQuery) AuthorPage(ctx db.Context, accountID string, before int64) (PostPage, error) {
	if accountID == "" {
		return PostPage{}, errors.New("an author page requires an account")
	}
	return postPage(ctx, accountID, before)
}

func postPage(ctx db.Context, accountID string, before int64) (PostPage, error) {
	const size = 20
	query := selectSummaries
	var args []any
	switch {
	case accountID != "" && before != 0:
		query += " WHERE author_id = $1 AND id < $2"
		args = []any{accountID, before}
	case accountID != "":
		query += " WHERE author_id = $1"
		args = []any{accountID}
	case before != 0:
		query += " WHERE id < $1"
		args = []any{before}
	}
	query += " ORDER BY id DESC LIMIT " + strconv.Itoa(size+1)
	rows, err := ctx.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return PostPage{}, err
	}
	posts, err := db.Collect(rows, scanSummary)
	if err != nil {
		return PostPage{}, err
	}
	page := PostPage{Posts: posts}
	if len(posts) > size {
		page.Posts = posts[:size]
		page.NextBefore = posts[size-1].ID
	}
	return page, nil
}
