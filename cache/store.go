package cache

import (
	"net/http"
	"sync"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/cachectx"
)

// Store holds disposable public values for one application database.
// Use Memory or Database when wiring the router.
type Store interface {
	read(db.Context, byte) (entry, error)
	write(db.Context, byte, entry) error
}

// WithStore makes store available to Fetch during requests to handler.
// Install it once per app. Public streams can share reads within this
// handler when using Memory or Database. Wrapped stores are request-only.
func WithStore(handler http.Handler, store Store) http.Handler {
	if store == nil {
		return handler
	}
	// A wrapper embedding Store could carry arbitrary request state.
	var public bool
	switch store.(type) {
	case *memoryStore, databaseStore:
		public = true
	}
	scope := cachectx.New(store, public)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r.WithContext(scope.Bind(r.Context())))
	})
}

type entry struct {
	key     string
	expires int64
	payload string
}

type memoryStore struct {
	mu    sync.Mutex
	slots [256]entry
}

// Memory starts an empty cache. Use a separate instance for each router.
func Memory() Store { return &memoryStore{} }

func (m *memoryStore) read(_ db.Context, slot byte) (entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.slots[slot], nil
}

func (m *memoryStore) write(_ db.Context, slot byte, value entry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.slots[slot] = value
	return nil
}

type databaseStore struct{}

// Database shares entries across restarts using the request's application database.
func Database() Store { return databaseStore{} }

func (databaseStore) read(ctx db.Context, slot byte) (entry, error) {
	var e entry
	err := ctx.DB().QueryRowContext(ctx,
		`SELECT cache_key, expires_at, payload FROM _tram_cache_entries
		WHERE slot = $1 AND octet_length(cache_key) <= $2 AND octet_length(payload) <= $3`, slot, maxKey, maxPayload).
		Scan(&e.key, &e.expires, &e.payload)
	return e, err
}

func (databaseStore) write(ctx db.Context, slot byte, e entry) error {
	// Concurrent misses can still take a lock, but need not rewrite an
	// identical live entry or extend its expiry. If it expires while we
	// wait for the database, the read check forces another miss.
	_, err := ctx.DB().ExecContext(ctx, `INSERT INTO _tram_cache_entries (slot, cache_key, expires_at, payload)
		VALUES ($1, $2, $3, $4) ON CONFLICT (slot) DO UPDATE SET
		cache_key = excluded.cache_key, expires_at = excluded.expires_at, payload = excluded.payload
		WHERE _tram_cache_entries.expires_at <= $5
		   OR _tram_cache_entries.cache_key <> excluded.cache_key
		   OR _tram_cache_entries.payload <> excluded.payload`,
		slot, e.key, e.expires, e.payload, time.Now().UnixNano())
	return err
}
