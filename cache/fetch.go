// Package cache reuses public data while the rows it depends on are unchanged.
package cache

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/cachectx"
	"github.com/tramhq/tram/internal/watch"
)

const (
	maxPayload = 128 << 10
	maxKey     = 2048
)

// Key identifies a projection of one group's rows.
type Key struct {
	group     Group
	id        int64
	namespace string
}

// Key names the data for rows where g.By equals id. Give each representation
// a distinct namespace (up to 256 bytes) and change it when the format changes.
func (g Group) Key(id int64, namespace string) Key {
	return Key{g, id, namespace}
}

// Only a known pool excludes transaction-local reads. Even a tracing
// wrapper can hide a transaction whose revision will be reused on rollback.
func (k Key) revision(ctx db.Context) string {
	switch ctx.DB().(type) {
	case *sql.DB, *db.Database:
	default:
		return ""
	}
	if k.id <= 0 || k.namespace == "" || len(k.namespace) > 256 {
		return ""
	}
	revision, err := k.group.revision(ctx, k.id)
	if err != nil {
		return ""
	}
	return strconv.FormatInt(revision, 10)
}

func (k Key) name(revision string, versioned bool) string {
	if revision == "" {
		return ""
	}
	name := fmt.Sprintf("%q/%q/%d/%q/%s", k.group.Table, k.group.By, k.id, k.namespace, revision)
	// Plain Fetch can publish newer rows under an old key during a commit.
	// Only use verified fills when returning a revision to the caller.
	if versioned {
		name = "verified/" + name
	}
	if len(name) > maxKey {
		return ""
	}
	return name
}

// Fetch reuses a value for up to ttl. Only load data safe to share across all
// readers of key, representable by a JSON round trip and derived from the
// tracked rows. Only *sql.DB and *db.Database use the cache. Transactions and
// custom executors bypass it. Store failures and values larger than 128 KiB
// of JSON cost a miss, never the result of a successful load.
func Fetch[T any](ctx db.Context, key Key, ttl time.Duration, load func(db.Context) (T, error)) (T, error) {
	value, _, err := fetch(ctx, key, ttl, load, false)
	return value, err
}

// FetchVersioned also returns the group's decimal revision for ordering
// snapshots. It checks the revision even without a store. A concurrent change
// during a miss can cause one retry, so load must be safe to repeat. An empty
// revision means the value could not be ordered (including transactions,
// custom executors, failed revision reads or another change on retry).
func FetchVersioned[T any](ctx db.Context, key Key, ttl time.Duration, load func(db.Context) (T, error)) (T, string, error) {
	if r, ok := ctx.(*watch.Read); ok {
		value, revision, err := fetch(r.Context, key, ttl, load, true)
		r.Record(revisions(key.group), key.id, revision)
		return value, revision, err
	}
	return fetch(ctx, key, ttl, load, true)
}

func fetch[T any](ctx db.Context, key Key, ttl time.Duration, load func(db.Context) (T, error), versioned bool) (T, string, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, "", err
	}
	store, _ := cachectx.Store(ctx).(Store)
	if ttl <= 0 {
		store = nil
	}
	// Resolve before loading. A slow fill cannot impersonate a new revision.
	var revision string
	if store != nil || versioned {
		revision = key.revision(ctx)
	}
	for attempt := 0; ; attempt++ {
		var slot byte
		name := key.name(revision, versioned)
		if store != nil && name != "" {
			// Hash only for placement. Always compare the full key.
			slot = sha256.Sum256([]byte(name))[0]
			e, err := store.read(ctx, slot)
			var hit T
			if err == nil && e.key == name && e.expires > time.Now().UnixNano() &&
				len(e.payload) <= maxPayload && json.Unmarshal([]byte(e.payload), &hit) == nil {
				return hit, revision, ctx.Err()
			}
		}

		if err := ctx.Err(); err != nil {
			return zero, "", err
		}
		value, err := load(ctx)
		if err != nil {
			return value, "", err
		}
		if err := ctx.Err(); err != nil {
			return zero, "", err
		}
		if revision == "" {
			return value, "", nil
		}
		if versioned {
			// Rows may be newer than the revision read before the query.
			if after := key.revision(ctx); after != revision {
				if after == "" || attempt > 0 {
					return value, "", ctx.Err()
				}
				revision = after
				continue
			}
		}
		if store != nil && name != "" {
			if data, err := json.Marshal(value); err == nil && len(data) <= maxPayload {
				_ = store.write(ctx, slot, entry{name, time.Now().Add(ttl).UnixNano(), string(data)})
			}
		}
		return value, revision, ctx.Err()
	}
}
