// Package dbopen shares connector support between db and apptest.
package dbopen

import (
	"context"
	"database/sql/driver"
)

// Context wraps the connector only for an explicit test connection.
// Keep DSN selection, pool limits and the initial ping inside db.Open.
type Context struct {
	context.Context
	Wrap func(driver.Connector) driver.Connector
}

// Connection collects the methods shared by the pinned SQLite and PostgreSQL
// drivers. Recheck optional interfaces when updating either driver. PostgreSQL
// also implements driver.NamedValueChecker for argument conversion.
type Connection interface {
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
