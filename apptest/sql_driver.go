package apptest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync/atomic"
)

// Wrap the pinned drivers below database/sql so cache and transaction code
// still see the original *sql.DB and *sql.Tx. Do not register a global driver.
type countConnector struct {
	driver driver.Driver
	name   string
	total  *atomic.Int64
}

func (c *countConnector) open(driverName, name string) (*sql.DB, error) {
	// Get the registered driver without opening a connection. In particular,
	// the registered SQLite driver may have app-defined functions.
	pool, err := sql.Open(driverName, name)
	if err != nil {
		return nil, err
	}
	c.driver, c.name = pool.Driver(), name
	if err := pool.Close(); err != nil {
		return nil, err
	}
	if _, ok := c.driver.(driver.DriverContext); ok {
		return nil, errors.New("apptest: SQL counting requires a driver without OpenConnector")
	}
	return sql.OpenDB(c), nil
}

func (c *countConnector) Driver() driver.Driver { return c.driver }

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

func (c *countConnector) Connect(context.Context) (driver.Conn, error) {
	raw, err := c.driver.Open(c.name)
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
