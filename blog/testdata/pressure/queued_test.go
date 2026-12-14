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
	want := map[string]int{}
	receipts := map[string]string{}
	for i := range forms {
		c := &copies[i%old]
		c.posts++
		forms[i] = emptyForm(t, c.base, fmt.Sprintf("Busy\n\nreply %d", i+1))
		body := forms[i].Get("body")
		want["Corrected\n\n"+body]++
		receipts[forms[i].Get("reply_id")] = fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	}
	if len(receipts) != len(forms) {
		t.Fatalf("expected %d distinct reply forms", replies)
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
		// Keep POSTs alive through up to twelve sequential two-second reads.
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
	reads := map[string]int{}
	for i, c := range copies {
		t.Logf("copy %d", i+1)
		readWhileQueued(t, c.base, first, reads)
	}
	// First activity snapshot on the editor transaction, after all reads.
	// This includes any additional pools that /pool doesn't know about.
	total := 0
	if overlap {
		writerPool(t, copies[old].base)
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
		t.Fatal("a POST returned before the editor released the title")
	}
	if overlap {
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
	base := copies[len(copies)-1].base
	type record struct {
		kind  string
		id    int64
		value string
	}
	verify := func(retries int) []record {
		t.Helper()
		s := inspect(t, base)
		if !maps.Equal(s.Replies, want) || !maps.Equal(s.Pending, want) || len(s.OtherClaims) != 0 {
			t.Fatal("unexpected replies or pending notifications after correction")
		}
		checkReplies(t, "after correction", displayed(t, get(t, base+path), "Corrected"), s.Comments["Corrected"])
		checkList(t, get(t, base+routes.PostsPath()), "Corrected")
		// Counts alone would allow a retry to replace an earlier row.
		rows, err := d.QueryContext(ctx, `
			SELECT 'reply' AS kind, id, body FROM comments
			UNION ALL SELECT 'mail', id, body FROM _tram_mail
			UNION ALL SELECT 'receipt', id, request_key FROM reply_receipts
			ORDER BY kind, id`)
		checkDB(t, "read saved IDs", err)
		saved, err := db.Collect(rows, func(row db.Scanner) (record, error) {
			var r record
			err := row.Scan(&r.kind, &r.id, &r.value)
			return r, err
		})
		checkDB(t, "collect saved IDs", err)
		if len(saved) != 3*len(forms) {
			t.Fatalf("got %d rows, want one reply, receipt and notification per form", len(saved))
		}
		for key, digest := range receipts {
			var count int
			err := d.QueryRowContext(ctx, "SELECT count(*) FROM reply_receipts WHERE request_key=$1 AND story_number=1 AND body_hash=$2", key, digest).Scan(&count)
			checkDB(t, "check receipt", err)
			if count != 1 {
				t.Fatal("expected one matching receipt per form")
			}
		}
		t.Logf("verified %d replies, receipts and pending notifications after %d retries", len(s.Replies), retries)
		return saved
	}
	original := verify(0)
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
	if !slices.Equal(verify(retries), original) {
		t.Fatal("retry changed a reply, receipt or notification ID")
	}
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

func readWhileQueued(t *testing.T, base, first string, reads map[string]int) {
	read := func(path string) string {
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
		reads[res.Request.URL.String()]++
		t.Logf("GET %s during wait took %s", path, elapsed)
		return string(body)
	}
	var previous string
	for _, title := range []string{first, "Busy"} {
		page := read(paths[title])
		checkReplies(t, "during correction", displayed(t, page, title), nil)
		previous = replyID(t, page, title, previous)
		if !strings.Contains(page, "<p>Story "+title+"</p>") {
			t.Fatalf("missing story body for %s", title)
		}
	}
	checkList(t, read(routes.PostsPath()), "Busy")
}

func checkList(t *testing.T, list, title string) {
	t.Helper()
	if !strings.Contains(list, "<h1>Posts</h1>") || strings.Count(list, "<article>") != 2 ||
		!strings.Contains(list, `href="`+paths["Busy"]+`">`+title+`</a>`) ||
		!strings.Contains(list, `href="`+paths["Quiet"]+`">Quiet</a>`) {
		t.Fatalf("expected %s and Quiet on the post list", title)
	}
}
