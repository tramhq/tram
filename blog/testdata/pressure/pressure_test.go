package pressure

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const held = "Busy\n\ninterrupted"

var guest = &http.Client{
	Timeout:       5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func get(t *testing.T, address string) string {
	t.Helper()
	r, err := guest.Get(address)
	check(t, err)
	defer r.Body.Close()
	data, err := io.ReadAll(r.Body)
	check(t, err)
	if r.StatusCode != 200 {
		t.Fatalf("GET %s: %s %s", address, r.Status, data)
	}
	return string(data)
}

func inspect(t *testing.T, base string) snapshot {
	var s snapshot
	check(t, json.Unmarshal([]byte(get(t, base+"/inspect")), &s))
	if s.Before.MaxOpenConnections != 1 || s.After.MaxOpenConnections != 1 || s.After.OpenConnections != 1 {
		t.Fatalf("expected one app connection, got %+v", s.After)
	}
	if n := s.After.WaitCount - s.Before.WaitCount; n != 0 {
		t.Logf("inspection waits=%d duration=%s", n, s.After.WaitDuration-s.Before.WaitDuration)
	}
	return s
}

type trip struct {
	start, post, redirect, end time.Time
	beforeClaim                int64
	initialGET                 time.Duration
	before, after              []string
	replyID                    string
}

var paths = map[string]string{"Busy": "/posts/1", "Quiet": "/posts/2"}

// The synthetic bodies are distinct, unescaped ASCII.
var replyItem = regexp.MustCompile(`<p data-tram-item><time>[^<]*</time>([^<]*)</p>`)

func displayed(t *testing.T, page, heading string) []string {
	t.Helper()
	items := replyItem.FindAllStringSubmatch(page, -1)
	if !strings.Contains(page, "<h1>"+heading+"</h1>") || len(items) != strings.Count(page, "data-tram-item") || len(items) > 25 {
		t.Fatalf("invalid page for %q with %d replies", heading, len(items))
	}
	bodies := make([]string, len(items))
	for i, item := range items {
		bodies[i] = item[1]
	}
	return bodies
}

func submit(t *testing.T, base, path string, form url.Values) {
	t.Helper()
	check(t, postReply(guest, base, path, form))
}

func postReply(client *http.Client, base, path string, form url.Values) error {
	res, err := client.PostForm(base+path+"/comments", form)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != 303 || res.Header.Get("Location") != path {
		return fmt.Errorf("POST %s: %s redirect %q", form.Get("body"), res.Status, res.Header.Get("Location"))
	}
	return nil
}

func reply(t *testing.T, base, msg string, all map[string]int) trip {
	return routedReply(t, base, base, base, false, msg, all)
}

func routedReply(t *testing.T, base, writer, follow string, keyed bool, msg string, all map[string]int) trip {
	title, body, _ := strings.Cut(msg, "\n\n")
	path := paths[title]
	x := trip{start: time.Now()}
	page := get(t, base+path)
	x.initialGET = time.Since(x.start)
	x.before = displayed(t, page, title)
	if !strings.Contains(page, "New comment") {
		t.Fatalf("missing comment form for %q", title)
	}
	if msg == held {
		// Bracket the first claim on the database clock. Never infer the
		// original lease length from the duration of the retry lease.
		x.beforeClaim = inspect(t, base).Now
	}
	form := url.Values{"body": {body}}
	if keyed {
		x.replyID = replyID(t, page, title, "")
		form.Set("reply_id", x.replyID)
	}
	x.post = time.Now()
	submit(t, writer, path, form)
	x.redirect = time.Now()
	page = get(t, follow+path)
	x.end = time.Now()
	if keyed {
		replyID(t, page, title, x.replyID)
	}
	x.after = displayed(t, page, title)
	if !slices.Contains(x.after, body) {
		t.Fatalf("missing reply %q after redirect", body)
	}
	for i, item := range x.after {
		if all[title+"\n\n"+item] != 1 || slices.Contains(x.after[:i], item) {
			t.Fatalf("unexpected or repeated reply %q on %s after redirect", item, title)
		}
	}
	t.Logf("%s 3 requests max=%s POST=%s", body, max(x.initialGET, x.redirect.Sub(x.post), x.end.Sub(x.redirect)), x.redirect.Sub(x.post))
	return x
}

// The SQL snapshot alone cannot catch a reply rendered on another post.
func pages(t *testing.T, base string, all map[string]int) {
	for title, path := range paths {
		page := get(t, base+path)
		count := 0
		for msg := range all {
			owner, body, _ := strings.Cut(msg, "\n\n")
			want := 0
			if owner == title {
				want = 1
				count++
			}
			if got := strings.Count(page, body); got != want || strings.Count(page, "</time>"+body+"</p>") != want {
				t.Fatalf("GET %s showed %q %d times, want %d", path, body, got, want)
			}
		}
		if !strings.Contains(page, "<h1>"+title+"</h1>") || strings.Count(page, "data-tram-item") != count {
			t.Fatalf("GET %s expected %s with %d replies", path, title, count)
		}
	}
}

func TestReplyPressure(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check pressure from the repository root")
	}
	t.Log("two authors and posts, one connection, 5s per HTTP request, SMTP hold <20s, ready backlog within 10s, retry within 5s of lease expiry")
	t.Log("one baseline, four sequential, one interrupted, two busy queued, then four busy and one quiet concurrently")
	dsn := seed(t)
	l, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	check(t, err)
	defer l.Close()
	base, kill := start(t, dsn, l.Addr().String())
	all := map[string]int{}
	before := inspect(t, base)
	report := func(phase string, pending map[string]int) snapshot {
		return before.report(t, base, phase, all, pending)
	}
	for i, msg := range []string{"Quiet\n\nbaseline", "Busy\n\nsteady1", "Busy\n\nsteady2", "Busy\n\nsteady3", "Quiet\n\nsteady4"} {
		all[msg]++
		x := reply(t, base, msg, all)
		mail := receive(t, l, x.post.Add(5*time.Second))
		if mail.body != msg {
			t.Fatalf("got %q want %q", mail.body, msg)
		}
		mail.accept(t)
		t.Logf("POST start to SMTP completion=%s redirect to completion=%s", time.Since(x.post), time.Since(x.redirect))
		if i == 0 || i == 4 {
			report("drained", nil)
		}
	}
	all[held]++
	first := reply(t, base, held, all)
	stalled := receive(t, l, first.post.Add(5*time.Second))
	if stalled.body != held {
		t.Fatalf("unexpected stalled mail %q", stalled.body)
	}
	hold := time.Now()
	pending := map[string]int{held: 1}
	leased := report("first claim", pending)
	if first.beforeClaim == 0 || leased.Attempt != 1 || leased.Due < first.beforeClaim+60 || leased.Due > leased.Now+60 {
		t.Fatalf("first SMTP attempt=%d due=%d, want attempt 1 with a 60s lease ending in [%d, %d]", leased.Attempt, leased.Due, first.beforeClaim+60, leased.Now+60)
	}
	msgs := []string{
		"Busy\n\nqueued1", "Busy\n\nqueued2",
		"Quiet\n\nquiet-guest", "Busy\n\nburst1", "Busy\n\nburst2", "Busy\n\nburst3", "Busy\n\nburst4",
	}
	trips := make([]trip, len(msgs))
	for i, msg := range msgs[:2] {
		pending[msg]++
		all[msg]++
		trips[i] = reply(t, base, msg, all)
	}
	if s := report("backlog", pending); s.Attempt != 1 || s.Due != leased.Due || s.Now >= s.Due {
		t.Fatal("lost first lease while building the backlog")
	}
	t.Run("burst", func(t *testing.T) {
		// The runner allocates one parallel slot per trip. All wait here
		// until the parent returns and releases them together.
		for i := 2; i < len(msgs); i++ {
			msg := msgs[i]
			pending[msg]++
			all[msg]++
			_, name, _ := strings.Cut(msg, "\n\n")
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				trips[i] = reply(t, base, msg, all)
			})
		}
	})
	if t.Failed() {
		t.FailNow()
	}
	overlap := 0
	for _, x := range trips[3:] {
		if x.start.Before(trips[2].end) && x.end.After(trips[2].start) {
			overlap++
		}
	}
	if overlap == 0 {
		t.Fatal("inconclusive burst: no busy HTTP trip overlapped the quiet guest")
	}
	s := report("held", pending)
	pages(t, base, all)
	if s.Attempt != 1 || s.Due != leased.Due || s.Now >= s.Due || time.Since(hold) >= 20*time.Second {
		t.Fatal("lease lost or hold exceeded", time.Since(hold))
	}
	stalled.interrupt(t, kill)
	t.Logf("hold=%s quiet trip overlaps=%d interrupted before acceptance=1", time.Since(hold), overlap)

	restart := time.Now()
	base, _ = start(t, dsn, l.Addr().String())
	before = snapshot{}
	for range msgs {
		mail := receive(t, l, restart.Add(10*time.Second))
		if mail.body == held || pending[mail.body] != 1 {
			t.Fatalf("unexpected delivery %q", mail.body)
		}
		mail.accept(t)
		delete(pending, mail.body)
		x := trips[slices.Index(msgs, mail.body)]
		t.Logf("%q ready after restart=%s POST start to completion=%s redirect to completion=%s", mail.body, time.Since(restart), time.Since(x.post), time.Since(x.redirect))
	}
	s = report("ready drained", pending)
	if s.Attempt != 1 || s.Due != leased.Due || s.Now >= s.Due || time.Since(restart) >= 10*time.Second {
		t.Fatal("ready messages missed recovery budget or original lease changed")
	}
	pages(t, base, all)
	retry := receive(t, l, hold.Add(66*time.Second))
	s = report("retry", pending)
	// Each claim sets due to database time plus 60 seconds. Compare the
	// two claims on that clock, even with a remote PostgreSQL server.
	lag := s.Due - 60 - leased.Due
	if retry.body != held || s.Attempt != 2 || s.Now < leased.Due || s.Now > leased.Due+5 || lag < 0 || lag > s.Now-leased.Due {
		t.Fatalf("unexpected retry %q attempt=%d claim lag=%ds observed lag=%ds", retry.body, s.Attempt, lag, s.Now-leased.Due)
	}
	retry.accept(t)
	t.Logf("retry claim after expiry=%ds POST start to completion=%s", lag, time.Since(first.post))
	report("recovered", nil)
	noExtraMail(t, l)
	t.Logf("accepted=%d interrupted=1 guest HTTP requests=%d plus 4 page checks", len(all), 3*len(all))
}

