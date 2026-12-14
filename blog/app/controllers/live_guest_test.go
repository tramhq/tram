package controllers_test

import (
	"strings"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
	"example.com/blog/routes"
)

func TestGuestReplyDelivery(t *testing.T) {
	t.Parallel()
	s := apptest.NewWithSQLCounts(t)
	unrelated := s.Fixtures().Comment("first")
	author := s.NewBrowser().As(s.LoginAccount("first"))

	// Use a fresh story for each reader count on the same router.
	save := func(readers int) (uploadCalls, replyCalls int64) {
		t.Helper()
		created := author.Post(routes.PostsPath(), apptest.Form{"title": "Back home", "body": "Last day"})
		post := apptest.Last(s, models.Posts())
		created.AssertRedirect(routes.PostPath(post.ID))
		file := routes.PostAttachmentsPath(post.ID)
		path := routes.PostCommentsPath(post.ID)
		form := apptest.Form{"body": "Walk & talk", "reply_id": replyID(t, s.Get(path).Body())}

		next := make([]func() string, readers)

		const empty, reply = "No comments yet.", "Walk &amp; talk"
		attachment := []string{`target="` + post.AttachmentID() + `"`, `href="` + file + `"`, "Download notes.txt"}
		check := func(stage string, want, absent []string) {
			t.Helper()
			want = append(want, `target="`+post.RepliesID()+`"`)
			absent = append(absent, "<form", "Walk & talk", unrelated.Body)
			var first string
			for i := range next {
				if next[i] == nil {
					next[i] = s.OpenPublicStream(path)
				}
				message := next[i]()
				for _, text := range want {
					if count := strings.Count(message, text); count != 1 {
						t.Fatalf("reader %d %s: found %q %d times, want once", i+1, stage, text, count)
					}
				}
				for _, text := range absent {
					if strings.Contains(message, text) {
						t.Fatalf("reader %d %s: unexpected %q", i+1, stage, text)
					}
				}
				if i == 0 {
					first = message
				} else if message != first {
					t.Fatalf("reader %d %s differs from reader 1", i+1, stage)
				}
			}
		}

		check("initial snapshot", []string{empty}, append(attachment, reply))
		uploadCalls = s.CountSQLCalls(func() {
			author.Post(file, apptest.Form{"attachment": apptest.File("testdata/notes.txt")}).AssertRedirect(routes.PostPath(post.ID))
			check("after upload", append(attachment, empty), []string{reply})
		})
		s.Get(file).AssertBody("Turn left after the footbridge.\n")

		replyCalls = s.CountSQLCalls(func() {
			s.Post(path, form).AssertRedirect(routes.PostPath(post.ID))
			check("after reply", append(attachment, reply), []string{empty})
		})
		return uploadCalls, replyCalls
	}

	uploadAlone, replyAlone := save(0)
	for _, readers := range []int{1, 96} {
		upload, reply := save(readers)
		t.Logf("SQL calls without readers and through delivery to %d: upload %d/%d, reply %d/%d",
			readers, uploadAlone, upload, replyAlone, reply)
		// A refresh reads the revision and attachment. A new reply also
		// needs the page and a second revision check.
		if extra := upload - uploadAlone; extra <= 0 || extra > 2 {
			t.Errorf("upload with %d readers added %d SQL calls, want 1 to 2", readers, extra)
		}
		if extra := reply - replyAlone; extra <= 0 || extra > 4 {
			t.Errorf("reply with %d readers added %d SQL calls, want 1 to 4", readers, extra)
		}
	}
}
