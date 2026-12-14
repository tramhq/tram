package models_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
)

// Keep the model's query and scan in both runs. Capture the SQL on the
// ordinary read so we can prepare that same statement on this connection.
type settingsRead struct {
	*sql.Tx
	t     *testing.T
	query string
	calls int64
	stmt  *sql.Stmt
}

func (r *settingsRead) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	r.calls++
	if r.query == "" {
		r.query = query
	}
	if query != r.query {
		r.t.Fatal("expected one reply settings query")
	}
	if r.stmt != nil {
		return r.stmt.QueryRowContext(ctx, args...)
	}
	return r.Tx.QueryRowContext(ctx, query, args...)
}

func TestReplySettingsRead(t *testing.T) {
	if !*replySkew {
		t.Skip("use -reply-skew to count replies after five reads of a busy story")
	}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	database := apptest.NewDatabase(t)
	tx, err := database.BeginTx(t.Context(), nil)
	check(err)
	defer tx.Rollback()
	ctx := &testdb.Read{Context: t.Context(), Executor: tx}
	post := func(title, owner string, closed bool, replies int64) models.ReplySettings {
		t.Helper()
		p, err := models.Posts().Create(ctx, models.PostParams{
			Title: title, Body: "Journal", AuthorID: owner, RepliesClosed: closed,
		})
		check(err)
		_, err = tx.ExecContext(ctx, `WITH RECURSIVE ids(i) AS (
			SELECT 1 UNION ALL SELECT i+1 FROM ids WHERE i < $1
		) INSERT INTO comments (post_id, body) SELECT $2, 'OK' FROM ids`, replies, p.ID)
		check(err)
		return models.ReplySettings{ID: p.ID, Title: title, RepliesClosed: closed, Replies: replies}
	}
	quiet := post("Quiet", "first", true, 26)
	busy := post("Busy", "second", false, 100000)
	_, err = tx.ExecContext(ctx, "ANALYZE comments")
	check(err)

	var tracked bool
	if database.IsPostgres() {
		var version, mode string
		check(tx.QueryRowContext(ctx, `SELECT current_setting('server_version'),
			current_setting('plan_cache_mode'), current_setting('track_counts')::boolean`).Scan(&version, &mode, &tracked))
		t.Logf("PostgreSQL %s plan_cache_mode=%s track_counts=%t", version, mode, tracked)
	}
	// Measure the actual call. Replaying it with EXPLAIN can choose another plan.
	visits := func() (seq, index int64) {
		if tracked {
			check(tx.QueryRowContext(ctx, `SELECT seq_tup_read,
				pg_stat_get_xact_tuples_returned('index_comments_on_post_id_and_id'::regclass)
				FROM pg_stat_xact_user_tables WHERE relid = 'comments'::regclass`).Scan(&seq, &index))
		}
		return
	}

	r := &settingsRead{Tx: tx, t: t}
	ctx.Executor = r
	read := func(p models.ReplySettings, account string, wantErr error) {
		t.Helper()
		calls := r.calls
		seq, index := visits()
		got, err := models.Posts().ReplySettings(ctx, p.ID, account)
		want := p
		if wantErr != nil {
			want = models.ReplySettings{}
		}
		if !errors.Is(err, wantErr) || got != want {
			t.Fatalf("%s as %s: got %+v, %v, want %+v, %v", p.Title, account, got, err, want, wantErr)
		}
		if r.query == "" || r.calls != calls+1 {
			t.Fatal("expected to capture one QueryRowContext call per settings read")
		}
		afterSeq, afterIndex := visits()
		if tracked {
			rows, entries := afterSeq-seq, afterIndex-index
			t.Logf("%s as %s: replies=%d sequential rows=%d paired index entries=%d",
				p.Title, account, got.Replies, rows, entries)
			if wantErr != nil && (rows != 0 || entries != 0) {
				t.Fatal("denied settings read visited comments")
			}
			if got.Replies > 0 && rows == 0 && entries == 0 {
				t.Log("No visits recorded for a nonempty count. Check statistics and other indexes.")
			}
		}
	}
	run := func(prepare, quietFirst bool) {
		t.Logf("prepare=%t quiet first=%t", prepare, quietFirst)
		r.calls = 0
		if prepare {
			stmt, err := tx.PrepareContext(ctx, r.query)
			check(err)
			r.stmt = stmt
			defer func() {
				r.stmt = nil
				check(stmt.Close())
			}()
		}
		if quietFirst {
			read(quiet, "first", nil)
		}
		for range 5 {
			read(busy, "second", nil)
		}
		read(quiet, "first", nil)
		if prepare {
			var generic, custom int64
			check(tx.QueryRowContext(ctx, `SELECT generic_plans, custom_plans FROM pg_prepared_statements
				WHERE statement = $1`, r.query).Scan(&generic, &custom))
			t.Logf("through quiet read: generic=%d custom=%d", generic, custom)
			if generic+custom != r.calls {
				t.Fatalf("prepared statement ran %d times for %d settings reads", generic+custom, r.calls)
			}
		}
		read(busy, "first", app.Forbidden)
	}
	run(false, false)
	if database.IsPostgres() {
		run(true, false)
		run(true, true)
	}
}
