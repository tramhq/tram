package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/tramhq/tram/internal/cachectx"
	"github.com/tramhq/tram/view"
)

// Pending changes occupy one slot per subscriber. Never hold the lock
// across a query, render or network operation.
type streams struct {
	mu      sync.Mutex
	topics  map[string]map[chan *publicResult]*publicGroup
	poll    *poller
	renders chan struct{}
}

func (s *streams) subscribe(topic string, projection publicProjection, scope *cachectx.Scope) (chan *publicResult, *publicGroup, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.topics == nil {
		s.topics = make(map[string]map[chan *publicResult]*publicGroup)
	}
	if s.topics[topic] == nil {
		s.topics[topic] = make(map[chan *publicResult]*publicGroup)
	}
	pending := make(chan *publicResult, 1)
	var group *publicGroup
	if projection != nil {
		for _, other := range s.topics[topic] {
			if other != nil && other.projection == projection && other.scope == scope {
				group = other
				break
			}
		}
		if group == nil {
			ctx, cancel := context.WithCancel(scope.Bind(context.Background()))
			group = &publicGroup{scope: scope, projection: projection, ctx: ctx, cancel: cancel}
			if p, ok := projection.(watchedProjection); ok && p.scope != nil {
				group.owner, group.topic = s, topic
				if s.renders == nil {
					s.renders = make(chan struct{}, 4)
				}
			}
		}
		group.readers++
	}
	s.topics[topic][pending] = group
	pending <- nil // The first snapshot follows registration.
	return pending, group, func() {
		s.mu.Lock()
		delete(s.topics[topic], pending)
		if len(s.topics[topic]) == 0 {
			delete(s.topics, topic)
		}
		if group != nil {
			group.readers--
			if group.readers == 0 {
				last := s.forget(group)
				s.mu.Unlock()
				group.cancel()
				if last != nil {
					last.cancel()
					<-last.done
				}
				if group.running != nil {
					<-group.running
				}
				return
			}
		}
		s.mu.Unlock()
	}
}

// Broadcast signals readers on this router to refresh a public snapshot.
// Call after commit. The signal carries no data and may coalesce with others.
func (c *Context) Broadcast(topic string) {
	s := c.streams
	s.mu.Lock()
	defer s.mu.Unlock()
	for pending, group := range s.topics[topic] {
		if group != nil {
			group.signal(pending)
			continue
		}
		select {
		case pending <- nil:
		default:
		}
	}
}

// StreamRequested reports a WebSocket upgrade request. Authorize the
// resource as for a normal GET before calling StreamUpdates.
func (c *Context) StreamRequested() bool {
	return c.request.Method == http.MethodGet && strings.EqualFold(c.request.Header.Get("Upgrade"), "websocket")
}

// Update replaces the contents of the element with the server-selected Target ID.
// Empty Content clears the element. Omit the update to leave the element alone.
type Update struct {
	Target  string
	Content view.HTML
}

var updateTemplate = view.MustParse("stream updates", `{{range index . 0}}<turbo-stream action="update" target="{{index . 0}}"><template>{{index . 1}}</template></turbo-stream>{{end}}`)

func renderUpdates(updates []Update) (string, error) {
	if len(updates) == 0 {
		return "", errors.New("app: stream snapshot needs at least one update")
	}
	var data view.Data
	add := data.Group()
	for _, update := range updates {
		if update.Target == "" {
			return "", errors.New("app: stream update needs a target")
		}
		var row view.Data
		row.Text(update.Target)
		row.Include(update.Content)
		add(row)
	}
	return updateTemplate.Render(data).Content()
}

// StreamUpdates serves a same-origin, read-only Turbo stream until disconnected.
// Choose the topic on the server. Return one or more complete public updates
// on connection and when signaled. Each snapshot renders fully before it is
// sent as a single message. A snapshot or rendering error closes the stream.
func (c *Context) StreamUpdates(topic string, snapshot func() ([]Update, error)) error {
	if topic == "" || snapshot == nil {
		return errors.New("app: stream needs a topic and snapshot")
	}
	return c.stream(topic, nil, snapshot)
}

func (c *Context) stream(topic string, projection publicProjection, snapshot func() ([]Update, error)) error {
	scheme := "http://"
	if !c.LoopbackHTTP() {
		scheme = "https://"
	}
	origin := c.request.Header.Values("Origin")
	if len(origin) != 1 || !strings.EqualFold(origin[0], scheme+c.request.Host) {
		return Forbidden
	}

	c.wroteResponse = true // Accept writes an HTTP response even on handshake failure.
	conn, err := websocket.Accept(c.response, c.request, nil)
	if err != nil {
		return err
	}
	defer conn.CloseNow()

	// Read control frames for pings and disconnects. Clients may not publish
	// data or select another topic over an established stream.
	ctx, cancel := c.Context, c.cancelStream
	defer cancel()
	var closed atomic.Bool
	go func() {
		defer cancel()
		_, _, err := conn.Reader(ctx)
		status := websocket.CloseStatus(err)
		if errors.Is(err, io.EOF) || status == websocket.StatusNormalClosure || status == websocket.StatusGoingAway {
			closed.Store(true)
		}
	}()
	var scope *cachectx.Scope
	if projection != nil {
		scope = cachectx.Public(ctx)
	}
	pending, group, remove := c.streams.subscribe(topic, projection, scope)
	defer remove()
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()
	var previous [sha256.Size]byte
	first := true
	for ctx.Err() == nil {
		var result *publicResult
		select {
		case <-ctx.Done():
			return nil
		case <-heartbeat.C:
			deadline, stop := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Ping(deadline)
			stop()
			if err != nil {
				return err
			}
			continue
		case result = <-pending:
		}
		var message []byte
		var digest [sha256.Size]byte
		shared := group != nil && !first
		switch {
		case group == nil:
			message, err = streamMessage(snapshot())
		case first:
			first = false
			// Never reuse an earlier broadcast for a new connection.
			message, err = group.sample(group.scope.Bind(isolatedContext{ctx}), c.database, pending)
			if group.owner == nil {
				// A racing broadcast could have sampled before this snapshot.
				// Request a follow-up that starts after it instead.
				c.streams.mu.Lock()
				if len(pending) != 0 {
					group.signal(pending)
				}
				c.streams.mu.Unlock()
			} else if message != nil {
				digest = sha256.Sum256(message)
			}
		default:
			result = c.publicRefresh(group, pending, result)
			if result == nil {
				if ctx.Err() == context.Canceled {
					return nil
				}
				return ctx.Err()
			}
			message, err, digest = result.message, result.err, result.digest
		}
		if err != nil {
			// Shared refreshes never use the request context. For a
			// per-reader snapshot, check before cleanup or a late cancellation.
			canceled := !shared && ctx.Err() == context.Canceled
			switch {
			case canceled && closed.Load():
				c.failureScope = closedStream
			case canceled && c.request.Context().Err() == context.Canceled:
				c.failureScope = requestFailure
			default:
				c.failureScope = independentRead
			}
			return err
		}
		if group != nil && group.owner != nil {
			// A local broadcast and a poll can observe the same write.
			if message == nil || previous == digest {
				continue
			}
			previous = digest
		}
		deadline, stop := context.WithTimeout(ctx, 5*time.Second)
		err = conn.Write(deadline, websocket.MessageText, message)
		stop()
		if err != nil {
			return err
		}
	}
	return nil
}

func streamMessage(updates []Update, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	message, err := renderUpdates(updates)
	return []byte(message), err
}
