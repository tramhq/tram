package mail_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/tramhq/tram/mail"
)

type recorder struct {
	context.Context
	messages []mail.Message
	err      error
}

func (r *recorder) EnqueueMail(m mail.Message) error {
	r.messages = append(r.messages, m)
	return r.err
}

func TestDeliverLater(t *testing.T) {
	m := mail.Message{
		From: "sender+blog@example.test", To: "reader@example.test",
		Subject: "Un café ☕", Text: "Hi,\r\n\tthanks <reader>!\n",
	}
	full := errors.New("queue full")
	r := &recorder{Context: t.Context(), err: full}
	if err := m.DeliverLater(r); !errors.Is(err, full) {
		t.Fatalf("want queue error, got %v", err)
	}
	if len(r.messages) != 1 || r.messages[0] != m {
		t.Fatal("queue did not receive the message exactly once")
	}
}

func TestInvalidMessageNeverQueued(t *testing.T) {
	r := &recorder{Context: t.Context()}
	for _, value := range []string{
		"", "private", "private@example.test, extra@example.test", "Name <private@example.test>",
		" private@example.test", "private@example.test (note)", "private@example.test\r\nBcc: extra@example.test",
		"privaté@example.test", "private@bad_domain", "private@-bad.test",
		strings.Repeat("p", 65) + "@example.test", "private@" + strings.Repeat("a", 64) + ".test",
		"private@" + strings.Repeat("123456789.", 25) + "test",
		"private\t@example.test", "private\x7f@example.test", "private\xff@example.test",
	} {
		for _, sender := range []bool{false, true} {
			m := mail.Message{From: "sender@example.test", To: "reader@example.test", Subject: "private subject"}
			if sender {
				m.From = value
			} else {
				m.To = value
			}
			checkRejected(t, r, m)
		}
	}
	for _, value := range []string{"", "  ", "private\n", "private\r", "private\t", "private\x00", "private\xff", "private\u0085", "private\u2028", strings.Repeat("é", 126)} {
		checkRejected(t, r, mail.Message{From: "sender@example.test", To: "reader@example.test", Subject: value})
	}
	for _, value := range []string{"private\x00", "private\xff"} {
		checkRejected(t, r, mail.Message{From: "sender@example.test", To: "reader@example.test", Subject: "subject", Text: value})
	}
}

func checkRejected(t *testing.T, r *recorder, m mail.Message) {
	t.Helper()
	if err := m.DeliverLater(r); err == nil || strings.Contains(err.Error(), "private") {
		t.Errorf("missing or unsafe validation error for %+q: %v", m, err)
	}
	if len(r.messages) != 0 {
		t.Fatal("invalid message reached queue")
	}
}
