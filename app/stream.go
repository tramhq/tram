package app

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/tramhq/tram/view"
)

// Pending changes occupy one slot per subscriber. Never hold the lock
// across a query, render or network operation.
type streams struct {
	mu     sync.Mutex
	topics map[string]map[chan struct{}]struct{}
}

func (s *streams) subscribe(topic string) (<-chan struct{}, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.topics == nil {
		s.topics = make(map[string]map[chan struct{}]struct{})
	}
	if s.topics[topic] == nil {
		s.topics[topic] = make(map[chan struct{}]struct{})
	}
	pending := make(chan struct{}, 1)
	s.topics[topic][pending] = struct{}{}
	pending <- struct{}{} // The first snapshot follows registration.
	return pending, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.topics[topic], pending)
		if len(s.topics[topic]) == 0 {
			delete(s.topics, topic)
		}
	}
}

// Broadcast signals readers on this router to refresh a public snapshot.
// Call after commit. The signal carries no data and may coalesce with others.
func (c *Context) Broadcast(topic string) {
	s := c.streams
	s.mu.Lock()
	defer s.mu.Unlock()
	for pending := range s.topics[topic] {
		select {
		case pending <- struct{}{}:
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
	go func() {
		defer cancel()
		_, _, _ = conn.Reader(ctx)
	}()
	pending, remove := c.streams.subscribe(topic)
	defer remove()
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()
	for ctx.Err() == nil {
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
		case <-pending:
			updates, err := snapshot()
			if err != nil {
				return err
			}
			message, err := renderUpdates(updates)
			if err != nil {
				return err
			}
			deadline, stop := context.WithTimeout(ctx, 5*time.Second)
			err = conn.Write(deadline, websocket.MessageText, []byte(message))
			stop()
			if err != nil {
				return err
			}
		}
	}
	return nil
}
