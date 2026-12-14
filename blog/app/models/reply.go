package models

import (
	"slices"
	"strconv"
	"time"

	"example.com/blog/db/setup"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/live"
)

type Reply struct {
	Body      string
	Published string
}

type ReplyPage struct {
	Items      []Reply
	NextBefore string // ID of the oldest displayed reply, empty on the last page.
}

type Discussion struct {
	ReplyPage
	Earlier  bool
	Revision string
}

func (p Post) PublicReplies(ctx db.Context) (Discussion, error) {
	return p.LiveReplies(live.From(ctx))
}

func (p Post) LiveReplies(ctx live.Context) (Discussion, error) {
	page, revision, err := live.FetchVersioned(ctx, setup.Discussion.Key(p.ID, "public-replies-v2"), 10*time.Minute, func(ctx db.Context) (ReplyPage, error) {
		return p.replyPage(ctx, 0)
	})
	return Discussion{ReplyPage: page, Revision: revision}, err
}

func (p Post) EarlierReplies(ctx db.Context, before int64) (Discussion, error) {
	page, err := p.replyPage(ctx, before)
	return Discussion{ReplyPage: page, Earlier: true}, err
}

// Start at the newest reply when before is zero. Read one extra row to
// decide whether to link to an earlier page, then display oldest first.
func (p Post) replyPage(ctx db.Context, before int64) (ReplyPage, error) {
	const size = 25
	query := "SELECT id, body, created_at FROM comments WHERE post_id = $1"
	args := []any{p.ID}
	if before != 0 {
		query += " AND id < $2"
		args = append(args, before)
	}
	query += " ORDER BY id DESC LIMIT " + strconv.Itoa(size+1)
	rows, err := ctx.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return ReplyPage{}, err
	}
	defer rows.Close()
	page := ReplyPage{Items: make([]Reply, 0, size)}
	var oldest int64
	for rows.Next() {
		if len(page.Items) == size {
			page.NextBefore = strconv.FormatInt(oldest, 10)
			break
		}
		var comment Comment
		if err := rows.Scan(&comment.ID, &comment.Body, &comment.CreatedAt); err != nil {
			return ReplyPage{}, err
		}
		oldest = comment.ID
		page.Items = append(page.Items, Reply{Body: comment.Body, Published: comment.Published()})
	}
	slices.Reverse(page.Items)
	return page, rows.Err()
}
