// Package mail queues plain text messages for delivery.
package mail

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Message uses bare ASCII addresses (up to 254 bytes, 64 before the @).
// Text must be UTF-8 without NUL, and may contain multiple lines.
// Subject must be nonblank, free of control characters and at most 250 bytes.
type Message struct {
	From, To, Subject, Text string
}

// Queue inserts the message using the caller's transaction. It must neither
// commit the transaction nor send the message before the transaction commits.
type Queue interface {
	EnqueueMail(context.Context, *sql.Tx, Message) error
}

// Context is implemented by both an app request and its transaction.
type Context interface {
	context.Context
	EnqueueMail(Message) error
}

// DeliverLater queues a snapshot of the message in the current transaction.
// Outside a transaction the request commits the message on its own.
func (m Message) DeliverLater(ctx Context) error {
	if err := m.Validate(); err != nil {
		return err
	}
	return ctx.EnqueueMail(m)
}

// Validate rejects malformed headers without returning their private contents.
func (m Message) Validate() error {
	if !ValidAddress(m.From) {
		return errors.New("mail: invalid sender")
	}
	if !ValidAddress(m.To) {
		return errors.New("mail: invalid recipient")
	}
	if len(m.Subject) > 250 || !utf8.ValidString(m.Subject) || strings.TrimSpace(m.Subject) == "" ||
		strings.IndexFunc(m.Subject, unicode.IsControl) >= 0 || strings.ContainsAny(m.Subject, "\u2028\u2029") {
		return errors.New("mail: invalid subject")
	}
	if !utf8.ValidString(m.Text) || strings.ContainsRune(m.Text, 0) {
		return errors.New("mail: invalid text")
	}
	return nil
}

// ValidAddress reports whether Message accepts value as a bare ASCII
// sender or recipient. It does not check whether the mailbox exists.
func ValidAddress(value string) bool {
	local, domain, ok := strings.Cut(value, "@")
	if !ok || len(value) > 254 || len(local) > 64 {
		return false
	}
	for _, ch := range value {
		if ch < '!' || ch > '~' {
			return false
		}
	}
	address, err := mail.ParseAddress(value)
	return err == nil && address.Name == "" && address.Address == value && validDomain(domain)
}

func validDomain(domain string) bool {
	if len(domain) > 253 {
		return false
	}
	for label := range strings.SplitSeq(domain, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, ch := range label {
			if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-') {
				return false
			}
		}
	}
	return true
}
