package pressure

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/db/setup"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
)

// Run with go -C blog test -count=1 -v ./testdata/pressure -run '^TestReplyImport$'
// Direct inserts exercise discussion tracking. They bypass the app's reply workflow.
func TestReplyImport(t *testing.T) {
	t.Run("interrupted", interruptedImport)

	const total = 10000
	for _, trial := range []struct {
		name                string
		tracked             bool
		statements, commits int
	}{
		{"app_only", false, 1, 1},
		{"tracked", true, 1, 1},
		{"ten_statements", true, 10, 1},
		{"ten_commits", true, 10, 10},
	} {
		t.Run(trial.name, func(t *testing.T) {
			var systems []db.SystemSchema
			var revision string
			if trial.tracked {
				systems = append(systems, cache.Schema(setup.Discussion))
				revision = strconv.Itoa(total)
			}
			d := apptest.NewDatabase(t, systems...)
			ctx := importReader{t.Context(), d}
			post := importPost(t, ctx, "Busy")
			size := total / trial.statements
			first := 1
			start := time.Now()
			for range trial.commits {
				tx, err := d.BeginTx(ctx, nil)
				checkDB(t, "begin import", err)
				defer tx.Rollback()
				for range trial.statements / trial.commits {
					_, err := tx.ExecContext(ctx, insertReplies, first, first+size-1, post.ID)
					checkDB(t, "insert replies", err)
					first += size
				}
				checkDB(t, "commit import", tx.Commit())
			}
			elapsed := time.Since(start)

			comments, err := post.Comments().All(ctx)
			checkDB(t, "read imported replies", err)
			if len(comments) != total {
				t.Fatalf("got %d replies, want %d", len(comments), total)
			}
			for i, c := range comments {
				if want := strconv.Itoa(i + 1); c.Body != want {
					t.Fatalf("got reply %q, want %q", c.Body, want)
				}
			}
			page, err := post.PublicReplies(ctx)
			checkDB(t, "read public replies", err)
			if page.Revision != revision || len(page.Items) != 25 || page.NextBefore != strconv.FormatInt(comments[total-25].ID, 10) {
				t.Fatalf("revision %q (want %q), %d visible, before %q", page.Revision, revision, len(page.Items), page.NextBefore)
			}
			for i, reply := range page.Items {
				if want := comments[total-25+i].Body; reply.Body != want {
					t.Fatalf("got public reply %q, want %q", reply.Body, want)
				}
			}
			t.Logf("replies=%d revision=%q statements=%d commits=%d first begin through last commit=%s", len(comments), page.Revision, trial.statements, trial.commits, elapsed)
		})
	}
}

// Order the inserts by number, even when the projected body sorts as text.
const insertReplies = `WITH RECURSIVE ids(i) AS (
	SELECT CAST($1 AS INTEGER) UNION ALL SELECT i+1 FROM ids WHERE i < $2
) INSERT INTO comments (post_id, body, created_at)
SELECT $3, CAST(i AS TEXT), '2001-01-01 00:00:00+00:00' FROM ids ORDER BY ids.i`

type importReader struct {
	context.Context
	d *db.Database
}

func (r importReader) DB() db.Executor { return r.d }

func importPost(t *testing.T, ctx db.Context, title string) models.Post {
	t.Helper()
	post, err := models.Posts().Create(ctx, models.PostParams{Title: title, Body: "Journal"})
	checkDB(t, "create post", err)
	return post
}

func interruptedImport(t *testing.T) {
	d := apptest.NewDatabase(t, setup.Systems...)
	ctx := importReader{t.Context(), d}
	busy, quiet := importPost(t, ctx, "Busy"), importPost(t, ctx, "Quiet")
	seed := func(p models.Post) models.Reply {
		c, err := p.Comments().Create(ctx, models.CommentParams{Body: p.Title + " live"})
		checkDB(t, "seed discussion", err)
		return models.Reply{Body: c.Body, Published: c.Published()}
	}
	live, other := seed(busy), seed(quiet)
	stores := map[string]cache.Store{"memory": cache.Memory(), "SQL": cache.Database()}
	read := func(n int) {
		t.Helper()
		want := []models.Reply{live}
		old := models.Comment{CreatedAt: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}
		for i := 1; i <= n; i++ {
			want = append(want, models.Reply{Body: strconv.Itoa(i), Published: old.Published()})
		}
		for name, store := range stores {
			h := cache.WithStore(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				reader := importReader{r.Context(), d}
				checkImport(t, reader, name, busy, want)
				checkImport(t, reader, name, quiet, []models.Reply{other})
				// Quiet can evict Busy from the same cache slot. Leave
				// Busy warm for the first read after the next write.
				checkImport(t, reader, name, busy, want)
			}), store)
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", "/", nil))
		}
	}

	read(0)
	_, err := d.ExecContext(ctx, insertReplies, 1, 10, busy.ID)
	checkDB(t, "commit first ten", err)
	read(10)
	tx, err := d.BeginTx(ctx, nil)
	checkDB(t, "begin next batch", err)
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, insertReplies, 101, 115, busy.ID)
	checkDB(t, "insert distinct replies", err)
	inserted, err := result.RowsAffected()
	checkDB(t, "count replies before rollback", err)
	if inserted != 15 {
		t.Fatalf("inserted %d replies before rollback, want 15", inserted)
	}
	checkDB(t, "abort next batch", tx.Rollback())
	read(10)
	_, err = d.ExecContext(ctx, insertReplies, 11, 25, busy.ID)
	checkDB(t, "resume import", err)
	read(25)
	t.Log("Memory and SQL hit the public key at revisions 1, 11, 11, 26. Quiet stayed at 1.")
	t.Log("The 25 backdated replies pushed the live reply onto the earlier page.")
}

func checkImport(t *testing.T, ctx db.Context, store string, p models.Post, want []models.Reply) {
	t.Helper()
	page, err := p.PublicReplies(ctx)
	checkDB(t, "read replies", err)
	key := setup.Discussion.Key(p.ID, "public-replies-v2")
	hit, revision, err := cache.FetchVersioned(ctx, key, time.Minute, func(db.Context) (models.ReplyPage, error) {
		t.Fatalf("%s missed warm key for %s at revision %q", store, p.Title, page.Revision)
		return models.ReplyPage{}, nil
	})
	checkDB(t, "read cached replies", err)
	if revision != strconv.Itoa(len(want)) || page.Revision != revision || !slices.Equal(hit.Items, page.Items) || hit.NextBefore != page.NextBefore {
		t.Fatalf("%s %s: unexpected page or cache at revision %q, cached %q, want %d", store, p.Title, page.Revision, revision, len(want))
	}

	// The blog currently pages by ID. A fresh cache can still give a bad
	// result for a team that needs the most recent publication dates.
	got := page.Items
	if len(want) > 25 {
		before, err := strconv.ParseInt(page.NextBefore, 10, 64)
		check(t, err)
		earlier, err := p.EarlierReplies(ctx, before)
		checkDB(t, "read earlier replies", err)
		if len(page.Items) != 25 || earlier.NextBefore != "" {
			t.Fatalf("%s %s: unexpected page boundary", store, p.Title)
		}
		got = append(earlier.Items, got...)
	} else if page.NextBefore != "" {
		t.Fatalf("%s %s: unexpected earlier page", store, p.Title)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s %s: got replies %v, want %v", store, p.Title, got, want)
	}
}
