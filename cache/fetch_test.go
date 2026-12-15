package cache_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

var discussion = cache.Group{Table: "comments", By: "post_id"}
var replies = discussion.Key(1, "replies-v1")

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func database(t *testing.T) *db.Database {
	t.Helper()
	d, err := db.Open(t.Context(), testdb.URL(t))
	must(t, err)
	t.Cleanup(func() { must(t, d.Close()) })
	must(t, db.Apply(t.Context(), d))
	_, err = d.ExecContext(t.Context(), "CREATE TABLE comments (id BIGINT PRIMARY KEY, post_id BIGINT NOT NULL, body TEXT NOT NULL)")
	must(t, err)
	_, err = cache.Schema(discussion)(t.Context(), d)
	must(t, err)
	return d
}

func request(t *testing.T, d *db.Database, store cache.Store, run func(*app.Context)) {
	t.Helper()
	router := app.NewRouter(d)
	router.Handle("GET /", func(ctx *app.Context) error {
		run(ctx)
		return nil
	})
	w := httptest.NewRecorder()
	cache.WithStore(router, store).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", "/", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /: %d", w.Code)
	}
}

func both(t *testing.T, run func(*testing.T, *app.Context)) {
	t.Helper()
	for name, s := range map[string]cache.Store{"memory": cache.Memory(), "database": cache.Database()} {
		t.Run(name, func(t *testing.T) {
			request(t, database(t), s, func(c *app.Context) { run(t, c) })
		})
	}
}

func TestHitAndIsolation(t *testing.T) {
	d := database(t)
	calls := 0
	fetch := func(s cache.Store, want int) {
		t.Helper()
		request(t, d, s, func(c *app.Context) {
			v, err := cache.Fetch(c, replies, time.Hour, func(db.Context) ([]string, error) {
				calls++
				return []string{"shared"}, nil
			})
			must(t, err)
			if calls != want || len(v) != 1 || v[0] != "shared" {
				t.Fatalf("load count %d, want %d, got %q", calls, want, v)
			}
			v[0] = "private"
		})
	}
	m := cache.Memory()
	fetch(m, 1)
	fetch(m, 1)
	fetch(m, 1)
	fetch(cache.Memory(), 2)
	fetch(cache.Database(), 3)
	fetch(cache.Database(), 3)
	fetch(nil, 4)
}

type childContext struct {
	context.Context
	executor db.Executor
}

func (c childContext) DB() db.Executor { return c.executor }

func withCancel(parent db.Context) (db.Context, context.CancelFunc) {
	// A driver can still be watching the original context after a query returns.
	ctx, cancel := context.WithCancel(parent)
	return childContext{ctx, parent.DB()}, cancel
}

func TestLoaderFailures(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		want := errors.New("load failed")
		_, err := cache.Fetch(c, replies, time.Hour, func(db.Context) (string, error) { return "partial", want })
		if err != want {
			t.Fatalf("loader error: %v", err)
		}
		ctx, cancel := withCancel(c)
		defer cancel()
		_, err = cache.Fetch(ctx, replies, time.Hour, func(db.Context) (string, error) { cancel(); return "cancelled", nil })
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel during load: %v", err)
		}
		_, err = cache.Fetch(ctx, replies, time.Hour, func(db.Context) (string, error) { t.Fatal("loaded after cancellation"); return "", nil })
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel before load: %v", err)
		}
		assertRead(t, c, replies, "fresh", "fresh")
	})
}

func assertRead(t *testing.T, c db.Context, key cache.Key, load, want string) {
	t.Helper()
	got, err := cache.Fetch(c, key, time.Hour, func(db.Context) (string, error) { return load, nil })
	must(t, err)
	if got != want {
		t.Fatalf("got %.60q, want %.60q", got, want)
	}
}

func TestBypassAndExpiry(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		for _, key := range []cache.Key{
			discussion.Key(0, "unknown"),
			discussion.Key(1, strings.Repeat("a", 257)),
			cache.Group{Table: "other", By: "post_id"}.Key(1, "replies"),
		} {
			assertRead(t, c, key, "one", "one")
			assertRead(t, c, key, "two", "two")
		}
		big := strings.Repeat("x", 128<<10)
		assertRead(t, c, replies, big, big)
		v, err := cache.Fetch(c, replies, time.Millisecond, func(db.Context) (string, error) { return "current", nil })
		must(t, err)
		if v != "current" {
			t.Fatal("oversized payload was cached")
		}
		time.Sleep(5 * time.Millisecond)
		assertRead(t, c, replies, "fresh", "fresh")
		assertRead(t, c, replies, "miss", "fresh")
		assertRead(t, c, discussion.Key(1, "replies-v2"), "new format", "new format")
	})
}

