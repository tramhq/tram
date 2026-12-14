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
	// Both discussions at revision 1 use slot 209 in existing databases.
	group := Group{Table: "comments", By: "post_id"}
	firstKey := group.Key(1, "public-replies-v2").name("1", true)
	otherKey := group.Key(2, "public-replies-v2").name("1", true)
	check := func(want entry) {
		t.Helper()
		got, err := store.read(ctx, firstKey)
		if err != nil || got != want {
			t.Fatalf("read slot: %+v, %v, want %+v", got, err, want)
		}
	}
	fill := func(value, want entry) {
		t.Helper()
		if err := store.write(ctx, value); err != nil {
			t.Fatal(err)
		}
		check(want)
	}

	first := entry{firstKey, time.Now().Add(time.Hour).UnixNano(), `"first"`}
	fill(first, first)
	later := first
	later.expires += int64(time.Minute)
	fill(later, first) // A duplicate must not extend the first fill's lifetime.
	revisionExec(t, d, "UPDATE _tram_cache_entries SET expires_at = 0 WHERE slot = 209")
	fill(later, later)
	changed := entry{firstKey, later.expires, `"changed"`}
	fill(changed, changed)
	collision := entry{otherKey, changed.expires, changed.payload}
	fill(collision, collision)
	revisionExec(t, d, "UPDATE _tram_cache_entries SET payload = '{'")
	fill(collision, collision)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.write(revisionContext{cancelled, d}, first); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled write: %v", err)
	}
	check(collision)
}
