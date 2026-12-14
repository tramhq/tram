package pressure

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tramhq/tram/db"
)

func TestMailCopies1x1(t *testing.T) { compareCopies(t, 1, 1) }
func TestMailCopies2x2(t *testing.T) { compareCopies(t, 2, 2) }
func TestMailCopies4x2(t *testing.T) { compareCopies(t, 4, 2) }
func TestMailCopies8x2(t *testing.T) { compareCopies(t, 8, 2) }
func TestMailCopies8x8(t *testing.T) { compareCopies(t, 8, 8) }

func compareCopies(t *testing.T, copies, slots int) {
	if !*enabled {
		t.Skip("run go run ./internal/check copies from the repository root")
	}
	mode := "uncapped"
	if copies > slots {
		mode = "capped"
	} else if copies == 1 {
		mode = "single-copy baseline"
	}
	t.Logf("PostgreSQL copies=%d, one worker, connection and memory cache each. Loopback relay %s, Busy slots=%d", copies, mode, slots)
	mailBurst(t, copies, slots)
}

const quiet = "Quiet\n\nafter-burst"

// Start with a receiver at DATA for every worker. After release a free
// receiver takes the next connection from any sender. Limit only the Busy
// acceptance delay and handshake. Quiet never needs a relay slot.
func acceptBurst(t *testing.T, parked []transfer, total, slots int, read func(*testing.T, time.Time) transfer, release time.Time) {
	inUse := make(chan struct{}, slots)
	var mu sync.Mutex
	var intervals []window
	accept := func(t *testing.T, m transfer) {
		if m.body == quiet {
			m.accept(t)
			return
		}
		inUse <- struct{}{}
		defer func() { <-inUse }()
		start := time.Now()
		time.Sleep(25 * time.Millisecond)
		m.accept(t)
		end := time.Now()
		mu.Lock()
		intervals = append(intervals, window{start, end})
		mu.Unlock()
	}
	remaining := make(chan struct{}, total-len(parked))
	for range cap(remaining) {
		remaining <- struct{}{}
	}
	close(remaining)
	together(t, "accept", len(parked), func(t *testing.T, i int) {
		accept(t, parked[i])
		for range remaining {
			accept(t, read(t, release.Add(20*time.Second)))
		}
	})
	var peak int
	var occupied time.Duration
	for _, w := range intervals {
		occupied += w.end.Sub(w.start)
		active := 0
		for _, other := range intervals {
			if !other.start.After(w.start) && other.end.After(w.start) {
				active++
			}
		}
		peak = max(peak, active)
	}
	if len(intervals) != 80 || peak > slots || len(parked) > 1 && peak < 2 {
		t.Fatalf("invalid Busy acceptance overlap, messages=%d peak=%d slots=%d", len(intervals), peak, slots)
	}
	t.Logf("Busy relay peak=%d of %d slots, total occupied=%s", peak, slots, occupied)
}

// A final refresh could hide a stale cross-copy redirect. Each read can
// include overlapping writes, but must include completed ones. FindForReply
// locks the post before insertion, so the observed IDs define commit order.
func checkVisits(t *testing.T, dsn string, visits []visit, comments map[string][]comment) {
	submitted := map[string]visit{}
	receipts := map[string]string{}
	var http []time.Duration
	for _, v := range visits {
		submitted[v.message] = v
		title, body, _ := strings.Cut(v.message, "\n\n")
		if v.replyID == "" || receipts[v.replyID] != "" {
			t.Fatalf("missing or repeated reply ID for %q", v.message)
		}
		receipts[v.replyID] = fmt.Sprintf("%s/%x", title, sha256.Sum256([]byte(body)))
		http = append(http, v.initialGET, v.redirect.Sub(v.post), v.end.Sub(v.redirect))
	}
	t.Logf("guest HTTP n=%d p95=%s max=%s", len(http), p95(http), slices.Max(http))
	for _, v := range visits {
		title, _, _ := strings.Cut(v.message, "\n\n")
		seq := comments[title]
		verify := func(start, end time.Time, got []string) {
			lo, hi := 0, len(seq)
			for i, c := range seq {
				x := submitted[title+"\n\n"+c.Body]
				if !x.redirect.After(start) {
					lo = max(lo, i+1)
				}
				if x.post.After(end) {
					hi = min(hi, i)
				}
			}
			for n := lo; n <= hi; n++ {
				if slices.EqualFunc(seq[max(0, n-25):n], got, func(c comment, b string) bool { return c.Body == b }) {
					return
				}
			}
			t.Fatalf("%q page inconsistent with %d..%d committed replies, got %v", v.message, lo, hi, got)
		}
		verify(v.start, v.start.Add(v.initialGET), v.before)
		verify(v.redirect, v.end, v.after)
	}
	d, err := db.Open(t.Context(), dsn)
	checkDB(t, "open receipt observer", err)
	defer d.Close()
	rows, err := d.QueryContext(t.Context(), `SELECT request_key, title, body_hash FROM reply_receipts LEFT JOIN posts ON story_number=posts.id`)
	checkDB(t, "read receipts", err)
	defer rows.Close()
	for rows.Next() {
		var key, title, hash string
		checkDB(t, "read receipt", rows.Scan(&key, &title, &hash))
		if receipts[key] != title+"/"+hash {
			t.Fatal("unexpected receipt, story or reply body")
		}
		delete(receipts, key)
	}
	checkDB(t, "read receipts", rows.Err())
	if len(receipts) != 0 {
		t.Fatal("missing reply receipts", len(receipts))
	}
}
