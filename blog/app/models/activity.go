package models

import "github.com/tramhq/tram/db"

type Activity struct {
	Posts, Replies int64
	LatestTitle    string
}

func JournalActivity(ctx db.Context) (Activity, error) {
	var activity Activity
	err := ctx.DB().QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM posts),
		       (SELECT COUNT(*) FROM comments),
		       COALESCE((SELECT title FROM posts ORDER BY id DESC LIMIT 1), '')`).
		Scan(&activity.Posts, &activity.Replies, &activity.LatestTitle)
	return activity, err
}
