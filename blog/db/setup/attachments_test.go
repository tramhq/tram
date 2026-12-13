package setup_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestAttachmentPreventsPostDeletion(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	publish := func(account, title string) models.Post {
		t.Helper()
		author := s.LoginAccount(account)
		res := s.As(author).Post(routes.PostsPath(), apptest.Form{"title": title, "body": "From the station"})
		post := apptest.Last(s, models.Posts())
		res.AssertRedirect(routes.PostPath(post.ID))
		if !post.OwnedBy(author.ID) {
			t.Fatalf("post %d has the wrong author", post.ID)
		}
		return post
	}
	post := publish("first", "Trail")
	path := routes.PostAttachmentsPath(post.ID)
	s.Post(path, apptest.Form{
		"attachment": apptest.File("../../app/controllers/testdata/notes.txt"),
	}).AssertRedirect(routes.PostPath(post.ID))

	// A maintenance delete of the highest ID lets SQLite reuse it on the next insert.
	const remove = "DELETE FROM posts WHERE id = $1"
	if _, err := s.DB().ExecContext(s, remove, post.ID); !foreignKeyViolation(err) {
		t.Errorf("deleting attached post %d should violate a foreign key, got %v", post.ID, err)
	}

	next := publish("other", "Lake")
	s.Get(routes.PostAttachmentsPath(next.ID)).AssertStatus(http.StatusNotFound)
	if got, err := models.Posts().Find(s, post.ID); err != nil || got != post {
		t.Fatalf("original post changed: %+v, %v", got, err)
	}
	s.Get(path).AssertContains("Turn left after the footbridge.")

	result, err := s.DB().ExecContext(s, remove, next.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		t.Fatalf("deleting unattached post affected %d rows, want one: %v", n, err)
	}
}

// Check the constraint itself even when the server translates error messages.
func foreignKeyViolation(err error) bool {
	var postgres interface{ SQLState() string }
	if errors.As(err, &postgres) {
		// PostgreSQL 18 changed ON DELETE RESTRICT from 23503 to 23001.
		state := postgres.SQLState()
		return state == "23503" || state == "23001"
	}
	// SQLite implements ON DELETE RESTRICT with a trigger. Its code alone
	// would also match unrelated trigger failures.
	var sqlite interface{ Code() int }
	return errors.As(err, &sqlite) && sqlite.Code() == 1811 &&
		strings.Contains(err.Error(), "FOREIGN KEY constraint failed")
}
