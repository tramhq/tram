package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/view"
)

// A fixture with a controllable read. The exported API accepts only named IDs.
type controlledProjection chan publicCall
type publicCall struct {
	ctx   db.Context
	reply chan string
}
type privateKey struct{}

func (p controlledProjection) PublicUpdates(ctx db.Context) ([]Update, error) {
	if ctx.Value(privateKey{}) != nil {
		return nil, errors.New("request value in public read")
	}
	call := publicCall{ctx, make(chan string, 1)}
	select {
	case p <- call:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case result := <-call.reply:
		if result == "" {
			return nil, errors.New("failed public read")
		}
		return []Update{{Target: "result", Content: view.TrustedHTML(result)}}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestStreamPublic(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := NewRouter(nil)
	finished := make(chan error, 8)
	one, two := make(controlledProjection), make(controlledProjection)
	r.Handle("GET /discussion", func(c *Context) error {
		p := one
		if c.request.URL.RawQuery == "other" {
			p = two
		}
		finished <- c.stream("same", p, nil)
		return nil
	})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), privateKey{}, "cookie")))
	}))
	defer s.Close()
	dial := func(query string) *websocket.Conn {
		t.Helper()
		conn, _, err := websocket.Dial(ctx, s.URL+"/discussion"+query, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {s.URL}}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.CloseNow() })
		return conn
	}
	next := func(p controlledProjection) publicCall {
		t.Helper()
		select {
		case call := <-p:
			if deadline, ok := call.ctx.Deadline(); !ok || time.Until(deadline) > 5*time.Second {
				t.Fatal("unbounded public read")
			}
			return call
		case <-ctx.Done():
			t.Fatal(ctx.Err())
			return publicCall{}
		}
	}
	read := func(conn *websocket.Conn, want string) {
		t.Helper()
		_, data, err := conn.Read(ctx)
		if err != nil || !strings.Contains(string(data), "<template>"+want+"</template>") {
			t.Fatalf("want %q, got %q, %v", want, data, err)
		}
	}
	exit := func() error {
		t.Helper()
		select {
		case err := <-finished:
			return err
		case <-ctx.Done():
			t.Fatal(ctx.Err())
			return nil
		}
	}
	broadcast := func() { (&Context{streams: &r.streams}).Broadcast("same") }
	broadcast()
	a := dial("")
	next(one).reply <- "first"
	read(a, "first")
	b := dial("")
	next(one).reply <- "fresh"
	read(b, "fresh")
	other := dial("?other")
	next(two).reply <- "other"
	read(other, "other")

	broadcast()
	inflight := next(one)
	next(two).reply <- "different"
	read(other, "different")
	other.CloseNow()
	exit()
	a.CloseNow()
	if err := exit(); err != nil {
		t.Fatalf("disconnect during shared read: %v", err)
	}
	if err := inflight.ctx.Err(); err != nil {
		t.Fatal("one disconnect canceled a shared read")
	}
	// A new reader must skip the old render still in progress.
	c := dial("")
	next(one).reply <- "joined"
	read(c, "joined")
	for range 100 {
		broadcast()
	}
	inflight.reply <- "old"
	next(one).reply <- "new"
	// The existing connection may have coalesced both signals.
	_, data, err := b.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "<template>old</template>") {
		read(b, "new")
	} else if !strings.Contains(string(data), "<template>new</template>") {
		t.Fatalf("unexpected message %q", data)
	}
	read(c, "new")

	broadcast()
	next(one).reply <- ""
	for _, conn := range []*websocket.Conn{b, c} {
		if _, msg, err := conn.Read(ctx); err == nil || ctx.Err() != nil {
			t.Fatalf("expected close, got %q, %v", msg, err)
		}
		if err := exit(); err == nil {
			t.Fatal("expected failed read")
		}
	}
	d := dial("")
	initial := next(one)
	broadcast()
	initial.reply <- "early"
	read(d, "early")
	next(one).reply <- "saved"
	read(d, "saved")

	// An earlier shared read stalls, its only original reader leaves and
	// a save races a new connection. Don't strand the new opening message.
	broadcast()
	stalled := next(one)
	e := dial("")
	joining := next(one)
	broadcast()
	joining.reply <- "joined"
	d.CloseNow()
	if err := exit(); err != nil {
		t.Fatalf("disconnect during stalled read: %v", err)
	}
	read(e, "joined")
	stalled.reply <- "stale"
	follow := next(one)
	broadcast()
	follow.reply <- "follow"
	read(e, "follow")
	next(one).reply <- "latest"
	read(e, "latest")

	// A broadcast shared by established readers can start before a joining
	// reader completes its first snapshot. Never send that older sample to it.
	f := dial("")
	opening := next(one)
	broadcast()
	older := next(one)
	opening.reply <- "fresh"
	read(f, "fresh")
	older.reply <- "older"
	read(e, "older")
	next(one).reply <- "after"
	read(f, "after")
	broadcast()
	next(one).reply <- "both"
	read(e, "both")
	read(f, "both")
	e.CloseNow()
	exit()
	broadcast()
	last := next(one)
	f.CloseNow()
	exit()
	if last.ctx.Err() == nil || len(r.streams.topics) != 0 {
		t.Fatal("last disconnect left the render or topic active")
	}
}