func TestCacheReadFailures(t *testing.T) {
	request(t, database(t), cache.Database(), func(c *app.Context) {
		assertRead(t, c, replies, "old", "old")
		_, err := c.DB().ExecContext(c, "UPDATE _tram_cache_entries SET payload = $1", `"`+strings.Repeat("x", 128<<10)+`"`)
		must(t, err)
		assertRead(t, c, replies, "small", "small")
		for _, stmt := range []string{
			"UPDATE _tram_cache_entries SET payload = '{'",
			"UPDATE _tram_cache_entries SET cache_key = 'wrong'",
			"DROP TABLE _tram_cache_entries",
		} {
			_, err := c.DB().ExecContext(c, stmt)
			must(t, err)
			assertRead(t, c, replies, stmt, stmt)
		}
	})
}

func TestTransactionRollback(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		assertRead(t, c, replies, "initial", "initial")
		rollback := errors.New("rollback")
		err := c.Transaction(func(tx *app.Tx) error {
			assertRead(t, tx, replies, "tx", "tx")
			assertRead(t, c, replies, "captured", "captured")
			if _, err := tx.DB().ExecContext(tx, "INSERT INTO comments VALUES (1,1,'temporary')"); err != nil {
				return err
			}
			assertRead(t, c, replies, "temporary", "temporary")
			return rollback
		})
		if err != rollback {
			t.Fatalf("rollback: %v", err)
		}
		assertRead(t, c, replies, "miss", "initial")
		_, err = c.DB().ExecContext(c, "INSERT INTO comments VALUES (1,1,'permanent')")
		must(t, err)
		assertRead(t, c, replies, "permanent", "permanent")
	})
}

func TestCommitDuringFill(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		// Pause after the cold reader sees the old rows. Let a writer commit
		// and a second reader populate the new revision before it resumes.
		paused := make(chan struct{})
		resume := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			_, err := cache.Fetch(c, replies, time.Hour, func(db.Context) (string, error) {
				close(paused)
				select {
				case <-resume:
					return "old", nil
				case <-c.Done():
					return "", c.Err()
				}
			})
			done <- err
		}()
		select {
		case err := <-done:
			t.Fatalf("cold reader returned before loading: %v", err)
		case <-paused:
		}
		func() {
			defer close(resume)
			_, err := c.DB().ExecContext(c, "INSERT INTO comments VALUES (1,1,'new')")
			must(t, err)
			assertRead(t, c, replies, "new", "new")
		}()
		must(t, <-done)
		assertRead(t, c, replies, "new", "new")
	})
}

func TestMemoryCapacity(t *testing.T) {
	request(t, database(t), cache.Memory(), func(c *app.Context) {
		miss := errors.New("probe without refilling")
		loads := 0
		read := func(id int64, fill bool) bool {
			t.Helper()
			key := discussion.Key(id, "public-replies-v2")
			got, rev, err := cache.FetchVersioned(c, key, time.Hour, func(db.Context) (int64, error) {
				loads++
				if !fill {
					return 0, miss
				}
				return id, nil
			})
			if err == miss {
				return false
			}
			must(t, err)
			if got != id || rev != "0" {
				t.Fatalf("post %d got %d at revision %q", id, got, rev)
			}
			return true
		}

		for id := int64(1); id <= 256; id++ {
			read(id, true)
		}
		for id := int64(1); id <= 256; id++ {
			read(id, false)
		}
		if loads != 256 {
			t.Fatalf("two passes over 256 posts took %d loads, want 256", loads)
		}

		// Rereading post 1 makes post 2 the least recently used.
		read(1, false)
		read(257, true)
		// Hits update recency even during a probe. Read post 1 last
		// so it stays hot through the following insertions.
		for id := int64(257); id > 0; id-- {
			wantHit := id != 2
			if hit := read(id, false); hit != wantHit {
				t.Fatalf("post %d cache hit = %t, want %t", id, hit, wantHit)
			}
		}
		for id := int64(258); id <= 513; id++ {
			read(id, true)
			if !read(1, false) {
				t.Fatalf("lost frequently read post after inserting post %d", id)
			}
		}
	})
}

func TestSlots(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		for i := int64(1); i <= 257; i++ {
			// A database slot collision or memory eviction may only cost a hit.
			got, err := cache.Fetch(c, discussion.Key(i, "count"), time.Hour, func(db.Context) (int64, error) { return i, nil })
			must(t, err)
			if got != i {
				t.Fatalf("post %d got %d", i, got)
			}
		}
		var count int
		must(t, c.DB().QueryRowContext(c, "SELECT count(*) FROM _tram_cache_entries").Scan(&count))
		if count > 256 {
			t.Fatalf("database has %d slots", count)
		}
	})
}

