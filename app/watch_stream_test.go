package app_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/live"
	"github.com/tramhq/tram/storage"
)

type watchedPost int64
type privateValue struct{}

var replies = cache.Group{Table: "comments", By: "post_id"}

func (id watchedPost) file() storage.Attachment {
	return storage.Attachment{Record: "posts", ID: int64(id), Field: "attachment", Types: []string{"text/plain"}, MaxBytes: 1024}
}

func (id watchedPost) PublicUpdates(ctx live.Context) ([]app.Update, error) {
	if _, ok := any(ctx).(db.Context); ok || ctx.Value(privateValue{}) != nil {
		return nil, errors.New("public context exposed the database or a reader value")
	}
	_, revision, err := live.FetchVersioned(ctx, replies.Key(int64(id), "count"), time.Minute, func(ctx db.Context) (int, error) {
		if ctx.Value(privateValue{}) != nil {
			return 0, errors.New("loader saw request data")
		}
		var n int
		err := ctx.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM comments WHERE post_id=$1", id).Scan(&n)
		return n, err
	})
	if err != nil {
		return nil, err
	}
	file, err := ctx.Attachment(id.file())
	return []app.Update{{Target: "post-" + revision + "-" + file.Name}}, err
}

func TestWatchPublic(t *testing.T) {
	d := apptest.NewDatabase(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	exec := func(q string) {
		t.Helper()
		if _, err := d.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE TABLE comments (post_id BIGINT)")
	exec("CREATE TABLE posts (id BIGINT PRIMARY KEY)")
	exec("INSERT INTO posts VALUES (1)")
	for _, install := range []db.SystemSchema{cache.Schema(replies), storage.Schema("posts")} {
		if _, err := install(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	router := app.NewRouter(d)
	done := make(chan struct{})
	router.Handle("GET /", func(c *app.Context) error {
		defer close(done)
		if c.Value(privateValue{}) == nil {
			return app.Forbidden
		}
		return app.WatchPublic(c, "topic", watchedPost(1))
	})
	router.Handle("POST /", func(c *app.Context) error {
		if _, err := c.Form(); err != nil {
			return err
		}
		return watchedPost(1).file().Attach(c, c.File("attachment"))
	})
	handler := app.PollPublic(cache.WithStore(router, cache.Memory()))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), privateValue{}, "cookie")))
	}))
	defer server.Close()
	conn, _, err := websocket.Dial(ctx, server.URL, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {server.URL}}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	read := func(target string) {
		t.Helper()
		_, message, err := conn.Read(ctx)
		if err != nil || !strings.Contains(string(message), `target="`+target+`"`) {
			t.Fatalf("expected %q, got %q, %v", target, message, err)
		}
	}
	read("post-0-")
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "INSERT INTO comments VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO comments VALUES (1)")
	read("post-1-")

	// Neither write broadcasts. Read the next message on the same socket.
	w := httptest.NewRecorder()
	app.WithStorage(router, storage.Local{Root: t.TempDir()}).ServeHTTP(w, uploadRequest(t, 1, "hello", ""))
	if w.Code != 200 {
		t.Fatalf("upload returned %d", w.Code)
	}
	read("post-1-café notes.txt")
	conn.CloseNow()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
