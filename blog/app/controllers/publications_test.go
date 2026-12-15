package controllers_test

import (
	"net/http"
	"strconv"
	"testing"

	"example.com/blog/app/jobs"
	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestPublishSavedDraftOnce(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author := s.LoginAccount("first")
	other := s.LoginAccount("other")
	path := routes.DraftsPath()
	const publish = "/publications"
	s.Get(publish).AssertStatus(http.StatusUnauthorized)
	s.Post(publish, apptest.Form{"draft_id": "1", "revision": "1"}).AssertStatus(http.StatusUnauthorized)
	s.As(author).Get(path).AssertNotContains("Review saved draft")
	s.Post(path, apptest.Form{"revision": "0", "title": "First", "body": "Earlier"}).AssertRedirect(path)
	id := strconv.FormatInt(apptest.Last(s, models.Drafts()).ID, 10)
	earlier := s.Get(publish).AssertStatus(http.StatusOK)
	earlier.AssertContains("Earlier")
	earlier.AssertContains(`name="revision" value="1"`)
	s.As(other).Post(path, apptest.Form{"revision": "0", "title": "Other", "body": "Untouched"}).AssertRedirect(path)
	s.Get(publish + "?author_id=" + author.ID).AssertNotContains("Earlier")
	s.Post(publish, apptest.Form{"draft_id": id, "revision": "1", "author_id": author.ID}).AssertStatus(http.StatusForbidden).AssertNotContains("Earlier")
	s.Post(publish, apptest.Form{"draft_id": id, "revision": "1", "_csrf": earlier.FormToken()}).AssertStatus(http.StatusForbidden)
	s.Get(path).AssertContains("Untouched")
	const body = "\nA <story>\n"
	s.As(author).Post(path, apptest.Form{"revision": "1", "title": "Final", "body": body}).AssertRedirect(path)
	editor := s.Get(path)
	editor.AssertContains(`href="/publications" target="_blank" rel="noopener">Review saved draft</a>`)
	editor.AssertNotContains(`action="/publications"`)
	page := s.Get(publish).AssertStatus(http.StatusOK)
	page.AssertHeader("Cache-Control", "no-store")
	page.AssertNotContains("<textarea")
	page.AssertContains(`action="/publications"`)
	page.AssertContains("Unsaved edits")
	page.AssertContains(`href="/drafts">Open editor in this tab</a>`)
	page.AssertContains("Anyone will be able to read and download this post.")
	page.AssertContains("Publish saved draft")
	page.AssertNotContains(`name="title"`)
	page.AssertNotContains(`name="body"`)
	page.AssertContains(`name="draft_id" value="` + id + `"`)
	page.AssertContains(`name="revision" value="2"`)
	page.AssertContains("<p>\nA &lt;story&gt;\n</p>")
	s.Post(publish, apptest.Form{"draft_id": id, "revision": "2", "_csrf": "wrong"}).AssertStatus(http.StatusForbidden)
	stale := s.Post(publish, apptest.Form{"draft_id": id, "revision": "1"}).AssertStatus(http.StatusConflict)
	stale.AssertHeader("Cache-Control", "no-store")
	stale.AssertNotContains("Publish saved draft")
	stale.AssertNotContains("Final")
	stale.AssertContains("changed or was already published")
	stale.AssertContains("return to the original tab")
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	response := s.Post(publish, apptest.Form{"draft_id": id, "revision": "2", "_csrf": page.FormToken(), "title": "Unsaved", "body": "Fake", "author_id": other.ID})
	post := apptest.Last(s, models.Posts())
	response.AssertRedirect(routes.PostPath(post.ID))
	if post.Title != "Final" || post.Body != body || !post.OwnedBy(author.ID) {
		t.Fatalf("published wrong post: %+v", post)
	}
	s.Post(publish, apptest.Form{"draft_id": id, "revision": "2"}).AssertStatus(http.StatusConflict)
	late := s.Post(path, apptest.Form{"revision": "2", "body": "Keep unsaved edits"}).AssertStatus(http.StatusConflict)
	late.AssertContains("Keep unsaved edits</textarea>")
	late.AssertNotContains("Last saved draft")
	empty := s.Get(path)
	empty.AssertNotContains("Final")
	empty.AssertNotContains("Review saved draft")
	empty.AssertContains(`name="revision" value="3"`)
	s.Get(publish).AssertNotContains("Publish saved draft")
	s.Post(path, apptest.Form{"revision": "3", "title": "Next", "body": "Private"}).AssertRedirect(path)
	s.Post(publish, apptest.Form{"draft_id": id, "revision": "2"}).AssertStatus(http.StatusConflict)
	s.Post(path, apptest.Form{"revision": "2", "body": "Late"}).AssertStatus(http.StatusConflict)
	s.Get(path).AssertContains("Next")
	posts, err := models.Posts().All(s)
	if err != nil || len(posts) != 1 {
		t.Fatalf("got %d posts, err %v", len(posts), err)
	}
	s.Post(routes.SignOutsPath(), nil).AssertRedirect("/")
	s.Get(routes.PostPath(post.ID)).AssertContains("A &lt;story&gt;")
	s.Get(routes.PostsPath()).AssertNotContains("Next")
}

func TestIncompleteDraftStaysPrivate(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	path := routes.DraftsPath()
	s.Post(path, apptest.Form{"revision": "0", "body": "Keep"}).AssertRedirect(path)
	id := strconv.FormatInt(apptest.Last(s, models.Drafts()).ID, 10)
	for _, revision := range []any{"", "0", "-1", "+1", []string{"1", "1"}, "9223372036854775807", apptest.File("testdata/notes.txt")} {
		s.Post("/publications", apptest.Form{"draft_id": id, "revision": revision}).AssertStatus(http.StatusBadRequest)
	}
	for _, badID := range []any{"", "0", "-1", "+1", []string{id, id}, apptest.File("testdata/notes.txt")} {
		s.Post("/publications", apptest.Form{"draft_id": badID, "revision": "1"}).AssertStatus(http.StatusBadRequest)
	}
	s.Post("/publications?draft_id="+id, apptest.Form{"revision": "1"}).AssertStatus(http.StatusBadRequest)
	s.Post("/publications?revision=1", apptest.Form{"draft_id": id}).AssertStatus(http.StatusBadRequest)
	review := s.Get("/publications")
	review.AssertNotContains("Publish saved draft")
	review.AssertContains("A title and body are required.")
	review.AssertContains("return to the original tab")
	rejected := s.Post("/publications", apptest.Form{"draft_id": id, "revision": "1"}).AssertStatus(http.StatusUnprocessableEntity)
	rejected.AssertContains("A title and body are required.")
	rejected.AssertContains("return to the original tab")
	page := s.Get(path)
	page.AssertContains("Keep")
	page.AssertContains(`name="revision" value="1"`)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
}

func TestPublicationRollsBackOnFailedInsert(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	existing := s.Fixtures().Post("first")
	// Force an actual INSERT error after the draft has been cleared.
	if _, err := s.DB().ExecContext(s, "CREATE UNIQUE INDEX reject_duplicate_title ON posts (title)"); err != nil {
		t.Fatal(err)
	}
	path := routes.DraftsPath()
	s.Post(path, apptest.Form{"revision": "0", "title": existing.Title, "body": "Still private"}).AssertRedirect(path)
	draft := apptest.Last(s, models.Drafts())
	form := apptest.Form{"draft_id": strconv.FormatInt(draft.ID, 10), "revision": "1"}
	s.Post("/publications", form).AssertStatus(http.StatusInternalServerError)
	if got := apptest.Last(s, models.Drafts()); got != draft {
		t.Fatalf("failed publication changed draft: %+v", got)
	}
	if _, err := s.DB().ExecContext(s, "DROP INDEX reject_duplicate_title"); err != nil {
		t.Fatal(err)
	}
	retry := s.Post("/publications", form)
	post := apptest.Last(s, models.Posts())
	retry.AssertRedirect(routes.PostPath(post.ID))
	if post.Body != draft.Body {
		t.Fatalf("retry did not publish saved body: %+v", post)
	}
}

func TestPublicationDigest(t *testing.T) {
	for _, trigger := range []string{"", "drain", "@daily", "publication"} {
		t.Run(trigger, func(t *testing.T) {
			t.Setenv("BLOG_DIGEST_CRON", trigger)
			s := apptest.New(t)
			s.As(s.LoginAccount("first"))
			edit, review := routes.DraftsPath(), routes.PublicationsPath()
			s.Post(edit, apptest.Form{"revision": "0", "body": "Private"}).AssertRedirect(edit)
			id := strconv.FormatInt(apptest.Last(s, models.Drafts()).ID, 10)
			s.Post(review, apptest.Form{"draft_id": id, "revision": "1"}).AssertStatus(http.StatusUnprocessableEntity)
			s.AssertNoJobEnqueued()

			s.Post(edit, apptest.Form{"revision": "1", "title": "Reviewed", "body": "Public"}).AssertRedirect(edit)
			form := apptest.Form{"draft_id": id, "revision": "2", "_csrf": s.Get(review).FormToken()}
			s.Post(review, form).AssertStatus(http.StatusSeeOther)
			s.Post(review, form).AssertStatus(http.StatusConflict)
			s.AssertNoEmailEnqueued()
			if trigger != "publication" {
				s.AssertNoJobEnqueued()
				return
			}
			s.AssertJobEnqueued(jobs.EditorDigest)

			// The worker sees activity committed after publication, too.
			s.Post(routes.PostsPath(), apptest.Form{"title": "Later", "body": "Direct post"}).AssertStatus(http.StatusSeeOther)
			worker, acceptsNew, err := jobs.EditorDigest.RegisteredWorker(jobs.Schedules()...)
			if err != nil {
				t.Fatal(err)
			}
			if !acceptsNew {
				t.Fatal("publication must accept new digest jobs")
			}
			s.PerformEnqueued(worker)
			s.AssertNoJobEnqueued()
			s.AssertEmailEnqueued(mailers.EditorDigest(models.Activity{Posts: 2, LatestTitle: "Later"}))
		})
	}
}

func TestPublicationRollsBackWhenDigestRejected(t *testing.T) {
	t.Setenv("BLOG_DIGEST_CRON", "publication")
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	path := routes.DraftsPath()
	s.Post(path, apptest.Form{"revision": "0", "title": "Draft", "body": "Still private"}).AssertRedirect(path)
	draft := apptest.Last(s, models.Drafts())
	s.FailJobEnqueues()
	s.Post(routes.PublicationsPath(), apptest.Form{"draft_id": strconv.FormatInt(draft.ID, 10), "revision": "1"}).AssertStatus(http.StatusInternalServerError)
	s.AssertNoJobEnqueued()
	s.AssertNoEmailEnqueued()
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	if got := apptest.Last(s, models.Drafts()); got != draft {
		t.Fatal("rejected digest changed the draft")
	}
}
