package models_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"example.com/blog/app/models"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

// Intercept only the writer. The observer uses an independent, unmodified pool.
type replyConnector struct {
	drv        driver.Driver
	name       string
	lostCommit bool
}

func (c replyConnector) Driver() driver.Driver { return c.drv }
func (c replyConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.drv.Open(c.name)
	if err != nil {
		return nil, err
	}
	return replyConn{conn, c.lostCommit}, nil
}

type replyConn struct {
	driver.Conn
	lostCommit bool
}

func (c replyConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, q, args)
	if err != nil || c.lostCommit || !strings.HasPrefix(q, "INSERT INTO") {
		return rows, err
	}
	return interruptedReply{rows}, nil
}

type interruptedReply struct{ driver.Rows }

var errReplyRead = errors.New("interrupted reply read")

func (r interruptedReply) Next(dest []driver.Value) error {
	// The real INSERT has produced its RETURNING row. Lose it before Scan.
	if err := r.Rows.Next(dest); err != nil {
		return err
	}
	return errReplyRead
}

func (c replyConn) Begin() (driver.Tx, error) {
	tx, err := c.Conn.Begin()
	if err != nil || !c.lostCommit {
		return tx, err
	}
	return lostReplyCommit{tx}, nil
}

type lostReplyCommit struct{ driver.Tx }

var errReplyCommit = errors.New("lost reply commit acknowledgement")

func (tx lostReplyCommit) Commit() error {
	if err := tx.Tx.Commit(); err != nil {
		return err
	}
	return errReplyCommit
}

type replyContext struct {
	context.Context
	executor db.Executor
}

func (r replyContext) DB() db.Executor { return r.executor }

func TestCreateReplyReadFailure(t *testing.T) {
	t.Parallel()
	name := apptest.SharedDatabaseURL(t)
	observer, err := db.Open(t.Context(), name)
	if err != nil {
		t.Fatal("open observer")
	}
	defer observer.Close()
	if err := observer.Migrate(t.Context()); err != nil {
		t.Fatal("migrate blog")
	}
	ctx := replyContext{t.Context(), observer.DB}
	post, err := models.Posts().Create(ctx, models.PostParams{Title: "Walk", Body: "Park"})
	if err != nil {
		t.Fatal("create post")
	}
	writer := func(lostCommit bool) *sql.DB {
		pool := sql.OpenDB(replyConnector{observer.Driver(), name, lostCommit})
		t.Cleanup(func() { pool.Close() })
		return pool
	}
	count := func(body string, want int) {
		t.Helper()
		var n int
		if err := observer.QueryRowContext(ctx, "SELECT count(*) FROM comments WHERE body = $1", body).Scan(&n); err != nil {
			t.Fatal("count replies")
		}
		if n != want {
			t.Errorf("%s: found %d committed replies, want %d", body, n, want)
		}
	}
	replies := post.Comments()
	pool := writer(false)
	params := models.CommentParams{Body: "First"}
	reply, err := replies.Create(replyContext{ctx, pool}, params)
	if !errors.Is(err, errReplyRead) || reply != (models.Comment{}) {
		t.Fatal("expected interrupted read and zero reply")
	}
	count(params.Body, 0)
	if _, err := replies.Create(ctx, params); err != nil {
		t.Fatal("retry reply")
	}
	count(params.Body, 1)

	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("begin transaction")
	}
	defer tx.Rollback()
	params.Body = "In transaction"
	if _, err := replies.Create(replyContext{ctx, tx}, params); !errors.Is(err, errReplyRead) {
		t.Fatal("expected interrupted read in caller transaction")
	}
	count(params.Body, 0)
	var pending int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM comments WHERE body = $1", params.Body).Scan(&pending); err != nil || pending != 1 {
		t.Fatal("caller should still own the pending reply")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal("caller lost rollback authority")
	}
	count(params.Body, 0)

	params.Body = "Uncertain"
	reply, err = replies.Create(replyContext{ctx, writer(true)}, params)
	if !errors.Is(err, errReplyCommit) || reply != (models.Comment{}) {
		t.Fatal("expected commit error and zero reply")
	}
	count(params.Body, 1)
}
