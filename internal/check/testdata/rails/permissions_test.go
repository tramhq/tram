package main

import (
	"os"
	"testing"

	"github.com/tramhq/tram/db"
)

// The replay adds this test only after Rails has migrated the disposable database.
func TestReaderPermissions(t *testing.T) {
	// Check grants without the reader's read-only transaction default.
	source := os.Getenv("LIBRARY_DB")
	if source == "" {
		t.Fatal("missing LIBRARY_DB")
	}
	library, err := db.Open(t.Context(), source)
	if err != nil {
		t.Fatal("cannot open ordinary connection for grant checks")
	}
	defer library.Close()
	var role string
	if err := library.QueryRowContext(t.Context(), "SELECT current_user").Scan(&role); err != nil || role != "reader" {
		t.Fatalf("expected reader, got %q (%v)", role, err)
	}
	// has_any_column_privilege includes grants on the whole table and individual columns.
	for _, table := range []string{"books", "chapters"} {
		const access = `SELECT has_table_privilege($1::text, 'SELECT')
		    AND NOT has_table_privilege($1::text, 'DELETE, TRUNCATE, TRIGGER, MAINTAIN, SELECT WITH GRANT OPTION')
		    AND NOT has_any_column_privilege($1::text, 'INSERT, UPDATE, REFERENCES, SELECT WITH GRANT OPTION')`
		var onlySelect bool
		if err := library.QueryRowContext(t.Context(), access, table).Scan(&onlySelect); err != nil || !onlySelect {
			t.Errorf("expected only SELECT on %s (got %v, %v)", table, onlySelect, err)
		}
	}
	for _, query := range []string{
		"SELECT * FROM subscriptions",
		"UPDATE chapters SET published = false WHERE false",
		"DELETE FROM books WHERE false",
		"CREATE TABLE another (id integer)",
		"CREATE TEMP TABLE another (id integer)",
	} {
		_, err := library.ExecContext(t.Context(), query)
		if state, ok := err.(interface{ SQLState() string }); !ok || state.SQLState() != "42501" {
			t.Errorf("%s expected insufficient privilege, got %v", query, err)
		}
	}

	reader, err := openLibrary(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	for _, query := range []string{
		"UPDATE chapters SET published = false WHERE false",
		"DELETE FROM books WHERE false",
	} {
		_, err := reader.ExecContext(t.Context(), query)
		if state, ok := err.(interface{ SQLState() string }); !ok || state.SQLState() != "25006" {
			t.Errorf("%s expected read-only transaction, got %v", query, err)
		}
	}
}
