package jobs_test

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/jobs"
	"github.com/tramhq/tram/mail"
)

var DiscussionDigest = jobs.DefineWithID("discussion_digest", func(tx *app.Tx, postID int64) error {
	var title string
	var replies int64
	err := tx.DB().QueryRowContext(tx, `
		SELECT title, (SELECT COUNT(*) FROM comments WHERE post_id = posts.id)
		FROM posts WHERE id = $1`, postID).Scan(&title, &replies)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // The post was removed before the job ran.
	}
	if err != nil {
		return err
	}
	// Older posts can contain bytes that mail cannot deliver.
	title = strings.ReplaceAll(strings.ToValidUTF8(title, "\uFFFD"), "\x00", "\uFFFD")
	return mail.Message{
		From:    "journal@example.test",
		To:      "editor@example.test",
		Subject: "Tram Journal discussion",
		Text:    fmt.Sprintf("Post: %s\nReplies: %d", title, replies),
	}.DeliverLater(tx)
})

func TestDiscussionDigest(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	first := publishPost(t, s)
	second, err := models.Posts().Create(s, models.PostParams{Title: "Today", Body: "A new story"})
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range []models.Post{first, second} {
		if _, err := post.Comments().Create(s, models.CommentParams{Body: "A reply"}); err != nil {
			t.Fatal(err)
		}
		if err := DiscussionDigest.PerformLater(s, post.ID); err != nil {
			t.Fatal(err)
		}
	}

	s.PerformEnqueued(DiscussionDigest.For(second.ID))
	s.AssertJobEnqueued(DiscussionDigest.For(first.ID))
	want := mail.Message{
		From:    "journal@example.test",
		To:      "editor@example.test",
		Subject: "Tram Journal discussion",
		Text:    "Post: Today\nReplies: 1",
	}
	s.AssertEmailEnqueued(want)

	if ok, err := first.CorrectTitle(s, "Yesterday revised", first.TitleRevision); err != nil || !ok {
		t.Fatalf("correct title: %v, %v", ok, err)
	}
	if _, err := first.Comments().Create(s, models.CommentParams{Body: "A later reply"}); err != nil {
		t.Fatal(err)
	}
	s.PerformEnqueued(DiscussionDigest.For(first.ID))
	s.AssertNoJobEnqueued()
	want.Text = "Post: Yesterday revised\nReplies: 2"
	if got := s.Emails(); len(got) != 2 || got[1] != want {
		t.Fatalf("expected a second digest for the revised story, got %+v", got)
	}
}

func TestDiscussionDigestSkipsMissingPost(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	s.Enqueue(DiscussionDigest.For(42))
	s.PerformEnqueued(DiscussionDigest.For(42))
	s.AssertNoJobEnqueued()
	s.AssertNoEmailEnqueued()
}
