package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/serve"
	"github.com/tramhq/tram/view"
)

func dialStream(t *testing.T, ctx context.Context, origin string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.Dial(ctx, origin+"/discussion", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

func TestStreamSnapshot(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := NewRouter(nil)
	entered, resume := make(chan struct{}), make(chan struct{})
	finished := make(chan int, 1)
	r.Handle("GET /discussion", func(c *Context) error {
		if !c.StreamRequested() {
			return c.HTML(view.TrustedHTML("ordinary"))
		}
		calls := 0
		defer func() { finished <- calls }()
		return c.StreamUpdates("/discussion", func() ([]Update, error) {
			calls++

			if calls == 1 {
				close(entered)
				select {
				case <-resume:
				case <-ctx.Done():
					return nil, ctx.Err()
				}
				return []Update{{Target: "post-1-replies", Content: view.TrustedHTML("old")}}, nil
			}
			return []Update{
				{Target: "post-1-replies", Content: view.TrustedHTML("<b>new</b>")},
				{Target: `file" onload="bad`, Content: view.TrustedHTML("download")},
			}, nil
		})
	})
	r.Handle("POST /discussion", func(c *Context) error {
		for range 100 {
			c.Broadcast("/discussion")
		}
		return nil
	})
	server := httptest.NewServer(r)
	defer server.Close()
	conn := dialStream(t, ctx, server.URL)
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "POST", "/discussion", nil))
	close(resume)
	for _, want := range []string{
		`<turbo-stream action="update" target="post-1-replies"><template>old</template></turbo-stream>`,
		`<turbo-stream action="update" target="post-1-replies"><template><b>new</b></template></turbo-stream>` +
			`<turbo-stream action="update" target="file&#34; onload=&#34;bad"><template>download</template></turbo-stream>`,
	} {
		typ, data, err := conn.Read(ctx)
		if err != nil || typ != websocket.MessageText || string(data) != want {
			t.Fatalf("message %q, %v, %v", data, typ, err)
		}
	}
	conn.CloseNow()
	select {
	case n := <-finished:
		if n != 2 {
			t.Fatalf("rendered %d snapshots, want 2", n)
		}
	case <-ctx.Done():
		t.Fatal("handler did not exit on disconnect")
	}
	if len(r.streams.topics) != 0 {
		t.Fatal("subscription leaked")
	}
}

func TestStreamEmptyContentClearsTarget(t *testing.T) {
	message, err := renderUpdates([]Update{{Target: "status"}})
	const want = `<turbo-stream action="update" target="status"><template></template></turbo-stream>`
	if err != nil || message != want {
		t.Fatalf("empty update %q, %v", message, err)
	}
}

