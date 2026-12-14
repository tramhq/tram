// Package cachectx lets public streams reuse the cache selected by middleware.
package cachectx

import "context"

type key struct{}

// Scope identifies one installation of cache.WithStore.
type Scope struct {
	store  any
	public bool
}

func New(store any, public bool) *Scope {
	return &Scope{store, public}
}

func (s *Scope) Bind(ctx context.Context) context.Context {
	if s == nil {
		return ctx
	}
	return context.WithValue(ctx, key{}, s)
}

func Store(ctx context.Context) any {
	if s, _ := ctx.Value(key{}).(*Scope); s != nil {
		return s.store
	}
	return nil
}

// Public returns only scopes safe to keep beyond the request.
func Public(ctx context.Context) *Scope {
	if s, _ := ctx.Value(key{}).(*Scope); s != nil && s.public {
		return s
	}
	return nil
}
