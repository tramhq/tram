package pressure

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/blog/routes"
	"github.com/tramhq/tram/db"
)

func TestQueuedReplies(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check queued from the repository root")
	}
	queuedReplies(t, 1, 4)
}

func TestReplyOverlap(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check overlap from the repository root")
	}
	queuedReplies(t, 3, 8)
}

type queuedCopy struct {
	base, name string
	crash      func()
	before     sql.DBStats
	posts      int64
}

func startQueuedCopy(t *testing.T, dsn string, overlap bool) queuedCopy {
	var c queuedCopy
	if overlap {
		// Tag only app connections. The editor and harness use the original URL.
		u, err := url.Parse(dsn)
		checkDB(t, "parse app database", err)
		c.name = "tram-" + rand.Text()
		q := u.Query()
		q.Set("application_name", c.name)
		q.Set("target_session_attrs", "primary")
		u.RawQuery = q.Encode()
		dsn = u.String()
	}
	c.base, c.crash = startService(t, dsn, "", nil, "-read-pages")
	return c
}

// Without SMTP or schedules, one POST holds the writer and the rest
// wait for it. No waiter should get the connection until the edit commits.
func (c queuedCopy) checkQueue(t *testing.T, deadline time.Time) {
	t.Helper()
	for {
		s := writerPool(t, c.base)
		if s.InUse == 1 && s.WaitCount-c.before.WaitCount == c.posts-1 && s.WaitDuration == c.before.WaitDuration {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("expected %d replies at writer pool, got %+v", c.posts, s)
		}
		time.Sleep(time.Millisecond)
	}
}

