package models_test

import (
	"context"
	"errors"
	"flag"
	"slices"
	"strconv"
	"strings"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

var listSkew = flag.Bool("list-skew", false, "add 80,000 newer posts and 130,000 newer saves and log list query plans")

func TestPrivateListRead(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	tx, err := database.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := &testdb.Read{Context: t.Context(), Executor: tx}

	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}

	const author, reader = "writer", "reader"
	const literal = "Café+%_'\\ "
	count, otherPosts, otherSaves := 100, 20, 30
	if *listSkew {
		count, otherPosts, otherSaves = 12_100, 80_000, 130_000
	}
	type entry struct {
		post     models.Post
		position int64
	}
	var mine, saved []entry
	for i := range count {
		fragment := literal
		switch i % 10 {
		case 1:
			fragment = strings.ToLower(literal)
		case 2:
			fragment = strings.TrimSpace(literal)
		}
		title := fragment + strconv.Itoa(i)
		if i == 0 {
			title += " oldest"
		}
		post, err := models.Posts().Create(ctx, models.PostParams{
			AuthorID: author, Title: title, Body: "Story", RepliesClosed: i%5 == 0,
		})
		if err != nil {
			t.Fatal(err)
		}
		mine = append(mine, entry{post, post.ID})
	}
	// 37 visits every story once for both list sizes, starting with the oldest.
	for i := range count {
		post := mine[i*37%count].post
		mark, err := post.Bookmarks().Create(ctx, models.BookmarkParams{ReaderID: reader})
		if err != nil {
			t.Fatal(err)
		}
		saved = append(saved, entry{post, mark.ID})
	}
	// Publication and save times can otherwise coincide in this transaction.
	exec(`UPDATE bookmarks SET created_at = '2001-01-01 00:00:00' WHERE id = $1`, saved[0].position)

	type readPage func(db.Context, string, models.PostFilter) (models.PostPage, error)
	check := func(owner string, list []entry, read readPage, limit int, extra ...string) {
		t.Helper()
		for _, filter := range []models.PostFilter{
			{},
			{OpenRepliesOnly: true, TitleContains: literal},
			{TitleContains: "oldest"},
		} {
			var matches []entry
			for _, item := range slices.Backward(list) {
				if filter.OpenRepliesOnly && item.post.RepliesClosed {
					continue
				}
				if strings.Contains(item.post.Title, filter.TitleContains) {
					matches = append(matches, item)
				}
			}

			// Start at the top, then jump to the penultimate page and follow its link.
			for len(matches) > 0 {
				page, err := read(ctx, owner, filter)
				if err != nil {
					t.Fatal(err)
				}
				if got, want := ctx.SummaryCount(t, extra...), min(limit, len(matches)); got != want {
					t.Fatalf("%s %+v: read %d rows, want %d", owner, filter, got, want)
				}
				var next int64
				if len(matches) > 20 {
					next = matches[19].position
				}
				if n := min(20, len(matches)); len(page.Posts) != n || page.NextBefore != next {
					t.Fatalf("%s %+v: got %d posts, next %d, want %d posts, next %d",
						owner, filter, len(page.Posts), page.NextBefore, n, next)
				}
				for i, post := range page.Posts {
					want := matches[i].post
					if post.ID != want.ID || post.Title != want.Title || !post.CreatedAt.Equal(want.CreatedAt) {
						t.Fatalf("%s %+v: row %d got %+v, want post %d (%q)", owner, filter, i, post, want.ID, want.Title)
					}
				}
				if *listSkew {
					t.Logf("%s %+v: %d posts, next %d", owner, filter, len(page.Posts), next)
					ctx.Explain(t, database.IsPostgres())
					if database.IsPostgres() && filter == (models.PostFilter{}) {
						const budget = 512
						blocks := ctx.PostgresSharedBlockAccesses(t)
						t.Logf("%s unfiltered first page: %d shared block accesses", owner, blocks)
						if blocks < 1 || blocks > budget {
							t.Errorf("%s unfiltered first page used %d shared block accesses, want 1–%d", owner, blocks, budget)
						}
					}
				}
				matches = matches[len(page.Posts):]
				filter.Before = page.NextBefore
				if skip := len(matches) - 40; skip > 0 {
					filter.Before = matches[skip-1].position
					matches = matches[skip:]
				}
			}
		}
	}
	compare := func() {
		t.Helper()
		if *listSkew {
			exec("ANALYZE posts")
			exec("ANALYZE bookmarks")
		}
		check(author, mine, models.Posts().AuthorPage, 20, "total", "reply_count", "excerpt")
		check(reader, saved, models.Posts().SavedPage, 21, "bookmark_id")
	}
	if *listSkew {
		compare()
	}

	// Other readers save 1,000 newer stories each in the large trial.
	const series = `WITH RECURSIVE ids(i) AS (
		SELECT 0 UNION ALL SELECT i+1 FROM ids WHERE i+1 < $1
	) `
	exec(series+`INSERT INTO posts (author_id, title, body)
		SELECT 'author-' || (i % 130), $2, 'Story' FROM ids`, otherPosts, literal+"other")
	exec(series+`INSERT INTO bookmarks (reader_id, post_id)
		SELECT 'reader-' || (i % 130), $2 + (i % $3) FROM ids`, otherSaves, mine[count-1].post.ID+1, otherPosts)
	t.Logf("after %d newer posts and %d newer saves", otherPosts, otherSaves)
	compare()

	if *listSkew {
		// Save a full page after the gap. Its older link should return the previous first page.
		readSaved := func(before int64) models.PostPage {
			t.Helper()
			page, err := models.Posts().SavedPage(ctx, reader, models.PostFilter{Before: before})
			if err != nil {
				t.Fatal(err)
			}
			return page
		}
		first := readSaved(0)
		exec(`INSERT INTO bookmarks (reader_id, post_id)
			SELECT $1, id FROM posts ORDER BY id DESC LIMIT 20`, reader)
		exec("ANALYZE bookmarks")
		before := readSaved(0).NextBefore
		// This transaction inserts consecutive IDs. The oldest new save immediately follows the gap.
		if want := saved[len(saved)-1].position + int64(otherSaves) + 1; before != want {
			t.Fatalf("older link before %d, want the oldest new bookmark %d", before, want)
		}
		older := readSaved(before)
		if older.NextBefore != first.NextBefore || !slices.Equal(older.Posts, first.Posts) {
			t.Fatalf("before %d: expected the previous first page, got %+v", before, older)
		}
		t.Logf("older link before %d across %d unrelated saves", before, otherSaves)
		ctx.Explain(t, database.IsPostgres())
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = models.Posts().SavedPage(&testdb.Read{Context: canceled, Executor: tx}, reader, models.PostFilter{})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("canceled saved page: %v", err)
	}
}