func TestStreamSnapshotFailure(t *testing.T) {
	broken := view.MustParse("broken", "{{index . 0}}").Render(view.Data{})
	if _, err := broken.Content(); err == nil {
		t.Fatal("expected a failed partial")
	}
	first := Update{Target: "replies", Content: view.TrustedHTML("public")}
	for _, tc := range []struct {
		name    string
		updates []Update
		err     error
	}{
		{"empty snapshot", nil, nil},
		{"read failed", []Update{first}, errors.New("read failed")},
		{"missing target", []Update{first, {}}, nil},
		{"failed partial", []Update{first, {Target: "attachment", Content: broken}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			r := NewRouter(nil)
			finished := make(chan error, 1)
			r.Handle("GET /discussion", func(c *Context) error {
				err := c.StreamUpdates("/discussion", func() ([]Update, error) {
					return tc.updates, tc.err
				})
				finished <- err
				return nil
			})
			server := httptest.NewServer(r)
			defer server.Close()
			conn := dialStream(t, ctx, server.URL)
			if _, data, err := conn.Read(ctx); err == nil || ctx.Err() != nil {
				t.Fatalf("want stream closed without a partial snapshot, got %q, %v", data, err)
			}
			select {
			case err := <-finished:
				if err == nil || tc.err != nil && !errors.Is(err, tc.err) {
					t.Fatalf("unexpected handler result %v", err)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		})
	}
}

func TestStreamOrigin(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := NewRouter(nil)
	r.Handle("GET /discussion", func(c *Context) error {
		return c.StreamUpdates("/discussion", func() ([]Update, error) {
			var data view.Data
			data.Text("</template>")
			content := view.MustParse("body", "{{index . 0}}").Render(data)
			return []Update{{Target: `id" onload="bad`, Content: content}}, nil
		})
	})
	server := httptest.NewServer(r)
	defer server.Close()
	for _, tc := range []struct {
		host   string
		origin []string
	}{
		{"localhost:3000", nil},
		{"localhost:3000", []string{"null"}},
		{"localhost:3000", []string{"http://other.example:3000"}},
		{"localhost:3000", []string{"http://localhost:1234"}},
		{"localhost:3000", []string{"https://localhost:3000"}},
		{"localhost:3000", []string{"http://localhost:3000", "http://elsewhere.example"}},
		{"blog.example", []string{"http://blog.example"}},
	} {
		conn, resp, err := websocket.Dial(ctx, server.URL+"/discussion", &websocket.DialOptions{
			Host:       tc.host,
			HTTPHeader: http.Header{"Origin": tc.origin, "X-Forwarded-Proto": {"https"}},
		})
		if err == nil {
			conn.CloseNow()
			t.Fatalf("accepted %v", tc)
		}
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected forbidden for %v, got %v, %v", tc, resp, err)
		}
	}

	// A TLS terminator can pass the original browser host to an HTTP listener.
	conn, _, err := websocket.Dial(ctx, server.URL+"/discussion", &websocket.DialOptions{
		Host: "blog.example:8443", HTTPHeader: http.Header{"Origin": {"https://blog.example:8443"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	_, message, err := conn.Read(ctx)
	const want = `<turbo-stream action="update" target="id&#34; onload=&#34;bad"><template>&lt;/template&gt;</template></turbo-stream>`
	if err != nil || string(message) != want {
		t.Fatalf("escaped message %q, %v", message, err)
	}
}

func TestStreamShutdown(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	listener, err := serve.Listen(ctx, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server, stop := context.WithCancel(ctx)
	defer stop()
	r := NewRouter(nil)
	finished := make(chan struct{})
	started := make(chan struct{})
	r.Handle("GET /discussion", func(c *Context) error {
		defer close(finished)
		return c.StreamUpdates("/discussion", func() ([]Update, error) {
			close(started)
			<-c.Done()
			return nil, c.Err()
		})
	})
	done := make(chan error, 1)
	go func() { done <- serve.Run(server, listener, r) }()
	conn := dialStream(t, ctx, "http://"+listener.Addr().String())
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case <-finished:
	default:
		t.Fatal("server returned before upgraded handler stopped")
	}
	if _, _, err := conn.Read(ctx); err == nil || ctx.Err() != nil {
		t.Fatalf("stream still open: %v", err)
	}
}

func TestStreamRetainedContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := NewRouter(nil)
	started := make(chan struct{})
	finished := make(chan error, 1)
	r.Handle("GET /discussion", func(c *Context) error {
		// A driver can still call Done on the context of the lookup that
		// authorized this stream, even after the lookup returned.
		before := c.Context
		ready := make(chan struct{})
		stop, stopped := make(chan struct{}), make(chan struct{})
		go func(lookup context.Context) {
			defer close(stopped)
			close(ready)
			for {
				select {
				case <-stop:
					return
				case <-lookup.Done():
					return
				default:
					runtime.Gosched()
				}
			}
		}(c)
		<-ready
		err := c.StreamUpdates("/discussion", func() ([]Update, error) {
			close(started)
			if before.Done() != c.Done() {
				return nil, errors.New("request cancellation changed during upgrade")
			}
			select {
			case <-before.Done():
				return nil, before.Err()
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		})
		close(stop)
		<-stopped
		finished <- err
		return nil
	})
	// A direct call to StreamUpdates can accept a protocol list even
	// when StreamRequested would not identify the request as a stream.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		req.Header["Upgrade"] = []string{"other", "example, websocket"}
		r.ServeHTTP(w, req)
	}))
	defer server.Close()
	conn := dialStream(t, ctx, server.URL)
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	conn.CloseNow()
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected snapshot canceled on disconnect, got %v", err)
		}
	case <-ctx.Done():
		t.Fatal("disconnect did not cancel snapshot")
	}
}

