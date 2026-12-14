package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/cachectx"
	"github.com/tramhq/tram/internal/watch"
)

type publicProjection interface {
	PublicUpdates(db.Context) ([]Update, error)
}

// StreamPublic reads a fresh snapshot on connection and shares refreshes
// by router, built-in cache middleware, topic, ID type and ID. Authorize
// before calling. Give each public view a distinct named int64 type
// with a PublicUpdates method. For example, a discussion uses this signature.
//
//	type discussion int64
//	func (id discussion) PublicUpdates(ctx db.Context) ([]app.Update, error)
//
// PublicUpdates must depend only on that ID and public database state.
// The context carries only the built-in cache, never reader values.
// PublicUpdates must honor cancellation. Each read has five seconds.
// A failed read closes the streams awaiting that result.
func StreamPublic[T interface {
	~int64
	publicProjection
}](c *Context, topic string, id T) error {
	if topic == "" {
		return errors.New("app: public stream needs a topic")
	}
	return c.stream(topic, id, nil)
}

type isolatedContext struct{ context.Context }

func (isolatedContext) Value(any) any { return nil }

type publicRead struct {
	context.Context
	database *db.Database
}

func (r publicRead) DB() db.Executor { return r.database.DB }

func (g *publicGroup) sample(parent context.Context, database *db.Database, opening chan *publicResult) ([]byte, error) {
	if g.owner != nil {
		select {
		case g.owner.renders <- struct{}{}:
			defer func() { <-g.owner.renders }()
		case <-parent.Done():
			return nil, parent.Err()
		}
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	var read db.Context = publicRead{ctx, database}
	if _, ok := g.projection.(watchedProjection); ok {
		read = &watch.Read{Context: read}
	}
	message, err := streamMessage(g.projection.PublicUpdates(read))
	if err == nil {
		err = ctx.Err()
	}
	if r, ok := read.(*watch.Read); ok && parent.Err() == nil {
		seen := r.Snapshot()
		ordered := seen.Ordered()
		if g.owner == nil {
			if !ordered && err == nil {
				return nil, errors.New("app: unordered public stream input")
			}
		} else if !ordered || err == nil {
			g.record(database, seen, ordered, opening)
		}
		if !ordered && g.owner != nil {
			// Retry failed inputs on the open socket. Application and
			// template errors keep the usual StreamPublic behavior.
			return nil, nil
		}
	}
	return message, err
}

// The router lock protects membership, the next signal and the running read.
type publicGroup struct {
	owner      *streams // non-nil only for views monitored by PollPublic
	topic      string
	scope      *cachectx.Scope
	projection publicProjection
	ctx        context.Context
	cancel     context.CancelFunc
	readers    int
	next       *publicResult
	running    chan struct{}
}

// Closing done publishes the immutable result to all waiting readers.
// Server writes read the same bytes concurrently. Never modify or reuse
// the buffer while a reader may still be sending it.
type publicResult struct {
	done    chan struct{}
	message []byte
	digest  [sha256.Size]byte
	err     error
}

func (r *publicResult) render(group *publicGroup, database *db.Database) {
	defer close(r.done)
	// A worker runs outside net/http's panic boundary.
	defer func() {
		if recover() != nil {
			r.err = errors.New("app: public stream render panicked")
		}
	}()
	r.message, r.err = group.sample(group.ctx, database, nil)
	if group.owner != nil && r.message != nil {
		r.digest = sha256.Sum256(r.message)
	}
}

// Replace a slow reader's pending result. Only readers hold a result once
// rendering starts, so an idle group keeps no rendered messages.
func (g *publicGroup) signal(pending chan *publicResult) {
	if g.next == nil {
		g.next = new(publicResult)
	}
	select {
	case <-pending:
	default:
	}
	pending <- g.next
}

// The first reader claims the next render. Serialize samples so a delayed
// query can never overtake a later one. Called with the router lock held.
func (g *publicGroup) claim(result *publicResult) (start bool, wait chan struct{}) {
	if result != g.next {
		return false, result.done
	}
	if g.running != nil {
		select {
		case <-g.running:
		default:
			return false, g.running
		}
	}
	result.done = make(chan struct{})
	g.next, g.running = nil, result.done
	return true, result.done
}

// A nil result means this reader stopped waiting. Keep that separate from
// a failed shared read, even when the application returns context.Canceled.
func (c *Context) publicRefresh(group *publicGroup, pending <-chan *publicResult, result *publicResult) *publicResult {
	for {
		c.streams.mu.Lock()
		// Coalesce any signal received before we acquired the lock.
		select {
		case result = <-pending:
		default:
		}
		start, wait := group.claim(result)
		claimed := result.done != nil
		c.streams.mu.Unlock()
		if start {
			go result.render(group, c.database)
		}
		select {
		case <-wait:
			if claimed {
				return result
			}
		case <-c.Done():
			return nil
		}
	}
}
