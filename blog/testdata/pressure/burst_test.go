package pressure

import (
	"fmt"
	"net"
	"regexp"
	"slices"
	"testing"
	"time"
)

type visit struct {
	message string
	trip
}

func TestMailBurst(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check burst from the repository root")
	}
	t.Log("one worker and DB connection, two posts sharing one editor, loopback SMTP")
	t.Log("experimental targets: 500ms per guest request, 1.5s to Quiet DATA and 6s to drain after release. MISS records timing only")
	dsn := seed(t)
	l, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	check(t, err)
	defer l.Close()
	base, _ := start(t, dsn, l.Addr().String())
	before := inspect(t, base)
	replies := map[string]int{}
	arrived := map[string]time.Time{}
	// Time arrival when the receiver has read DATA, before the 250 response.
	read := func(t *testing.T, deadline time.Time) transfer {
		m := receive(t, l, deadline)
		now := time.Now()
		if replies[m.body] != 1 || !arrived[m.body].IsZero() {
			t.Fatalf("unexpected or repeated message %q", m.body)
		}
		arrived[m.body] = now
		return m
	}

	for _, n := range []int{1, 20} {
		phase := "baseline"
		if n > 1 {
			phase = "steady"
		}
		visits := make([]visit, n)
		for i := range visits {
			title := "Quiet"
			if n > 1 && i%2 == 0 {
				title = "Busy"
			}
			visits[i].message = fmt.Sprintf("%s\n\n%s-%02d", title, phase, i)
			replies[visits[i].message]++
		}
		// Schedule visits independently of SMTP. Waiting for each delivery
		// before the next guest would hide the worker's idle polling cost.
		together(t, phase, 2, func(t *testing.T, i int) {
			if i == 0 {
				start := time.Now()
				for j, v := range visits {
					time.Sleep(time.Until(start.Add(time.Duration(j) * 500 * time.Millisecond)))
					visits[j].trip = reply(t, base, v.message, replies)
				}
				return
			}
			for range visits {
				read(t, time.Now().Add(6*time.Second)).accept(t)
			}
		})
		before.report(t, base, phase, replies, nil)
		measure(t, phase, visits, arrived, time.Time{})
	}

	busy := make([]visit, 80)
	busy[0].message = held
	replies[held]++
	busy[0].trip = reply(t, base, held, replies)
	first := read(t, time.Now().Add(10*time.Second))
	pending := map[string]int{held: 1}
	// One of the 80 has reached DATA. Keep its acceptance outstanding
	// while the other 79 guests build up the queue in groups of four.
	overlap := false
	for i := 1; i < len(busy); i += 4 {
		group := busy[i:min(i+4, len(busy))]
		for j := range group {
			msg := fmt.Sprintf("Busy\n\nburst-%02d", i+j)
			group[j].message = msg
			replies[msg]++
			pending[msg]++
		}
		together(t, "busy", len(group), func(t *testing.T, j int) {
			group[j].trip = reply(t, base, group[j].message, replies)
		})
		for _, v := range group[1:] {
			if v.start.Before(group[0].end) && v.end.After(group[0].start) {
				overlap = true
			}
		}
	}
	if !overlap {
		t.Fatal("no overlapping Busy visits")
	}
	leased := before.report(t, base, "held", replies, pending)
	const quiet = "Quiet\n\nafter-burst"
	pending[quiet]++
	replies[quiet]++
	last := visit{quiet, reply(t, base, quiet, replies)}
	s := before.report(t, base, "Quiet submitted", replies, pending)
	// A later refresh could hide a truncated page on the redirect itself.
	// No other guest writes to Quiet during this visit.
	checkReplies(t, "Quiet before submission", last.before, leased.Comments["Quiet"])
	checkReplies(t, "Quiet after redirect", last.after, s.Comments["Quiet"])
	if leased.Attempt != 1 || s.Due != leased.Due || s.Attempt != 1 || s.Due > leased.Now+60 || s.Due <= s.Now || s.Due < busy[0].beforeClaim+60 {
		t.Fatal("lost first SMTP lease")
	}

	release := time.Now()
	t.Logf("first Busy POST to DATA=%s hold=%s, delaying each Busy acceptance by 25ms", arrived[held].Sub(busy[0].post), release.Sub(arrived[held]))
	time.Sleep(25 * time.Millisecond)
	first.accept(t)
	for range len(pending) - 1 {
		m := read(t, release.Add(20*time.Second))
		if m.body != quiet {
			time.Sleep(25 * time.Millisecond)
		}
		m.accept(t)
	}
	drained := before.report(t, base, "drained", replies, nil)
	drain := time.Since(release)
	measure(t, "Busy", busy[1:], arrived, release)
	measure(t, "Quiet", []visit{last}, arrived, release)
	measure(t, "first Busy", busy[:1], arrived, time.Time{})
	t.Logf("drain after release=%s", drain)
	if d := arrived[quiet].Sub(release); d > 1500*time.Millisecond {
		t.Logf("MISS Quiet DATA after release=%s (target 1.5s)", d)
	}
	if drain > 6*time.Second {
		t.Logf("MISS drain after release=%s (target 6s)", drain)
	}
	checkHistory(t, base, drained.Comments)
	noExtraMail(t, l)
	before.report(t, base, "verified", replies, nil)
	if len(arrived) != 102 || len(replies) != 102 {
		t.Fatalf("got %d messages for %d replies, want 102 each", len(arrived), len(replies))
	}
	t.Log("verified 102 messages and 306 guest requests")
}

