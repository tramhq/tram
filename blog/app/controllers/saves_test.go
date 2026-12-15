package controllers_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestPrivateSavedPosts(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	author, reader := s.LoginAccount("first"), s.LoginAccount("other")
	post, err := models.Posts().Create(s, models.PostParams{
		AuthorID: author.ID, Title: "A long walk", Body: "Story",
	})
	if err != nil {
		t.Fatal(err)
	}
	page := routes.PostPath(post.ID)
	path := routes.PostSavesPath(post.ID)
	s.Get(page).AssertNotContains(path)
	s.Get("/posts").AssertNotContains("/bookmarks")
	s.Get("/bookmarks").AssertStatus(http.StatusUnauthorized).AssertHeader("Cache-Control", "no-store")
	s.Get(path).AssertStatus(http.StatusUnauthorized)
	s.Post(path, apptest.Form{"saved": "true"}).AssertStatus(http.StatusUnauthorized)

	story := s.As(reader).Get(page)
	story.AssertContains(`href="` + path + `"`)
	story.AssertNotContains(`name="_csrf"`)
	save := s.Get(path)
	save.AssertHeader("Cache-Control", "no-store")
	save.AssertContains(`action="` + path + `"`)
	save.AssertContains(`<input type="hidden" name="saved" value="true">`)
	save.AssertContains(`<button>Save for later</button>`)
	s.Get("/bookmarks").AssertNotContains(post.Title)
	form := apptest.Form{"saved": "true", "reader_id": author.ID, "_csrf": save.FormToken()}
	s.Post(path, form).AssertRedirect("/bookmarks")
	s.Post(path, form).AssertRedirect("/bookmarks")
	s.As(author).Get("/bookmarks?reader_id=" + reader.ID).AssertNotContains(post.Title)
	s.Get(path).AssertContains("Save for later")
	s.Post(path, form).AssertStatus(http.StatusForbidden)
	s.Post(path, apptest.Form{"saved": "true"}).AssertRedirect("/bookmarks")
	s.Post(routes.PostCorrectionsPath(post.ID), apptest.Form{"title": "Longer <walk>", "revision": "0"}).AssertRedirect(page)

	list := s.As(reader).Get("/bookmarks")
	list.AssertHeader("Cache-Control", "no-store")
	list.AssertContains(`href="` + page + `">Longer &lt;walk&gt;</a>`)
	list.AssertContains(`href="` + path + `"`)
	list.AssertNotContains("New post")
	list.AssertContains(`action="` + routes.SignOutsPath() + `"`)
	list.AssertNotContains(post.Title)
	remove := s.Get(path)
	remove.AssertContains(`action="` + path + `"`)
	remove.AssertContains(`<input type="hidden" name="saved" value="false">`)
	remove.AssertContains(`<button>Remove from saved posts</button>`)
	form = apptest.Form{"saved": "false", "_csrf": remove.FormToken()}
	s.Post(path, form).AssertRedirect("/bookmarks")
	s.Post(path, form).AssertRedirect("/bookmarks")
	s.Get("/bookmarks").AssertContains("No saved posts yet.")
	s.Get(path).AssertContains("Save for later")
	s.As(author).Get("/bookmarks").AssertContains("Longer &lt;walk&gt;")
}

func TestSaveRequiresExplicitChoice(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post := s.Fixtures().Post("first")
	path := routes.PostSavesPath(post.ID)
	s.As(s.LoginAccount("first")).Post(path, apptest.Form{"saved": "true", "_csrf": "bad"}).AssertStatus(http.StatusForbidden)
	for _, invalid := range []any{"", "1", "on", "TRUE", []string{"true", "false"}, apptest.File("testdata/notes.txt")} {
		s.Post(path, apptest.Form{"saved": invalid}).AssertStatus(http.StatusBadRequest)
	}
	s.Post(path+"?saved=true", nil).AssertStatus(http.StatusBadRequest)
	s.Post(routes.PostSavesPath(post.ID+100), apptest.Form{"saved": "true"}).AssertStatus(http.StatusNotFound)
	s.Get("/bookmarks").AssertContains("No saved posts yet.")
	for _, query := range []string{"q=x&q=y", "q=%00", "before=0", "before=1&before=2"} {
		s.Get("/bookmarks?" + query).AssertStatus(http.StatusBadRequest)
	}
}

