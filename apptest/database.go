package apptest

import (
	"context"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

// NewDatabase ignores DATABASE_URL. Tests must opt into a dedicated PostgreSQL
// test database; otherwise each test gets its own in-memory SQLite connection.
// It checks pending app migrations as in db.Migrate, then runs the
// supplied system installers.
func NewDatabase(t *testing.T, systems ...db.SystemSchema) *db.Database {
	t.Helper()
	return newDatabase(t, t.Context(), nil, systems...)
}

func newDatabase(t *testing.T, ctx context.Context, inherited *InheritedDatabase, systems ...db.SystemSchema) *db.Database {
	t.Helper()
	database := openDatabase(t, ctx)
	if inherited != nil {
		if err := inherited.prepare(t.Context(), database); err != nil {
			t.Fatal("prepare inherited test database:", err)
		}
	}
	if err := database.Migrate(t.Context(), systems...); err != nil {
		t.Fatal(err)
	}
	return database
}

// NewDatabaseBefore creates an isolated test database as in NewDatabase,
// stopping before the named app migration. Seed the old schema with SQL,
// then call database.Migrate(ctx) to check the remaining migrations or
// db.Apply for the low-level path. No framework tables are installed.
func NewDatabaseBefore(t *testing.T, version string) *db.Database {
	t.Helper()
	database := openDatabase(t, t.Context())
	if err := db.ApplyBefore(t.Context(), database, version); err != nil {
		t.Fatal(err)
	}
	return database
}

func openDatabase(t *testing.T, ctx context.Context) *db.Database {
	t.Helper()
	database, err := db.Open(ctx, testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Error(err)
		}
	})
	return database
}
