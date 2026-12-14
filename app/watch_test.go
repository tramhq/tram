package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/watch"
	"github.com/tramhq/tram/live"
)

// Each check sees one complete response, even if it stalls while the test
// prepares the next tick.
type markerSource struct{ atomic.Pointer[markerResponse] }

type markerResponse struct {
	marker  string
	fail    bool
	stall   chan context.Context
	release chan struct{}
}

func (source *markerSource) Check(ctx context.Context, _ *db.Database, ids []int64) (map[int64]string, error) {
	m := source.Load()
	if m.stall != nil {
		m.stall <- ctx
		<-ctx.Done()
		<-m.release
		return nil, ctx.Err()
	}
	if m.fail {
		return nil, errors.New("interrupted check")
	}
	return map[int64]string{ids[0]: m.marker}, nil
}

func TestWatchGroup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := new(streams)
		p := watchedProjection{scope: new(pollingScope)}
		peer, g, leave := s.subscribe("story", p, nil)
		<-peer
		off, local, stop := s.subscribe("story", watchedProjection{}, nil)
		defer stop()
		<-off
		_, separate, remove := s.subscribe("story", watchedProjection{scope: new(pollingScope)}, nil)
		defer remove()
		if local.owner != nil || g == separate {
			t.Fatal("crossed middleware scopes")
		}

		replies, file := new(markerSource), new(markerSource)
		replies.Store(&markerResponse{marker: "0"})
		file.Store(&markerResponse{marker: "absent"})
		record := func(version string, opening chan *publicResult) {
			var read watch.Read
			read.Record(replies, 1, version)
			read.Record(file, 1, "absent")
			seen := read.Snapshot()
			g.record(nil, seen, seen.Ordered(), opening)
		}
		tick := func() { time.Sleep(time.Second); synctest.Wait() }
		record("0", peer)
		tick()
		if len(peer) != 0 {
			t.Fatal("unexpected idle refresh")
		}

		// Keep a second opening in flight while a partial check fails,
		// then recovers without another change or a local broadcast.
		joining, same, disconnect := s.subscribe("story", p, nil)
		<-joining
		if same != g {
			t.Fatal("did not share a group")
		}
		replies.Store(&markerResponse{marker: "1"})
		file.Store(&markerResponse{fail: true})
		tick()
		if len(peer) != 0 {
			t.Fatal("accepted a partial check")
		}
		file.Store(&markerResponse{marker: "absent"})
		tick()
		if len(peer) != 1 || len(joining) != 1 || len(off) != 0 {
			t.Fatal("recovery missed or crossed groups")
		}
		result := <-peer
		g.claim(result)
		record("1", nil)
		close(result.done)

		// The opening sampled the same first write. Its follow-up can
		// discover a second write and must reach the established peer.
		record("1", joining)
		replies.Store(&markerResponse{marker: "2"})
		if len(peer) != 1 || len(joining) != 1 || <-peer != <-joining {
			t.Fatal("opening stole the next refresh")
		}
		record("2", nil)
		tick()
		if len(peer) != 0 {
			t.Fatal("second write was delivered twice")
		}

		// A failed read cannot establish an ordered baseline. Retry even
		// if the next successful check sees the same committed revision.
		record("", nil)
		tick()
		if len(peer) != 1 {
			t.Fatal("lost retry after unordered sample")
		}
		disconnect()
		stall := make(chan context.Context, 1)
		release := make(chan struct{})
		file.Store(&markerResponse{stall: stall, release: release})
		tick()
		check := <-stall
		if check.Err() != nil {
			t.Fatal("check expired before disconnect")
		}
		left := make(chan struct{})
		go func() { leave(); close(left) }()
		synctest.Wait()
		if s.poll != nil || !errors.Is(check.Err(), context.Canceled) {
			t.Error("last interested disconnect left a check active")
		}
		select {
		case <-left:
			t.Error("reader returned before its database check finished")
		default:
		}
		if s.mu.TryLock() {
			s.mu.Unlock()
		} else {
			t.Error("reader waited while holding the router lock")
		}
		close(release)
		<-left
	})
}

type racingPost int64

func (id racingPost) PublicUpdates(ctx live.Context) ([]Update, error) {
	count := func(ctx db.Context) (int, error) {
		var n int
		err := ctx.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM comments WHERE post_id=$1", id).Scan(&n)
		return n, err
	}
	_, first, err := live.FetchVersioned(ctx, streamReplies.Key(int64(id), "count"), time.Minute, count)
	if err != nil {
		return nil, err
	}
	_, last, err := live.FetchVersioned(ctx, streamReplies.Key(int64(id), "items"), time.Minute, func(ctx db.Context) (int, error) {
		n, err := count(ctx)
		// Two commits exhaust the loader's retry at revisions 1 and 2.
		// One more at 4 lets it succeed at 5, disagreeing with the count.
		if err == nil && (n == 1 || n == 2 || n == 4) {
			_, err = ctx.DB().ExecContext(ctx, "INSERT INTO comments VALUES ($1)", id)
		}
		return n, err
	})
	return []Update{{Target: "revision-" + first + "-" + last}}, err
}

func TestWatchOrder(t *testing.T) {
	for _, mode := range []string{"local", "database"} {
		t.Run(mode, func(t *testing.T) {
			d := discussionDatabase(t)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			router := NewRouter(d)
			finished := make(chan error, 1)
			router.Handle("GET /discussion", func(c *Context) error {
				finished <- WatchPublic(c, "topic", racingPost(1))
				return nil
			})
			var handler http.Handler = router
			if mode == "database" {
				handler = PollPublic(router)
			}
			server := httptest.NewServer(handler)
			defer server.Close()
			read := func(conn *websocket.Conn, want string) {
				t.Helper()
				_, b, err := conn.Read(ctx)
				if err != nil || !strings.Contains(string(b), `target="revision-`+want+`"`) {
					t.Fatalf("want revision %s, got %q, %v", want, b, err)
				}
			}
			conn := dialStream(t, ctx, server.URL)
			read(conn, "0-0")
			for _, want := range []string{"3-3", "5-5"} {
				if _, err := d.ExecContext(ctx, "INSERT INTO comments VALUES (1)"); err != nil {
					t.Fatal(err)
				}
				(&Context{streams: &router.streams}).Broadcast("topic")
				if mode == "local" {
					if _, b, err := conn.Read(ctx); err == nil || ctx.Err() != nil {
						t.Fatalf("expected close instead of unordered update, got %q, %v", b, err)
					}
					select {
					case err := <-finished:
						if err == nil {
							t.Fatal("missing stream error")
						}
					case <-ctx.Done():
						t.Fatal(ctx.Err())
					}
					conn = dialStream(t, ctx, server.URL)
				}
				read(conn, want)
			}
			conn.CloseNow()
			select {
			case <-finished:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		})
	}
}
