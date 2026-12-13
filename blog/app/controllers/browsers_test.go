package controllers_test

import (
	"net/http"
	"testing"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestReaderRepliesAfterAuthorReopens(t *testing.T) {
	t.Parallel()
	author := apptest.New(t)
	owner := author.LoginAccount("first")
	author.As(owner)
	reader := author.NewBrowser()
	reader.Get(routes.SessionsPath()).AssertNotContains("Signed in as")
	visitor := reader.LoginAccount("other")
	reader.As(visitor)
	checkAccounts := func() {
		t.Helper()
		author.Get(routes.SessionsPath()).AssertContains("Signed in as " + owner.Email)
		reader.Get(routes.SessionsPath()).AssertContains("Signed in as " + visitor.Email)
	}
	checkAccounts()

	post, err := models.Posts().Create(author, models.PostParams{
		AuthorID: owner.ID, Title: "A walking tour", Body: "Along the coast",
	})
	if err != nil {
		t.Fatal(err)
	}
	page := routes.PostPath(post.ID)
	comments := routes.PostCommentsPath(post.ID)
	settings := routes.PostReplySettingsPath(post.ID)
	reader.Get(page).AssertContains("Add comment")
	reader.Post(settings, apptest.Form{"closed": "true"}).AssertStatus(http.StatusForbidden)
	const draft = "Where does the trail start?"
	reply := apptest.Form{"body": draft}

	author.Post(settings, apptest.Form{"closed": "true"}).AssertRedirect(page)
	closed := reader.Post(comments, reply).AssertStatus(http.StatusConflict)
	closed.AssertContains("Replies are closed.")
	closed.AssertContains(draft + "</textarea>")
	replies, err := post.Comments().All(author)
	if err != nil || len(replies) != 0 {
		t.Fatalf("want no replies while closed, got %v, %v", replies, err)
	}
	author.AssertNoEmailEnqueued()
	checkAccounts()

	author.Post(settings, apptest.Form{"closed": "false"}).AssertRedirect(page)
	reader.Get(page).AssertContains(`action="` + comments + `"`)
	reader.Post(comments, reply).AssertRedirect(page)
	replies, err = post.Comments().All(author)
	if err != nil || len(replies) != 1 || replies[0].Body != draft {
		t.Fatalf("want only the reader's draft after reopening, got %v, %v", replies, err)
	}
	author.AssertEmailEnqueued(mailers.CommentNotification(post, replies[0]))
	checkAccounts()
}

func TestSameAccountInTwoBrowsers(t *testing.T) {
	t.Parallel()
	desktop := apptest.New(t)
	phone := desktop.NewBrowser()
	account := desktop.LoginAccount("first")
	desktop.As(account)
	phone.As(account)
	token := desktop.Get(routes.PostsPath()).FormToken()
	phone.Post(routes.SignOutsPath(), apptest.Form{"_csrf": token}).AssertStatus(http.StatusForbidden)
	phone.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	phone.Get(routes.SessionsPath()).AssertNotContains(account.Email)
	desktop.Get(routes.SessionsPath()).AssertContains(account.Email)
	desktop.Post(routes.SignOutsPath(), apptest.Form{"_csrf": token}).AssertRedirect("/")
}
