// Package dev rebuilds a Tram app behind one stable development address.
package dev

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/tramhq/tram/internal/serve"
	"golang.org/x/net/http/httpguts"
)

// Run watches the app in dir and serves requests until ctx is cancelled.
func Run(ctx context.Context, dir, addr string) (err error) {
	work, err := os.MkdirTemp("", "tram-dev-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(work)) }()
	listener, err := serve.Listen(ctx, addr)
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancel(ctx)
	proxy := newHandler(ctx, listener.Addr())
	done := make(chan struct{})
	go func() {
		defer close(done)
		watch(ctx, dir, work, proxy, os.Stderr, subscribe)
	}()
	err = serve.Run(ctx, listener, proxy)
	stop()
	<-done
	return err
}

func newHandler(ctx context.Context, public net.Addr) *handler {
	return &handler{public: public, firstBuild: make(chan struct{}), stopped: ctx.Done()}
}

type handler struct {
	firstBuild  chan struct{}
	stopped     <-chan struct{}
	public      net.Addr
	mu          sync.Mutex
	current     *child
	upgrades    context.Context
	disconnect  context.CancelFunc
	retirements sync.WaitGroup
}

func plainGet(r *http.Request) bool {
	return r.Method == http.MethodGet && r.ContentLength == 0 && r.Body == http.NoBody &&
		len(r.Header.Values("Expect")) == 0 && len(r.Header.Values("Upgrade")) == 0 &&
		!httpguts.HeaderValuesContainsToken(r.Header.Values("Connection"), "upgrade")
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	// A browser can reach the announced address before the first build.
	// Wait only for that attempt, never for the developer to fix a file.
	if h.current == nil && plainGet(r) {
		h.mu.Unlock()
		select {
		case <-r.Context().Done():
		case <-h.stopped:
		case <-h.firstBuild:
		case <-time.After(30 * time.Second):
		}
		if r.Context().Err() != nil {
			return
		}
		h.mu.Lock()
	}
	c := h.current
	if c != nil {
		if r.Method == http.MethodGet && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			// A live reader must reconnect to the new app.
			request, cancel := context.WithCancel(r.Context())
			defer cancel()
			detach := context.AfterFunc(h.upgrades, cancel)
			defer detach()
			r = r.WithContext(request)
		} else {
			c.requests.Add(1)
			defer c.requests.Done()
		}
	}
	h.mu.Unlock()
	if c == nil {
		http.Error(w, "Waiting for the app. Check the tram dev terminal.", http.StatusServiceUnavailable)
		return
	}
	c.proxy.ServeHTTP(w, r)
}

// Send new requests to the replacement immediately. Give the old app time
// to finish existing requests without letting a stuck handler block reloads.
func (h *handler) use(ctx context.Context, next *child) {
	h.mu.Lock()
	old := h.current
	if old != nil {
		// Stop taking jobs and previews even if a slow HTTP request
		// keeps this process alive for the full drain period.
		if old.workerPipe != nil {
			old.workerPipe.Close()
		}
		h.disconnect()
	}
	if next != nil {
		h.upgrades, h.disconnect = context.WithCancel(ctx)
	}
	h.current = next
	h.mu.Unlock()
	if old == nil {
		return
	}
	h.retirements.Go(func() {
		drained := make(chan struct{})
		go func() {
			old.requests.Wait()
			close(drained)
		}()
		select {
		case <-drained:
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
		old.stop()
	})
}
