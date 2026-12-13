package monthly_test

import (
	"context"
	"database/sql"
	"flag"
	"slices"
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/app/models/monthly"
	"example.com/blog/db/setup"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

var archiveSkew = flag.Bool("archive-skew", false, "add 400,000 newer posts and log both archive page plans")

type pageTx struct {
	*testdb.Read
	postgres bool
	reads    []*testdb.Read
}

func (tx *pageTx) IsPostgres() (bool, error) { return tx.postgres, nil }

func (tx *pageTx) DB() db.Executor { return tx }

func (tx *pageTx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	read := &testdb.Read{Context: tx.Context, Executor: tx.Executor}
	tx.reads = append(tx.reads, read)
	return read.QueryContext(ctx, query, args...)
}

func TestArchiveRead(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t, setup.Systems...)
	tx, err := database.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := &testdb.Read{Context: t.Context(), Executor: tx}
	web := &pageTx{Read: ctx, postgres: database.IsPostgres()}
	checkPage := func(date time.Time, before *int64, want []models.PostSummary) {
		t.Helper()
		web.reads = nil
		page, err := monthly.ReadPage(web, date, before)
		same := func(a, b models.PostSummary) bool {
			return a.ID == b.ID && a.Title == b.Title && a.CreatedAt.Equal(b.CreatedAt)
		}
		if err != nil || !slices.EqualFunc(page.Posts, want[:min(20, len(want))], same) {
			t.Fatalf("web page for %v: got %v, %v, expected first 20 of %v", date, page, err, want)
		}
		if len(want) > 20 {
			if page.NextBefore == nil || *page.NextBefore != want[19].ID {
				t.Fatalf("expected older link before %d", want[19].ID)
			}
		} else if page.NextBefore != nil {
			t.Error("unexpected older link on final page")
		}
	}
	if database.IsPostgres() {
		if _, err := tx.ExecContext(ctx, "SET LOCAL TIME ZONE 'Asia/Kathmandu'"); err != nil {
			t.Fatal(err)
		}
	}
	post, err := models.Posts().Create(ctx, models.PostParams{Title: "Default timestamp", Body: "Journal"})
	if err != nil {
		t.Fatal(err)
	}
	posts, err := monthly.Posts(ctx, post.CreatedAt.UTC())
	if err != nil || len(posts) != 1 || posts[0].ID != post.ID {
		t.Fatalf("default timestamp: got %v, %v", posts, err)
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM posts WHERE id = $1", post.ID); err != nil {
		t.Fatal(err)
	}

	publish := func(title string, date time.Time) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, "INSERT INTO posts (title, body, created_at) VALUES ($1, $2, $3)", title, "Journal", date); err != nil {
			t.Fatal(err)
		}
	}
	first := time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
	publish("First", first)
	publish("Last", last)
	for date, title := range map[time.Time]string{first: "First", last: "Last"} {
		posts, err := monthly.Posts(ctx, date)
		if err != nil || len(posts) != 1 || posts[0].Title != title {
			t.Fatalf("archive for %v: got %v, %v", date, posts, err)
		}
		before := posts[0].ID + 1
		checkPage(date, &before, posts)
	}

	start := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	east, west := time.FixedZone("LINT", 14*3600), time.FixedZone("PST", -8*3600)
	publish("January", start.Add(-time.Microsecond).In(east))
	publish("Leap day", end.Add(-time.Microsecond).In(east))
	publish("Opening", start.In(west))
	publish("March", end.In(west))
	posts, err = monthly.Posts(ctx, start)
	if err != nil || len(posts) != 2 || posts[0].Title != "Opening" || posts[1].Title != "Leap day" {
		t.Fatalf("expected February in descending ID order, got %v, %v", posts, err)
	}

	n := ctx.SummaryCount(t)
	t.Logf("read %d summaries from six posts for two February entries", n)
	if n < 2 || n > 4 {
		t.Errorf("read %d rows, want the two February entries and at most their two neighbors", n)
	}
	checkPage(start, nil, posts)
	if web.postgres && (len(web.reads) != 1 || web.reads[0].SummaryCount(t) != 2) {
		t.Fatal("expected one PostgreSQL query returning only the two February entries")
	}

	for range 40 {
		publish("February", start)
	}
	posts, err = monthly.Posts(ctx, start)
	if err != nil || len(posts) != 42 {
		t.Fatalf("expected 42 entries in the full export, got %d, %v", len(posts), err)
	}
	add := func(count int, date time.Time) {
		t.Helper()
		_, err := tx.ExecContext(ctx, `WITH RECURSIVE ids(i) AS (
			SELECT 1 UNION ALL SELECT i+1 FROM ids WHERE i < $1
		) INSERT INTO posts (title, body, created_at) SELECT 'Later', 'Journal', $2 FROM ids`, count, date)
		if err != nil {
			t.Fatal(err)
		}
	}
	neighbors := 50
	if *archiveSkew {
		neighbors = 25_000
	}
	add(neighbors, end)
	if *archiveSkew {
		add(375_000, end.AddDate(0, 1, 0))
		if _, err := tx.ExecContext(ctx, "ANALYZE posts"); err != nil {
			t.Fatal(err)
		}
	}

	// Replay the SQL to check columns and result sizes. SQLite stops consuming
	// its candidate stream after the 21st match, before the replay ends.
	for i, before := range []*int64{nil, &posts[19].ID} {
		checkPage(start, before, posts[i*20:])
		if web.postgres {
			if len(web.reads) != 1 || web.reads[0].SummaryCount(t) != 21 {
				t.Fatalf("page %d: expected one PostgreSQL query returning 21 summaries", i+1)
			}
			if *archiveSkew {
				t.Logf("page %d: PostgreSQL returned 21 summaries", i+1)
				web.reads[0].Explain(t, true)
			}
			continue
		}
		if len(web.reads) != 2 || web.reads[1].SummaryCount(t) != 20 {
			t.Fatalf("page %d: expected one SQLite candidate query and one read of 20 summaries", i+1)
		}
		// Two adjacent dates lie below the cursor. The newer March rows only appear on page one.
		limit := len(posts[i*20:]) + 2
		if before == nil {
			limit += neighbors
		}
		n := web.reads[0].RowCount(t, []string{"id", "created_at"})
		if n > limit {
			t.Fatalf("page %d: SQLite replay returned %d candidates, want at most %d", i+1, n, limit)
		}
		if *archiveSkew {
			t.Logf("page %d: SQLite replay returned %d ID/date pairs, stream stops at match 21, fetched 20 summaries", i+1, n)
			web.reads[0].Explain(t, false)
			web.reads[1].Explain(t, false)
		}
	}
	checkPage(start, &posts[21].ID, posts[22:])
}

