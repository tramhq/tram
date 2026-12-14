// Package live limits the inputs to a public view that can follow writes
// from another server.
package live

import (
	"context"
	"time"

	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/storage"
)

type lifetime interface{ context.Context }

// Context exposes cancellation and the reads supported by app.WatchPublic.
// It cannot be passed to a database finder.
type Context struct {
	lifetime
	read db.Context
}

// From lets ordinary callers reuse a model method that takes a live.Context.
// It does not start a watch or change transaction or cache behavior.
func From(ctx db.Context) Context { return Context{ctx, ctx} }

// FetchVersioned follows cache.FetchVersioned's contract. The repeatable
// loader must depend only on public data in the group identified by key.
func FetchVersioned[T any](ctx Context, key cache.Key, ttl time.Duration, load func(db.Context) (T, error)) (T, string, error) {
	return cache.FetchVersioned(ctx.read, key, ttl, load)
}

// Attachment reads the metadata of an immutable first attachment, including
// its absence. Replacement and removal are not supported.
func (ctx Context) Attachment(a storage.Attachment) (storage.Info, error) {
	return a.Info(ctx.read)
}
