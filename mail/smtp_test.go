package mail

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http/httptest"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/internal/testsmtp"
)

func TestInvalidHeaders(t *testing.T) {
	for i := range 3 {
		m := sampleMessage()
		field := []*string{&m.From, &m.To, &m.Subject}[i]
		*field += "\r\nBcc: hidden@example.test"
		for _, sender := range []Sender{NewPreview(), SMTP{}} {
			want := m.Validate()
			if err := sender.Send(t.Context(), m); want == nil || err == nil || err.Error() != want.Error() {
				t.Errorf("%T failed to reject header %d before delivery: %v", sender, i, err)
			}
		}
	}
}

func TestSMTPLoopback(t *testing.T) {
	rec, err := testsmtp.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	m := sampleMessage()
	m.Subject = "A reply • été"
	m.Text = "Hello 😊\n.\n..\n" + strings.Repeat("a=", 100) + "\n"
	s := SMTP{Addr: rec.Addr()}
	if err := s.Send(ctx, m); err != nil {
		t.Fatal(err)
	}
	d, err := rec.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if d.From != m.From || len(d.To) != 1 || d.To[0] != m.To {
		t.Fatalf("bad envelope %+v", d)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(d.Data))
	if err != nil {
		t.Fatal(err)
	}
	h := msg.Header
	subject, err := new(mime.WordDecoder).DecodeHeader(h.Get("Subject"))
	if err != nil || subject != m.Subject || h.Get("From") != m.From || h.Get("To") != m.To ||
		h.Get("Content-Type") != "text/plain; charset=utf-8" ||
		h.Get("Content-Transfer-Encoding") != "quoted-printable" {
		t.Fatalf("bad headers %v: %v", h, err)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
	if err != nil || string(body) != m.Text {
		t.Fatalf("bad text %q: %v", body, err)
	}
}

func TestSMTPCancelDuringGreeting(t *testing.T) {
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	l.SetDeadline(time.Now().Add(5 * time.Second))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := SMTP{Addr: l.Addr().String()}
	done := make(chan error, 1)
	go func() { done <- s.Send(ctx, sampleMessage()) }()
	c, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SMTP ignored cancellation during greeting")
	}
}

func TestSMTPFailure(t *testing.T) {
	const local = "127.0.0.1"
	for _, tc := range []struct {
		name, host        string
		auth              bool
		reply, next, want string
	}{
		{"remote without TLS", "relay.example.test", false, "250 OK", "", "STARTTLS"},
		{"no plaintext auth", local, true, "250 OK", "", "STARTTLS"},
		{"no downgrade", local, false, "250-test\r\n250 STARTTLS", "STARTTLS", "STARTTLS"},
		{"sender rejected", local, false, "250 OK", "MAIL FROM:<journal@example.test>", "sender"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, server := net.Pipe()
			defer server.Close()
			server.SetDeadline(time.Now().Add(5 * time.Second))
			s := SMTP{}
			if tc.auth {
				s.Username, s.Password = "user", "example"
			}
			done := make(chan error, 1)
			go func() {
				defer client.Close()
				done <- s.deliver(client, tc.host, sampleMessage(), nil)
			}()
			r := bufio.NewReader(server)
			fmt.Fprint(server, "220 ready\r\n")
			if line, _ := r.ReadString('\n'); !strings.HasPrefix(line, "EHLO ") {
				t.Fatalf("got %q", line)
			}
			fmt.Fprint(server, tc.reply+"\r\n")
			if tc.next != "" {
				if line, _ := r.ReadString('\n'); line != tc.next+"\r\n" {
					t.Fatalf("got %q, want %q", line, tc.next)
				}
				fmt.Fprint(server, "550 private server response\r\n")
			}
			if line, err := r.ReadString('\n'); line != "" || !errors.Is(err, io.EOF) {
				t.Fatalf("expected disconnect, got %q: %v", line, err)
			}
			err := <-done
			if err == nil || !strings.Contains(err.Error(), tc.want) ||
				strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), "example") {
				t.Fatalf("unexpected delivery result %v", err)
			}
		})
	}
}

