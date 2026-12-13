package apptest_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

func TestMailIsolatedUntilCommit(t *testing.T) {
	t.Parallel()
	message := mail.Message{
		From: "blog@example.test", To: "editor@example.test",
		Subject: "A comment", Text: "Hi <script>\n'quoted'",
	}
	router := func(database *db.Database) http.Handler {
		r := app.NewRouter(database)
		r.Handle("POST /abort", func(c *app.Context) error {
			return c.Transaction(func(tx *app.Tx) error {
				if err := message.DeliverLater(tx); err != nil {
					return err
				}
				return app.Invalid("abort")
			})
		})
		r.Handle("POST /save", func(c *app.Context) error {
			return c.Transaction(func(tx *app.Tx) error {
				return message.DeliverLater(tx)
			})
		})
		r.Handle("POST /notify", func(c *app.Context) error {
			return message.DeliverLater(c)
		})
		return r
	}

	first := apptest.New(t, router)
	second := apptest.New(t, router)
	first.Post("/abort", nil).AssertStatus(http.StatusUnprocessableEntity)
	first.AssertNoEmailEnqueued()
	first.Post("/save", nil).AssertStatus(http.StatusOK)
	first.AssertEmailEnqueued(message)
	browser := first.NewBrowser()
	browser.AssertEmailEnqueued(message)
	browser.FailMailEnqueues()
	first.Post("/save", nil).AssertStatus(http.StatusInternalServerError)
	first.Post("/notify", nil).AssertStatus(http.StatusInternalServerError)
	second.AssertNoEmailEnqueued()
	second.Post("/notify", nil).AssertStatus(http.StatusOK)
	second.AssertEmailEnqueued(message)
	first.AssertEmailEnqueued(message)
}

func TestDirectEnqueueRejectsInvalidHeaders(t *testing.T) {
	t.Parallel()
	message := mail.Message{
		From: "blog@example.test", To: "editor@example.test",
		Subject: "New comment\r\nBcc: extra@example.test",
	}
	s := apptest.New(t, func(database *db.Database) http.Handler {
		r := app.NewRouter(database)
		r.Handle("POST /request", func(c *app.Context) error {
			return c.EnqueueMail(message)
		})
		r.Handle("POST /transaction", func(c *app.Context) error {
			return c.Transaction(func(tx *app.Tx) error {
				return tx.EnqueueMail(message)
			})
		})
		return r
	})
	for _, path := range []string{"/request", "/transaction"} {
		s.Post(path, nil).AssertStatus(http.StatusInternalServerError)
		s.AssertNoEmailEnqueued()
	}
}

func TestMailLeavesAppTableAvailable(t *testing.T) {
	t.Parallel()
	s := apptest.New(t, func(database *db.Database) http.Handler {
		return app.NewRouter(database)
	})
	if _, err := s.DB().ExecContext(s, "CREATE TABLE tram_test_mail (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB().ExecContext(s, "INSERT INTO tram_test_mail (id) VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	s.AssertNoEmailEnqueued()
}

func TestEmailsReturnsIsolatedSnapshotsInEnqueueOrder(t *testing.T) {
	t.Parallel()
	first := mail.Message{From: "blog@example.test", To: "editor@example.test", Subject: "Request", Text: "First"}
	next := first
	next.Subject, next.Text = "Confirmation", "Second"
	router := func(database *db.Database) http.Handler {
		r := app.NewRouter(database)
		r.Handle("POST /send", func(c *app.Context) error {
			return c.Transaction(func(tx *app.Tx) error {
				if err := first.DeliverLater(tx); err != nil {
					return err
				}
				return next.DeliverLater(tx)
			})
		})
		return r
	}
	s := apptest.New(t, router)
	other := apptest.New(t, router)
	s.Post("/send", nil).AssertStatus(http.StatusOK)
	if len(other.Emails()) != 0 {
		t.Fatal("another session saw the messages")
	}
	want := []mail.Message{first, next}
	got := s.Emails()
	if !slices.Equal(got, want) {
		t.Fatal("expected both messages in enqueue order")
	}
	got[0].Text = "edited"
	if !slices.Equal(s.Emails(), want) {
		t.Fatal("reading or editing a snapshot changed the mailbox")
	}
}