func queuedReplies(t *testing.T, old, replies int) {
	dsn := seed(t)
	overlap := old > 1
	copies := make([]queuedCopy, old)
	for i := range copies {
		copies[i] = startQueuedCopy(t, dsn, overlap)
	}
	forms := make([]url.Values, replies)
	for i := range forms {
		c := &copies[i%old]
		c.posts++
		forms[i] = emptyForm(t, c.base, fmt.Sprintf("Busy\n\nreply %d", i+1))
	}
	ctx := t.Context()
	d, err := db.Open(ctx, dsn)
	checkDB(t, "open editor", err)
	defer d.Close()
	tx, err := d.BeginTx(ctx, nil)
	checkDB(t, "start title correction", err)
	var posts sync.WaitGroup
	defer posts.Wait()
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "UPDATE posts SET title='Corrected' WHERE id=1 AND title='Busy'")
	checkDB(t, "hold title correction", err)
	n, err := result.RowsAffected()
	checkDB(t, "count corrections", err)
	if n != 1 {
		t.Fatal("expected to hold one uncommitted change to Busy")
	}

	for i := range copies {
		copies[i].before = writerPool(t, copies[i].base)
	}
	path := paths["Busy"]
	client := guest
	if overlap {
		// Keep POSTs alive through thirteen two-second reads and a two-second POST.
		client = &http.Client{Timeout: 30 * time.Second, CheckRedirect: guest.CheckRedirect}
	}
	var returned atomic.Bool
	for i, form := range forms {
		base := copies[i%old].base
		posts.Go(func() {
			err := postReply(client, base, path, form)
			returned.Store(true)
			if err != nil {
				t.Error(err)
			}
		})
	}

	deadline := time.Now().Add(2 * time.Second)
	for _, c := range copies {
		c.checkQueue(t, deadline)
	}
	first := "Busy"
	if overlap {
		copies = append(copies, startQueuedCopy(t, dsn, true))
		first = "Quiet"
	}
	base := copies[len(copies)-1].base
	var firstID string
	reads := map[string]int{}
	for i, c := range copies {
		if overlap && i == old-1 {
			// Leave the last original copy cold for Quiet until the redirect.
			continue
		}
		t.Logf("copy %d", i+1)
		id := readWhileQueued(t, c.base, first, reads, nil)
		if i == 0 {
			firstID = id
		}
	}
	var quiet url.Values
	var before []queuedRecord
	total := 0
	if overlap {
		// Post the form from copy one to the replacement, then return to copy one.
		quiet = url.Values{"body": {"replacement reply"}, "reply_id": {firstID}}
		client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: guest.CheckRedirect}
		start := time.Now()
		check(t, postReply(client, base, paths["Quiet"], quiet))
		elapsed := time.Since(start)
		if elapsed > client.Timeout {
			t.Fatalf("Quiet redirect took %s, want within 2s", elapsed)
		}
		t.Logf("Quiet redirected in %s on copy %d", elapsed, len(copies))
		page := readQueuedStory(t, copies[0].base, "Quiet", nil)
		checkRedirectPage(t, page, "Quiet", quiet)
		t.Logf("copy 1 showed the Quiet reply and a fresh form within 2s after copy %d redirected", len(copies))
		t.Logf("copy %d", old)
		readWhileQueued(t, copies[old-1].base, "Quiet", reads, quiet)
		t.Logf("copy %d showed the Quiet reply and a fresh form on its first Quiet read within 2s", old)
		before = verifyQueued(t, tx, base, nil, quiet)

		// Take the first activity snapshot after the Quiet save. This
		// includes any additional pools that /pool doesn't know about.
		writerPool(t, base)
		if len(reads) != 3*len(copies) {
			t.Fatalf("read %d distinct URLs, want three per copy", len(reads))
		}
		for i, c := range copies {
			if reads[c.base+paths["Quiet"]] != 1 || reads[c.base+paths["Busy"]] != 1 || reads[c.base+routes.PostsPath()] != 1 {
				t.Fatalf("copy %d did not serve Quiet, Busy and the index once each", i+1)
			}
			var n int
			err := tx.QueryRowContext(ctx, "SELECT count(*) FROM pg_stat_activity WHERE application_name=$1", c.name).Scan(&n)
			checkDB(t, "count app connections", err)
			if n != 2 {
				t.Fatalf("copy %d has %d PostgreSQL connections, want 2", i+1, n)
			}
			total += n
		}
	}
	for _, c := range copies[:old] {
		c.checkQueue(t, time.Time{})
	}
	if returned.Load() {
		t.Fatal("a Busy POST returned before the editor released the title")
	}
	if overlap {
		t.Log("verified one Quiet reply, receipt and pending notification before releasing Busy")
		t.Logf("read Quiet, Busy and the index within 2s each on %d copies with %d connections while %d replies waited", len(copies), total, replies)
	} else {
		t.Logf("read %d story pages and the list within 2s each while one reply held the connection and three waited", reads[copies[0].base+paths["Busy"]])
	}
	checkDB(t, "commit title correction", tx.Commit())
	posts.Wait()
	if t.Failed() {
		t.FailNow()
	}

	// In the overlap trial every retry goes through the new copy.
	original := verifyQueued(t, d, base, forms, quiet)
	for _, r := range before {
		if !slices.Contains(original, r) {
			t.Fatalf("Quiet %s changed when Busy was released", r.kind)
		}
	}
	t.Logf("verified %d replies, receipts and pending notifications after 0 retries", len(original)/3)
	if overlap {
		for _, c := range copies[:old] {
			c.crash()
			t.Log("stopped an original copy before retries")
		}
	}
	retries := 0
	for _, form := range forms {
		submit(t, base, path, form)
		retries++
	}
	if overlap {
		submit(t, base, paths["Quiet"], quiet)
		retries++
	}
	if !slices.Equal(verifyQueued(t, d, base, forms, quiet), original) {
		t.Fatal("retry changed a reply, receipt or notification ID")
	}
	t.Logf("verified %d replies, receipts and pending notifications after %d retries", len(original)/3, retries)
}

type queuedRecord struct {
	kind  string
	id    int64
	value string
}

