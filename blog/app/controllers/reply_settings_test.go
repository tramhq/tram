package controllers_test

import (
	"fmt"
	"net/http"
	"testing"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestCloseAndReopenReplies(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	post, err := models.Posts().Create(s, models.PostParams{
		AuthorID: author.ID, Title: "An old post", Body: "A walking tour",
	})
	if err != nil {
		t.Fatal(err)
	}
	original, err := post.Comments().Create(s, models.CommentParams{Body: "An older reply"})
	if err != nil {
		t.Fatal(err)
	}

	page := routes.PostPath(post.ID)
	comments := routes.PostCommentsPath(post.ID)
	settings := routes.PostReplySettingsPath(post.ID)
	open := s.Get(page)
	open.AssertContains("Add comment")
	id := replyID(t, open.Body())
	s.As(author).Get(page).AssertContains(`href="` + settings + `"`)
	closePage := s.Get(settings)
	closePage.AssertHeader("Cache-Control", "no-store")
	closePage.AssertContains(`action="` + settings + `"`)
	closePage.AssertContains(`<input type="hidden" name="closed" value="true">`)
	closePage.AssertContains(`<button>Close replies</button>`)
	closeForm := apptest.Form{"closed": "true", "_csrf": closePage.FormToken()}
	s.Post(settings, closeForm).AssertRedirect(page)
	// Retrying the same request must leave the discussion closed.
	s.Post(settings, closeForm).AssertRedirect(page)
	post.Title = "A corrected title"
	s.Post(routes.PostCorrectionsPath(post.ID), apptest.Form{"title": post.Title, "revision": "0"}).AssertRedirect(page)
	s.Get(page).AssertContains("<h1>A corrected title</h1>")
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	for _, path := range []string{page, comments} {
		closed := s.Get(path)
		closed.AssertContains(original.Body)
		closed.AssertContains("Replies are closed.")
		closed.AssertNotContains("Add comment")
		closed.AssertNotContains(`action="` + comments + `"`)
		closed.AssertContains(`<textarea data-tram-draft name="body" readonly`)
	}

	const draft = "A late </textarea><script>alert(1)</script> & more"
	form := apptest.Form{"body": draft, "closed": "false", "reply_id": id}
	rejected := s.Post(comments, form).AssertStatus(http.StatusConflict)
	rejected.AssertHeader("Cache-Control", "no-store")
	rejected.AssertContains(`<turbo-frame id="comments"`)
	rejected.AssertContains(original.Body)
	rejected.AssertContains("Replies are closed.")
	rejected.AssertContains("A late &lt;/textarea&gt;&lt;script&gt;alert(1)&lt;/script&gt; &amp; more")
	rejected.AssertNotContains(draft)
	rejected.AssertNotContains("Add comment")
	rejected.AssertContains("Copy it before leaving this page.")
	s.Get(page).AssertNotContains("A late")
	s.Post(comments, apptest.Form{"body": "hidden\x00text"}).
		AssertStatus(http.StatusUnprocessableEntity).AssertNotContains("hidden")
	s.Post(comments, apptest.Form{"body": "\nFirst\nSecond"}).
		AssertStatus(http.StatusConflict).AssertContains("\n\nFirst\nSecond</textarea>")
	replies, err := post.Comments().All(s)
	if err != nil || len(replies) != 1 || replies[0].ID != original.ID {
		t.Fatalf("replies after stale submission = %v, %v", replies, err)
	}
	s.AssertNoEmailEnqueued()

	reopen := s.As(author).Get(settings)
	reopen.AssertContains(`action="` + settings + `"`)
	reopen.AssertContains(`<input type="hidden" name="closed" value="false">`)
	reopen.AssertContains(`<button>Reopen replies</button>`)
	s.Post(settings, apptest.Form{"closed": "false", "_csrf": reopen.FormToken()}).AssertRedirect(page)
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.Get(page).AssertContains("Add comment")
	s.Post(comments, form).AssertRedirect(page)
	s.AssertEmailEnqueued(mailers.CommentNotification(post, apptest.Last(s, post.Comments())))
}

func TestManageRepliesTotal(t *testing.T) {
	t.Parallel()
	s := apptest.NewWithSQLCounts(t)
	s.Fixtures().Comment("first") // A reply to another post.
	author := s.LoginAccount("first")
	post, err := models.Posts().Create(s, models.PostParams{
		AuthorID: author.ID, Title: "Morning", Body: "A walking tour",
	})
	if err != nil {
		t.Fatal(err)
	}
	s.As(author)
	settings := routes.PostReplySettingsPath(post.ID)
	check := func(title string, total int, action string) {
		t.Helper()
		page := s.Get(settings).AssertStatus(http.StatusOK)
		page.AssertContains("<h1>" + title + "</h1>")
		page.AssertContains(fmt.Sprintf("<p>Total replies: %d</p>", total))
		page.AssertContains(action)
		// One session lookup and one read of the author's settings.
		if got := page.SQLCalls(); got != 2 {
			t.Errorf("got %d SQL calls with %d replies, want 2", got, total)
		}
	}
	check("Morning", 0, "Close replies")
	for range 26 {
		if _, err := post.Comments().Create(s, models.CommentParams{Body: "I was there"}); err != nil {
			t.Fatal(err)
		}
	}
	guest := s.NewBrowser()
	page, comments := routes.PostPath(post.ID), routes.PostCommentsPath(post.ID)
	for _, path := range []string{page, comments} {
		public := guest.Get(path)
		public.AssertContains("Showing the latest 25 comments.")
		public.AssertNotContains("Total replies:")
	}
	check("Morning", 26, "Close replies")

	s.Post(routes.PostCorrectionsPath(post.ID), apptest.Form{"title": "Morning & noon", "revision": "0"}).AssertRedirect(page)
	check("Morning &amp; noon", 26, "Close replies")
	guest.Post(comments, apptest.Form{"body": "One more"}).AssertRedirect(page)
	check("Morning &amp; noon", 27, "Close replies")
	s.Post(settings, apptest.Form{"closed": "true"}).AssertRedirect(page)
	check("Morning &amp; noon", 27, "Reopen replies")
}

func TestOnlyAuthorControlsReplies(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author, other := s.LoginAccount("first"), s.LoginAccount("other")
	post, err := models.Posts().Create(s, models.PostParams{
		AuthorID: author.ID, Title: "My post", Body: "A walking tour", Byline: other.Email,
	})
	if err != nil {
		t.Fatal(err)
	}
	page := routes.PostPath(post.ID)
	path := routes.PostReplySettingsPath(post.ID)
	forged := apptest.Form{"closed": "true", "author_id": author.ID}
	s.Get(page).AssertNotContains(path)
	s.Get(path).AssertStatus(http.StatusUnauthorized).AssertNotContains(`name="_csrf"`)
	s.Post(path, forged).AssertStatus(http.StatusUnauthorized)
	s.As(other).Get(page).AssertNotContains(path)
	s.Get(path).AssertStatus(http.StatusForbidden).AssertNotContains(`name="_csrf"`)
	s.Post(path, forged).AssertStatus(http.StatusForbidden)
	s.As(author).Post(path, apptest.Form{"closed": "true", "_csrf": "bad"}).AssertStatus(http.StatusForbidden)
	s.Get(routes.PostReplySettingsPath(post.ID + 1)).AssertStatus(http.StatusNotFound)
	s.Post(routes.PostReplySettingsPath(post.ID+1), forged).AssertStatus(http.StatusNotFound)
	for _, invalid := range []any{
		"", "1", "0", "TRUE", "on", []string{"true", "true"}, []string{"true", "false"},
		apptest.File("testdata/notes.txt"),
	} {
		s.Post(path, apptest.Form{"closed": invalid}).AssertStatus(http.StatusBadRequest)
	}
	s.Post(path+"?closed=true", nil).AssertStatus(http.StatusBadRequest)
	s.Get(page).AssertContains("Add comment")
	legacy := s.Fixtures().Post("first")
	s.Get(routes.PostReplySettingsPath(legacy.ID)).AssertStatus(http.StatusForbidden)
	s.Post(routes.PostReplySettingsPath(legacy.ID), forged).AssertStatus(http.StatusForbidden)
	s.Post(routes.PostCommentsPath(legacy.ID), apptest.Form{"body": "Still open"}).AssertRedirect(routes.PostPath(legacy.ID))
}

func TestReplyStateIsServerControlled(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first")).Post(routes.PostsPath(), apptest.Form{
		"title": "Old post", "body": "A day outside", "replies_closed": "true",
	})
	p := apptest.Last(s, models.Posts())
	path := routes.PostCommentsPath(p.ID)
	s.Get(path).AssertContains("Add comment")
}
