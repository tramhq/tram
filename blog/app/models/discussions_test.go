package models_test

import (
	"strconv"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest"
)

func TestAuthorDiscussionsRead(t *testing.T) {
	if !*replySkew {
		t.Skip("use -reply-skew to check a busy story on both sides of the page boundary")
	}
	database := apptest.NewDatabase(t)
	tx, err := database.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := &testdb.Read{Context: t.Context(), Executor: tx}
	exec := func(q string) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	// Only the oldest of 21 stories has replies. Its author sees it on
	// the second page. Another author has a full page of quiet stories.
	exec(`WITH RECURSIVE ids(i) AS (
		SELECT 1 UNION ALL SELECT i+1 FROM ids WHERE i < 41
	) INSERT INTO posts (author_id, title, body)
	SELECT CASE WHEN i <= 21 THEN 'writer' ELSE 'other' END, 'Story', 'Body' FROM ids ORDER BY ids.i`)
	exec(`WITH RECURSIVE ids(i) AS (
		SELECT 1 UNION ALL SELECT i+1 FROM ids WHERE i < 100000
	) INSERT INTO comments (post_id, body) SELECT 1, CAST(i AS TEXT) FROM ids ORDER BY ids.i`)
	exec("ANALYZE comments")
	exec("ANALYZE posts")

	// Measure the real query before replaying it for the plan. Counting
	// even a bounded sample on the hidden story can fit the block budget.
	visits := func() int64 {
		t.Helper()
		if !database.IsPostgres() {
			return 0
		}
		var n int64
		if err := tx.QueryRowContext(ctx, `SELECT seq_tup_read +
		pg_stat_get_xact_tuples_returned('index_comments_on_post_id_and_id'::regclass)
		FROM pg_stat_xact_user_tables WHERE relid='comments'::regclass`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	read := func(owner string, filter models.PostFilter, budget, blockLimit int64) models.PostPage {
		t.Helper()
		before := visits()
		page, err := models.Posts().AuthorPage(ctx, owner, filter)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s before %d: %d stories", owner, filter.Before, len(page.Posts))
		if database.IsPostgres() {
			n := visits() - before
			t.Logf("%d comment rows or index entries with PostgreSQL tracking", n)
			if n > budget {
				t.Errorf("visited %d replies or index entries, want at most %d", n, budget)
			}
		}
		ctx.Explain(t, database.IsPostgres())
		if database.IsPostgres() {
			blocks := ctx.PostgresSharedBlockAccesses(t)
			t.Logf("%d shared block accesses", blocks)
			if blocks < 1 || (blockLimit > 0 && blocks > blockLimit) {
				t.Errorf("unexpected shared block accesses: %d (budget %d)", blocks, blockLimit)
			}
		}
		return page
	}
	quiet := read("other", models.PostFilter{}, 0, 512)
	first := read("writer", models.PostFilter{}, 0, 512)
	if len(quiet.Posts) != 20 || len(first.Posts) != 20 || first.NextBefore != 2 || len(first.Replies) != 20 {
		t.Fatal("expected two full pages with the busy story still hidden")
	}
	older := read("writer", models.PostFilter{Before: first.NextBefore}, 1002, 512)
	reply := older.Replies[1]
	if _, exact := reply.ExactCount(); exact || reply.Excerpt != "100000" || older.NextBefore != 0 {
		t.Fatalf("expected newest reply 100000 and a bounded count, got %+v", reply)
	}

	// Interleave replies from 20 stories. A bitmap scan can collect every
	// matching ID before applying LIMIT. Count visits, since each story's
	// first 1,001 replies can now touch many different heap blocks.
	exec(`WITH RECURSIVE ids(i) AS (
		SELECT 1 UNION ALL SELECT i+1 FROM ids WHERE i < 10000
	) INSERT INTO comments (post_id, body)
	SELECT p.id, CAST(p.id AS TEXT) || '-' || ids.i
	FROM ids CROSS JOIN posts p WHERE p.id BETWEEN 2 AND 21 ORDER BY ids.i, p.id`)
	exec("ANALYZE comments")
	first = read("writer", models.PostFilter{}, 20*1002, 0)
	if len(first.Posts) != 20 || first.NextBefore != 2 {
		t.Fatal("expected 20 busy stories")
	}
	for _, post := range first.Posts {
		reply := first.Replies[post.ID]
		if _, exact := reply.ExactCount(); exact || reply.Excerpt != strconv.FormatInt(post.ID, 10)+"-10000" {
			t.Fatalf("story %d: wrong count or last reply: %+v", post.ID, reply)
		}
	}
	read("writer", models.PostFilter{Before: first.NextBefore}, 1002, 512)
}
