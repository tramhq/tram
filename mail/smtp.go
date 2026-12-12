package mail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// Sender delivers one committed message.
type Sender interface {
	Send(context.Context, Message) error
}

// SMTP delivers plain text mail via STARTTLS. Only an unauthenticated
// loopback IP may omit STARTTLS, for a local test server.
type SMTP struct {
	Addr               string // host:port
	Username, Password string // optional, supplied together
}

// Validate checks the SMTP configuration without contacting the server.
func (s SMTP) Validate() error {
	host, port, err := net.SplitHostPort(s.Addr)
	if err != nil || host == "" || !validSMTPHost(host) {
		return errors.New("mail: SMTP address must be host:port")
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return errors.New("mail: SMTP port must be a number from 1 to 65535")
	}
	if (s.Username == "") != (s.Password == "") {
		return errors.New("mail: SMTP username and password must be supplied together")
	}
	if strings.ContainsRune(s.Username, 0) || strings.ContainsRune(s.Password, 0) {
		return errors.New("mail: SMTP credentials cannot contain NUL")
	}
	return nil
}

func validSMTPHost(host string) bool {
	return net.ParseIP(host) != nil || validDomain(strings.TrimSuffix(host, "."))
}

func (s SMTP) Send(ctx context.Context, m Message) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if err := s.Validate(); err != nil {
		return err
	}
	host, _, _ := net.SplitHostPort(s.Addr)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.Addr)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("mail: SMTP connection failed")
	}
	defer conn.Close()
	// net/smtp has no context support, including while reading the greeting.
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	err = s.deliver(conn, host, m, nil)
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// SMTP replies may repeat credentials or private message contents. Report
// which step failed without forwarding the server's text to worker logs.
func (s SMTP) deliver(conn net.Conn, host string, m Message, roots *x509.CertPool) error {
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return errors.New("mail: SMTP greeting failed")
	}
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host, RootCAs: roots}); err != nil {
			return errors.New("mail: SMTP STARTTLS failed")
		}
	} else if s.Username != "" || !net.ParseIP(host).IsLoopback() {
		return errors.New("mail: SMTP server must support STARTTLS")
	}
	if s.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, host)); err != nil {
			return errors.New("mail: SMTP authentication failed")
		}
	}
	if err := client.Mail(m.From); err != nil {
		return errors.New("mail: SMTP sender rejected")
	}
	if err := client.Rcpt(m.To); err != nil {
		return errors.New("mail: SMTP recipient rejected")
	}
	data, err := client.Data()
	if err != nil {
		return errors.New("mail: SMTP DATA failed")
	}
	if err := writeMessage(data, m); err != nil {
		return errors.New("mail: SMTP write failed")
	}
	if err := data.Close(); err != nil {
		return errors.New("mail: SMTP message was not acknowledged")
	}
	// The server has accepted DATA. A failed QUIT must not trigger a retry.
	_ = client.Quit()
	return nil
}

func writeMessage(w io.Writer, m Message) error {
	_, err := fmt.Fprintf(w, "Date: %s\r\nFrom: %s\r\nTo: %s\r\nSubject: %s\r\n"+
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n"+
		"Content-Transfer-Encoding: quoted-printable\r\n\r\n",
		time.Now().UTC().Format(time.RFC1123Z), m.From, m.To, encodeSubject(m.Subject))
	if err != nil {
		return err
	}
	body := quotedprintable.NewWriter(w)
	if _, err := io.WriteString(body, m.Text); err != nil {
		return err
	}
	return body.Close()
}

func encodeSubject(subject string) string {
	encoded := mime.BEncoding.Encode("utf-8", subject)
	if encoded != subject || (strings.TrimSpace(subject) == subject && !strings.Contains(subject, "=?")) {
		return encoded
	}
	// mime leaves printable ASCII alone, but header readers trim outer spaces
	// and may decode a literal encoded-word. Protect both with base64 words.
	// 45 ASCII bytes fit in 60 base64 characters within RFC 2047's 75-byte limit.
	var words []string
	for len(subject) > 0 {
		n := min(45, len(subject))
		words = append(words, "=?utf-8?b?"+base64.StdEncoding.EncodeToString([]byte(subject[:n]))+"?=")
		subject = subject[n:]
	}
	return strings.Join(words, "\r\n ")
}
