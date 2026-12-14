package pressure

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tramhq/tram/db"
)

func TestBackfillBaseline(t *testing.T) { trial(t, false, 0) }
func TestBackfillUnpaced(t *testing.T)  { trial(t, true, 0) }
func TestBackfillPaced(t *testing.T)    { trial(t, true, 20*time.Millisecond) }

type window struct{ start, end time.Time }

func maintain(t *testing.T, d *db.Database, pause time.Duration, active *[2]window) {
	ctx := t.Context()
	var commits int
	var slept time.Duration
	afterCommit := func() {
		commits++
		if pause > 0 {
			start := time.Now()
			time.Sleep(pause)
			elapsed := time.Since(start)
			if elapsed < pause {
				t.Fatalf("commit %d paused for %s, want at least %s", commits, elapsed, pause)
			}
			slept += elapsed
		}
	}
	active[0].start = time.Now()
	done, err := fill(ctx, d, afterCommit, true)
	active[0].end = time.Now()
	if err != interrupted || done != 100 {
		t.Fatalf("interruption after %d, want 100 committed updates and injected rollback (error %T)", done, err)
	}
	// With every tenth estimate supplied, -1 through 109 include 100
	// missing times. ID 110 was the first write in the aborted transaction.
	var remaining, rolledBack int
	checkDB(t, "check progress", d.QueryRow(`SELECT count(*), min(id) FROM posts
		WHERE id <= $1 AND reading_minutes=0`, lastImport).Scan(&remaining, &rolledBack))
	if remaining != 28610 || rolledBack != 110 {
		t.Fatalf("after rollback: %d missing, first %d", remaining, rolledBack)
	}
	_, err = d.Exec("UPDATE posts SET reading_minutes=71 WHERE id=$1 AND reading_minutes=0", overrideID)
	checkDB(t, "editor change", err)
	active[1].start = time.Now()
	done, err = fill(ctx, d, afterCommit, false)
	active[1].end = time.Now()
	checkDB(t, "resume", err)
	t.Logf("100 committed, third batch rolled back after one write; resumed %d. Initial=%s resume=%s", done, active[0].end.Sub(active[0].start), active[1].end.Sub(active[1].start))
	// Two initial commits, then 572 full batches and a final partial batch.
	// Sleep promises a minimum duration. There is no scheduling upper bound.
	t.Logf("commits=%d requested pause=%s total sleep=%s", commits, pause, slept)
	if commits != 575 || slept < 575*pause {
		t.Errorf("expected 575 commits each followed by a %s pause", pause)
	}
	if done != 28609 {
		t.Errorf("expected 28609 on resume, got %d", done)
	}
}

type request struct {
	at    time.Time
	id    int
	reply string
	window
	result string
}

func (r *request) send(client *http.Client, base string) string {
	path := fmt.Sprintf("/posts/%d", r.id)
	var resp *http.Response
	var err error
	if r.reply == "" {
		resp, err = client.Get(base + path)
	} else {
		resp, err = client.PostForm(base+path+"/comments", url.Values{"body": {r.reply}})
	}
	if err != nil {
		return "transport"
	}
	defer resp.Body.Close()
	page, err := io.ReadAll(resp.Body)
	if err != nil {
		return "read"
	}
	if r.reply == "" && resp.StatusCode == 200 {
		_, rest, open := strings.Cut(string(page), "<article>")
		article, _, closed := strings.Cut(rest, "</article>")
		if !open || !closed || !strings.Contains(article, "<h1>"+story(r.id)+"</h1>") {
			return "wrong heading"
		}
		if !strings.Contains(article, "<p>"+strings.Repeat("old ", words(r.id))+"</p>") {
			return "wrong article paragraph"
		}
	} else if r.reply != "" && resp.StatusCode == 303 {
		if resp.Header.Get("Location") != path {
			return "wrong redirect"
		}
	} else {
		return resp.Status
	}
	return "ok"
}

// Every 200ms, read five different articles and reply to the same one.
// A slow response can delay dispatch but never shifts the next due time.
func schedule(start time.Time) ([]request, map[string]time.Time) {
	var visits []request
	due := map[string]time.Time{}
	for i := range 150 {
		for j := range 5 {
			at := start.Add(time.Duration(i*5+j) * 40 * time.Millisecond)
			visits = append(visits, request{at: at, id: 1 + ((i*5+j)*977)%lastImport})
			if j == 0 {
				body := fmt.Sprintf("reply-%d", i)
				at = at.Add(20 * time.Millisecond)
				visits = append(visits, request{at: at, id: 1, reply: body})
				due[story(1)+"\n\n"+body] = at
			}
		}
	}
	return visits, due
}

func guests(base string, visits []request) {
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: guest.CheckRedirect, Transport: &http.Transport{DisableKeepAlives: true}}
	slots := make(chan struct{}, 32)
	var wg sync.WaitGroup
	for i := range visits {
		r := &visits[i]
		time.Sleep(time.Until(r.at))
		slots <- struct{}{}
		wg.Go(func() {
			r.start = time.Now()
			r.result = r.send(client, base)
			r.end = time.Now()
			<-slots
		})
	}
	wg.Wait()
}

