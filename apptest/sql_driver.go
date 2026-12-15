package apptest

import (
	"context"
	"database/sql/driver"
	"errors"
	"sync/atomic"
)

// Wrap the pinned drivers below database/sql so cache and transaction code
// still see the original *sql.DB and *sql.Tx. Do not register a global driver.
func (c *sqlCounter) wrap(connector driver.Connector) driver.Connector {
	return &countConnector{connector, &c.total}
}

type countConnector struct {
	driver.Connector
	total *atomic.Int64
}

// Both drivers implement these methods. Preserve the PostgreSQL argument
// converter separately. Recheck optional interfaces when updating drivers.
type connection interface {
	driver.Queryer
	driver.Execer
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
	driver.Pinger
	driver.SessionResetter
	driver.Validator
}

func (c *countConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	base, ok := raw.(connection)
	if !ok {
		raw.Close()
		return nil, errors.New("apptest: incompatible SQL connection")
	}
	conn := countConn{base, c.total}
	if checker, ok := raw.(driver.NamedValueChecker); ok {
		return struct {
			countConn
			driver.NamedValueChecker
		}{conn, checker}, nil
	}
	return conn, nil
}

type countConn struct {
	connection
	total *atomic.Int64
}

// SQLite follows Unwrap to read connection limits through sql.Conn.Raw.
func (c countConn) Unwrap() driver.Conn { return c.connection }

func (c countConn) Exec(q string, args []driver.Value) (driver.Result, error) {
	c.total.Add(1)
	return c.connection.Exec(q, args)
}

func (c countConn) Query(q string, args []driver.Value) (driver.Rows, error) {
	c.total.Add(1)
	return c.connection.Query(q, args)
}

func (c countConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	c.total.Add(1)
	return c.connection.ExecContext(ctx, q, args)
}

func (c countConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	c.total.Add(1)
	return c.connection.QueryContext(ctx, q, args)
}

type statement interface {
	driver.Stmt
	driver.StmtExecContext
	driver.StmtQueryContext
}

func (c countConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	return c.wrap(c.connection.PrepareContext(ctx, q))
}

func (c countConn) Prepare(q string) (driver.Stmt, error) {
	return c.wrap(c.connection.Prepare(q))
}

func (c countConn) wrap(raw driver.Stmt, err error) (driver.Stmt, error) {
	if err != nil {
		return nil, err
	}
	// pq COPY uses a separate, non-contextual protocol.
	if st, ok := raw.(statement); ok {
		return countStmt{legacyStmt{raw, c.total}, st}, nil
	}
	return legacyStmt{raw, c.total}, nil
}

type legacyStmt struct {
	driver.Stmt
	total *atomic.Int64
}

func (s legacyStmt) Exec(args []driver.Value) (driver.Result, error) {
	s.total.Add(1)
	return s.Stmt.Exec(args)
}

func (s legacyStmt) Query(args []driver.Value) (driver.Rows, error) {
	s.total.Add(1)
	return s.Stmt.Query(args)
}

type countStmt struct {
	legacyStmt
	ctx statement
}

func (s countStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	s.total.Add(1)
	return s.ctx.ExecContext(ctx, args)
}

func (s countStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	s.total.Add(1)
	return s.ctx.QueryContext(ctx, args)
}
