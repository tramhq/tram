package pressure

import (
	"encoding/xml"
	"maps"
	"net"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/blog/app/models"
)

// Each copy has its own SMTP listener. Either worker can win the first
// claim, independently of which copy handled the POST.
type delivery struct {
	source int
	socket net.Conn
	err    error
}

func startCopy(t *testing.T, dsn string, source int, incoming chan<- delivery, totalCPU *time.Duration) (string, func()) {
	l, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	check(t, err)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			c, err := l.Accept()
			select {
			case incoming <- delivery{source, c, err}:
			case <-t.Context().Done():
				if c != nil {
					c.Close()
				}
				return
			}
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { l.Close(); <-done })
	return startService(t, dsn, l.Addr().String(), totalCPU)
}

func nextTransfer(t *testing.T, incoming <-chan delivery, deadline time.Time) (transfer, int) {
	t.Helper()
	select {
	case d := <-incoming:
		check(t, d.err)
		return readTransfer(t, d.socket, deadline), d.source
	case <-time.After(time.Until(deadline)):
		t.Fatal("missing SMTP delivery")
		return transfer{}, -1
	}
}

func noFurtherMail(t *testing.T, incoming <-chan delivery, wait time.Duration) {
	t.Helper()
	select {
	case d := <-incoming:
		if d.socket != nil {
			d.socket.Close()
		}
		t.Fatalf("unexpected SMTP after drain on copy %d: %v", d.source, d.err)
	case <-time.After(wait):
	}
}

func emptyForm(t *testing.T, base, msg string) url.Values {
	t.Helper()
	title, body, _ := strings.Cut(msg, "\n\n")
	page := get(t, base+paths[title])
	checkReplies(t, title+" before submission", displayed(t, page, title), nil)
	return url.Values{"body": {body}, "reply_id": {replyID(t, page, title, "")}}
}

// Read this blog's anonymous POST form. The XML decoder handles its bare
// attributes and unclosed inputs. Browser behavior is checked separately.
func replyID(t *testing.T, page, title, previous string) string {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(page))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	var form map[string]string
	var id string
	var body bool
	for {
		token, err := d.Token()
		if err != nil {
			t.Fatalf("missing guest reply form on %s: %v", title, err)
		}
		if end, ok := token.(xml.EndElement); ok && form != nil && strings.EqualFold(end.Name.Local, "form") {
			break
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		tag := strings.ToLower(start.Name.Local)
		attrs := map[string]string{}
		for _, a := range start.Attr {
			attrs[strings.ToLower(a.Name.Local)] = a.Value
		}
		if form == nil {
			if tag == "form" && strings.EqualFold(attrs["method"], "post") && attrs["action"] == paths[title]+"/comments" {
				form = attrs
			}
			continue
		}
		_, disabled := attrs["disabled"]
		if tag == "form" || tag == "fieldset" && disabled {
			t.Fatalf("nested form or disabled fieldset on %s", title)
		}
		name := attrs["name"]
		if name != "reply_id" && name != "body" {
			continue
		}
		if owner, set := attrs["form"]; disabled || set && (owner == "" || owner != form["id"]) {
			t.Fatalf("%s control is disabled or belongs to another form on %s", name, title)
		}
		if name == "reply_id" {
			if id != "" || tag != "input" || !strings.EqualFold(attrs["type"], "hidden") || !models.ValidReplyID(attrs["value"]) {
				t.Fatalf("invalid or repeated hidden reply ID on %s", title)
			}
			id = attrs["value"]
		} else {
			if _, readonly := attrs["readonly"]; readonly || body || tag != "textarea" {
				t.Fatalf("invalid or repeated reply body on %s", title)
			}
			body = true
		}
	}
	if !body || id == "" || id == previous {
		t.Fatalf("%s form needs a writable reply body and a fresh reply ID", title)
	}
	return id
}

// A later refresh could hide a missing or misplaced reply on the redirect.
func follow(t *testing.T, base, title string, form url.Values) {
	t.Helper()
	checkRedirectPage(t, get(t, base+paths[title]), title, form)
}

func checkRedirectPage(t *testing.T, page, title string, form url.Values) {
	t.Helper()
	if got := displayed(t, page, title); !slices.Equal(got, []string{form.Get("body")}) {
		t.Fatalf("%s redirect showed %q, want just %q", title, got, form.Get("body"))
	}
	replyID(t, page, title, form.Get("reply_id"))
}

