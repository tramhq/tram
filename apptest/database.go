package apptest

import (
	"context"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

// NewDatabase ignores DATABASE_URL. Tests must opt into a dedicated PostgreSQL
// test database; otherwise each test gets its own in-memory SQLite connection.
// As in db.Migrate, explicit system schemas run after the app migrations.
func NewDatabase(t *testing.T, systems ...db.SystemSchema) *db.Database {
	t.Helper()
	return newDatabase(t, t.Context(), systems...)
}

func newDatabase(t *testing.T, ctx context.Context, systems ...db.SystemSchema) *db.Database {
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
	if err := db.Apply(t.Context(), database); err != nil {
		t.Fatal(err)
	}
	for _, install := range systems {
		if _, err := install(t.Context(), database); err != nil {
			t.Fatal(err)
		}
	}
	return database
}
