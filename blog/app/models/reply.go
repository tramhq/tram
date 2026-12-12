package models

import (
	"time"

	"example.com/blog/db/setup"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
)

type Reply struct {
	Body      string
	Published string
}

type Discussion struct {
	Items    []Reply
	Revision string
}

func (p Post) PublicReplies(ctx db.Context) (Discussion, error) {
	items, revision, err := cache.FetchVersioned(ctx, setup.Discussion.Key(p.ID, "public-replies-v1"), 10*time.Minute, p.loadPublicReplies)
	return Discussion{Items: items, Revision: revision}, err
}

func (p Post) loadPublicReplies(ctx db.Context) ([]Reply, error) {
	comments, err := p.Comments().All(ctx)
	if err != nil {
		return nil, err
	}
	replies := make([]Reply, len(comments))
	for i, comment := range comments {
		replies[i] = Reply{Body: comment.Body, Published: comment.Published()}
	}
	return replies, nil
}
