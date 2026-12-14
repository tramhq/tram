package pressure

import (
	"errors"
	"io"
	"net"
	"net/textproto"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	sender       = "journal@example.test"
	recipient    = "editor@example.test"
	notification = "New comment on Tram Journal"
)

type transfer struct {
	*textproto.Conn
	socket net.Conn
	body   string
}

// Synchronous, unlike the recording inbox. The caller owns the final DATA
// response and can leave it outstanding while the worker is killed.
func receive(t *testing.T, listener *net.TCPListener, deadline time.Time) transfer {
	t.Helper()
	check(t, listener.SetDeadline(deadline))
	c, err := listener.Accept()
	check(t, err)
	return readTransfer(t, c, deadline)
}

func readTransfer(t *testing.T, c net.Conn, deadline time.Time) transfer {
	t.Helper()
	t.Cleanup(func() { c.Close() })
	check(t, c.SetDeadline(deadline))
	p := textproto.NewConn(c)
	for _, step := range []struct{ reply, command string }{
		{"220 local", "EHLO "},
		{"250 local", "MAIL FROM:<" + sender + ">"},
		{"250 ok", "RCPT TO:<" + recipient + ">"},
		{"250 ok", "DATA"},
	} {
		check(t, p.PrintfLine("%s", step.reply))
		line, err := p.ReadLine()
		check(t, err)
		if line != step.command && !(step.command == "EHLO " && strings.HasPrefix(line, step.command)) {
			t.Fatalf("unexpected SMTP command %q", line)
		}
	}
	check(t, p.PrintfLine("354 go"))
	h, err := p.ReadMIMEHeader()
	check(t, err)
	for key, want := range map[string]string{"From": sender, "To": recipient, "Subject": notification} {
		if !slices.Equal(h.Values(key), []string{want}) {
			t.Fatalf("%s headers %q, want %q", key, h.Values(key), want)
		}
	}
	// All synthetic titles and replies are short ASCII lines.
	b, err := p.ReadDotBytes()
	check(t, err)
	return transfer{p, c, strings.TrimSuffix(string(b), "\n")}
}

// QUIT shows the sender heard the relay accept DATA. The worker still
// waits for 221 before it can record completion in the database.
func (x transfer) acknowledge(t *testing.T) {
	t.Helper()
	check(t, x.PrintfLine("250 ok"))
	line, err := x.ReadLine()
	check(t, err)
	if line != "QUIT" {
		t.Fatalf("expected QUIT, got %q", line)
	}
}

func (x transfer) accept(t *testing.T) {
	t.Helper()
	x.acknowledge(t)
	check(t, x.PrintfLine("221 bye"))
	x.Close()
}

// A dropped connection before the crash would test an SMTP failure instead.
func (x transfer) interrupt(t *testing.T, kill func()) {
	check(t, x.socket.SetReadDeadline(time.Now().Add(time.Millisecond)))
	if _, err := x.ReadLine(); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("SMTP did not stay open until process loss: %v", err)
	}
	kill()
	check(t, x.socket.SetReadDeadline(time.Now().Add(2*time.Second)))
	if line, err := x.ReadLine(); err != io.EOF {
		t.Fatalf("expected sender disconnect on process loss, got %q %v", line, err)
	}
	x.Close()
}
