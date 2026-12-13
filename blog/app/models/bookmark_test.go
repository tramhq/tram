package models_test

import (
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest"
)

func TestSavedPage(t *testing.T) {
	t.Parallel()
	ctx := &testdb.Read{Context: t.Context(), Executor: apptest.NewDatabase(t)}
	create := func(title string) models.Post {
		t.Helper()
		post, err := models.Posts().Create(ctx, models.PostParams{Title: title, Body: "Story", AuthorID: "writer"})
		if err != nil {
			t.Fatal(err)
		}
		return post
	}
	set := func(post models.Post, reader string, saved bool) {
		t.Helper()
		if err := post.SetSaved(ctx, reader, saved); err != nil {
			t.Fatal(err)
		}
		got, err := post.SavedBy(ctx, reader)
		if err != nil || got != saved {
			t.Fatalf("post %d saved by %q: %v, %v", post.ID, reader, got, err)
		}
	}
	const reader = "reader's account"
	const fragment = "Go%_"
	// Save in reverse publication order. A repeated save must not move a post.
	var posts [21]models.Post
	for i := range posts {
		posts[i] = create("Learning " + fragment)
	}
	set(posts[20], reader, true)
	set(posts[19], "writer", true)
	foreign, err := posts[19].Bookmarks().Last(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := 19; i >= 0; i-- {
		set(posts[i], reader, true)
	}
	set(posts[20], reader, true)
	set(create("Learning go%_"), reader, true)
	set(create("Learning Gold"), reader, true)
	boundary, err := posts[19].Bookmarks().Last(ctx)
	if err != nil || boundary.ID == posts[19].ID {
		t.Fatalf("need distinct bookmark and post IDs: %v, %v", boundary, err)
	}

	filter := models.PostFilter{TitleContains: fragment}
	page, err := models.Posts().SavedPage(ctx, reader, filter)
	if err != nil || len(page.Posts) != 20 || page.NextBefore == 0 {
		t.Fatalf("first page: %v, %v", page, err)
	}
	if got := ctx.SummaryCount(t, "bookmark_id"); got != 21 {
		t.Fatalf("read %d rows, want 21 summaries", got)
	}
	for i, p := range page.Posts {
		if p.ID != posts[i].ID {
			t.Fatalf("position %d: post %d, want %d", i, p.ID, posts[i].ID)
		}
	}
	if page.NextBefore != boundary.ID {
		t.Errorf("cursor %d, want bookmark %d", page.NextBefore, boundary.ID)
	}
	checkOlder := func(before int64) {
		t.Helper()
		filter.Before = before
		last, err := models.Posts().SavedPage(ctx, reader, filter)
		if err != nil || len(last.Posts) != 1 || last.Posts[0].ID != posts[20].ID || last.NextBefore != 0 {
			t.Errorf("before %d: got %d posts, want only the oldest, err %v", before, len(last.Posts), err)
		}
	}
	checkOlder(page.NextBefore)
	checkOlder(foreign.ID)
	set(posts[19], reader, false)
	set(posts[19], reader, false)
	if saved, err := posts[19].SavedBy(ctx, "writer"); err != nil || !saved {
		t.Fatalf("writer's bookmark: %v, %v", saved, err)
	}
	checkOlder(page.NextBefore)
	set(posts[19], reader, true)
	checkOlder(page.NextBefore)
	// Even a position beyond the newest save stays scoped to this reader.
	page, err = models.Posts().SavedPage(ctx, reader, models.PostFilter{Before: boundary.ID + 1000})
	if err != nil || len(page.Posts) != 20 || page.Posts[0].ID != posts[19].ID {
		t.Fatalf("saved again: %v, %v", page, err)
	}
}

func TestBookmarkNeedsReader(t *testing.T) {
	t.Parallel()
	ctx := &testdb.Read{Context: t.Context(), Executor: apptest.NewDatabase(t)}
	post, err := models.Posts().Create(ctx, models.PostParams{Title: "Story", Body: "First"})
	if err != nil {
		t.Fatal(err)
	}
	for _, saved := range []bool{true, false} {
		if err := post.SetSaved(ctx, "", saved); err == nil {
			t.Errorf("SetSaved(%v) accepted empty reader", saved)
		}
	}
	if _, err := post.SavedBy(ctx, ""); err == nil {
		t.Error("SavedBy accepted empty reader")
	}
	if _, err := models.Posts().SavedPage(ctx, "", models.PostFilter{}); err == nil {
		t.Error("SavedPage accepted empty reader")
	}
}

func TestConcurrentSaves(t *testing.T) {
	t.Parallel()
	database := twoConnectionDatabase(t)
	ctx := &testdb.Read{Context: t.Context(), Executor: database}
	post, err := models.Posts().Create(ctx, models.PostParams{Title: "Story", Body: "First"})
	if err != nil {
		t.Fatal(err)
	}
	var tabs [2]*testdb.Read
	for i := range tabs {
		conn, err := database.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		tabs[i] = &testdb.Read{Context: t.Context(), Executor: conn}
	}
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, tab := range tabs {
		go func() {
			<-start
			done <- post.SetSaved(tab, "reader", true)
		}()
	}
	close(start)
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	page, err := models.Posts().SavedPage(tabs[0], "reader", models.PostFilter{})
	if err != nil || len(page.Posts) != 1 || page.Posts[0].ID != post.ID {
		t.Fatalf("concurrent saves: %v, %v", page, err)
	}
}
