package pressure

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
)

// Only these synthetic imports treat zero as missing. Keep the last 100
// posts out of the import even when they arrive without a reading time.
const (
	lastImport = 31898
	overrideID = lastImport - 1
)

func story(id int) string { return fmt.Sprintf("Story %d", id) }
func words(id int) int    { return 199 + (id+2)%5 }

func importPosts(t *testing.T, d *db.Database) {
	tx, err := d.Begin()
	checkDB(t, "begin import", err)
	defer tx.Rollback()
	q := "INSERT INTO posts (id,title,body,reading_minutes,created_at,updated_at) "
	if d.IsPostgres() {
		q += "OVERRIDING SYSTEM VALUE "
	}
	insert, err := tx.Prepare(q + "VALUES ($1,$2,$3,$4,'2001-02-03 04:05:06','2001-02-03 04:05:06')")
	checkDB(t, "prepare import", err)
	defer insert.Close()
	for id := -1; id <= lastImport+100; id++ {
		minutes := 0
		if (id+2)%10 == 0 {
			minutes = 17
		}
		_, err := insert.Exec(id, story(id), strings.Repeat("old ", words(id)), minutes)
		checkDB(t, "import post", err)
	}
	checkDB(t, "commit import", tx.Commit())
}

type estimate struct {
	id      int64
	body    string
	minutes int
}

// Exercise the real update before timing, with a stale two-row selection.
// The imported copy of 7 now has a different body. An editor supplied 17
// for 8 without changing its body. Neither write may change a timestamp.
func checkGuards(t *testing.T, d *db.Database) {
	stale := []estimate{{id: 7, body: "previous"}, {id: 8, body: strings.Repeat("old ", words(8))}}
	checkDB(t, "guarded update", writeEstimates(t.Context(), d, stale, false))
	var n int
	checkDB(t, "check guards", d.QueryRow(`SELECT count(*) FROM posts WHERE updated_at=created_at AND
        ((id=7 AND reading_minutes=0) OR (id=8 AND reading_minutes=17))`).Scan(&n))
	if n != 2 {
		t.Fatal("lost an editor's estimate or used a stale body")
	}
}

var interrupted = errors.New("stop after writing one row of the third batch")

func writeEstimates(ctx context.Context, d *db.Database, batch []estimate, stop bool) error {
	for i, p := range batch {
		n := 0
		for range strings.FieldsSeq(p.body) {
			n++
		}
		batch[i].minutes = (n + 199) / 200
	}
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, p := range batch {
		result, err := tx.ExecContext(ctx, `UPDATE posts SET reading_minutes=$1, updated_at=CURRENT_TIMESTAMP
			WHERE id=$2 AND reading_minutes=0 AND body=$3`, p.minutes, p.id, p.body)
		if err != nil {
			return err
		}
		if stop {
			if n, err := result.RowsAffected(); err != nil || n != 1 {
				return errors.New("interruption did not follow one written row")
			}
			return interrupted
		}
	}
	return tx.Commit()
}

// Read and close one page before writing. Resume by looking for remaining
// work from the first possible ID. A pause never holds a transaction open.
func fill(ctx context.Context, d *db.Database, afterCommit func(), stop bool) (int, error) {
	done := 0
	for next := int64(math.MinInt64); next <= lastImport; {
		rows, err := d.QueryContext(ctx, `SELECT id,body FROM posts
			WHERE id >= $1 AND id <= $2 AND reading_minutes=0 ORDER BY id LIMIT 50`, next, lastImport)
		if err != nil {
			return done, err
		}
		batch, err := db.Collect(rows, func(s db.Scanner) (estimate, error) {
			var p estimate
			err := s.Scan(&p.id, &p.body)
			return p, err
		})
		if err != nil || len(batch) == 0 {
			return done, err
		}
		if err := writeEstimates(ctx, d, batch, stop && done == 100); err != nil {
			return done, err
		}
		done += len(batch)
		next = batch[len(batch)-1].id + 1
		afterCommit()
	}
	return done, nil
}

func auditPosts(t *testing.T, d *db.Database, filled bool) {
	rows, err := d.Query(`SELECT id,title,body,reading_minutes,created_at='2001-02-03 04:05:06',
		updated_at=created_at,author_id,byline,title_revision,replies_closed FROM posts ORDER BY id`)
	checkDB(t, "audit posts", err)
	defer rows.Close()
	n := 0
	for rows.Next() {
		var id, minutes, revision int
		var title, body, author, byline string
		var original, unchanged, closed bool
		checkDB(t, "read post", rows.Scan(&id, &title, &body, &minutes, &original, &unchanged, &author, &byline, &revision, &closed))
		want, changed := 0, false
		switch {
		case (id+2)%10 == 0:
			want = 17
		case filled && id == overrideID:
			want = 71
		case filled && id <= lastImport:
			want, changed = 1, true
			if words(id) > 200 {
				want = 2
			}
		}
		if id != n-1 || title != story(id) || body != strings.Repeat("old ", words(id)) || minutes != want ||
			!original || unchanged == changed || author != "" || byline != "" || revision != 0 || closed {
			t.Fatalf("post %d at offset %d: minutes %d want %d, check unchanged fields and timestamps", id, n, minutes, want)
		}
		n++
	}
	checkDB(t, "finish audit", rows.Err())
	if n != 32000 {
		t.Fatalf("audited %d posts, want 32000", n)
	}
}
