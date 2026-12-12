package jobs

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/serve"
	"github.com/tramhq/tram/mail"
)

func TestDeliveryMode(t *testing.T) {
	app := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	status := func(h http.Handler, path string) int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost"+path, nil))
		return w.Code
	}
	t.Setenv(serve.DevMarkerEnv, "")
	t.Setenv("_TRAM_DEV_LOCAL", "1")
	t.Setenv("TRAM_SMTP_ADDR", "")
	t.Setenv("TRAM_SMTP_USERNAME", "")
	t.Setenv("TRAM_SMTP_PASSWORD", "")
	name, sender, h, err := deliveryMode(app)
	must(t, err)
	if name != mailQueue || sender != nil || status(h, "/_tram/mail") != http.StatusNoContent {
		t.Fatal("unconfigured deployment must pause without preview")
	}

	t.Setenv("TRAM_SMTP_ADDR", "127.0.0.1:2525")
	t.Setenv("TRAM_SMTP_USERNAME", "user")
	t.Setenv("TRAM_SMTP_PASSWORD", "example")
	name, sender, h, err = deliveryMode(app)
	must(t, err)
	want := mail.SMTP{Addr: "127.0.0.1:2525", Username: "user", Password: "example"}
	if name != mailQueue || sender != want || status(h, "/_tram/mail") != http.StatusNoContent {
		t.Fatal("deployment must only select SMTP")
	}

	t.Setenv(serve.DevMarkerEnv, "dev")
	t.Setenv("TRAM_SMTP_ADDR", "invalid")
	t.Setenv("TRAM_SMTP_USERNAME", "")
	t.Setenv("_TRAM_DEV_LOCAL", "")
	name, sender, h, err = deliveryMode(app)
	must(t, err)
	if name != previewQueue || sender != nil || status(h, "/_tram/mail") != http.StatusNoContent {
		t.Fatal("nonlocal development must disable SMTP and preview")
	}

	t.Setenv("_TRAM_DEV_LOCAL", "1")
	name, sender, h, err = deliveryMode(app)
	must(t, err)
	if _, ok := sender.(*mail.Preview); !ok || name != previewQueue || status(h, "/_tram/mail") != http.StatusOK {
		t.Fatal("local development must use preview")
	}
	if status(h, "/") != http.StatusNoContent || status(h, "/_tram/mail/other") != http.StatusNoContent {
		t.Fatal("preview intercepted the app router")
	}
}

func TestInvalidDeploymentFailsBeforeListening(t *testing.T) {
	t.Setenv(serve.DevMarkerEnv, "")
	database := open(t, databaseURL(t))
	for _, config := range []mail.SMTP{
		{Username: "private-user"},
		{Password: "private-password"},
		{Username: "private-user", Password: "private-password"},
		{Addr: "private-addr"},
		{Addr: "private-addr:2525", Username: "private-user"},
		{Addr: "private-addr:2525", Password: "private-password"},
	} {
		t.Setenv("TRAM_SMTP_ADDR", config.Addr)
		t.Setenv("TRAM_SMTP_USERNAME", config.Username)
		t.Setenv("TRAM_SMTP_PASSWORD", config.Password)
		// Invalid configuration should fail even before schema and address checks.
		err := Serve(t.Context(), "invalid", database, http.NotFoundHandler())
		want := config.Validate()
		if err == nil || want == nil || err.Error() != want.Error() || strings.Contains(err.Error(), "private-") {
			t.Fatal("expected a redacted SMTP configuration error at boot")
		}
	}
}

func TestDevWorkerRetirement(t *testing.T) {
	t.Setenv(serve.DevMarkerEnv, "child")
	t.Setenv(serve.DevWorkerPipeEnv, "child")
	url := databaseURL(t)
	must(t, db.Migrate(t.Context(), "", Schema))
	q := queue{open(t, url), previewQueue}
	enqueue(t, q, "old")
	enqueue(t, q, "next")
	pipe, signal := io.Pipe()
	defer pipe.Close()
	defer signal.Close()
	server, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	worker, stop := workerContext(server, pipe)
	defer stop()
	delivered := 0
	q.run(worker, sendFunc(func(ctx context.Context, m mail.Message) error {
		delivered++
		// A preview already being sent can finish. The next claim belongs
		// to the replacement even though this HTTP server is still running.
		must(t, signal.Close())
		<-ctx.Done()
		return nil
	}))
	if server.Err() != nil || delivered != 1 {
		t.Fatalf("worker did not stop independently: %d deliveries, server error %v", delivered, server.Err())
	}
	next, err := q.claim(server)
	must(t, err)
	if next.message.Subject != "next" || next.attempt != 1 {
		t.Fatal("old worker claimed the next preview")
	}
}

func TestStandaloneWorkersIgnoreStdin(t *testing.T) {
	for _, tc := range []struct{ marker, pipe string }{{"", ""}, {"manual", ""}, {"child", "stale"}} {
		t.Setenv(serve.DevMarkerEnv, tc.marker)
		t.Setenv(serve.DevWorkerPipeEnv, tc.pipe)
		synctest.Test(t, func(t *testing.T) {
			worker, stop := workerContext(t.Context(), strings.NewReader(""))
			defer stop()
			synctest.Wait()
			if worker.Err() != nil {
				t.Fatal("stdin closed standalone worker")
			}
		})
	}
}
