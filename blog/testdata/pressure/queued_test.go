package pressure

import (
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
	"testing"
	"time"

	"example.com/blog/routes"
	"github.com/tramhq/tram/db"
)

func TestQueuedReplies(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check queued from the repository root")
	}
	dsn := seed(t)
	base, _ := startService(t, dsn, "", nil, "-read-pages")
	var forms [4]url.Values
	want := map[string]int{}
	receipts := map[string]string{}
	for i := range forms {
		forms[i] = emptyForm(t, base, fmt.Sprintf("Busy\n\nreply %d", i+1))
		body := forms[i].Get("body")
		want["Corrected\n\n"+body]++
		receipts[forms[i].Get("reply_id")] = fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	}
	if len(receipts) != len(forms) {
		t.Fatal("expected four distinct reply forms")
	}
	ctx := t.Context()
	d, err := db.Open(ctx, dsn)
	checkDB(t, "open editor", err)
	defer d.Close()
	tx, err := d.BeginTx(ctx, nil)
	checkDB(t, "start title correction", err)
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "UPDATE posts SET title='Corrected' WHERE id=1 AND title='Busy'")
	checkDB(t, "hold title correction", err)
	n, err := result.RowsAffected()
	checkDB(t, "count corrections", err)
	if n != 1 {
		t.Fatal("expected to hold one uncommitted change to Busy")
	}

	// No SMTP or schedules, so only the four POSTs use this pool.
	stats := func(t *testing.T) sql.DBStats {
		var s sql.DBStats
		check(t, json.Unmarshal([]byte(get(t, base+"/pool")), &s))
		return s
	}
	before := stats(t)
	queued := func(s sql.DBStats) bool {
		return s.MaxOpenConnections == 1 && s.InUse == 1 &&
			s.WaitCount-before.WaitCount == int64(len(forms)-1) && s.WaitDuration == before.WaitDuration
	}
	path := paths["Busy"]
	// internal/check gives the four submitters and the observer parallel slots.
	if !t.Run("overlap", func(t *testing.T) {
		for _, form := range forms {
			t.Run("reply", func(t *testing.T) {
				t.Parallel()
				submit(t, base, path, form)
			})
		}
		t.Run("guests", func(t *testing.T) {
			t.Parallel()
			defer tx.Rollback()
			deadline := time.Now().Add(2 * time.Second)
			for {
				s := stats(t)
				if queued(s) {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("four replies did not reach the writer pool: %+v", s)
				}
				time.Sleep(time.Millisecond)
			}
			readWhileQueued(t, base, path)
			if !queued(stats(t)) {
				t.Fatal("writer queue changed before commit")
			}
			checkDB(t, "commit title correction", tx.Commit())
		})
	}) {
		t.FailNow()
	}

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
	retries := 0
	for _, form := range forms {
		submit(t, base, path, form)
		retries++
	}
	if !slices.Equal(verify(retries), original) {
		t.Fatal("retry changed a reply, receipt or notification ID")
	}
}

func readWhileQueued(t *testing.T, base, path string) {
	client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: guest.CheckRedirect, Transport: &http.Transport{DisableKeepAlives: true}}
	read := func(path string) string {
		t.Helper()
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
		t.Logf("GET %s during wait took %s", path, elapsed)
		return string(body)
	}
	var previous string
	guests := 0
	for range 2 {
		page := read(path)
		checkReplies(t, "during correction", displayed(t, page, "Busy"), nil)
		previous = replyID(t, page, "Busy", previous)
		if !strings.Contains(page, "<p>Story Busy</p>") || strings.Contains(page, "Corrected") {
			t.Fatal("missing story body or uncommitted change visible")
		}
		guests++
	}
	checkList(t, read(routes.PostsPath()), "Busy")
	t.Logf("read %d story pages and the list within 2s each while one reply held the connection and three waited", guests)
}

func checkList(t *testing.T, list, title string) {
	t.Helper()
	if !strings.Contains(list, "<h1>Posts</h1>") || strings.Count(list, "<article>") != 2 ||
		!strings.Contains(list, `href="`+paths["Busy"]+`">`+title+`</a>`) ||
		!strings.Contains(list, `href="`+paths["Quiet"]+`">Quiet</a>`) {
		t.Fatalf("expected %s and Quiet on the post list", title)
	}
}
