package models

import (
	"errors"
	"strconv"
	"strings"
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

type PostFilter struct {
	Before        int64  // Zero starts at the latest posts.
	TitleContains string // Literal and case-sensitive. Empty matches all titles.
}

func (PostQuery) IndexPage(ctx db.Context, filter PostFilter) (PostPage, error) {
	return postPage(ctx, "", filter)
}

func (PostQuery) AuthorPage(ctx db.Context, accountID string, filter PostFilter) (PostPage, error) {
	if accountID == "" {
		return PostPage{}, errors.New("an author page requires an account")
	}
	return postPage(ctx, accountID, filter)
}

func postPage(ctx db.Context, accountID string, filter PostFilter) (PostPage, error) {
	const size = 20
	query := selectSummaries
	var args []any
	bind := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}
	var filters []string
	if accountID != "" {
		filters = append(filters, "author_id = "+bind(accountID))
	}
	if filter.Before != 0 {
		filters = append(filters, "id < "+bind(filter.Before))
	}
	if filter.TitleContains != "" {
		// Removing a literal substring changes the title only if it occurs.
		// Unlike LIKE, replace respects case on both SQLite and PostgreSQL.
		filters = append(filters, "replace(title, "+bind(filter.TitleContains)+", '') <> title")
	}
	if len(filters) > 0 {
		query += " WHERE " + strings.Join(filters, " AND ")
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
