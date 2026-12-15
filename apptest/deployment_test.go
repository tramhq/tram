package apptest

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/jobs"
	"github.com/tramhq/tram/mail"
)

func openShared(t *testing.T, name string) *db.Database {
	t.Helper()
	d, err := db.Open(t.Context(), name)
	if err != nil {
		t.Fatal("open shared test database")
	}
	t.Cleanup(func() {
		if d.Close() != nil {
			t.Error("close shared test database")
		}
	})
	return d
}

func TestSharedDatabaseURL(t *testing.T) {
	ambient := filepath.Join(t.TempDir(), "unused.sqlite3")
	t.Setenv("DATABASE_URL", ambient)
	seed := func(t *testing.T, value int) string {
		t.Helper()
		name := SharedDatabaseURL(t)
		d := openShared(t, name)
		if d.IsPostgres() != (os.Getenv("TRAM_TEST_POSTGRES_URL") != "") {
			t.Fatal("wrong test engine")
		}
		if _, err := d.ExecContext(t.Context(), "CREATE TABLE sample (n INTEGER)"); err != nil {
			t.Fatal("expected a fresh database")
		}
		if _, err := d.ExecContext(t.Context(), "INSERT INTO sample VALUES ($1)", value); err != nil {
			t.Fatal("insert sample")
		}
		return name
	}
	check := func(t *testing.T, name string, want int) {
		t.Helper()
		var n int
		if err := openShared(t, name).QueryRowContext(t.Context(), "SELECT n FROM sample").Scan(&n); err != nil || n != want {
			t.Fatal("expected the original value on a second connection")
		}
	}
	first := seed(t, 1)
	check(t, seed(t, 2), 2)
	t.Run("separate", func(t *testing.T) { check(t, seed(t, 3), 3) })
	check(t, first, 1)
	if _, err := os.Stat(ambient); !os.IsNotExist(err) {
		t.Fatal("touched DATABASE_URL")
	}
}

func TestPendingEmails(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	name := SharedDatabaseURL(t)
	writer, reader := openShared(t, name), openShared(t, name)
	if _, err := pendingEmails(ctx, reader); err == nil {
		t.Fatal("missing queue looked empty")
	}
	if writer.Migrate(ctx, jobs.Schema) != nil {
		t.Fatal("install job schema")
	}
	first := mail.Message{From: "a@example.test", To: "b@example.test", Subject: "Comment", Text: "First\nline"}
	next := first
	next.Text = "Second"
	add := func(d db.Executor, m mail.Message) {
		t.Helper()
		_, err := d.ExecContext(ctx, `INSERT INTO _tram_mail(queue, available_at, sender, recipient, subject, body)
			VALUES ('smtp', 0, $1, $2, $3, $4)`, m.From, m.To, m.Subject, m.Text)
		if err != nil {
			t.Fatal("enqueue")
		}
	}
	tx, err := writer.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("begin")
	}
	defer tx.Rollback()
	add(tx, first)
	if len(PendingEmails(t, reader)) != 0 {
		t.Fatal("uncommitted mail visible")
	}
	if tx.Commit() != nil {
		t.Fatal("commit")
	}
	add(writer, next)
	add(writer, first)
	got := PendingEmails(t, reader)
	if len(got) != 3 || got[0].Message != first || got[1].Message != next || got[2].Message != first || got[0] == got[2] {
		t.Fatal("lost order, contents or distinct identities")
	}
	if !slices.Equal(got, PendingEmails(t, reader)) {
		t.Fatal("read changed the queue")
	}
	if _, err := writer.ExecContext(ctx, "DELETE FROM _tram_mail"); err != nil {
		t.Fatal("remove messages")
	}
	add(writer, first)
	replacement := PendingEmails(t, reader)
	if len(replacement) != 1 || replacement[0].Message != first || replacement[0] == got[0] {
		t.Fatal("missed identical replacement")
	}
	add(writer, next)
	for _, change := range []string{"queue='preview'", "queue='other'", "queue='smtp', attempts=1"} {
		if _, err := writer.ExecContext(ctx, "UPDATE _tram_mail SET "+change+" WHERE body=$1", next.Text); err != nil {
			t.Fatal("change queue")
		}
		if messages, err := pendingEmails(ctx, reader); err == nil || len(messages) != 0 {
			t.Fatal("unexpected mail hidden behind valid entry")
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := pendingEmails(canceled, reader); err == nil {
		t.Fatal("canceled query looked empty")
	}
}

// A conversion error can quote the value that failed to scan.
func TestPendingEmailsScanError(t *testing.T) {
	d := openShared(t, SharedDatabaseURL(t))
	if _, err := d.ExecContext(t.Context(), `CREATE TABLE _tram_mail (
 id INTEGER, queue TEXT, attempts TEXT, sender TEXT, recipient TEXT, subject TEXT, body TEXT)`); err != nil {
		t.Fatal("create incompatible queue")
	}
	const private = "must stay private"
	if _, err := d.ExecContext(t.Context(), `INSERT INTO _tram_mail VALUES (1,'smtp',$1,'','','','')`, private); err != nil {
		t.Fatal("insert incompatible entry")
	}
	got, err := pendingEmails(t.Context(), d)
	if err == nil || len(got) != 0 || strings.Contains(err.Error(), private) {
		t.Fatal("expected a safe error for an unreadable entry")
	}
}
