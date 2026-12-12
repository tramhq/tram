// Package testdb scopes PostgreSQL connections to a private test schema.
package testdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"modernc.org/sqlite"
)

// Diagnostic adds only an error category to a test failure. Driver messages
// can contain connection details, SQL or bound values.
func Diagnostic(message string, err error) string {
	if e, ok := errors.AsType[*pq.Error](err); ok && e.Code.Name() != "" {
		return fmt.Sprintf("%s (%s)", message, e.Code.Name())
	}
	if e, ok := errors.AsType[*sqlite.Error](err); ok {
		return fmt.Sprintf("%s (SQLite code %d)", message, e.Code())
	}
	return message
}

func URL(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TRAM_TEST_POSTGRES_URL")
	if dsn == "" {
		return ":memory:"
	}
	name, cleanup, err := Isolate(t.Context(), dsn)
	if err != nil {
		t.Fatal(Diagnostic("cannot create PostgreSQL test schema. Check TRAM_TEST_POSTGRES_URL and CREATE permission", err))
	}
	t.Cleanup(func() {
		if err := cleanup(); err != nil {
			t.Error(Diagnostic("cannot drop PostgreSQL test schema or close its connection", err))
		}
	})
	return name
}

func Isolate(ctx context.Context, dsn string) (string, func() error, error) {
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return "", nil, errors.New("TRAM_TEST_POSTGRES_URL must be a PostgreSQL URL")
	}
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		return "", nil, err
	}
	// The fixed prefix and base32 alphabet give us a safe SQL identifier.
	schema := "tram_" + strings.ToLower(rand.Text())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		return "", nil, errors.Join(err, admin.Close())
	}
	cleanup := func() error {
		// testing cancels t.Context before running cleanups.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
		return errors.Join(err, admin.Close())
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String(), cleanup, nil
}
