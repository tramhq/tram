package apptest

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// OpenPublicStream opens an anonymous WebSocket on the test app, without
// cookies or redirects. Read the initial snapshot before making a change,
// then call next after each expected update. Read one message at a time.
// Each read allows five seconds and 1 MiB of rendered HTML.
// Test cleanup disconnects and waits for the handler to return.
func (s *Session) OpenPublicStream(path string) (next func() string) {
	s.t.Helper()
	if newRequest(s, http.MethodGet, path) == nil || strings.HasPrefix(path, "//") || strings.Contains(path, "#") {
		s.t.Fatal("invalid public stream path")
	}

	// Server.Close stops the listener but does not wait for upgraded
	// connections. Join the handler before releasing the test database.
	lifetime, stop := context.WithCancel(s.t.Context())
	var handlers sync.WaitGroup
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlers.Add(1)
		defer handlers.Done()
		s.handler.ServeHTTP(w, r)
	}))
	server.Config.BaseContext = func(net.Listener) context.Context { return lifetime }
	server.Start()
	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	ctx, cancel := context.WithTimeout(s, 5*time.Second)
	defer cancel()
	conn, resp, err := websocket.Dial(ctx, server.URL+path, &websocket.DialOptions{
		HTTPClient: client,
		HTTPHeader: http.Header{"Origin": {server.URL}},
	})
	if err != nil {
		stop()
		server.Close()
		handlers.Wait()
		if ctx.Err() != nil {
			s.t.Fatal("timed out opening public stream")
		}
		if resp != nil {
			s.t.Fatalf("could not open public stream (HTTP %d)", resp.StatusCode)
		}
		s.t.Fatal("could not open public stream")
	}
	server.Close()
	s.t.Cleanup(func() {
		stop()
		conn.CloseNow()
		handlers.Wait()
	})

	conn.SetReadLimit(1 << 20)
	stage := "initial snapshot"
	return func() string {
		s.t.Helper()
		ctx, cancel := context.WithTimeout(s, 5*time.Second)
		defer cancel()
		kind, data, err := conn.Read(ctx)
		switch {
		case errors.Is(err, websocket.ErrMessageTooBig):
			s.t.Fatalf("public stream %s exceeds the 1 MiB test limit", stage)
		case err != nil && ctx.Err() != nil:
			s.t.Fatalf("timed out waiting for public stream %s", stage)
		case err != nil:
			s.t.Fatalf("could not read public stream %s", stage)
		case kind != websocket.MessageText:
			s.t.Fatalf("expected text for public stream %s", stage)
		}
		stage = "update"
		return string(data)
	}
}