// Use parallel subtests so a failed guest or receiver can call Fatal and
// the parent waits for the whole group before reading the results.
func together(t *testing.T, name string, n int, run func(*testing.T, int)) {
	t.Helper()
	completed := make([]bool, n)
	t.Run(name, func(t *testing.T) {
		for i := range n {
			t.Run(fmt.Sprint(i), func(t *testing.T) {
				t.Parallel()
				run(t, i)
				completed[i] = true
			})
		}
	})
	if slices.Contains(completed, false) {
		t.Fatalf("incomplete %s group", name)
	}
}

func measure(t *testing.T, phase string, visits []visit, arrived map[string]time.Time, release time.Time) {
	var get, post, reopen, age, queued, after []time.Duration
	for _, v := range visits {
		data, ok := arrived[v.message]
		if !ok {
			t.Fatalf("missing message %q", v.message)
		}
		a, b, c := v.initialGET, v.redirect.Sub(v.post), v.end.Sub(v.redirect)
		get, post, reopen = append(get, a), append(post, b), append(reopen, c)
		if max(a, b, c) > 500*time.Millisecond {
			t.Logf("MISS HTTP %q GET=%s POST=%s reopen=%s (target 500ms each)", v.message, a, b, c)
		}
		age = append(age, data.Sub(v.post))
		if !release.IsZero() {
			queued = append(queued, data.Sub(v.redirect))
			after = append(after, data.Sub(release))
		}
	}
	report := func(name string, values []time.Duration) {
		slices.Sort(values)
		n := len(values)
		t.Logf("%s %s n=%d p50=%s p95=%s max=%s", phase, name, n, values[(n-1)/2], values[(95*n-1)/100], values[n-1])
	}
	report("GET", get)
	report("POST", post)
	report("reopen", reopen)
	report("POST to DATA", age)
	if !release.IsZero() {
		report("redirect to DATA", queued)
		report("release to DATA", after)
	}
}

func checkReplies(t *testing.T, label string, got []string, want []comment) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s showed %d replies, want %d", label, len(got), len(want))
	}
	for i, body := range got {
		if body != want[i].Body {
			t.Fatalf("%s got %q, want %q for ID %d", label, body, want[i].Body, want[i].ID)
		}
	}
}

// Match page boundaries and order to actual IDs. Concurrent guests need
// not commit in the order in which they started their visits.
func checkHistory(t *testing.T, base string, comments map[string][]comment) {
	link := regexp.MustCompile(`href="(/posts/[0-9]+/comments\?before=[0-9]+)"`)
	for title, path := range paths {
		rest := comments[title]
		url, heading := path, title
		for page := 1; ; page++ {
			html := get(t, base+url)
			split := max(0, len(rest)-25)
			want := rest[split:]
			checkReplies(t, fmt.Sprintf("%s page %d", title, page), displayed(t, html, heading), want)
			next := link.FindAllStringSubmatch(html, -1)
			if split == 0 {
				if len(next) != 0 {
					t.Fatalf("unexpected earlier link on %s page %d", title, page)
				}
				t.Logf("%s pages=%d", title, page)
				break
			}
			if len(next) != 1 || next[0][1] != fmt.Sprintf("%s/comments?before=%d", path, want[0].ID) {
				t.Fatalf("bad earlier link on %s page %d", title, page)
			}
			url, heading = next[0][1], "Comments on "+title
			rest = rest[:split]
		}
	}
}