func TestStreamCancellationLogs(t *testing.T) {
	const (
		failure  = "controller error on \"GET /discussion\" after response started\n"
		canceled = "stream canceled on \"GET /discussion\" after response started\n"
	)
	send := func(ctx context.Context, conn *websocket.Conn) error {
		return conn.Write(ctx, websocket.MessageText, []byte("private data"))
	}
	leave := func(_ context.Context, conn *websocket.Conn) error {
		return conn.Close(websocket.StatusGoingAway, "private reason")
	}
	drop := func(_ context.Context, conn *websocket.Conn) error { return conn.CloseNow() }
	broken := errors.New("private failure")
	for _, test := range []struct {
		name   string
		client func(context.Context, *websocket.Conn) error
		result error
		line   string
	}{
		{"closed during read", drop, nil, canceled},
		{"going away", leave, nil, canceled},
		{"closed during failure", drop, broken, failure},
		{"client sends data", send, nil, failure},
		{"read canceled independently", nil, context.Canceled, failure},
		{"read failed", nil, broken, failure},
	} {
		t.Run(test.name, func(t *testing.T) {
			output := captureActionLogs(t)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			r := NewRouter(nil)
			started, done := make(chan struct{}), make(chan struct{})
			r.Handle("GET /discussion", func(c *Context) error {
				return c.StreamUpdates("/discussion", func() ([]Update, error) {
					close(started)
					if test.client != nil {
						select {
						case <-c.Done():
						case <-ctx.Done():
							return nil, ctx.Err()
						}
					}
					if test.result != nil {
						return nil, test.result
					}
					return nil, c.Err()
				})
			})
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				r.ServeHTTP(w, req)
				close(done)
			}))
			defer s.Close()
			conn := dialStream(t, ctx, s.URL)
			select {
			case <-started:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			if test.client != nil {
				if err := test.client(ctx, conn); err != nil {
					t.Fatal(err)
				}
			}
			select {
			case <-done:
				if got := output.String(); got != test.line {
					t.Errorf("log = %q, want %q", got, test.line)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		})
	}
}

type failedRefresh struct{ opened bool }

func (p *failedRefresh) PublicUpdates(db.Context) ([]Update, error) {
	if p.opened {
		return nil, fmt.Errorf("private refresh: %w", context.Canceled)
	}
	p.opened = true
	return []Update{{Target: "post"}}, nil
}

func TestStreamSharedFailureAfterCancellation(t *testing.T) {
	output := captureActionLogs(t)
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	request, cancel := context.WithCancel(ctx)
	defer cancel()
	r := NewRouter(nil)
	r.Handle("GET /discussion", func(c *Context) error {
		err := c.stream("post", &failedRefresh{}, nil)
		cancel() // The request ends after the shared refresh failed.
		return err
	})
	done := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.ServeHTTP(w, req.WithContext(request))
		close(done)
	}))
	defer s.Close()
	conn := dialStream(t, ctx, s.URL)
	if _, _, err := conn.Read(ctx); err != nil {
		t.Fatal(err)
	}
	(&Context{streams: &r.streams}).Broadcast("post")
	select {
	case <-done:
		const want = "controller error on \"GET /discussion\" after response started (request canceled)\n"
		if got := output.String(); got != want {
			t.Errorf("log = %q, want %q", got, want)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
