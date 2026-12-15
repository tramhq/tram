package models_test

import (
	"slices"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest"
)

func TestPostPageRead(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	tx, err := database.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ctx := &testdb.Read{Context: t.Context(), Executor: tx}

	const owner = "writer's account"
	var all, mine []int64
	// The last page is exactly full for both lists.
	for range 40 {
		for _, account := range []string{owner, ""} {
			p, err := models.Posts().Create(ctx, models.PostParams{Title: "Story", Body: "Body", AuthorID: account})
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, p.ID)
			if account == owner {
				mine = append(mine, p.ID)
			}
		}
	}
	if _, err := models.Posts().AuthorPage(ctx, "", models.PostFilter{}); err == nil {
		t.Error("an empty account must not select public or ownerless posts")
	}

	check := func(ids []int64, read func(int64) (models.PostPage, error), limit int, extra ...string) {
		t.Helper()
		slices.Reverse(ids)
		var before int64
		for len(ids) > 0 {
			page, err := read(before)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := ctx.SummaryCount(t, extra...), min(limit, len(ids)); got != want {
				t.Fatalf("before %d: database returned %d rows, want %d", before, got, want)
			}
			n := min(20, len(ids))
			if len(page.Posts) != n {
				t.Fatalf("before %d: got %d posts, want %d", before, len(page.Posts), n)
			}
			for i, post := range page.Posts {
				if post.ID != ids[i] {
					t.Fatalf("before %d: post %d has ID %d, want %d", before, i, post.ID, ids[i])
				}
			}
			before = 0
			if len(ids) > n {
				before = ids[n-1]
			}
			if page.NextBefore != before {
				t.Fatalf("got next cursor %d, want %d", page.NextBefore, before)
			}
			ids = ids[n:]
		}
	}
	check(all, func(before int64) (models.PostPage, error) {
		return models.Posts().IndexPage(ctx, models.PostFilter{Before: before})
	}, 21)
	check(mine, func(before int64) (models.PostPage, error) {
		return models.Posts().AuthorPage(ctx, owner, models.PostFilter{Before: before})
	}, 20, "total", "reply_count", "excerpt")
}
