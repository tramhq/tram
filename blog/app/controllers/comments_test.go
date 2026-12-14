package controllers_test

import (
	"net/http"
	"os"
	"strconv"
	"testing"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestCreateComment(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	post := s.Fixtures().Post("first")
	other := s.Fixtures().Post("other")

	res := s.Post(routes.PostCommentsPath(post.ID), apptest.Form{
		"body":    "Hi <script>alert(1)</script>",
		"post_id": strconv.FormatInt(other.ID, 10),
	})

	comment := apptest.Last(s, post.Comments())
	res.AssertRedirect(routes.PostPath(post.ID))
	s.AssertEmailEnqueued(mailers.CommentNotification(post, comment))
	if comment.PostID != post.ID || comment.Body != "Hi <script>alert(1)</script>" {
		t.Fatalf("unexpected associated comment: %+v", comment)
	}
	page := s.Get(routes.PostPath(post.ID))
	page.AssertContains("Hi &lt;script&gt;alert(1)&lt;/script&gt;")
	page.AssertContains(post.Published())
	page.AssertContains(comment.Published())
	s.Get(routes.PostPath(other.ID)).AssertContains("No comments yet.")
}

func TestCommentRollsBackWhenNotificationFails(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post := s.Fixtures().Post("first")
	s.FailMailEnqueues()

	id := replyID(t, s.Get(routes.PostPath(post.ID)).Body())
	s.Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": "A valid reply", "reply_id": id}).
		AssertStatus(http.StatusInternalServerError)
	s.AssertNoEmailEnqueued()
	if receipts, err := models.ReplyReceipts().All(s); err != nil || len(receipts) != 0 {
		t.Fatalf("expected no receipts after failed notification, got %d, %v", len(receipts), err)
	}
	replies, err := post.Comments().All(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(replies) != 0 {
		t.Fatalf("want no replies after failed notification, got %d", len(replies))
	}
	s.Get(routes.PostPath(post.ID)).AssertContains("No comments yet.")
}

func TestInvalidInput(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	s.Post(routes.PostsPath()+"?title=spoofed", apptest.Form{"body": "No title"}).AssertStatus(http.StatusUnprocessableEntity)
	s.Get(routes.PostsPath()).AssertContains("No posts yet.")
	s.Get(routes.PostsPath() + "/invalid").AssertStatus(http.StatusNotFound)
	s.Post(routes.PostsPath()+"/invalid/comments", apptest.Form{"body": "No parent"}).AssertStatus(http.StatusNotFound)

	post := s.Fixtures().Post("first")
	s.Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": "  "}).AssertStatus(http.StatusUnprocessableEntity)
	s.Get(routes.PostPath(post.ID)).AssertContains("No comments yet.")
	s.Get(routes.PostPath(post.ID + 1)).AssertStatus(http.StatusNotFound)
	s.Post(routes.PostCommentsPath(post.ID+1), apptest.Form{"body": "No parent"}).AssertStatus(http.StatusNotFound)
	s.AssertNoEmailEnqueued()
}

func TestDiscussion(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	s.As(s.LoginAccount("first"))
	s.Get(routes.PostsPath()).AssertContains(`name="byline"`)
	const byline = "Ada & <friends> '); DROP TABLE posts; --"
	res := s.Post(routes.PostsPath()+"?byline=spoofed", apptest.Form{
		"title": "Tram <news>", "body": "First edition", "byline": byline,
		"id": "-42", "created_at": "2001-01-01",
	})
	post := apptest.Last(s, models.Posts())
	res.AssertRedirect(routes.PostPath(post.ID))
	if post.Byline != byline || post.ID < 1 || post.CreatedAt.Year() == 2001 {
		t.Fatalf("unexpected post: %+v", post)
	}
	path := routes.PostCommentsPath(post.ID)
	s.Get(routes.PostPath(post.ID)).AssertContains(`href="` + path + `"`)
	s.Get(path).AssertContains("No comments yet.")
	s.Post(path, apptest.Form{"body": "One <reply>"}).AssertRedirect(routes.PostPath(post.ID))
	page := s.Get(path)
	page.AssertHeader("Cache-Control", "no-store")
	page.AssertContains("<title>Comments on Tram &lt;news&gt; · Tram Journal</title>")
	page.AssertContains("By Ada &amp; &lt;friends&gt;")
	page.AssertContains("One &lt;reply&gt;")
	page.AssertContains(`action="` + path + `"`)
	s.Get(routes.PostCommentsPath(post.ID + 1)).AssertStatus(http.StatusNotFound)
	s.Get("/posts/invalid/comments").AssertStatus(http.StatusNotFound)
}

func TestAlternatingDiscussions(t *testing.T) {
	t.Parallel()
	s := apptest.NewWithSQLCounts(t)
	first := s.Fixtures().Comment("first")
	other, err := s.Fixtures().Post("other").Comments().Create(s, models.CommentParams{Body: "See you soon!"})
	if err != nil {
		t.Fatal(err)
	}

	check := func(want, unrelated models.Comment, calls int64) {
		t.Helper()
		path := routes.PostCommentsPath(want.PostID)
		page := s.Get(path).AssertStatus(http.StatusOK)
		page.AssertContains(want.Body)
		page.AssertNotContains(unrelated.Body)
		if got := page.SQLCalls(); got != calls {
			t.Errorf("GET %s made %d SQL calls, want %d", path, got, calls)
		}
	}
	// A cold read also loads the replies and checks their revision again.
	check(first, other, 4)
	check(other, first, 4)
	// On a hit only the post and the revision need a read.
	check(first, other, 2)
	check(other, first, 2)
}

func TestLiveDiscussion(t *testing.T) {
	t.Parallel()
	s := apptest.New(t)
	post := s.Fixtures().Post("first")
	other := s.Fixtures().Post("other")
	path := routes.PostCommentsPath(post.ID)
	source := `<tram-stream src="` + path + `"></tram-stream>`
	target := `id="post-` + strconv.FormatInt(post.ID, 10) + `-replies"`
	for _, url := range []string{routes.PostPath(post.ID), path} {
		page := s.Get(url)
		page.AssertContains(source)
		page.AssertContains(target)
		page.AssertContains(`data-tram-revision="0"`)
		page.AssertContains(`<script type="module" src="/_tram/streams.js"></script>`)
	}
	invalid := s.Post(path, apptest.Form{"body": " "}).AssertStatus(http.StatusUnprocessableEntity)
	invalid.AssertHeader("Cache-Control", "no-store")
	invalid.AssertContains(source)
	invalid.AssertContains(target)
	invalid.AssertContains(`data-tram-revision="0"`)
	invalid.AssertContains(`role="alert"`)

	unrelated := s.Get(routes.PostPath(other.ID))
	unrelated.AssertNotContains(source)
	unrelated.AssertNotContains(target)
}

func TestNamedFixtures(t *testing.T) {
	for _, order := range []string{"parent first", "child first"} {
		t.Run(order, func(t *testing.T) {
			t.Parallel()
			s := apptest.New(t)
			s.Get(routes.PostsPath()).AssertContains("No posts yet.")
			if order == "parent first" {
				post := s.Fixtures().Post("first")
				s.Get(routes.PostPath(post.ID)).AssertContains("No comments yet.")
			}

			comment := s.Fixtures().Comment("first")
			s.AssertNoEmailEnqueued()
			post := s.Fixtures().Post("first")
			if comment.PostID != post.ID || comment.Body != "Safe travels!" || post.Title != "On the road" {
				t.Fatalf("unexpected fixtures: %+v, %+v", post, comment)
			}
			page := s.Get(routes.PostPath(post.ID))
			page.AssertContains(post.Published())
			page.AssertContains(comment.Body)
			page.AssertContains(`data-tram-revision="1"`)
			page.AssertContains(comment.Published())

			if s.Fixtures().Post("first") != post || s.Fixtures().Comment("first") != comment {
				t.Fatal("a repeated lookup returned a different record")
			}
			other := s.NewBrowser()
			if other.Fixtures().Post("first") != post || other.Fixtures().Comment("first") != comment {
				t.Fatal("another browser should see the same named records")
			}
			posts, err := models.Posts().All(s)
			if err != nil || len(posts) != 1 || posts[0].ID != post.ID {
				t.Fatalf("want only the named post, got %v, %v", posts, err)
			}
			replies, err := post.Comments().All(s)
			if err != nil || len(replies) != 1 || replies[0].ID != comment.ID {
				t.Fatalf("want only the named comment, got %v, %v", replies, err)
			}
		})
	}
}

func TestMalformedFormText(t *testing.T) {
	for name, value := range map[string]string{"NUL": "a\x00b", "bad UTF-8": "a\xffb"} {
		t.Run("post "+name, func(t *testing.T) {
			s := apptest.New(t)
			s.As(s.LoginAccount("first"))
			s.Post(routes.PostsPath(), apptest.Form{"title": value, "body": "Text"}).
				AssertStatus(http.StatusUnprocessableEntity)
			s.Get(routes.PostsPath()).AssertContains("No posts yet.")
			s.AssertNoEmailEnqueued()
		})
		t.Run("comment "+name, func(t *testing.T) {
			s := apptest.New(t)
			post := s.Fixtures().Post("first")
			s.Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": value}).
				AssertStatus(http.StatusUnprocessableEntity)
			s.Get(routes.PostPath(post.ID)).AssertContains("No comments yet.")
			s.AssertNoEmailEnqueued()
		})
	}
}

func TestReplyToLegacyPost(t *testing.T) {
	// Earlier SQLite writes could store titles that no longer pass validation.
	t.Setenv("TRAM_TEST_POSTGRES_URL", "")
	s := apptest.New(t)
	post := s.Fixtures().Post("first")
	const title = "Montréal\x00to\xff東京"
	if _, err := s.DB().ExecContext(s, "UPDATE posts SET title = $1 WHERE id = $2", title, post.ID); err != nil {
		t.Fatal(err)
	}

	const reply = "Bon voyage!\n🚋"
	s.Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": reply}).AssertRedirect(routes.PostPath(post.ID))
	comment := apptest.Last(s, post.Comments())
	if comment.Body != reply {
		t.Fatalf("got reply %q", comment.Body)
	}
	want := mailers.CommentNotification(post, comment)
	want.Text = "Montréal\uFFFDto\uFFFD東京\n\n" + reply
	s.AssertEmailEnqueued(want)
	if stored, err := models.Posts().Find(s, post.ID); err != nil || stored.Title != title {
		t.Fatalf("legacy title changed: %q, %v", stored.Title, err)
	}
}

func TestReplyDoesNotEditPost(t *testing.T) {
	for _, policy := range []string{"audit", "skip unchanged updates"} {
		t.Run(policy, func(t *testing.T) {
			t.Parallel()
			s := apptest.New(t)
			owner := s.LoginAccount("first")
			post, err := models.Posts().Create(s, models.PostParams{Title: "A walk", Body: "By the sea", AuthorID: owner.ID})
			if err != nil {
				t.Fatal(err)
			}
			exec := func(query string) {
				t.Helper()
				if _, err := s.DB().ExecContext(s, query); err != nil {
					t.Fatal(err)
				}
			}
			exec("CREATE TABLE post_edits (edited INTEGER)")
			if os.Getenv("TRAM_TEST_POSTGRES_URL") != "" {
				// Even a zero-row UPDATE fires a statement trigger.
				exec(`CREATE FUNCTION log_edit() RETURNS trigger AS $$
					BEGIN INSERT INTO post_edits VALUES (1); RETURN NULL; END;
					$$ LANGUAGE plpgsql`)
				exec("CREATE TRIGGER audit AFTER UPDATE ON posts FOR EACH STATEMENT EXECUTE FUNCTION log_edit()")
				if policy == "skip unchanged updates" {
					exec("CREATE TRIGGER skip BEFORE UPDATE ON posts FOR EACH ROW EXECUTE FUNCTION suppress_redundant_updates_trigger()")
				}
			} else {
				exec("CREATE TRIGGER audit AFTER UPDATE ON posts BEGIN INSERT INTO post_edits VALUES (1); END")
				if policy == "skip unchanged updates" {
					exec(`CREATE TRIGGER skip BEFORE UPDATE OF replies_closed ON posts
						WHEN OLD.replies_closed = NEW.replies_closed BEGIN SELECT RAISE(IGNORE); END`)
				}
			}
			checkEdits := func(want int) {
				t.Helper()
				var n int
				if err := s.DB().QueryRowContext(s, "SELECT count(*) FROM post_edits").Scan(&n); err != nil || n != want {
					t.Fatalf("post edits = %d, want %d: %v", n, want, err)
				}
			}
			path := routes.PostCommentsPath(post.ID)
			guest := s.NewBrowser()
			guest.Post(path, apptest.Form{"body": "What time?"}).AssertRedirect(routes.PostPath(post.ID))
			checkEdits(0)
			if after, err := models.Posts().Find(s, post.ID); err != nil || after != post {
				t.Fatalf("post changed after reply: %+v, %v", after, err)
			}
			for range 2 {
				s.As(owner).Post(routes.PostReplySettingsPath(post.ID), apptest.Form{"closed": "true"}).AssertRedirect(routes.PostPath(post.ID))
			}
			guest.Post(path, apptest.Form{"body": "Late draft"}).AssertStatus(http.StatusConflict).AssertContains("Late draft")
			checkEdits(1)
			replies, err := post.Comments().All(s)
			if err != nil || len(replies) != 1 || replies[0].Body != "What time?" {
				t.Fatalf("replies = %v, %v", replies, err)
			}
			s.AssertEmailEnqueued(mailers.CommentNotification(post, replies[0]))
		})
	}
}
