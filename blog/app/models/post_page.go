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

type PostPage struct {
	Posts      []PostSummary
	NextBefore int64 // Zero on the last page.
}

type PostFilter struct {
	OpenRepliesOnly bool
	Before          int64  // A bookmark ID for saved posts, a post ID elsewhere. Zero starts at the latest.
	TitleContains   string // Literal and case-sensitive. Empty matches all titles.
}

func (PostQuery) IndexPage(ctx db.Context, filter PostFilter) (PostPage, error) {
	return postList{}.page(ctx, filter)
}

func (PostQuery) AuthorPage(ctx db.Context, accountID string, filter PostFilter) (PostPage, error) {
	if accountID == "" {
		return PostPage{}, errors.New("an author page requires an account")
	}
	return postList{authorID: accountID}.page(ctx, filter)
}

func (PostQuery) SavedPage(ctx db.Context, readerID string, filter PostFilter) (PostPage, error) {
	if err := (BookmarkParams{ReaderID: readerID}).Validate(); err != nil {
		return PostPage{}, err
	}
	return postList{readerID: readerID}.page(ctx, filter)
}

type postList struct {
	authorID string
	readerID string
}

func (list postList) page(ctx db.Context, filter PostFilter) (PostPage, error) {
	const size = 20
	query := selectSummaries
	var args []any
	bind := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}
	var filters []string
	order := "id"
	if list.readerID != "" {
		query = `SELECT posts.id, posts.title, posts.created_at, bookmarks.id AS bookmark_id
			FROM bookmarks JOIN posts ON posts.id = bookmarks.post_id`
		order = "bookmarks.id"
		filters = append(filters, "bookmarks.reader_id = "+bind(list.readerID))
	} else if list.authorID != "" {
		filters = append(filters, "author_id = "+bind(list.authorID))
	}
	if filter.OpenRepliesOnly {
		filters = append(filters, "posts.replies_closed = FALSE")
	}
	if filter.Before != 0 {
		// Compare positions directly so a removal or re-save cannot move an older link.
		filters = append(filters, order+" < "+bind(filter.Before))
	}
	if filter.TitleContains != "" {
		// Removing a literal substring changes the title only if it occurs.
		// Unlike LIKE, replace respects case on both SQLite and PostgreSQL.
		filters = append(filters, "replace(title, "+bind(filter.TitleContains)+", '') <> title")
	}
	if len(filters) > 0 {
		query += " WHERE " + strings.Join(filters, " AND ")
	}
	query += " ORDER BY " + order + " DESC LIMIT " + strconv.Itoa(size+1)
	rows, err := ctx.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return PostPage{}, err
	}
	defer rows.Close()
	var page PostPage
	var before int64
	for rows.Next() {
		if len(page.Posts) == size {
			page.NextBefore = before
			break
		}
		var p PostSummary
		if list.readerID != "" {
			err = rows.Scan(&p.ID, &p.Title, &p.CreatedAt, &before)
		} else {
			err = rows.Scan(&p.ID, &p.Title, &p.CreatedAt)
			before = p.ID
		}
		if err != nil {
			return PostPage{}, err
		}
		page.Posts = append(page.Posts, p)
	}
	return page, rows.Err()
}
