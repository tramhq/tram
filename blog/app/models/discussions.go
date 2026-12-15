package models

import (
	"errors"
	"strconv"
	"strings"

	"github.com/tramhq/tram/db"
)

const replyCountLimit = 1000

type ReplySummary struct {
	sampled int
	Excerpt string
}

// ExactCount reports false when only Manage replies has the full count.
func (r ReplySummary) ExactCount() (int, bool) {
	if r.sampled > replyCountLimit {
		return 0, false
	}
	return r.sampled, true
}

// AuthorPage reads stories, counts and latest replies in one snapshot.
// The extra candidate decides the link but never needs a reply lookup.
func (PostQuery) AuthorPage(ctx db.Context, accountID string, filter PostFilter) (PostPage, error) {
	if accountID == "" {
		return PostPage{}, errors.New("an author page requires an account")
	}
	candidates, args := postList{authorID: accountID}.candidates(filter)

	const excerptSize = 80

	// With equality PostgreSQL can scan a busy discussion for every quiet
	// story. Use the (post_id, id) index order within a one-post range.
	// Ordering the sample lets the scan stop early even when PostgreSQL
	// would otherwise collect all matching IDs in a bitmap.
	// The newest reply may be outside the sample used for the count.
	rows, err := ctx.DB().QueryContext(ctx, `WITH candidates AS (`+candidates+`),
	visible AS (
		SELECT id, title, created_at, COUNT(*) OVER () AS total
		FROM candidates ORDER BY id DESC LIMIT `+strconv.Itoa(postPageSize)+`
	)
	SELECT id, title, created_at, total,
		(SELECT COUNT(*) FROM (
			SELECT id FROM comments
			WHERE post_id BETWEEN visible.id AND visible.id
			ORDER BY post_id, id
			LIMIT `+strconv.Itoa(replyCountLimit+1)+`
		) AS sample) AS reply_count,
		COALESCE((
			SELECT substr(body, 1, `+strconv.Itoa(excerptSize+1)+`)
			FROM comments WHERE post_id BETWEEN visible.id AND visible.id
			ORDER BY post_id DESC, id DESC LIMIT 1
		), '') AS excerpt
	FROM visible ORDER BY id DESC`, args...)
	if err != nil {
		return PostPage{}, err
	}
	defer rows.Close()
	page := PostPage{Replies: make(map[int64]ReplySummary)}
	for rows.Next() {
		var post PostSummary
		var total int
		var reply ReplySummary
		if err := rows.Scan(&post.ID, &post.Title, &post.CreatedAt, &total, &reply.sampled, &reply.Excerpt); err != nil {
			return PostPage{}, err
		}
		chars := []rune(reply.Excerpt)
		prefix := string(chars[:min(len(chars), excerptSize)])
		reply.Excerpt = strings.Join(strings.Fields(prefix), " ")
		if reply.Excerpt != "" && len(chars) > excerptSize {
			reply.Excerpt += "…"
		}
		page.Replies[post.ID] = reply
		page.Posts = append(page.Posts, post)
		if total > postPageSize {
			page.NextBefore = post.ID
		}
	}
	return page, rows.Err()
}
