package models_test

import (
	"flag"
	"strconv"
	"testing"

	"example.com/blog/app/models"
	"github.com/tramhq/tram/apptest"
)

var replySkew = flag.Bool("reply-skew", false, "load 60,027 comments and log reply query plans")

func TestReplyPageRead(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	tx, err := database.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := &summaryRead{Context: t.Context(), Executor: tx}

	post := func(title string) models.Post {
		t.Helper()
		p, err := models.Posts().Create(ctx, models.PostParams{Title: title, Body: "Journal"})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	quiet, busy, tail := post("Quiet"), post("Busy"), post("Tail")
	// Number each body with its expected ID in this fresh database.
	last := 0
	add := func(p models.Post, n int) {
		t.Helper()
		_, err := tx.ExecContext(ctx, `WITH RECURSIVE ids(i) AS (
			SELECT CAST($1 AS INTEGER) UNION ALL SELECT i+1 FROM ids WHERE i < $2
		) INSERT INTO comments (post_id, body) SELECT $3, CAST(i AS TEXT) FROM ids ORDER BY ids.i`,
			last+1, last+n, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		last += n
	}
	old, gap, recent := 100, 400, 500
	if *replySkew {
		old, gap, recent = 42000, 12000, 6000
	}
	add(quiet, 2)
	add(busy, old)
	earlier := last - 24
	add(tail, gap)
	latest := last + 1
	add(busy, 25)
	add(tail, recent)
	if _, err := tx.ExecContext(ctx, "ANALYZE comments"); err != nil {
		t.Fatal(err)
	}

	check := func(p models.Post, before, first, count int, next string) {
		t.Helper()
		var page models.Discussion
		var err error
		if before == 0 {
			page, err = p.PublicReplies(ctx)
		} else {
			page, err = p.EarlierReplies(ctx, int64(before))
		}
		if err != nil {
			t.Fatal(err)
		}
		if got, want := ctx.rowCount(t, []string{"id", "body", "created_at"}), min(count, 26); got != want {
			t.Fatalf("%s before %d returned %d rows, want %d", p.Title, before, got, want)
		}
		if len(page.Items) != min(count, 25) || page.NextBefore != next {
			t.Fatalf("%s before %d: got %d replies, next %q", p.Title, before, len(page.Items), page.NextBefore)
		}
		for i, reply := range page.Items {
			if reply.Body != strconv.Itoa(first+i) {
				t.Fatalf("%s before %d: got %q, want reply %d", p.Title, before, reply.Body, first+i)
			}
		}
		if *replySkew {
			t.Logf("%s before %d", p.Title, before)
			ctx.explain(t, database.IsPostgres())
		}
	}
	check(quiet, 0, 1, 2, "")
	check(busy, 0, latest, old+25, strconv.Itoa(latest))
	check(busy, latest, earlier, old, strconv.Itoa(earlier))
}

func (r *summaryRead) explain(t *testing.T, postgres bool) {
	t.Helper()
	prefix := "EXPLAIN QUERY PLAN "
	if postgres {
		prefix = "EXPLAIN (ANALYZE, BUFFERS, TIMING OFF) "
	}
	rows, err := r.Executor.QueryContext(r, prefix+r.query, r.args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var line string
		if postgres {
			err = rows.Scan(&line)
		} else {
			var id, parent, unused int
			err = rows.Scan(&id, &parent, &unused, &line)
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Log(line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