func TestSMTPValidate(t *testing.T) {
	for _, addr := range []string{"localhost:1", "mail.example.test:587", "127.0.0.1:65535", "[::1]:2525"} {
		if err := (SMTP{Addr: addr}).Validate(); err != nil {
			t.Errorf("%s failed validation: %v", addr, err)
		}
	}
	const local = "127.0.0.1:2525"
	for _, s := range []SMTP{
		{}, {Addr: "mail"}, {Addr: ":25"}, {Addr: "[]:25"}, {Addr: "mail:"}, {Addr: "mail:0"},
		{Addr: "mail:65536"}, {Addr: "mail:smtp"}, {Addr: "mail:+25"}, {Addr: "mail:25 "},
		{Addr: " mail:25"}, {Addr: "ma\ril:25"}, {Addr: "ma\u00a0il:25"}, {Addr: "ma\x00il:25"},
		{Addr: "private@mail:25"}, {Addr: "[not:ipv6]:25"}, {Addr: local, Username: "private"},
		{Addr: local, Password: "private"},
	} {
		if err := s.Validate(); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("expected safe validation error, got %v", err)
		}
	}
}

func TestSMTPSubject(t *testing.T) {
	for _, subject := range []string{"=?UTF-8?Q?Hello?=", "  Hello  ", "Hello", " 🎈 ", "=?" + strings.Repeat("a", 248)} {
		m := sampleMessage()
		m.Subject = subject
		var b bytes.Buffer
		if err := writeMessage(&b, m); err != nil {
			t.Fatal(err)
		}
		msg, err := mail.ReadMessage(&b)
		if err != nil {
			t.Fatal(err)
		}
		got, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
		if err != nil || got != subject {
			t.Errorf("subject %q became %q: %v", subject, got, err)
		}
	}
}

func TestSMTPAuthenticated(t *testing.T) {
	cert := httptest.NewTLSServer(nil)
	defer cert.Close()
	roots := x509.NewCertPool()
	roots.AddCert(cert.Certificate())
	s := SMTP{Addr: "127.0.0.1:587", Username: rand.Text(), Password: rand.Text()}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	client, server := net.Pipe()
	defer server.Close()
	server.SetDeadline(time.Now().Add(5 * time.Second))
	done := make(chan error, 1)
	go func() {
		defer client.Close()
		done <- s.deliver(client, "127.0.0.1", sampleMessage(), roots)
	}()

	c := textproto.NewConn(server)
	expect := func(reply, command string) {
		t.Helper()
		if err := c.PrintfLine("%s", reply); err != nil {
			t.Fatal(err)
		}
		if line, err := c.ReadLine(); err != nil || line != command {
			t.Fatalf("unexpected SMTP command after %q: %v", reply, err)
		}
	}
	expect("220 ready", "EHLO localhost")
	expect("250-local\r\n250 STARTTLS", "STARTTLS")
	if err := c.PrintfLine("220 go ahead"); err != nil {
		t.Fatal(err)
	}
	c = textproto.NewConn(tls.Server(server, cert.TLS))
	if line, err := c.ReadLine(); err != nil || line != "EHLO localhost" {
		t.Fatalf("missing EHLO after STARTTLS: %v", err)
	}
	expect("250-local\r\n250 AUTH PLAIN", "AUTH PLAIN "+base64.StdEncoding.EncodeToString([]byte("\x00"+s.Username+"\x00"+s.Password)))
	expect("235 authenticated", "MAIL FROM:<journal@example.test>")
	expect("250 OK", "RCPT TO:<editor@example.test>")
	expect("250 OK", "DATA")
	if err := c.PrintfLine("354 send message"); err != nil {
		t.Fatal(err)
	}
	if data, err := c.ReadDotBytes(); err != nil || !bytes.HasSuffix(data, []byte("\n\nHello\n")) {
		t.Fatalf("bad SMTP body: %v", err)
	}
	expect("250 accepted", "QUIT")
	server.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
