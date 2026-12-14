package apptest

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/view"
)

func TestCountSQLCallsThroughDelivery(t *testing.T) {
	t.Parallel()
	afterPost := make(chan struct{})
	stopped := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-stopped:
		default:
			t.Error("stream handler still running after cleanup")
		}
	})
	large := strings.Repeat("a", 40<<10)
	s := NewWithSQLCounts(t, func(d *db.Database) http.Handler {
		r := app.NewRouter(d)
		r.Handle("GET /news", func(c *app.Context) error {
			defer close(stopped)
			first := true
			return c.StreamUpdates("news", func() ([]app.Update, error) {
				if first {
					first = false
					return []app.Update{{Target: "news", Content: view.TrustedHTML(large)}}, nil
				}
				select {
				case <-afterPost:
				case <-c.Done():
					return nil, c.Err()
				}
				var one int
				if err := c.DB().QueryRowContext(c, "SELECT 1").Scan(&one); err != nil {
					return nil, err
				}
				return []app.Update{{Target: "news", Content: view.TrustedHTML("updated")}}, nil
			})
		})
		r.Handle("POST /news", func(c *app.Context) error {
			c.Broadcast("news")
			return nil
		})
		return r
	})
	next := s.OpenPublicStream("/news")
	if !strings.Contains(next(), large) {
		t.Fatal("missing large initial snapshot")
	}
	calls := s.CountSQLCalls(func() {
		if got := s.Post("/news", nil).SQLCalls(); got != 0 {
			t.Errorf("POST counted %d calls before refresh", got)
		}
		close(afterPost)
		if !strings.Contains(next(), "updated") {
			t.Fatal("missing update")
		}
	})
	if calls != 1 {
		t.Errorf("got %d calls, want one after the POST", calls)
	}
}

func TestPublicStreamFailures(t *testing.T) {
	t.Parallel()
	s := New(t, func(d *db.Database) http.Handler {
		r := app.NewRouter(d)
		r.Handle("GET /stopped", func(c *app.Context) error {
			return c.StreamUpdates("news", func() ([]app.Update, error) {
				return nil, errors.New("cannot load news")
			})
		})
		r.Handle("GET /moved", func(c *app.Context) error { return c.Redirect("/stopped") })
		r.Handle("GET /page", func(c *app.Context) error { return c.TextStatus(http.StatusOK, "news") })
		return r
	})
	s.t = captureFailure{t}
	for _, path := range []string{"news", "//news", "/%zz", "/news#top"} {
		wantFailure(t, "invalid public stream path", func() { s.OpenPublicStream(path) })
	}
	wantFailure(t, "could not open public stream (HTTP 303)", func() { s.OpenPublicStream("/moved") })
	wantFailure(t, "could not open public stream (HTTP 200)", func() { s.OpenPublicStream("/page") })
	wantFailure(t, "could not read public stream initial snapshot", func() { s.OpenPublicStream("/stopped")() })
}
