package apptest

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
	"github.com/tramhq/tram/mail"
)

// SharedDatabaseURL gives trusted test processes a common database target.
// Each call returns a new temporary SQLite filename or, with
// TRAM_TEST_POSTGRES_URL, an empty schema in a dedicated PostgreSQL test
// database. It ignores DATABASE_URL and runs no migrations.
//
// Run the app's migration command once. Stop all processes and close their
// connections before test cleanup removes the file or schema. The returned
// value may contain credentials. Never log it or pass it on the command line.
func SharedDatabaseURL(t *testing.T) string {
	t.Helper()
	if name := testdb.URL(t); name != ":memory:" {
		return name
	}
	return filepath.Join(t.TempDir(), "test.sqlite3")
}

// PendingEmail is one queued message. Compare whole entries from the same
// database to distinguish two enqueues with identical contents.
type PendingEmail struct {
	Message mail.Message
	id      int64
}

// PendingEmails reads the entire committed mail queue in ID order. Use it
// on a small isolated test database with jobs.Schema and delivery disabled.
// Any preview or previously attempted message fails the test. For an
// in-process test with a fake queue, use Session.Emails instead.
func PendingEmails(t *testing.T, database *db.Database) []PendingEmail {
	t.Helper()
	messages, err := pendingEmails(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}
	return messages
}

func pendingEmails(ctx context.Context, database *db.Database) ([]PendingEmail, error) {
	rows, err := database.QueryContext(ctx, `SELECT id, queue, attempts, sender, recipient, subject, body
		FROM _tram_mail ORDER BY id`)
	if err != nil {
		return nil, errors.New("cannot query the deployed mail queue")
	}
	// Driver errors may include connection details or message contents.
	messages, err := db.Collect(rows, func(row db.Scanner) (PendingEmail, error) {
		var p PendingEmail
		var queue string
		var attempts int64
		m := &p.Message
		if err := row.Scan(&p.id, &queue, &attempts, &m.From, &m.To, &m.Subject, &m.Text); err != nil {
			return PendingEmail{}, err
		}
		if queue != "smtp" || attempts != 0 {
			return PendingEmail{}, errors.New("unexpected queue or attempt")
		}
		return p, nil
	})
	if err != nil {
		return nil, errors.New("expected only unattempted SMTP messages in the deployed mail queue")
	}
	return messages, nil
}
