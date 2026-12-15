package cache

import (
	"crypto/sha256"
	"database/sql"
	"net/http"
	"time"
	"weak"

	"github.com/hashicorp/golang-lru/v2"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/cachectx"
)

// Store holds disposable public values for one application database.
// Use Memory or Database when wiring the router.
type Store interface {
	read(db.Context, string) (entry, error)
	write(db.Context, entry) error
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

// Revisions are local to a database. A weak key distinguishes pools
// without keeping a retired pool alive until its entries are evicted.
type memoryKey struct {
	pool weak.Pointer[sql.DB]
	name string
}

type memoryStore struct {
	entries *lru.Cache[memoryKey, entry]
}

// Memory starts an empty cache. Use a separate instance for each router.
// It keeps up to 256 entries and evicts the least recently used first.
func Memory() Store {
	entries, err := lru.New[memoryKey, entry](256)
	if err != nil {
		return nil
	}
	return &memoryStore{entries: entries}
}

func (m *memoryStore) read(ctx db.Context, key string) (entry, error) {
	e, _ := m.entries.Get(memoryKey{weak.Make(pool(ctx)), key})
	return e, nil
}

func (m *memoryStore) write(ctx db.Context, e entry) error {
	m.entries.Add(memoryKey{weak.Make(pool(ctx)), e.key}, e)
	return nil
}

type databaseStore struct{}

// Database shares entries across restarts using the request's application database.
func Database() Store { return databaseStore{} }

// Hash only for placement. Fetch always compares the full key.
func databaseSlot(key string) byte { return sha256.Sum256([]byte(key))[0] }

func (databaseStore) read(ctx db.Context, key string) (entry, error) {
	var e entry
	err := ctx.DB().QueryRowContext(ctx,
		`SELECT cache_key, expires_at, payload FROM _tram_cache_entries
		WHERE slot = $1 AND octet_length(cache_key) <= $2 AND octet_length(payload) <= $3`, databaseSlot(key), maxKey, maxPayload).
		Scan(&e.key, &e.expires, &e.payload)
	return e, err
}

func (databaseStore) write(ctx db.Context, e entry) error {
	// Concurrent misses can still take a lock, but need not rewrite an
	// identical live entry or extend its expiry. If it expires while we
	// wait for the database, the read check forces another miss.
	_, err := ctx.DB().ExecContext(ctx, `INSERT INTO _tram_cache_entries (slot, cache_key, expires_at, payload)
		VALUES ($1, $2, $3, $4) ON CONFLICT (slot) DO UPDATE SET
		cache_key = excluded.cache_key, expires_at = excluded.expires_at, payload = excluded.payload
		WHERE _tram_cache_entries.expires_at <= $5
		   OR _tram_cache_entries.cache_key <> excluded.cache_key
		   OR _tram_cache_entries.payload <> excluded.payload`,
		databaseSlot(e.key), e.key, e.expires, e.payload, time.Now().UnixNano())
	return err
}