func TestSearchSavedPosts(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	save := func(title string) models.Post {
		t.Helper()
		post, err := models.Posts().Create(s, models.PostParams{Title: title, Body: "Story"})
		if err != nil {
			t.Fatal(err)
		}
		s.Post(routes.PostSavesPath(post.ID), apptest.Form{"saved": "true"}).AssertRedirect("/bookmarks")
		return post
	}
	old := save("First published A+B")
	first := save("First saved A+B")
	if err := first.SetSaved(s, s.LoginAccount("other").ID, true); err != nil {
		t.Fatal(err)
	}
	boundary := save("Boundary A+B")
	bookmark, err := boundary.Bookmarks().Last(s)
	if err != nil || bookmark.ID == boundary.ID {
		t.Fatalf("need distinct bookmark and post IDs: %v, %v", bookmark, err)
	}
	for i := range 18 {
		save(fmt.Sprintf("Entry %d A+B", i))
	}
	save("Unrelated a+b")
	s.Post(routes.PostSavesPath(old.ID), apptest.Form{"saved": "false"}).AssertRedirect("/bookmarks")
	s.Post(routes.PostSavesPath(old.ID), apptest.Form{"saved": "true"}).AssertRedirect("/bookmarks")
	s.Post(routes.PostSavesPath(first.ID), apptest.Form{"saved": "true"}).AssertRedirect("/bookmarks")

	for _, path := range []string{"/posts", "/my_posts"} {
		page := s.Get(path + "?q=A%2BB")
		page.AssertContains(`href="/bookmarks?q=A%2BB">Saved posts</a>`)
		page.AssertNotContains(`id="saved-refresh"`)
	}
	list := s.Get("/bookmarks?q=A%2BB")
	list.AssertContains(`Results for “<bdi>A&#43;B</bdi>”`)
	list.AssertContains(`<button type="button" id="saved-refresh" hidden>Refresh results</button>`)
	list.AssertContains(`href="` + routes.PostPath(old.ID) + `"`)
	list.AssertContains(`href="` + routes.PostPath(boundary.ID) + `"`)
	list.AssertNotContains(`href="` + routes.PostPath(first.ID) + `"`)
	list.AssertNotContains("Unrelated")
	list.AssertContains(fmt.Sprintf(`href="/bookmarks?before=%d&amp;q=A%%2BB"`, bookmark.ID))
	older := fmt.Sprintf("/bookmarks?before=%d&q=A%%2BB", bookmark.ID)
	checkOlder := func() {
		t.Helper()
		last := s.Get(older)
		last.AssertContains(`href="` + routes.PostPath(first.ID) + `"`)
		last.AssertNotContains(`href="` + routes.PostPath(boundary.ID) + `"`)
		last.AssertNotContains("Entry ")
		last.AssertNotContains(old.Title)
		last.AssertContains(`href="/bookmarks?q=A%2BB">Latest`)
	}
	checkOlder()
	for _, state := range []string{"false", "true"} {
		s.Post(routes.PostSavesPath(boundary.ID), apptest.Form{"saved": state}).AssertRedirect("/bookmarks")
		checkOlder()
	}
}

func TestOlderLinkAfterClearingSavedPosts(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	var posts [21]models.Post
	for i := range posts {
		post, err := models.Posts().Create(s, models.PostParams{Title: fmt.Sprintf("Story %d", i), Body: "Story"})
		if err != nil {
			t.Fatal(err)
		}
		posts[i] = post
		s.Post(routes.PostSavesPath(post.ID), apptest.Form{"saved": "true"}).AssertRedirect("/bookmarks")
	}
	boundary, err := posts[1].Bookmarks().Last(s)
	if err != nil {
		t.Fatal(err)
	}
	older := fmt.Sprintf("/bookmarks?before=%d", boundary.ID)
	s.Get("/bookmarks").AssertContains(`href="` + older + `">Older posts</a>`)
	s.Get(older).AssertContains(posts[0].Title)

	for _, post := range posts {
		s.Post(routes.PostSavesPath(post.ID), apptest.Form{"saved": "false"}).AssertRedirect("/bookmarks")
	}
	s.Get("/bookmarks").AssertContains("No saved posts yet.")
	newest := posts[20]
	s.Post(routes.PostSavesPath(newest.ID), apptest.Form{"saved": "true"}).AssertRedirect("/bookmarks")
	s.Get("/bookmarks").AssertContains(newest.Title)
	last := s.Get(older)
	last.AssertNotContains(newest.Title)
	last.AssertContains("No older posts.")
}

