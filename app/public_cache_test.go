package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

type cachedDiscussion int64

var streamReplies = cache.Group{Table: "comments", By: "post_id"}

func (id cachedDiscussion) PublicUpdates(ctx db.Context) ([]Update, error) {
	if ctx.Value(privateKey{}) != nil {
		return nil, errors.New("request value in public read")
	}
	target, err := cache.Fetch(ctx, streamReplies.Key(int64(id), "target"), time.Hour, func(db.Context) (string, error) {
		return "uncached", nil
	})
	return []Update{{Target: target}}, err
}

func discussionDatabase(t *testing.T) *db.Database {
	t.Helper()
	d, err := db.Open(t.Context(), testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.Apply(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ExecContext(t.Context(), "CREATE TABLE comments (post_id BIGINT)"); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Schema(streamReplies)(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestStreamPublicCache(t *testing.T) {
	d := discussionDatabase(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := NewRouter(d)
	r.Handle("GET /discussion", func(c *Context) error {
		if c.Value(privateKey{}) == nil {
			return Forbidden
		}
		return StreamPublic(c, "post", cachedDiscussion(1))
	})
	r.Handle("GET /warm", func(c *Context) error {
		_, err := cache.Fetch(c, streamReplies.Key(1, "target"), time.Hour, func(db.Context) (string, error) {
			return c.request.URL.RawQuery, nil
		})
		return err
	})
	read := func(conn *websocket.Conn, want string) {
		t.Helper()
		_, data, err := conn.Read(ctx)
		if err != nil || !strings.Contains(string(data), "target=\""+want+"\"") {
			t.Fatalf("want %q, got %q, %v", want, data, err)
		}
	}

	// Warm the same key with distinct markers so a refresh using the wrong
	// middleware cannot pass just because the readers share a database.
	type wrapped struct {
		cache.Store
		state []byte
	}
	readers := make(map[*websocket.Conn]string)
	for name, store := range map[string]cache.Store{
		"first":    cache.Memory(),
		"second":   cache.Memory(),
		"database": cache.Database(),
		"wrapped":  wrapped{cache.Memory(), []byte("private")},
	} {
		handler := cache.WithStore(r, store)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", "/warm?"+name, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("warming %s: %d", name, w.Code)
		}
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			handler.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), privateKey{}, "session")))
		}))
		t.Cleanup(s.Close)
		conn := dialStream(t, ctx, s.URL)
		if name == "wrapped" {
			name = "uncached"
		}
		read(conn, name)
		readers[conn] = name
	}
	(&Context{streams: &r.streams}).Broadcast("post")
	for conn, want := range readers {
		read(conn, want)
	}
}
