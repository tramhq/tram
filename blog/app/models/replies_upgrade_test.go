package models_test

import (
	"slices"
	"testing"

	"example.com/blog/app/models"
	_ "example.com/blog/db/migrate"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

func TestOldPostStillAcceptsReplies(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := apptest.NewDatabaseBefore(t, "2026121203_add_replies_closed")
	rows, err := d.QueryContext(ctx, "SELECT * FROM posts LIMIT 0")
	if err != nil {
		t.Fatal("read old posts")
	}
	columns, err := rows.Columns()
	rows.Close()
	if err != nil || slices.Contains(columns, "replies_closed") {
		t.Fatal("expected posts before replies_closed")
	}

	var id int64
	if err := d.QueryRowContext(ctx, "INSERT INTO posts (title, body) VALUES ('Walk', 'Park') RETURNING id").Scan(&id); err != nil {
		t.Fatal("insert old post")
	}
	if err := db.Apply(ctx, d); err != nil {
		t.Fatal("upgrade old post")
	}
	tx := beginReplyTransaction(t, d)
	post, err := models.Posts().FindForReply(tx.Tx(), id)
	if err != nil || post.ID != id || post.Title != "Walk" || post.Body != "Park" || post.RepliesClosed {
		t.Fatal("expected the original post with replies open")
	}
	reply, err := post.Comments().Create(tx.Tx(), models.CommentParams{Body: "Coming too"})
	if err != nil {
		t.Fatal("reply to old post")
	}
	if err := tx.Commit(); err != nil {
		t.Fatal("commit reply")
	}
	read := beginReplyTransaction(t, d)
	saved, err := post.Comments().Last(read.Tx())
	if err != nil || saved.ID != reply.ID || saved.PostID != id || saved.Body != "Coming too" {
		t.Fatal("read committed reply on original post")
	}
}
