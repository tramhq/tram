package apptest

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/tramhq/tram/db"
)

// InheritedDatabase starts each test just before the first Tram migration.
// Define func inheritedDatabase() InheritedDatabase in the app's
// apptest/inherited_database.go and regenerate to use it in both session
// constructors. Reader sessions and [NewDatabase] are unaffected.
//
// Load runs for every session. Use trusted fixtures to recreate the inherited
// tables and required rows on the supplied empty test pool. Do not open the
// deployment database, run migrations or restore recorded Tram versions.
// Return any error to fail the test and discard its database.
//
// FirstMigration and Check are the exact first version and read-only check
// used by the app's [db.Database.Adopt] call. After adoption, normal checked
// migration runs the remaining steps and installs the supplied systems.
type InheritedDatabase struct {
	Load           func(context.Context, *db.Database) error
	FirstMigration string
	Check          func(context.Context, *db.Database) error
}

func (inherited InheritedDatabase) prepare(ctx context.Context, d *db.Database) error {
	if inherited.Load == nil || inherited.FirstMigration == "" || inherited.Check == nil {
		return errors.New("set Load, FirstMigration and Check in apptest/inherited_database.go")
	}
	if err := inherited.Load(ctx, d); err != nil {
		return err
	}
	// Adopt skips Check when the version is recorded. Each fresh test must
	// exercise the actual migration, even when a backup already includes it.
	checked := false
	err := d.Adopt(ctx, inherited.FirstMigration, func(ctx context.Context, d *db.Database) error {
		checked = true
		return inherited.Check(ctx, d)
	})
	if err != nil {
		return err
	}
	if !checked {
		return errors.New("Load supplied recorded Tram migrations. Load the schema and data from before the first Tram migration")
	}
	return nil
}

// New starts a session as in [New], with the inherited database.
func (inherited InheritedDatabase) New(t *testing.T, router func(*db.Database) http.Handler, systems ...db.SystemSchema) *Session {
	t.Helper()
	d := newDatabase(t, t.Context(), &inherited, systems...)
	return newSession(t, router, d)
}

// NewWithSQLCounts starts a session as in [NewWithSQLCounts], with the
// inherited database and SQL call counting on the same pool.
func (inherited InheritedDatabase) NewWithSQLCounts(t *testing.T, router func(*db.Database) http.Handler, systems ...db.SystemSchema) *Session {
	t.Helper()
	return countedSession(t, router, &inherited, systems...)
}
