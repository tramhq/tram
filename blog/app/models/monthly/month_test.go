package monthly_test

import (
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/app/models/monthly"
	"example.com/blog/db/setup"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest"
)

func TestArchiveRead(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t, setup.Systems...)
	tx, err := database.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := &testdb.Read{Context: t.Context(), Executor: tx}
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
}