type publicTitle int64
type publicSummary int64

func (publicTitle) PublicUpdates(db.Context) ([]Update, error) {
	return []Update{{Target: "title"}}, nil
}

func (publicSummary) PublicUpdates(db.Context) ([]Update, error) {
	return []Update{{Target: "summary"}}, nil
}

func TestStreamPublicViews(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := NewRouter(nil)
	r.Handle("GET /discussion", func(c *Context) error {
		switch c.request.URL.RawQuery {
		case "title":
			return StreamPublic(c, "post", publicTitle(1))
		case "summary":
			return StreamPublic(c, "post", publicSummary(1))
		}
		return c.StreamUpdates("post", func() ([]Update, error) {
			return []Update{{Target: c.request.URL.RawQuery}}, nil
		})
	})
	s := httptest.NewServer(r)
	defer s.Close()
	read := func(conn *websocket.Conn, target string) {
		t.Helper()
		_, data, err := conn.Read(ctx)
		if err != nil || !strings.Contains(string(data), "target=\""+target+"\"") {
			t.Fatalf("want %q, got %q, %v", target, data, err)
		}
	}
	readers := map[string]*websocket.Conn{}
	for _, target := range []string{"title", "summary", "left", "right"} {
		conn, _, err := websocket.Dial(ctx, s.URL+"/discussion?"+target, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {s.URL}}})
		if err != nil {
			t.Fatal(err)
		}
		defer conn.CloseNow()
		read(conn, target)
		readers[target] = conn
	}
	(&Context{streams: &r.streams}).Broadcast("post")
	for target, conn := range readers {
		read(conn, target)
	}
}

func TestStreamPublicTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := make(controlledProjection)
		s := new(streams)
		reader, cancel := context.WithCancel(t.Context())
		defer cancel()
		a := &Context{Context: reader, streams: s}
		first, group, leave := s.subscribe("post", p, nil)
		<-first
		a.Broadcast("post")
		done := make(chan *publicResult, 1)
		go func() {
			done <- a.publicRefresh(group, first, <-first)
		}()
		stalled := <-p
		b := &Context{Context: t.Context(), streams: s}
		second, current, remove := s.subscribe("post", p, nil)
		defer remove()
		<-second
		b.Broadcast("post")
		cancel()
		if <-done != nil {
			t.Fatal("reader did not exit")
		}
		leave()

		// The first read has no consumer left. A later signal must still
		// make progress without another save or a socket reconnect.
		start := time.Now()
		go func() { (<-p).reply <- "recovered" }()
		result := b.publicRefresh(current, second, <-second)
		if result == nil || result.err != nil || !strings.Contains(string(result.message), "<template>recovered</template>") {
			t.Fatalf("recovery got %+v", result)
		}
		if !errors.Is(stalled.ctx.Err(), context.DeadlineExceeded) || time.Since(start) != 5*time.Second {
			t.Fatalf("stalled read ended with %v after %v", stalled.ctx.Err(), time.Since(start))
		}
	})
}

type lateProjection int64

func (lateProjection) PublicUpdates(ctx db.Context) ([]Update, error) {
	// Even a successful result is stale when the read has timed out.
	select {
	case <-ctx.Done():
	case <-time.After(6 * time.Second):
	}
	return []Update{{Target: "late"}}, nil
}

func TestStreamPublicLateSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		group := publicGroup{projection: lateProjection(1)}
		_, err := group.sample(t.Context(), nil, nil)
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 5*time.Second {
			t.Fatalf("public read ended after %v with %v", time.Since(start), err)
		}
	})
}

func TestStreamPublicSlowWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := new(streams)
		c := &Context{Context: t.Context(), streams: s}
		fast, group, leave := s.subscribe("post", publicTitle(1), nil)
		defer leave()
		slow, other, remove := s.subscribe("post", publicTitle(1), nil)
		defer remove()
		<-fast // Both readers have opened.
		<-slow

		publish := func() *publicResult {
			t.Helper()
			c.Broadcast("post")
			result := c.publicRefresh(group, fast, <-fast)
			if result == nil || result.err != nil || len(result.message) == 0 {
				t.Fatalf("fast reader got %+v", result)
			}
			return result
		}
		first := publish()
		if c.publicRefresh(other, slow, <-slow) != first {
			t.Fatal("readers did not share the first refresh")
		}

		// Leave the slow reader writing the first message across two saves.
		middle := publish()
		latest := publish()
		if middle == first || latest == middle || latest == first {
			t.Fatal("fast reader missed a refresh")
		}
		if len(slow) != 1 || c.publicRefresh(other, slow, <-slow) != latest {
			t.Fatal("expected exactly one pending result matching the latest shared refresh")
		}
	})
}
