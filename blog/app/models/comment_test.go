package models_test

import (
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest"
)

// An older link can outlive every reply that was on the page.
func TestClearDiscussion(t *testing.T) {
	t.Parallel()
	ctx := &testdb.Read{Context: t.Context(), Executor: apptest.NewDatabase(t)}
	post, err := models.Posts().Create(ctx, models.PostParams{Title: "Walk", Body: "Park"})
	if err != nil {
		t.Fatal(err)
	}
	reply := func(body string) int64 {
		t.Helper()
		comment, err := post.Comments().Create(ctx, models.CommentParams{Body: body})
		if err != nil {
			t.Fatal(err)
		}
		return comment.ID
	}
	reply("First")
	before := reply("Second")
	if _, err := ctx.DB().ExecContext(ctx, "DELETE FROM comments WHERE post_id = $1", post.ID); err != nil {
		t.Fatal(err)
	}
	if next := reply("New"); next <= before {
		t.Fatalf("new comment got ID %d after clearing through %d", next, before)
	}
}