func (before *snapshot) report(t *testing.T, base, phase string, all, pending map[string]int, otherClaims ...string) snapshot {
	t.Helper()
	s := inspect(t, base)
	load := s.Before
	// Acknowledgement commits after the relay sends its final response.
	deadline := time.Now().Add(2 * time.Second)
	for len(s.Pending) > len(pending) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		s = inspect(t, base)
	}
	if len(s.OtherClaims) != len(otherClaims) || !maps.Equal(s.Replies, all) || !maps.Equal(s.Pending, pending) {
		t.Fatalf("%s got replies %v pending %v other claims %v, want %v and %v", phase, s.Replies, s.Pending, s.OtherClaims, all, pending)
	}
	for _, c := range s.OtherClaims {
		if !slices.Contains(otherClaims, c.Body) {
			t.Fatalf("%s unexpected claim %+v", phase, c)
		}
	}
	t.Logf("%s replies=%d pending=%d pool waits=%d duration=%s cap=%d heap=%d KiB goroutines=%d", phase, len(s.Replies), len(s.Pending), load.WaitCount-before.After.WaitCount, load.WaitDuration-before.After.WaitDuration, load.MaxOpenConnections, s.HeapBytes/1024, s.Goroutines)
	*before = s
	return s
}

func noExtraMail(t *testing.T, l *net.TCPListener) {
	check(t, l.SetDeadline(time.Now().Add(time.Second)))
	if extra, err := l.Accept(); !errors.Is(err, os.ErrDeadlineExceeded) {
		if extra != nil {
			extra.Close()
		}
		t.Fatalf("unexpected SMTP connection after drain: %v", err)
	}
}
