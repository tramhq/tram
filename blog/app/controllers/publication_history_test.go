package controllers_test

import (
	"net/http"
	"strconv"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestOldReviewAfterRestoringTheSameText(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	s.As(author)
	edit, review := routes.DraftsPath(), routes.PublicationsPath()
	save := func(revision, body string) {
		t.Helper()
		s.Post(edit, apptest.Form{"revision": revision, "title": "River", "body": body}).AssertRedirect(edit)
	}
	save("0", "Original")
	id := strconv.FormatInt(apptest.Last(s, models.Drafts()).ID, 10)
	original := apptest.Form{"draft_id": id, "revision": "1", "_csrf": s.Get(review).FormToken()}
	save("1", "Alternative")
	save("2", "Original")
	// Matching text is insufficient. The author must be able to withdraw
	// a review by saving a new revision, even if the words later match.
	s.Post(review, original).AssertStatus(http.StatusConflict)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	current := apptest.Form{"draft_id": id, "revision": "3", "_csrf": s.Get(review).FormToken()}
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.Post(review, current).AssertStatus(http.StatusUnauthorized)
	s.As(author).Post(review, current).AssertStatus(http.StatusForbidden)
	s.Get(edit).AssertContains("Original")
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	current["_csrf"] = s.Get(review).FormToken()
	s.Post(review, current).AssertStatus(http.StatusSeeOther)
	s.Post(review, current).AssertStatus(http.StatusConflict)
	posts, err := models.Posts().All(s)
	if err != nil || len(posts) != 1 || posts[0].Body != "Original" {
		t.Fatalf("expected one publication after fresh review: %v", err)
	}
}
