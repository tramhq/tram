package controllers_test

import (
	"testing"

	"example.com/story/app/models"
	"github.com/tramhq/tram/apptest"
)

func TestSeed(t *testing.T) {
	ctx := request{t.Context(), apptest.ReplayDB(t, true)}
	post, err := models.Posts().Create(ctx, models.PostParams{Title: "First Title", Body: "First Body"})
	must(t, err)
	row, err := post.Comments().Create(ctx, models.CommentParams{Body: "Sample Body"})
	must(t, err)
	if post.ID != 9107199254740993 || row.ID != 9007199254740993 || row.PostID != post.ID || row.Body != "Sample Body" {
		t.Fatalf("unexpected seed: %+v", row)
	}
}
