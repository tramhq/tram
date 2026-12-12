package apptest

import (
	"context"
	"database/sql"
	"errors"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

// FailMailEnqueues rejects future mail in this session. Previously queued
// messages remain visible to the mail assertions.
func (s *Session) FailMailEnqueues() {
	s.queue.failMail.Store(true)
}

func (q *testQueue) EnqueueMail(ctx context.Context, tx *sql.Tx, m mail.Message) error {
	if q.failMail.Load() {
		return errors.New("apptest: simulated mail queue failure")
	}
	_, err := tx.ExecContext(ctx,
		"INSERT INTO _tram_test_mail (sender, recipient, subject, body) VALUES ($1, $2, $3, $4)",
		m.From, m.To, m.Subject, m.Text)
	return err
}

// Emails returns a fresh snapshot of this session's committed messages in
// enqueue order. Reading the mailbox leaves messages available for assertions.
func (s *Session) Emails() []mail.Message {
	s.t.Helper()
	rows, err := s.DB().QueryContext(s, "SELECT sender, recipient, subject, body FROM _tram_test_mail ORDER BY id")
	if err != nil {
		s.t.Fatal("could not query queued emails")
	}
	messages, err := db.Collect(rows, func(row db.Scanner) (mail.Message, error) {
		var m mail.Message
		err := row.Scan(&m.From, &m.To, &m.Subject, &m.Text)
		return m, err
	})
	if err != nil {
		s.t.Fatal("could not read queued emails")
	}
	return messages
}

// AssertEmailEnqueued checks that this session queued exactly one email
// and that all four fields match.
func (s *Session) AssertEmailEnqueued(want mail.Message) {
	s.t.Helper()
	messages := s.Emails()
	if len(messages) != 1 {
		s.t.Fatalf("want 1 queued email, got %d", len(messages))
	}
	got := messages[0]
	switch {
	case got.From != want.From:
		s.t.Fatal("queued email has the wrong sender")
	case got.To != want.To:
		s.t.Fatal("queued email has the wrong recipient")
	case got.Subject != want.Subject:
		s.t.Fatal("queued email has the wrong subject")
	case got.Text != want.Text:
		s.t.Fatal("queued email has the wrong text")
	}
}

// AssertNoEmailEnqueued checks that this session queued no email.
func (s *Session) AssertNoEmailEnqueued() {
	s.t.Helper()
	if count := len(s.Emails()); count != 0 {
		s.t.Fatalf("want 0 queued emails, got %d", count)
	}
}
