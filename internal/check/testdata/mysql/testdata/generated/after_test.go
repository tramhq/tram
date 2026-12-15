package controllers_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"example.com/story/app/models"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

// The second writer commits between the generated INSERT and its readback.
type between struct {
	db.Executor
	hook func(sql.Result)
}

func (b between) ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error) {
	result, err := b.Executor.ExecContext(ctx, q, args...)
	if err == nil {
		b.hook(result)
	}
	return result, err
}

func observed(t *testing.T, observer *db.Database, id int64) models.Comment {
	t.Helper()
	var c models.Comment
	row := observer.QueryRow("SELECT id,post_id,body,caption,`rank`,created_at,updated_at FROM comments WHERE id=?", id)
	must(t, row.Scan(&c.ID, &c.PostID, &c.Body, &c.Caption, &c.Rank, &c.CreatedAt, &c.UpdatedAt))
	return c
}

func TestReadBack(t *testing.T) {
	observer := apptest.ReplayDB(t, true)
	ctx := request{t.Context(), apptest.ReplayDB(t, true)}
	old := observed(t, observer, 9007199254740993)
	created := time.Date(2026, 1, 2, 3, 4, 5, 123456000, time.UTC)
	updated := time.Date(2026, 1, 3, 4, 5, 6, 654321000, time.UTC)
	if old.PostID != 9107199254740993 || old.Body != "Sample Body" || old.Caption != "" || old.Rank != 0 || old.CreatedAt != created || old.UpdatedAt != updated {
		t.Fatalf("changed during upgrade: %+v", old)
	}
	parent, err := models.Posts().Find(ctx, old.PostID)
	must(t, err)
	if parent.Title != "First Title" || parent.Body != "First Body" || parent.ID != old.PostID {
		t.Fatalf("wrong parent: %+v", parent)
	}
	rejectOrphan(t, ctx, models.Post{ID: 1})
	for _, mode := range []string{"pool", "caller"} {
		for _, scan := range []string{"good", "bad"} {
			t.Run(mode+"/"+scan, func(t *testing.T) {
				replay(t, observer, parent, old, mode == "caller", scan == "good")
			})
		}
	}
	if observed(t, observer, old.ID) != old {
		t.Fatal("changed original")
	}
}

func replay(t *testing.T, observer *db.Database, parent models.Post, old models.Comment, caller, parseTime bool) {
	count := func(table string, id int64, want int) {
		t.Helper()
		var n int
		must(t, observer.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE id=?", id).Scan(&n))
		if n != want {
			t.Fatalf("%s %d count %d want %d", table, id, n, want)
		}
	}
	pool := apptest.ReplayDB(t, parseTime)
	var base db.Executor = pool
	var tx *sql.Tx
	var marker int64
	if caller {
		var err error
		tx, err = pool.BeginTx(t.Context(), nil)
		must(t, err)
		defer tx.Rollback()
		base = tx
		r, err := tx.Exec("INSERT INTO posts(title,body) VALUES('my work','before')")
		must(t, err)
		marker, err = r.LastInsertId()
		must(t, err)
	}
	var id, higher int64
	wrapped := db.WrapExecutor(base, func(ex db.Executor) db.Executor {
		return between{ex, func(result sql.Result) {
			if id != 0 {
				t.Fatal("more than one insert")
			}
			var err error
			id, err = result.LastInsertId()
			must(t, err)
			count("comments", id, 0)
			r, err := observer.Exec("INSERT INTO comments(post_id,body) VALUES(?,?)", parent.ID, "other")
			must(t, err)
			higher, err = r.LastInsertId()
			must(t, err)
		}}
	})
	p := models.CommentParams{Body: "Café 雪 " + t.Name() + " ", Caption: "e\u0301 🛤️ ' ? $1 ", Rank: 42}
	got, err := parent.Comments().Create(request{t.Context(), wrapped}, p)
	if id <= old.ID || higher <= id {
		t.Fatalf("expected competing inserts, got %d and %d", id, higher)
	}
	want := models.Comment{ID: id, PostID: parent.ID, Body: p.Body, Caption: p.Caption, Rank: p.Rank, CreatedAt: old.CreatedAt, UpdatedAt: old.UpdatedAt}
	visible := 1
	if !parseTime {
		// MySQL returns bytes for DATETIME. Scanning into time.Time must fail.
		if err == nil || !strings.Contains(err.Error(), "Scan error") || !strings.Contains(err.Error(), "created_at") || got != (models.Comment{}) {
			t.Fatalf("expected date scan failure: %+v %v", got, err)
		}
		visible = 0
	} else {
		must(t, err)
		if got != want {
			t.Fatalf("wrong row: got %+v want %+v", got, want)
		}
	}
	if caller {
		count("posts", marker, 0)
		count("comments", id, 0)
		// The caller can still use its transaction and decide its outcome.
		result, updateErr := tx.Exec("UPDATE posts SET body='after' WHERE id=?", marker)
		must(t, updateErr)
		n, updateErr := result.RowsAffected()
		must(t, updateErr)
		if n != 1 {
			t.Fatal("lost caller work")
		}
		if err != nil {
			must(t, tx.Rollback())
		} else {
			must(t, tx.Commit())
		}
		count("posts", marker, visible)
	}
	count("comments", id, visible)
	if visible == 1 && observed(t, observer, id) != want {
		t.Fatal("stored value mismatch")
	}
	if observed(t, observer, higher).Body != "other" {
		t.Fatal("lost competing write")
	}
	t.Logf("id %d, competitor %d, visible %d, error %v", id, higher, visible, err)
}