func TestArchivePageRailsSQLite(t *testing.T) {
	t.Parallel()
	database, err := db.Open(t.Context(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	tx, err := app.BeginTx(t.Context(), database, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := tx.Tx().DB().ExecContext(tx.Tx(), query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at datetime(6))")
	exec("INSERT INTO posts VALUES (0, 'Invalid', '2018-02-01 private')")
	for id := 1; id <= 21; id++ {
		exec("INSERT INTO posts VALUES ($1, 'Closing', '2018-01-31 23:59:59.999999')", id)
	}
	exec("INSERT INTO posts VALUES (22, 'February', '2018-02-01 00:00:00')")

	// Stop after finding a successor. The next request encounters the invalid margin date.
	last := time.Date(2018, 1, 31, 23, 59, 59, 999999000, time.UTC)
	page, err := monthly.ReadPage(tx.Tx(), last, nil)
	if err != nil || len(page.Posts) != 20 || page.Posts[0].CreatedAt != last || page.NextBefore == nil || *page.NextBefore != 2 {
		t.Fatalf("expected 20 January entries and an older link, got %v, %v", page, err)
	}
	if _, err := monthly.ReadPage(tx.Tx(), last, page.NextBefore); err != monthly.ErrArchiveTime {
		t.Fatalf("expected an invalid date error, got %v", err)
	}
}