func TestSavedPostsOpenForReplies(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	reader, author := s.LoginAccount("first"), s.LoginAccount("other")
	const path = "/bookmarks?replies=open"
	s.Get(path).AssertStatus(http.StatusUnauthorized)
	post, err := models.Posts().Create(s, models.PostParams{
		Title: "Discussion", Body: "Story", AuthorID: author.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.As(reader).Post(routes.PostSavesPath(post.ID), apptest.Form{"saved": "true"}).AssertRedirect("/bookmarks")
	s.Get(path).AssertContains(post.Title)

	settings := routes.PostReplySettingsPath(post.ID)
	s.As(author).Post(settings, apptest.Form{"closed": "true"}).AssertRedirect(routes.PostPath(post.ID))
	empty := s.As(reader).Get(path)
	empty.AssertNotContains(post.Title)
	empty.AssertContains("No matching posts.")
	s.Get("/bookmarks").AssertContains(post.Title)
	s.As(author).Post(settings, apptest.Form{"closed": "false"}).AssertRedirect(routes.PostPath(post.ID))
	s.As(reader).Get(path).AssertContains(post.Title)
	for _, query := range []string{"replies=", "replies=other", "replies=open&replies=open"} {
		s.Get("/bookmarks?" + query).AssertStatus(http.StatusBadRequest)
	}
}

func TestSearchSavedPostsOpenForReplies(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	reader, author := s.LoginAccount("first"), s.LoginAccount("other")
	save := func(readerID, title string, closed bool) models.Post {
		t.Helper()
		post, err := models.Posts().Create(s, models.PostParams{
			Title: title, Body: "Story", AuthorID: author.ID, RepliesClosed: closed,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := post.SetSaved(s, readerID, true); err != nil {
			t.Fatal(err)
		}
		return post
	}
	first := save(reader.ID, "First A+B", false)
	if err := first.SetSaved(s, author.ID, true); err != nil {
		t.Fatal(err)
	}
	private := save(author.ID, "Private A+B", false)
	s.As(author).Get("/bookmarks?q=A%2BB&replies=open").AssertContains(routes.PostPath(private.ID) + `"`)
	s.As(reader)
	boundary := save(reader.ID, "Boundary A+B", false)
	bookmark, err := boundary.Bookmarks().Last(s)
	if err != nil || bookmark.ID == boundary.ID {
		t.Fatalf("need distinct bookmark and post IDs: %v, %v", bookmark, err)
	}
	for i := range 19 {
		save(reader.ID, fmt.Sprintf("Entry %d A+B", i), false)
	}
	save(reader.ID, "Other a+b", false)
	save(reader.ID, "Locked A+B", true)
	all := s.Get("/bookmarks?q=A%2BB")
	all.AssertContains("Locked")
	all.AssertContains(`href="/bookmarks?q=A%2BB&amp;replies=open"`)
	list := s.Get("/bookmarks?q=A%2BB&replies=open")
	list.AssertHeader("Cache-Control", "no-store")
	list.AssertContains(routes.PostPath(boundary.ID) + `"`)
	list.AssertNotContains("Locked")
	list.AssertNotContains("Other a")
	list.AssertNotContains(routes.PostPath(private.ID) + `"`)
	list.AssertContains(`name="replies" value="open"`)
	list.AssertContains(`href="/bookmarks?replies=open">Clear search`)
	list.AssertContains(`href="/posts?q=A%2BB">All posts`)
	list.AssertContains(`href="/my_posts?q=A%2BB">My posts`)
	list.AssertContains(fmt.Sprintf(`href="/bookmarks?before=%d&amp;q=A%%2BB&amp;replies=open"`, bookmark.ID))
	last := s.Get(fmt.Sprintf("/bookmarks?before=%d&q=A%%2BB&replies=open", bookmark.ID))
	last.AssertContains(routes.PostPath(first.ID) + `"`)
	last.AssertNotContains(routes.PostPath(private.ID) + `"`)
	last.AssertNotContains(routes.PostPath(boundary.ID) + `"`)
	last.AssertContains(`href="/bookmarks?q=A%2BB&amp;replies=open">Latest`)
	last.AssertContains(`href="/bookmarks?q=A%2BB">Show all saved posts`)
}

func TestSavedPostsSQLCalls(t *testing.T) {
	t.Parallel()
	s := apptest.NewWithSQLCounts(t)
	reader := s.LoginAccount("first")
	browser := s.NewBrowser().As(reader)
	posts := []models.Post{s.Fixtures().Post("first")}
	if browser.Fixtures().Post("first").ID != posts[0].ID {
		t.Fatal("browsers must share the named post")
	}
	if err := posts[0].SetSaved(s, reader.ID, true); err != nil {
		t.Fatal(err)
	}
	closed, err := models.Posts().Create(s, models.PostParams{Title: "Locked story", Body: "Journal", RepliesClosed: true})
	if err != nil {
		t.Fatal(err)
	}
	check := func(path string) {
		t.Helper()
		page := browser.Get(path)
		if got := strings.Count(page.Body(), "<article>"); got != len(posts) {
			t.Fatalf("%s got %d articles, want %d", path, got, len(posts))
		}
		for _, post := range posts {
			page.AssertContains(`href="` + routes.PostPath(post.ID) + `">` + post.Title + `</a>`)
		}
		// One session lookup and one page of saved posts, regardless of size.
		if got := page.SQLCalls(); got != 2 {
			t.Errorf("%s got %d SQL calls with list size %d, want 2", path, got, len(posts))
		}
	}
	checkBoth := func() {
		t.Helper()
		check(routes.BookmarksPath())
		// The newest save must be filtered out before paging.
		if err := closed.SetSaved(s, reader.ID, true); err != nil {
			t.Fatal(err)
		}
		check(routes.BookmarksPath() + "?replies=open")
		if err := closed.SetSaved(s, reader.ID, false); err != nil {
			t.Fatal(err)
		}
	}
	checkBoth()
	for len(posts) < 20 {
		post, err := models.Posts().Create(s, models.PostParams{Title: fmt.Sprintf("Story %d", len(posts)+1), Body: "Journal"})
		if err != nil {
			t.Fatal(err)
		}
		if err := post.SetSaved(s, reader.ID, true); err != nil {
			t.Fatal(err)
		}
		posts = append(posts, post)
	}
	checkBoth()
}

func TestSaveWithdrawnPost(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post, err := models.Posts().Create(s, models.PostParams{
		AuthorID: s.LoginAccount("first").ID, Title: "A long walk", Body: "Story",
	})
	if err != nil {
		t.Fatal(err)
	}
	reader := s.LoginAccount("other")
	path := routes.PostSavesPath(post.ID)
	form := s.As(reader).Get(path)
	form.AssertContains("Save for later")
	token := form.FormToken()

	// Withdraw the post while the reader still has the form open.
	if _, err := s.DB().ExecContext(s, "DELETE FROM posts WHERE id = $1", post.ID); err != nil {
		t.Fatal(err)
	}
	missing := s.Post(path, apptest.Form{"saved": "true", "_csrf": token}).AssertStatus(http.StatusNotFound)
	if saved, err := post.SavedBy(s, reader.ID); err != nil || saved {
		t.Fatalf("saved = %v, error = %v", saved, err)
	}
	missing.AssertHeader("Cache-Control", "no-store")
	missing.AssertHeader("Content-Type", "text/html; charset=utf-8")
	missing.AssertHeader("X-Content-Type-Options", "nosniff")
	missing.AssertContains("This post is unavailable.")
	missing.AssertContains(`href="` + routes.PostsPath() + `">All posts</a>`)
	for _, link := range []string{path, routes.PostPath(post.ID), "/posts/old-slug"} {
		s.Get(link).AssertStatus(http.StatusNotFound).AssertBody(missing.Body())
	}

	for _, link := range []string{routes.PostAttachmentsPath(post.ID), "/2024/02/posts/99999.md", "/no/such/path"} {
		s.Get(link).AssertStatus(http.StatusNotFound).AssertBody("404 page not found\n")
	}
	s.Post(routes.PostPath(post.ID), nil).AssertStatus(http.StatusMethodNotAllowed)
}
