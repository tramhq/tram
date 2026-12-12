package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDatabaseFillReplacement(t *testing.T) {
	d := revisionDB(t)
	ctx := revisionContext{t.Context(), d}
	if _, err := Schema()(ctx, d); err != nil {
		t.Fatal(err)
	}
	store := Database()
	check := func(want entry) {
		t.Helper()
		got, err := store.read(ctx, 1)
		if err != nil || got != want {
			t.Fatalf("read slot: %+v, %v, want %+v", got, err, want)
		}
	}
	fill := func(value, want entry) {
		t.Helper()
		if err := store.write(ctx, 1, value); err != nil {
			t.Fatal(err)
		}
		check(want)
	}

	first := entry{"a", time.Now().Add(time.Hour).UnixNano(), `"first"`}
	fill(first, first)
	later := first
	later.expires += int64(time.Minute)
	fill(later, first) // A duplicate must not extend the first fill's lifetime.
	revisionExec(t, d, "UPDATE _tram_cache_entries SET expires_at = 0")
	fill(later, later)
	changed := entry{"a", later.expires, `"changed"`}
	fill(changed, changed)
	collision := entry{"b", changed.expires, changed.payload}
	fill(collision, collision)
	revisionExec(t, d, "UPDATE _tram_cache_entries SET payload = '{'")
	fill(collision, collision)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.write(revisionContext{cancelled, d}, 1, first); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled write: %v", err)
	}
	check(collision)
}