func p95(d []time.Duration) time.Duration {
	slices.Sort(d)
	return d[(len(d)*95-1)/100]
}

func reportTraffic(t *testing.T, visits []request, post bool, active []window) {
	method, want, goal := "GET", 750, 250*time.Millisecond
	if post {
		method, want, goal = "POST", 150, 500*time.Millisecond
	}
	status := map[string]int{}
	var latency, dispatch, wire, overlap []time.Duration
	for _, r := range visits {
		if (r.reply != "") != post {
			continue
		}
		status[r.result]++
		latency = append(latency, r.end.Sub(r.at))
		dispatch = append(dispatch, r.start.Sub(r.at))
		wire = append(wire, r.end.Sub(r.start))
		// The brief interruption alone cannot establish service during recovery.
		if len(active) == 2 && r.start.Before(active[1].end) && r.end.After(active[1].start) {
			overlap = append(overlap, r.end.Sub(r.at))
		}
	}
	if status["ok"] != want || len(latency) != want {
		t.Errorf("%s expected %d successes, got %v", method, want, status)
	}
	if len(latency) == 0 {
		return
	}
	t.Logf("%s %v p95 dispatch delay=%s wire=%s", method, status, p95(dispatch), p95(wire))
	report := func(label string, d []time.Duration) {
		if len(d) == 0 {
			t.Errorf("no %s during resumed maintenance", method)
			return
		}
		p := p95(d)
		t.Logf("%s %s n=%d scheduled p95=%s max=%s", method, label, len(d), p, d[len(d)-1])
		if p > goal {
			t.Logf("MISS %s %s scheduled p95 %s exceeds %s", method, label, p, goal)
		}
	}
	report("whole", latency)
	if active != nil {
		report("resume overlap", overlap)
	}
}

func trial(t *testing.T, backfill bool, pause time.Duration) {
	if !*enabled {
		t.Skip("run go run ./internal/check backfill from the repository root")
	}
	t.Logf("32000 posts, 30s at 25 GET/s and 5 POST/s, 32 slots, one service connection, loopback SMTP, maintenance=%t pause=%s", backfill, pause)
	t.Log("exploratory scheduled p95 GET 250ms, POST 500ms. MISS records timing only")
	dsn := fixture(t)
	d, err := db.Open(t.Context(), dsn)
	checkDB(t, "maintenance pool", err)
	defer d.Close()
	importPosts(t, d)
	checkGuards(t, d)
	l, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	check(t, err)
	defer l.Close()
	base, _ := start(t, dsn, l.Addr().String())
	before := inspect(t, base)
	startAt := time.Now().Add(200 * time.Millisecond)
	visits, due := schedule(startAt)
	var active [2]window
	var ages []time.Duration
	received := map[string]int{}
	// Subtests keep fatal SMTP and database checks on their testing
	// goroutines. Always join the guests and report failures before audit.
	t.Run("load", func(t *testing.T) {
		t.Run("guests", func(t *testing.T) {
			t.Parallel()
			guests(base, visits)
		})
		if backfill {
			t.Run("maintenance", func(t *testing.T) {
				t.Parallel()
				time.Sleep(time.Until(startAt.Add(time.Second)))
				maintain(t, d, pause, &active)
			})
		}
		t.Run("SMTP", func(t *testing.T) {
			t.Parallel()
			for range 150 {
				m := receive(t, l, startAt.Add(50*time.Second))
				received[m.body]++
				ages = append(ages, time.Since(due[m.body]))
				m.accept(t)
			}
		})
	})
	var windows []window
	if backfill {
		windows = active[:]
	}
	reportTraffic(t, visits, false, windows)
	reportTraffic(t, visits, true, windows)
	if len(ages) > 0 {
		t.Logf("scheduled POST to SMTP DATA n=%d p95=%s max=%s", len(ages), p95(ages), slices.Max(ages))
	}
	for body := range due {
		if received[body] != 1 {
			t.Errorf("expected one delivery for %q, got %d", body, received[body])
		}
	}
	if len(due) != 150 || len(ages) != 150 {
		t.Errorf("expected 150 replies and messages, got %d and %d", len(due), len(ages))
	}
	before.report(t, base, "drained", received, nil)
	noExtraMail(t, l)
	auditPosts(t, d, backfill)
	if backfill {
		done, err := fill(t.Context(), d, func() { t.Error("unexpected commit on no-op") }, false)
		checkDB(t, "no-op", err)
		if done != 0 {
			t.Fatalf("repeated %d updates", done)
		}
	}
	if !t.Failed() {
		t.Logf("verified %d guest requests and %d deliveries, maintenance=%t pause=%s", len(visits), len(ages), backfill, pause)
	}
}
