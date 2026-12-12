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
	proxy := handler{public: listener.Addr()}
	done := make(chan struct{})
	go func() {
		defer close(done)
		watch(ctx, dir, work, &proxy, os.Stderr)
	}()
	err = serve.Run(ctx, listener, &proxy)
	stop()
	<-done
	return err
}

type handler struct {
	public      net.Addr
	mu          sync.Mutex
	current     *child
	upgrades    context.Context
	disconnect  context.CancelFunc
	retirements sync.WaitGroup
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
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
