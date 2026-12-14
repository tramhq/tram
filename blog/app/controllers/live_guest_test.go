package controllers_test

import (
	"strings"
	"testing"

	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestGuestReplyDelivery(t *testing.T) {
	t.Parallel()
	save := func(watching bool) int64 {
		t.Helper()
		s := apptest.NewWithSQLCounts(t)
		unrelated := s.Fixtures().Comment("first")
		post := s.Fixtures().Post("other")
		path := routes.PostCommentsPath(post.ID)
		form := apptest.Form{"body": "Walk & talk", "reply_id": replyID(t, s.Get(path).Body())}

		var next func() string
		target := `target="` + post.RepliesID() + `"`
		if watching {
			next = s.OpenPublicStream(path)
			initial := next()
			if !strings.Contains(initial, target) || !strings.Contains(initial, "No comments yet.") ||
				strings.Contains(initial, unrelated.Body) || strings.Contains(initial, "Walk &amp; talk") {
				t.Fatal("expected the empty discussion for this post")
			}
		}

		return s.CountSQLCalls(func() {
			s.Post(path, form).AssertRedirect(routes.PostPath(post.ID))
			if watching {
				update := next()
				if !strings.Contains(update, target) || strings.Count(update, "Walk &amp; talk") != 1 ||
					strings.Contains(update, unrelated.Body) || strings.Contains(update, "No comments yet.") {
					t.Fatal("expected only the new reply on this post")
				}
			}
		})
	}

	alone, live := save(false), save(true)
	t.Logf("SQL calls without a reader: %d, through delivery: %d", alone, live)
	// With no concurrent edits, one reader needs at most a revision read,
	// the reply page, a revision check and an attachment lookup.
	if extra := live - alone; extra <= 0 || extra > 4 {
		t.Errorf("one reader added %d SQL calls, want 1 to 4", extra)
	}
}
