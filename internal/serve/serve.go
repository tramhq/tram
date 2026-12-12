// Package serve shares the HTTP lifecycle between applications and tram dev.
package serve

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

const Listening = "Listening on http://"
const MailPreviewPath = "/_tram/mail"

// DevMarkerEnv tags the child announcement so tram dev can distinguish
// it from the same text printed by unrelated startup code.
const DevMarkerEnv = "_TRAM_DEV_MARKER"

// DevWorkerPipeEnv matches DevMarkerEnv only in a child whose stdin is
// reserved by tram dev for signalling worker retirement.
const DevWorkerPipeEnv = "_TRAM_DEV_WORKER_PIPE"

func Listen(ctx context.Context, addr string) (net.Listener, error) {
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	var config net.ListenConfig
	return config.Listen(ctx, "tcp", addr)
}

func Run(ctx context.Context, listener net.Listener, handler http.Handler) error {
	return RunWithDevLink(ctx, listener, handler, "")
}

// RunWithDevLink adds a path to the private readiness line for tram dev
// to advertise on its stable listener. Standalone output stays unchanged.
func RunWithDevLink(ctx context.Context, listener net.Listener, handler http.Handler, path string) error {
	// Shutdown stops tracking a connection as soon as it is hijacked.
	// Keep upgrade requests (including the dev proxy) attached to this
	// server's lifetime while ordinary requests drain normally.
	upgrades, stop := context.WithCancel(ctx)
	defer stop()
	var active sync.WaitGroup
	tracked := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "" {
			active.Add(1)
			defer active.Done()
			request, cancel := context.WithCancel(r.Context())
			defer cancel()
			detach := context.AfterFunc(upgrades, cancel)
			defer detach()
			r = r.WithContext(request)
		}
		handler.ServeHTTP(w, r)
	})
	server := &http.Server{Handler: tracked, ReadHeaderTimeout: 5 * time.Second}
	closePendingOnShutdown(server)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	marker := os.Getenv(DevMarkerEnv)
	if marker == "" {
		path = ""
	}
	fmt.Printf("%s%s%s%s\n", marker, Listening, listener.Addr(), path)
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
	}
	stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if failure := server.Shutdown(shutdown); failure != nil {
		server.Close()
		return failure
	}
	if err == nil {
		err = <-done
	}
	// After Shutdown succeeds no more handlers can enter the group.
	drained := make(chan struct{})
	go func() { active.Wait(); close(drained) }()
	select {
	case <-shutdown.Done():
		return shutdown.Err()
	case <-drained:
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// A client can connect without sending a request. Waiting for its first
// headers would use the entire shutdown budget. Track only StateNew:
// net/http calls StateActive before the handler can start reading a body.
func closePendingOnShutdown(server *http.Server) {
	var mu sync.Mutex
	pending := make(map[net.Conn]struct{})
	server.ConnState = func(c net.Conn, state http.ConnState) {
		if state == http.StateIdle || state == http.StateHijacked {
			return // Already removed by StateActive.
		}
		mu.Lock()
		defer mu.Unlock()
		if state != http.StateNew {
			delete(pending, c)
			return
		}
		if pending == nil {
			// Accept raced with Shutdown closing the listener.
			c.Close()
			return
		}
		pending[c] = struct{}{}
	}
	server.RegisterOnShutdown(func() {
		mu.Lock()
		conns := pending
		pending = nil
		mu.Unlock()
		for c := range conns {
			c.Close()
		}
	})
}