func TestMailTakeover(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check takeover from the repository root")
	}
	t.Log("two copies, one connection each, 5s per HTTP request, 5s for new mail, 5s after Busy lease expiry")
	dsn := seed(t)
	incoming := make(chan delivery)
	var base [2]string
	var kill [2]func()
	var before [2]snapshot
	for i := range base {
		base[i], kill[i] = startCopy(t, dsn, i, incoming, nil)
		before[i] = inspect(t, base[i])
	}
	data, accepted := map[string]int{}, map[string]int{}
	next := func(want string, deadline time.Time) (transfer, int) {
		t.Helper()
		x, source := nextTransfer(t, incoming, deadline)
		data[x.body]++
		if x.body != want {
			t.Fatalf("copy %d sent %q, want %q", source, x.body, want)
		}
		return x, source
	}

	// Warm A's page, submit its actual form to B and follow the redirect
	// on A. Prove both the save and the claim before replaying anything.
	busy := emptyForm(t, base[0], held)
	pending := map[string]int{held: 1}
	all := maps.Clone(pending)
	lower := inspect(t, base[0]).Now
	started := time.Now()
	submit(t, base[1], paths["Busy"], busy)
	follow(t, base[0], "Busy", busy)
	pages(t, base[1], all)
	first, owner := next(held, started.Add(5*time.Second))
	live := 1 - owner
	peer := base[live]
	report := func(label string, queue map[string]int) snapshot {
		return before[live].report(t, peer, label, all, queue)
	}
	original := report("first claim", pending)
	lease := original.claim
	if lower == 0 || lease.ID <= 0 || lease.Attempt != 1 || lease.Due < lower+60 || lease.Due > original.Now+60 || lease.Due <= original.Now {
		t.Fatalf("first claim %+v, want attempt 1 due in [%d,%d]", lease, lower+60, original.Now+60)
	}
	unchanged := func(s snapshot) {
		t.Helper()
		if s.claim != lease || s.Now >= lease.Due || !slices.Equal(s.Comments["Busy"], original.Comments["Busy"]) {
			t.Fatalf("lost original Busy reply or lease %+v at %d, got %+v and %+v", lease, s.Now, s.Comments["Busy"], s.claim)
		}
	}

	// The survivor might be B, which handled the POST. Replay on A
	// while both copies are still up to guarantee a different writer.
	replay := func(on, label string) {
		submit(t, on, paths["Busy"], busy)
		follow(t, on, "Busy", busy)
		unchanged(report(label, pending))
		pages(t, on, all)
	}
	replay(base[0], "replayed on copy 0 before acceptance")

	first.acknowledge(t)
	accepted[first.body]++
	unchanged(report("accepted before 221", pending))
	first.interrupt(t, kill[owner])
	t.Logf("stopped copy %d after 250 and QUIT, before 221. Copy %d inherits Busy ID=%d attempt=%d due=%d", owner, live, lease.ID, lease.Attempt, lease.Due)
	unchanged(report("after loss", pending))
	pages(t, peer, all)
	replay(peer, "replayed on survivor")

	const fresh = "Quiet\n\nstill-here"
	quiet := emptyForm(t, peer, fresh)
	all[fresh] = 1
	post := time.Now()
	submit(t, peer, paths["Quiet"], quiet)
	follow(t, peer, "Quiet", quiet)
	mail, sender := next(fresh, post.Add(5*time.Second))
	s := inspect(t, peer)
	unchanged(s)
	if sender != live || !maps.Equal(s.Pending, all) || !maps.Equal(s.Replies, all) || len(s.OtherClaims) != 1 || s.OtherClaims[0].Attempt != 1 {
		t.Fatalf("copy %d fresh mail, got replies %v pending %v claims %+v", sender, s.Replies, s.Pending, s.OtherClaims)
	}
	mail.accept(t)
	accepted[mail.body]++
	drained := report("Quiet drained", pending)
	unchanged(drained)
	elapsed := time.Since(post)
	if elapsed > 5*time.Second {
		t.Fatalf("Quiet POST to drain took %s, want at most 5s", elapsed)
	}
	t.Logf("Quiet POST to drain=%s", elapsed)
	pages(t, peer, all)

	retry, sender := next(held, time.Now().Add(time.Duration(lease.Due-drained.Now+6)*time.Second))
	s = report("Busy retry", pending)
	lag := s.Due - 60 - lease.Due // both deadlines are in whole database seconds
	if sender != live || s.ID != lease.ID || s.Attempt != 2 || lag < 0 || lag > s.Now-lease.Due || s.Now > lease.Due+5 {
		t.Fatalf("copy %d retry %+v at %d, want attempt 2 on %+v within 5s of expiry", sender, s.claim, s.Now, lease)
	}
	retry.accept(t)
	accepted[retry.body]++
	t.Logf("Busy claim after expiry=%ds. D56 permits duplicate acceptance after loss before completion", lag)
	report("drained", nil)
	noFurtherMail(t, incoming, 2*time.Second)
	final := report("after observation", nil)
	pages(t, peer, all)
	want := map[string]int{held: 2, fresh: 1}
	if !maps.Equal(data, want) || !maps.Equal(accepted, want) ||
		!slices.Equal(final.Comments["Busy"], original.Comments["Busy"]) ||
		!slices.Equal(final.Comments["Quiet"], drained.Comments["Quiet"]) {
		t.Fatalf("revisit the crash window between acceptance and completion. DATA=%v accepted=%v saved=%v", data, accepted, final.Comments)
	}
	t.Log("verified Busy/Quiet replies=1/1 DATA=2/1 accepted=2/1 pending=0")
}
