package models_test

import (
	"context"
	"database/sql"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/db"
)

func TestCorrectTitleDuringAnotherSave(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	post, err := models.Posts().Create(s, models.PostParams{Title: "Tral", Body: "Text", AuthorID: "owner"})
	if err != nil {
		t.Fatal(err)
	}

	// Both edits start at revision zero. Let "Trail" commit through the
	// original session after any reads for "Tram", just before its write.
	intervened := false
	ctx := &beforeTitleWrite{Context: s, Executor: s.DB(), save: func() {
		if saved, err := post.CorrectTitle(s, "Trail", 0); err != nil || !saved {
			t.Fatalf("competing correction saved = %t, err = %v", saved, err)
		}
		intervened = true
	}}
	saved, err := post.CorrectTitle(ctx, "Tram", 0)
	if !intervened {
		t.Fatal("the competing correction never ran")
	}
	if err != nil || saved {
		t.Errorf("stale correction saved = %t, err = %v", saved, err)
	}

	got, err := models.Posts().Find(s, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Trail" {
		t.Error("the competing title did not survive")
	}
	if got.TitleRevision != 1 {
		t.Errorf("want title revision 1, got %d", got.TitleRevision)
	}
}

type beforeTitleWrite struct {
	context.Context
	db.Executor
	save func()
}

func (c *beforeTitleWrite) DB() db.Executor { return c }

func (c *beforeTitleWrite) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	c.save()
	return c.Executor.ExecContext(ctx, query, args...)
}
