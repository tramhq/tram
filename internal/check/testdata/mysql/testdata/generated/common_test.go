package controllers_test

import (
	"context"
	"errors"
	"testing"

	"example.com/story/app/models"
	"example.com/story/apptest"
	"github.com/go-sql-driver/mysql"
	"github.com/tramhq/tram/db"
)

type request struct {
	context.Context
	ex db.Executor
}

func (r request) DB() db.Executor { return r.ex }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func rejectOrphan(t *testing.T, ctx db.Context, post models.Post) {
	t.Helper()
	_, err := post.Comments().Create(ctx, models.CommentParams{Body: "orphan"})
	var fk *mysql.MySQLError
	if !errors.As(err, &fk) || fk.Number != 1452 {
		t.Errorf("expected MySQL foreign key error 1452: %v", err)
	}
	if rows, err := post.Comments().All(ctx); err != nil || len(rows) != 0 {
		t.Fatalf("leaked reply: %v %v", rows, err)
	}
}

// Two independent setups, even within one test and alongside the controllers.
func TestIsolation(t *testing.T) {
	t.Parallel()
	a := apptest.New(t)
	if rows, e := models.Posts().All(a); e != nil || len(rows) != 0 {
		t.Fatalf("leaked at start: %v %v", rows, e)
	}
	p := a.Fixtures().Post("first")
	a.Fixtures().Comment("first")
	b := apptest.New(t)
	if rows, e := models.Posts().All(b); e != nil || len(rows) != 0 {
		t.Fatalf("leaked across sessions: %v %v", rows, e)
	}
	rejectOrphan(t, b, p) // Only a has this post.
	b.Fixtures().Post("first")
	if rows, e := models.Posts().All(a); e != nil || len(rows) != 1 || rows[0] != p {
		t.Fatalf("overwrote fixture: %v %v", rows, e)
	}
}