// A query tracer may hide *sql.Tx behind db.Executor.
type tracedExecutor struct{ db.Executor }
type tracedContext struct{ db.Context }

func (c tracedContext) DB() db.Executor { return tracedExecutor{c.Context.DB()} }

func TestTracedTransactionRollback(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		body := func(ctx db.Context) string {
			t.Helper()
			got, err := cache.Fetch(ctx, replies, time.Hour, func(ctx db.Context) (string, error) {
				var body string
				err := ctx.DB().QueryRowContext(ctx, "SELECT body FROM comments WHERE post_id = 1").Scan(&body)
				return body, err
			})
			must(t, err)
			return got
		}
		rollback := errors.New("rollback")
		err := c.Transaction(func(tx *app.Tx) error {
			if _, err := tx.DB().ExecContext(tx, "INSERT INTO comments VALUES (1,1,'temporary')"); err != nil {
				return err
			}
			if got := body(tracedContext{tx}); got != "temporary" {
				t.Fatalf("in transaction: %q", got)
			}
			return rollback
		})
		if err != rollback {
			t.Fatalf("rollback: %v", err)
		}
		// The committed insert reuses the revision from the rolled-back transaction.
		_, err = c.DB().ExecContext(c, "INSERT INTO comments VALUES (1,1,'public')")
		must(t, err)
		if got := body(c); got != "public" {
			t.Fatalf("after commit: %q", got)
		}
		assertRead(t, tracedContext{c}, replies, "uncached", "uncached")
	})
}

func TestFetchVersioned(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		assertRead(t, c, replies, "unchecked", "unchecked")
		calls := 0
		load := func(ctx db.Context) (string, error) {
			calls++
			var body string
			err := ctx.DB().QueryRowContext(ctx, "SELECT COALESCE(MAX(body), '') FROM comments").Scan(&body)
			return body, err
		}
		check := func(ctx db.Context, want, revision string, count int) {
			t.Helper()
			got, rev, err := cache.FetchVersioned(ctx, replies, time.Hour, load)
			must(t, err)
			if got != want || rev != revision || calls != count {
				t.Fatalf("got %q at %q after %d loads, want %q at %q after %d", got, rev, calls, want, revision, count)
			}
		}
		check(c, "", "0", 1)
		check(c, "", "0", 1)
		rollback := errors.New("rollback")
		if err := c.Transaction(func(tx *app.Tx) error {
			if _, err := tx.DB().ExecContext(tx, "INSERT INTO comments VALUES (1,1,'temporary')"); err != nil {
				return err
			}
			check(tx, "temporary", "", 2)
			check(tracedContext{tx}, "temporary", "", 3)
			return rollback
		}); err != rollback {
			t.Fatal(err)
		}
		for i, change := range []struct{ sql, body, revision string }{
			{"INSERT INTO comments VALUES (1,1,'new')", "new", "1"},
			{"UPDATE comments SET body = 'changed'", "changed", "2"},
			{"DELETE FROM comments", "", "3"},
		} {
			_, err := c.DB().ExecContext(c, change.sql)
			must(t, err)
			check(c, change.body, change.revision, i+4)
		}
		check(c, "", "3", 6)
	})
}

func TestVersionWithoutStore(t *testing.T) {
	request(t, database(t), nil, func(c *app.Context) {
		check := func(want string) {
			t.Helper()
			got, rev, err := cache.FetchVersioned(c, replies, 0, func(db.Context) (string, error) { return "direct", nil })
			must(t, err)
			if got != "direct" || rev != want {
				t.Fatalf("got %q at %q, want direct at %q", got, rev, want)
			}
		}
		check("0")
		_, err := c.DB().ExecContext(c, "DROP TABLE _tram_cache_revisions")
		must(t, err)
		check("")
	})
}

func TestVersionChangedDuringLoad(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		calls := 0
		load := func(ctx db.Context) (int, error) {
			calls++
			_, err := ctx.DB().ExecContext(ctx, "INSERT INTO comments VALUES ($1,1,'change')", calls)
			return calls, err
		}
		got, rev, err := cache.FetchVersioned(c, replies, time.Hour, load)
		must(t, err)
		if calls != 2 || got != 2 || rev != "" {
			t.Fatalf("continuous changes: got %d at %q after %d loads", got, rev, calls)
		}
		got, rev, err = cache.FetchVersioned(c, replies, time.Hour, func(ctx db.Context) (int, error) {
			if calls == 2 {
				return load(ctx)
			}
			calls++
			return 42, nil
		})
		must(t, err)
		if calls != 4 || got != 42 || rev != "3" {
			t.Fatalf("one change: got %d at %q after %d loads", got, rev, calls)
		}
	})
}