// Use the editor transaction while Busy is locked, then its pool after commit.
func verifyQueued(t *testing.T, d db.Executor, base string, busy []url.Values, quiet url.Values) []queuedRecord {
	t.Helper()
	ctx := t.Context()
	want := map[string]int{}
	seen := map[string]bool{}
	expect := func(story int, title string, form url.Values) {
		t.Helper()
		key, body := form.Get("reply_id"), form.Get("body")
		if seen[key] {
			t.Fatal("expected distinct reply forms")
		}
		seen[key] = true
		want[title+"\n\n"+body]++
		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
		var count int
		err := d.QueryRowContext(ctx, "SELECT count(*) FROM reply_receipts WHERE request_key=$1 AND story_number=$2 AND body_hash=$3", key, story, digest).Scan(&count)
		checkDB(t, "check receipt", err)
		if count != 1 {
			t.Fatalf("found %d matching receipts, want one", count)
		}
	}
	for _, form := range busy {
		expect(1, "Corrected", form)
	}
	if quiet != nil {
		expect(2, "Quiet", quiet)
	}
	s := inspect(t, base)
	if !maps.Equal(s.Replies, want) || !maps.Equal(s.Pending, want) || len(s.OtherClaims) != 0 {
		t.Fatalf("reply or notification mismatch across %d submitted forms", len(seen))
	}
	if quiet != nil {
		checkReplies(t, "Quiet", displayed(t, get(t, base+paths["Quiet"]), "Quiet"), s.Comments["Quiet"])
	}
	if len(busy) > 0 {
		checkReplies(t, "after correction", displayed(t, get(t, base+paths["Busy"]), "Corrected"), s.Comments["Corrected"])
		checkList(t, get(t, base+routes.PostsPath()), "Corrected")
	}
	// Counts alone would allow a retry to replace an earlier row.
	rows, err := d.QueryContext(ctx, `
		SELECT 'reply' AS kind, id, body FROM comments
		UNION ALL SELECT 'mail', id, body FROM _tram_mail
		UNION ALL SELECT 'receipt', id, request_key FROM reply_receipts
		ORDER BY kind, id`)
	checkDB(t, "read saved IDs", err)
	saved, err := db.Collect(rows, func(row db.Scanner) (queuedRecord, error) {
		var r queuedRecord
		err := row.Scan(&r.kind, &r.id, &r.value)
		return r, err
	})
	checkDB(t, "collect saved IDs", err)
	if len(saved) != 3*len(seen) {
		t.Fatalf("got %d rows, want one reply, receipt and notification per form", len(saved))
	}
	return saved
}

func writerPool(t *testing.T, base string) sql.DBStats {
	t.Helper()
	var s sql.DBStats
	check(t, json.Unmarshal([]byte(get(t, base+"/pool")), &s))
	if s.MaxOpenConnections != 1 || s.OpenConnections != 1 {
		t.Fatalf("expected one writer connection, got %+v", s)
	}
	return s
}

func readQueuedPage(t *testing.T, base, path string, reads map[string]int) string {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: guest.CheckRedirect, Transport: &http.Transport{DisableKeepAlives: true}}
	start := time.Now()
	res, err := client.Get(base + path)
	check(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	check(t, err)
	elapsed := time.Since(start)
	if res.StatusCode != 200 || elapsed > client.Timeout || !strings.Contains(string(body), "</html>") {
		t.Fatalf("GET %s returned %s in %s, want full page within 2s", path, res.Status, elapsed)
	}
	if strings.Contains(string(body), "Corrected") {
		t.Fatal("uncommitted change visible")
	}
	if reads != nil {
		reads[res.Request.URL.String()]++
	}
	t.Logf("GET %s during wait took %s", path, elapsed)
	return string(body)
}

func readQueuedStory(t *testing.T, base, title string, reads map[string]int) string {
	t.Helper()
	page := readQueuedPage(t, base, paths[title], reads)
	if !strings.Contains(page, "<p>Story "+title+"</p>") {
		t.Fatalf("missing story body for %s", title)
	}
	return page
}

func readWhileQueued(t *testing.T, base, first string, reads map[string]int, redirect url.Values) string {
	var previous, firstID string
	for i, title := range []string{first, "Busy"} {
		page := readQueuedStory(t, base, title, reads)
		if i == 0 && redirect != nil {
			checkRedirectPage(t, page, title, redirect)
		} else {
			checkReplies(t, "during correction", displayed(t, page, title), nil)
		}
		previous = replyID(t, page, title, previous)
		if i == 0 {
			firstID = previous
		}
	}
	checkList(t, readQueuedPage(t, base, routes.PostsPath(), reads), "Busy")
	return firstID
}

func checkList(t *testing.T, list, title string) {
	t.Helper()
	if !strings.Contains(list, "<h1>Posts</h1>") || strings.Count(list, "<article>") != 2 ||
		!strings.Contains(list, `href="`+paths["Busy"]+`">`+title+`</a>`) ||
		!strings.Contains(list, `href="`+paths["Quiet"]+`">Quiet</a>`) {
		t.Fatalf("expected %s and Quiet on the post list", title)
	}
}
