package app

import (
	"context"
	"errors"
	"log"
	"maps"
	"net/http"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/watch"
	"github.com/tramhq/tram/live"
)

type pollingKey struct{}
type pollingScope struct{ _ byte }

// PollPublic checks the inputs of active WatchPublic streams once a second.
// Install it on readers that share a database with other writers. Local
// broadcasts still work. StreamPublic and StreamUpdates are unaffected.
func PollPublic(h http.Handler) http.Handler {
	scope := new(pollingScope)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), pollingKey{}, scope)))
	})
}

type liveProjection interface {
	PublicUpdates(live.Context) ([]Update, error)
}

type watchedProjection struct {
	id    liveProjection
	scope *pollingScope
}

func (p watchedProjection) PublicUpdates(ctx db.Context) ([]Update, error) {
	return p.id.PublicUpdates(live.From(ctx))
}

// WatchPublic works like StreamPublic with a narrower input type.
//
//	type discussion int64
//	func (id discussion) PublicUpdates(ctx live.Context) ([]app.Update, error)
//
// Authorize before calling. Use only the ID, live.FetchVersioned and
// ctx.Attachment to choose public content. Honor cancellation and deadlines.
// An unordered snapshot is never sent. With PollPublic, the stream
// retries failed or unordered inputs in place. Without it, only Broadcast
// schedules refreshes and an unordered read closes the stream so the
// browser reconnects for a fresh snapshot.
func WatchPublic[T interface {
	~int64
	liveProjection
}](c *Context, topic string, id T) error {
	if topic == "" {
		return errors.New("app: public stream needs a topic")
	}
	scope, _ := c.Value(pollingKey{}).(*pollingScope)
	return c.stream(topic, watchedProjection{id, scope}, nil)
}

type observation struct {
	seen    watch.Snapshot
	backoff time.Duration
	retryAt time.Time
}

type poller struct {
	cancel context.CancelFunc
	done   chan struct{}
	groups map[*publicGroup]*observation
}

// Remember the inputs used by the renderer, never the result of a later
// poll. Every change to the shared baseline must reach the entire group.
func (g *publicGroup) record(d *db.Database, seen watch.Snapshot, ordered bool, opening chan *publicResult) {
	s := g.owner
	s.mu.Lock()
	defer s.mu.Unlock()
	if g.readers == 0 || len(seen) == 0 {
		return
	}
	if s.poll == nil {
		ctx, cancel := context.WithCancel(context.Background())
		s.poll = &poller{cancel: cancel, done: make(chan struct{}), groups: make(map[*publicGroup]*observation)}
		go s.poll.run(ctx, s, d)
	}
	prev := s.poll.groups[g]
	if !ordered && (prev == nil || opening == nil || prev.backoff == 0) {
		// Wait until all inputs can be checked. If the check succeeds
		// but rendering keeps failing, back off to once every 32 seconds.
		next := &observation{seen: seen, backoff: time.Second}
		if prev != nil {
			next.seen = prev.seen
			next.retryAt = time.Now().Add(prev.backoff)
			if prev.backoff != 0 {
				next.backoff = min(2*prev.backoff, 32*time.Second)
			}
		}
		s.poll.groups[g] = next
	} else if ordered && (opening == nil || prev == nil) {
		s.poll.groups[g] = &observation{seen: seen}
	}
	if opening != nil {
		// A racing refresh may have started before this opening. Its
		// follow-up can discover another write, even for existing readers.
		differs := ordered && prev != nil && (prev.backoff > 0 || !maps.Equal(prev.seen, seen))
		if len(opening) != 0 || differs {
			g.notify()
		}
	}
}

func (g *publicGroup) notify() {
	for pending, other := range g.owner.topics[g.topic] {
		if other == g {
			g.signal(pending)
		}
	}
}

// Detach the last poller under the router lock. Cancel it and wait for
// any outstanding database check only after the caller releases the lock.
func (s *streams) forget(g *publicGroup) *poller {
	p := s.poll
	if p == nil {
		return nil
	}
	delete(p.groups, g)
	if len(p.groups) > 0 {
		return nil
	}
	s.poll = nil
	return p
}

func (p *poller) run(ctx context.Context, s *streams, d *db.Database) {
	defer close(p.done)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	failed := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		s.mu.Lock()
		groups := maps.Clone(p.groups)
		s.mu.Unlock()
		samples := make([]watch.Snapshot, 0, len(groups))
		healthy := true
		for _, snapshot := range groups {
			samples = append(samples, snapshot.seen)
			healthy = healthy && snapshot.backoff == 0
		}
		current, complete := watch.Check(ctx, d, samples)
		if ctx.Err() != nil {
			return
		}
		if healthy && complete {
			if failed {
				log.Print("app: public stream checks recovered")
			}
			failed = false
		} else if !failed {
			log.Print("app: public stream check or read failed, retrying")
			failed = true
		}
		s.mu.Lock()
		for g, snap := range groups {
			if p.groups[g] == snap && !time.Now().Before(snap.retryAt) && snap.seen.Changed(current, snap.backoff > 0) {
				g.notify()
			}
		}
		s.mu.Unlock()
	}
}