func TestVersionedLoadFailure(t *testing.T) {
	both(t, func(t *testing.T, c *app.Context) {
		want := errors.New("load failed")
		calls := 0
		_, rev, err := cache.FetchVersioned(c, replies, time.Hour, func(ctx db.Context) (string, error) {
			calls++
			_, err := ctx.DB().ExecContext(ctx, "INSERT INTO comments VALUES (1,1,'change')")
			must(t, err)
			return "partial", want
		})
		if calls != 1 || rev != "" || err != want {
			t.Fatalf("failed load got revision %q and error %v after %d loads", rev, err, calls)
		}

		ctx, cancel := withCancel(c)
		defer cancel()
		_, rev, err = cache.FetchVersioned(ctx, replies, time.Hour, func(db.Context) (string, error) {
			calls++
			cancel()
			return "partial", nil
		})
		if calls != 2 || rev != "" || !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled load got revision %q and error %v after %d loads", rev, err, calls)
		}
	})
}

func TestConcurrentVersionedFills(t *testing.T) {
	d := database(t)
	exec := func(stmt string) {
		t.Helper()
		_, err := d.ExecContext(t.Context(), stmt)
		must(t, err)
	}
	exec("INSERT INTO comments VALUES (1,1,'shared')")
	exec("CREATE TABLE fills (slot INTEGER)")
	if d.IsPostgres() {
		exec(`CREATE FUNCTION record_fill() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN INSERT INTO fills VALUES (NEW.slot); RETURN NEW; END $$`)
		exec(`CREATE TRIGGER record_fill AFTER INSERT OR UPDATE ON _tram_cache_entries
			FOR EACH ROW EXECUTE FUNCTION record_fill()`)
	} else {
		for _, event := range []string{"INSERT", "UPDATE"} {
			exec(`CREATE TRIGGER record_` + event + ` AFTER ` + event + ` ON _tram_cache_entries
				BEGIN INSERT INTO fills VALUES (NEW.slot); END`)
		}
	}

	request(t, d, cache.Database(), func(c *app.Context) {
		// Hold each loader until every reader has missed the same revision.
		const readers = 4
		ready := make(chan struct{}, readers)
		release := make(chan struct{})
		var wg sync.WaitGroup
		for range readers {
			wg.Go(func() {
				got, rev, err := cache.FetchVersioned(c, replies, time.Hour, func(ctx db.Context) (string, error) {
					ready <- struct{}{}
					<-release
					var body string
					err := ctx.DB().QueryRowContext(ctx, "SELECT body FROM comments WHERE post_id = 1").Scan(&body)
					return body, err
				})
				if got != "shared" || rev != "1" || err != nil {
					t.Errorf("got %q at %q, %v", got, rev, err)
				}
			})
		}
		timeout := time.After(5 * time.Second)
		for range readers {
			select {
			case <-ready:
			case <-timeout:
				close(release)
				wg.Wait()
				t.Fatal("readers did not reach their loaders")
			}
		}
		close(release)
		wg.Wait()
		var fills int
		must(t, d.QueryRowContext(c, "SELECT count(*) FROM fills").Scan(&fills))
		if fills != 1 {
			t.Fatalf("%d cold readers wrote the same revision %d times, want once", readers, fills)
		}
	})
}

func TestMemorySeparatesPools(t *testing.T) {
	first, second := database(t), database(t)
	for d, body := range map[*db.Database]string{first: "first", second: "second"} {
		_, err := d.ExecContext(t.Context(), "INSERT INTO comments VALUES (1,1,$1)", body)
		must(t, err)
	}
	store := cache.Memory()
	loads := 0
	load := func(ctx db.Context) (string, error) {
		loads++
		var body string
		err := ctx.DB().QueryRowContext(ctx, "SELECT body FROM comments WHERE post_id = 1").Scan(&body)
		return body, err
	}
	check := func(d *db.Database, want string, count int) {
		t.Helper()
		request(t, d, store, func(c *app.Context) {
			for _, pool := range []db.Executor{d, d.DB} {
				ctx := childContext{c, pool}
				got, rev, err := cache.FetchVersioned(ctx, replies, time.Hour, load)
				must(t, err)
				if got != want || rev != "1" {
					t.Fatalf("got %q at %q, want %q at revision 1", got, rev, want)
				}
				plain, err := cache.Fetch(ctx, replies, time.Hour, load)
				must(t, err)
				if plain != want || loads != count {
					t.Fatalf("got %q after %d loads, want %q after %d", plain, loads, want, count)
				}
			}
		})
	}
	check(first, "first", 2)
	check(second, "second", 4)
	check(first, "first", 4)
}
