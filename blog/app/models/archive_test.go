package models_test

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"

	"example.com/blog/app/models"
	_ "example.com/blog/db/migrate"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

// Capture the actual read so the test can inspect the columns and number
// of rows returned by the database before processing in Go.
type summaryRead struct {
	context.Context
	db.Executor
	query string
	args  []any
}

func (r *summaryRead) DB() db.Executor { return r }

func (r *summaryRead) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	r.query, r.args = query, args
	return r.Executor.QueryContext(ctx, query, args...)
}

func TestArchiveRead(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	tx, err := database.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := &summaryRead{Context: t.Context(), Executor: tx}
	if database.IsPostgres() {
		if _, err := tx.ExecContext(ctx, "SET LOCAL TIME ZONE 'Asia/Kathmandu'"); err != nil {
			t.Fatal(err)
		}
	}
	post, err := models.Posts().Create(ctx, models.PostParams{Title: "Default timestamp", Body: "Journal"})
	if err != nil {
		t.Fatal(err)
	}
	posts, err := models.PostsInMonth(ctx, post.CreatedAt.UTC())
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
		posts, err := models.PostsInMonth(ctx, date)
		if err != nil || len(posts) != 1 || posts[0].Title != title {
			t.Fatalf("archive for %v: got %v, %v", date, posts, err)
		}
	}

	start := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	east, west := time.FixedZone("LINT", 14*3600), time.FixedZone("PST", -8*3600)
	publish("January", start.Add(-time.Microsecond).In(east))
	publish("Leap day", end.Add(-time.Microsecond).In(east))
	publish("Opening", start.In(west))
	publish("March", end.In(west))
	posts, err = models.PostsInMonth(ctx, start)
	if err != nil || len(posts) != 2 || posts[0].Title != "Opening" || posts[1].Title != "Leap day" {
		t.Fatalf("expected February in descending ID order, got %v, %v", posts, err)
	}

	n := ctx.summaryCount(t)
	t.Logf("read %d summaries from six posts for two February entries", n)
	if n < 2 || n > 4 {
		t.Errorf("read %d rows, want the two February entries and at most their two neighbors", n)
	}
}

func (r *summaryRead) summaryCount(t *testing.T, extra ...string) int {
	t.Helper()
	return r.rowCount(t, append([]string{"id", "title", "created_at"}, extra...))
}

func (r *summaryRead) rowCount(t *testing.T, want []string) int {
	t.Helper()
	rows, err := r.Executor.QueryContext(r, r.query, r.args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(columns, want) {
		t.Errorf("unexpected columns %v, want %v", columns, want)
	}
	n := 0
	for rows.Next() {
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return n
}
