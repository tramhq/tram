package db

import (
	"database/sql"
	"errors"
)

// WrapExecutor decorates base for queries and generated writes. For example,
// a query counter can return this executor from its context's DB method:
//
//	db.WrapExecutor(pool, func(ex db.Executor) db.Executor {
//	    return &counted{Executor: ex, counts: counts}
//	})
//
// bind must delegate to the executor it receives. Capturing the original
// pool can bypass a transaction. WrapExecutor calls bind immediately.
// InsertReturning binds each layer again, in the same order, when it opens
// a transaction. Keep shared state such as counters outside bind. A wrapper
// over a caller's transaction keeps its existing state. Only calls through
// the returned executor are decorated. Begin, commit and rollback aren't.
func WrapExecutor(base Executor, bind func(Executor) Executor) Executor {
	return &wrappedExecutor{Executor: bind(base), base: base, bind: bind}
}

type wrappedExecutor struct {
	Executor
	base Executor
	bind func(Executor) Executor
}

func bindTransaction(ex Executor, tx *sql.Tx) Executor {
	if w, ok := ex.(*wrappedExecutor); ok {
		return w.bind(bindTransaction(w.base, tx))
	}
	return tx
}

// InsertReturning runs a single INSERT RETURNING and reads one record.
// read must call Scan once and return its error.
// Generated Create methods use it to keep a pool's write provisional until
// read succeeds. This adds a begin and commit on *sql.DB and *Database.
// With *sql.Tx the caller owns the transaction and must propagate errors
// to roll back. Use WrapExecutor for decorators over these executors.
//
// An error returns the zero value. A commit error can leave the outcome
// unknown. Do not retry blindly.
func InsertReturning[T any](ctx Context, read func(Scanner) (T, error), query string, args ...any) (T, error) {
	var zero T
	ex := ctx.DB()
	tx, err := beginInsert(ctx, ex)
	if err != nil {
		return zero, err
	}
	if tx != nil {
		defer tx.Rollback()
		ex = bindTransaction(ex, tx)
	}
	value, err := read(ex.QueryRowContext(ctx, query, args...))
	if err != nil {
		return zero, err
	}
	if tx != nil {
		if err := tx.Commit(); err != nil {
			return zero, err
		}
	}
	return value, nil
}

// A nil transaction means the caller already owns one. Match exact types
// so a promoted BeginTx cannot silently bypass a wrapper's query methods.
func beginInsert(ctx Context, ex Executor) (*sql.Tx, error) {
	for {
		switch base := ex.(type) {
		case *wrappedExecutor:
			ex = base.base
			continue
		case *sql.Tx:
			if base != nil {
				return nil, nil
			}
		case *sql.DB:
			if base != nil {
				return base.BeginTx(ctx, nil)
			}
		case *Database:
			if base != nil && base.DB != nil {
				return base.BeginTx(ctx, nil)
			}
		}
		return nil, errors.New("db: Create needs *sql.DB, *db.Database or *sql.Tx. Use db.WrapExecutor for a wrapper")
	}
}
