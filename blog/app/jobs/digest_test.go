package jobs_test

import (
	"testing"

	"example.com/blog/app/jobs"
	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/mail"
)

func publishPost(t *testing.T, s *apptest.Session) models.Post {
	t.Helper()
	post, err := models.Posts().Create(s, models.PostParams{Title: "Yesterday", Body: "An earlier post"})
	if err != nil {
		t.Fatal(err)
	}
	return post
}

func TestEditorDigest(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	post := publishPost(t, s)
	if _, err := post.Comments().Create(s, models.CommentParams{Body: "A reply"}); err != nil {
		t.Fatal(err)
	}
	s.Enqueue(jobs.EditorDigest)
	s.AssertJobEnqueued(jobs.EditorDigest)
	s.AssertNoEmailEnqueued()

	const title = "A café <opening> & 50% off"
	if _, err := models.Posts().Create(s, models.PostParams{Title: title, Body: "Today"}); err != nil {
		t.Fatal(err)
	}
	s.PerformEnqueued(jobs.EditorDigest)
	s.AssertNoJobEnqueued()
	s.AssertEmailEnqueued(mail.Message{
		From:    "journal@example.test",
		To:      "editor@example.test",
		Subject: "Tram Journal activity",
		Text:    "Posts: 2\nReplies: 1\n\nLatest post: " + title,
	})
}

func TestEditorDigestSkipsEmptyJournal(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	s.Enqueue(jobs.EditorDigest)
	s.PerformEnqueued(jobs.EditorDigest)
	s.AssertNoJobEnqueued()
	s.AssertNoEmailEnqueued()
}

func TestEditorDigestWithLegacyTitle(t *testing.T) {
	// Only SQLite allowed these bytes in posts before text validation.
	t.Setenv("TRAM_TEST_POSTGRES_URL", "")
	s := testdb.New(t)
	post := publishPost(t, s)
	const title = "Montréal\x00to\xff東京"
	if _, err := s.DB().ExecContext(s, "UPDATE posts SET title = $1 WHERE id = $2", title, post.ID); err != nil {
		t.Fatal(err)
	}

	s.Enqueue(jobs.EditorDigest)
	s.PerformEnqueued(jobs.EditorDigest)
	s.AssertNoJobEnqueued()
	s.AssertEmailEnqueued(mail.Message{
		From:    "journal@example.test",
		To:      "editor@example.test",
		Subject: "Tram Journal activity",
		Text:    "Posts: 1\nReplies: 0\n\nLatest post: Montréal\uFFFDto\uFFFD東京",
	})
	if stored, err := models.Posts().Find(s, post.ID); err != nil || stored.Title != title {
		t.Fatalf("legacy title changed: %q, %v", stored.Title, err)
	}
}
