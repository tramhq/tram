// Package dbopen lets apptest wrap the connector configured by db.Open.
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
