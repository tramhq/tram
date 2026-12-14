// Package dbopen lets apptest observe the same driver and DSN that db.Open uses.
package dbopen

import (
	"context"
	"database/sql"
)

// Context substitutes the pool opener only for an explicit test connection.
// Keep DSN selection, pool limits and the initial ping inside db.Open.
type Context struct {
	context.Context
	Open func(driver, name string) (*sql.DB, error)
}
