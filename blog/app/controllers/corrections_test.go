package controllers_test

import (
	"math"
	"net/http"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestCorrectTitle(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	owner := s.LoginAccount("first")
	other := s.LoginAccount("other")
	post, err := models.Posts().Create(s, models.PostParams{
		Title: "Tral", Body: "From the bridge", Byline: other.Email, ReadingMinutes: 3, AuthorID: owner.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	page := routes.PostPath(post.ID)
	path := routes.PostCorrectionsPath(post.ID)
	form := apptest.Form{"title": "Trail", "revision": "0", "author_id": owner.ID, "body": "Changed", "byline": "Changed", "reading_minutes": "1"}
	guest := s.Get(page)
	guest.AssertNotContains(`name="revision"`)
	guest.AssertNotContains(path)
	s.Get(path).AssertStatus(http.StatusUnauthorized).AssertNotContains(`name="_csrf"`)
	s.Post(path, form).AssertStatus(http.StatusUnauthorized)
	reader := s.As(other).Get(page)
	reader.AssertNotContains(`name="revision"`)
	reader.AssertNotContains(path)
	s.Get(path).AssertStatus(http.StatusForbidden).AssertNotContains(`name="_csrf"`)
	s.Post(path, form).AssertStatus(http.StatusForbidden)
	s.As(owner).Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": "Lovely walk"}).AssertRedirect(page)
	before := s.Get(page)
	before.AssertContains(`href="` + path + `"`)
	before.AssertNotContains(`name="revision"`)
	uploadToken := before.FormToken()
	file := routes.PostAttachmentsPath(post.ID)
	s.Post(file, apptest.Form{"attachment": apptest.File("testdata/notes.txt")}).AssertRedirect(page)
	after := s.Get(page)
	after.AssertContains(`href="` + path + `"`)
	after.AssertNotContains(uploadToken)
	after.AssertNotContains(`name="_csrf"`)
	first := s.Get(path)
	first.AssertHeader("Cache-Control", "no-store")
	first.AssertContains("<h1>Tral</h1>")
	first.AssertContains(`action="` + path + `"`)
	first.AssertContains(`name="title" value="Tral"`)
	first.AssertContains(`name="revision" value="0"`)
	s.Post(path, apptest.Form{"title": "Forged", "revision": "0", "_csrf": "wrong"}).AssertStatus(http.StatusForbidden)
	s.Post(path+"?revision=0", apptest.Form{"title": "No revision"}).AssertStatus(http.StatusBadRequest)
	for _, rev := range []string{"", "-1", "+0", "-0", "0.0", "9223372036854775808"} {
		s.Post(path, apptest.Form{"title": "Invalid revision", "revision": rev}).AssertStatus(http.StatusBadRequest)
	}
	s.Post(path, apptest.Form{"title": "   ", "revision": "0"}).AssertStatus(http.StatusUnprocessableEntity)
	form["_csrf"] = first.FormToken()
	s.Post(path, form).AssertRedirect(page)
	s.Get(page).AssertContains("<h1>Trail</h1>")
	conflict := s.Post(path, apptest.Form{"title": "My draft", "revision": "0"}).AssertStatus(http.StatusConflict)
	conflict.AssertHeader("Cache-Control", "no-store")
	conflict.AssertContains("<h1>Trail</h1>")
	conflict.AssertContains(`name="title" value="My draft"`)
	conflict.AssertContains(`name="revision" value="1"`)

	// Another tab changes the title back. The original revision must still be stale.
	s.Post(path, apptest.Form{"title": "Tral", "revision": "1"}).AssertRedirect(page)
	stale := s.Post(path, apptest.Form{"title": "Trail <west>", "revision": "0"}).AssertStatus(http.StatusConflict)
	stale.AssertContains("<h1>Tral</h1>")
	stale.AssertContains(`role="alert"`)
	stale.AssertContains(`name="title" value="Trail &lt;west&gt;"`)
	stale.AssertContains(`name="revision" value="2"`)
	s.Get(page).AssertContains("<h1>Tral</h1>")
	s.Post(path, apptest.Form{"title": "Trail west", "revision": "2", "_csrf": stale.FormToken()}).AssertRedirect(page)
	got := apptest.Last(s, models.Posts())
	if got.ID != post.ID || got.Title != "Trail west" || got.AuthorID != post.AuthorID || got.Body != post.Body ||
		got.Byline != post.Byline || got.ReadingMinutes != post.ReadingMinutes || !got.CreatedAt.Equal(post.CreatedAt) {
		t.Fatalf("changed post: %+v", got)
	}
	s.Get(page).AssertContains("Lovely walk")
	s.Get(file).AssertContains("Turn left after the footbridge.")
}

func TestOwnerlessPostCannotBeCorrected(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post := s.Fixtures().Post("first")
	path := routes.PostCorrectionsPath(post.ID)
	author := s.LoginAccount("first")
	s.As(author).Get(routes.PostPath(post.ID)).AssertNotContains(path)
	s.Get(path).AssertStatus(http.StatusForbidden)
	s.Post(path, apptest.Form{"title": "Mine", "revision": "0", "author_id": author.ID}).AssertStatus(http.StatusForbidden)
	s.Get(routes.PostPath(post.ID)).AssertContains(post.Title)
}

func TestCorrectTitleValidation(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first")).Post(routes.PostsPath(), apptest.Form{"title": "Old", "body": "Text"})
	post := apptest.Last(s, models.Posts())
	path := routes.PostCorrectionsPath(post.ID)
	for _, title := range []string{"unsafe\x00", "unsafe\xff"} {
		page := s.Post(path, apptest.Form{"title": title, "revision": "0"}).AssertStatus(http.StatusUnprocessableEntity)
		page.AssertContains(`role="alert"`)
		page.AssertContains("valid UTF-8")
		page.AssertNotContains("unsafe")
	}
	page := s.Post(path, apptest.Form{"title": "   ", "revision": "0"}).AssertStatus(http.StatusUnprocessableEntity)
	page.AssertHeader("Cache-Control", "no-store")
	page.AssertContains("A title is required.")
	page.AssertContains(`name="title" value="   "`)
	page.AssertContains(`name="revision" value="0"`)
	s.Post(path, apptest.Form{"title": "New", "revision": "0", "_csrf": page.FormToken()}).AssertRedirect(routes.PostPath(post.ID))

	// An invalid draft from an old tab must not silently acquire the new revision.
	stale := s.Post(path, apptest.Form{"title": "", "revision": "0"}).AssertStatus(http.StatusUnprocessableEntity)
	stale.AssertContains(`name="revision" value="0"`)
	s.Post(path, apptest.Form{"title": "Draft", "revision": "0", "_csrf": stale.FormToken()}).AssertStatus(http.StatusConflict)
}

func TestCorrectTitleRejectsInvalidRevision(t *testing.T) {
	t.Parallel()
	for name, form := range map[string]apptest.Form{
		"repeated":           {"title": "New", "revision": []string{"0", "0"}},
		"multipart repeated": {"title": "New", "revision": []string{"0", "0"}, "attachment": apptest.File("testdata/notes.txt")},
		"file":               {"title": "New", "revision": apptest.File("testdata/notes.txt")},
	} {
		t.Run(name, func(t *testing.T) {
			s := apptest.New(t)
			s.As(s.LoginAccount("first")).Post(routes.PostsPath(), apptest.Form{"title": "Old", "body": "Text"})
			post := apptest.Last(s, models.Posts())
			s.Post(routes.PostCorrectionsPath(post.ID), form).AssertStatus(http.StatusBadRequest)
			got, err := models.Posts().Find(s, post.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Title != post.Title || got.TitleRevision != post.TitleRevision || !got.UpdatedAt.Equal(post.UpdatedAt) {
				t.Fatal("invalid revision changed the post")
			}
		})
	}
}

func TestCorrectTitleRevisionLimit(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	owner := s.LoginAccount("first")
	post, err := models.Posts().Create(s, models.PostParams{
		Title: "Original", Body: "Text", AuthorID: owner.ID, TitleRevision: math.MaxInt64 - 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := routes.PostCorrectionsPath(post.ID)
	draft := apptest.Form{"title": "Draft", "revision": "9223372036854775807"}
	s.As(owner).Post(path, draft).AssertStatus(http.StatusConflict)
	s.Post(path, apptest.Form{"title": "Published", "revision": "9223372036854775806"}).AssertRedirect(routes.PostPath(post.ID))
	before := apptest.Last(s, models.Posts())

	page := s.Post(path, draft).AssertStatus(http.StatusUnprocessableEntity)
	page.AssertContains("This title has reached its revision limit.")
	page.AssertContains(`name="title" value="Draft"`)
	got := apptest.Last(s, models.Posts())
	if got.Title != "Published" || got.TitleRevision != math.MaxInt64 || !got.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatal("correction at the revision limit changed the post")
	}
}
