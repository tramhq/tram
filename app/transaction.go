package app

import (
	"context"
	"database/sql"
	"errors"
	"go/token"
	"net/http"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

// Store only the reason to refuse an independent transaction. Derived
// contexts must not keep a request or SQL transaction alive through this key.
type beginTxErrorKey struct{}

var (
	errRequestTx = errors.New("app: use Context.Transaction in a request, or use tx inside its callback")
	errNestedTx  = errors.New("app: transaction already active, use tx for queries and delivery")
)

// Tx runs queries and queues work in one transaction. In a request, use it only
// within the Transaction callback and write the response after that returns.
type Tx struct {
	context.Context
	tx       *sql.Tx
	database *db.Database
}

func (tx *Tx) DB() db.Executor { return tx.tx }

// IsPostgres reports whether this transaction uses PostgreSQL.
// It returns an error for transactions adapted with NewTx.
func (tx *Tx) IsPostgres() (bool, error) {
	if tx.database == nil {
		return false, errors.New("app: transaction database unknown, use app.BeginTx")
	}
	return tx.database.IsPostgres(), nil
}

// Transaction commits only if work succeeds and the request is still active.
// Pass tx to every query and enqueue inside work. Nested transactions and
// enqueuing through c during work return an error. Queries using c.DB() during
// work join the same transaction, including concurrent queries on this request.
// Use the request sequentially and don't reuse a previously captured executor.
func (c *Context) Transaction(work func(tx *Tx) error) error {
	tx, err := c.beginTransaction()
	if err != nil {
		return err
	}
	defer func() {
		c.txMu.Lock()
		defer c.txMu.Unlock()
		tx.Rollback()
		c.activeTx = nil
	}()
	scoped := NewTx(c.Context, tx, nil)
	scoped.database = c.database
	if err := work(scoped); err != nil {
		return err
	}
	if err := c.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

func (c *Context) beginTransaction() (*sql.Tx, error) {
	c.txMu.Lock()
	defer c.txMu.Unlock()
	if c.activeTx != nil {
		return nil, errNestedTx
	}
	tx, err := c.database.BeginTx(c, nil)
	if err != nil {
		return nil, err
	}
	c.activeTx = tx
	return tx, nil
}

type mailQueueKey struct{}

// WithMailQueue connects a router to its delivery queue for each request.
func WithMailQueue(handler http.Handler, queue mail.Queue) http.Handler {
	if queue == nil {
		return handler
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), mailQueueKey{}, queue)
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}

// EnqueueMail implements mail.Context for standalone delivery.
func (c *Context) EnqueueMail(message mail.Message) error {
	return c.Transaction(func(tx *Tx) error {
		return tx.EnqueueMail(message)
	})
}

// EnqueueMail implements mail.Context for delivery alongside other writes.
func (tx *Tx) EnqueueMail(message mail.Message) error {
	if err := message.Validate(); err != nil {
		return err
	}
	queue, ok := tx.Value(mailQueueKey{}).(mail.Queue)
	if !ok {
		return errors.New("app: mail queue missing, wrap the router with app.WithMailQueue")
	}
	return queue.EnqueueMail(tx, tx.tx, message)
}

// Transaction owns a database transaction started outside a request.
// Pass only Tx() to code that should not decide whether to commit.
type Transaction struct {
	raw  *sql.Tx // The caller of Tx can overwrite the handle it receives.
	work *Tx
}

// BeginTx starts an independent transaction. Pass nil for queue if work
// needs no delivery. On success, defer transaction.Rollback() immediately
// and return transaction.Commit() when work succeeds.
// BeginTx rejects request and transaction contexts, including their children.
// In a controller use Context.Transaction. In a job use the supplied Tx.
func BeginTx(ctx context.Context, database *db.Database, queue mail.Queue) (*Transaction, error) {
	if err, ok := ctx.Value(beginTxErrorKey{}).(error); ok {
		return nil, err
	}
	raw, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	tx := NewTx(ctx, raw, queue)
	tx.database = database
	return &Transaction{raw: raw, work: tx}, nil
}

// Tx returns the transaction used by models and enqueues until commit or rollback.
func (t *Transaction) Tx() *Tx { return t.work }

// Commit commits the transaction and returns any commit error.
func (t *Transaction) Commit() error { return t.raw.Commit() }

// Rollback abandons the transaction.
func (t *Transaction) Rollback() error { return t.raw.Rollback() }

// NewTx adapts an existing SQL transaction for background work. The caller
// owns rollback and commit. Give it the context used to begin the transaction.
// Use BeginTx instead if a model needs to call Tx.IsPostgres.
func NewTx(ctx context.Context, tx *sql.Tx, queue mail.Queue) *Tx {
	if queue != nil {
		ctx = context.WithValue(ctx, mailQueueKey{}, queue)
	}
	ctx = context.WithValue(ctx, beginTxErrorKey{}, errNestedTx)
	return &Tx{Context: ctx, tx: tx}
}

// EnqueueJob queues standalone work on the request's job queue.
func (c *Context) EnqueueJob(name string) error {
	return c.Transaction(func(tx *Tx) error {
		return tx.EnqueueJob(name)
	})
}

// EnqueueJob shares the transaction used by queries and mail delivery.
func (tx *Tx) EnqueueJob(name string) error {
	if !token.IsIdentifier(name) || name == "_" {
		return errors.New("app: job name must be a Go identifier")
	}
	queue, ok := tx.Value(mailQueueKey{}).(interface {
		EnqueueJob(context.Context, *sql.Tx, string) error
	})
	if !ok {
		return errors.New("app: job queue missing, run the router with jobs.Serve")
	}
	return queue.EnqueueJob(tx, tx.tx, name)
}
