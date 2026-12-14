package models_test

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

// Commit the publication after the first query gets its snapshot, before
// JournalActivity can ask for another. Either query method can come first.
type activityRead struct {
	db.Executor
	publish func()
}

func (r activityRead) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	defer r.publish()
	return r.Executor.QueryRowContext(ctx, query, args...)
}

func (r activityRead) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	defer r.publish()
	return r.Executor.QueryContext(ctx, query, args...)
}

func TestJournalActivityDuringPublication(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	if !database.IsPostgres() {
		t.Skip("SQLite reserves the writer for the job transaction")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	journal := &testdb.Read{Context: ctx, Executor: database}
	_, err := models.Posts().Create(journal, models.PostParams{Title: "Yesterday", Body: "First"})
	must(err)

	publication, err := app.BeginTx(ctx, database, nil)
	must(err)
	defer publication.Rollback()
	post, err := models.Posts().Create(publication.Tx(), models.PostParams{Title: "Today", Body: "Second"})
	must(err)
	_, err = post.Comments().Create(publication.Tx(), models.CommentParams{Body: "A reply"})
	must(err)

	// At PostgreSQL's default isolation a second query in the same job
	// transaction could see Today alongside Yesterday's totals.
	job, err := app.BeginTx(ctx, database, nil)
	must(err)
	defer job.Rollback()
	var publicationErr error
	read := activityRead{
		Executor: job.Tx().DB(),
		publish:  sync.OnceFunc(func() { publicationErr = publication.Commit() }),
	}

	check := func(source db.Context, posts, replies int64, latest string) {
		t.Helper()
		got, err := models.JournalActivity(source)
		must(err)
		if got.Posts != posts || got.Replies != replies || got.LatestTitle != latest {
			t.Fatalf("want Posts=%d Replies=%d LatestTitle=%q, got %+v", posts, replies, latest, got)
		}
	}
	check(&testdb.Read{Context: job.Tx(), Executor: read}, 1, 0, "Yesterday")
	must(publicationErr)
	check(journal, 2, 1, "Today")
}
