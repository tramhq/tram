package mail

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func sampleMessage() Message {
	return Message{From: "journal@example.test", To: "editor@example.test", Subject: "A reply", Text: "Hello"}
}

func inbox(p *Preview) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	p.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1/_tram/mail", nil))
	return w
}

func TestPreview(t *testing.T) {
	p := NewPreview()
	w := inbox(p)
	if !strings.Contains(w.Body.String(), "No messages yet") ||
		!strings.Contains(w.Header().Get("Cache-Control"), "no-store") ||
		!strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatal(w)
	}
	m := sampleMessage()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := p.Send(ctx, m); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	m.Subject = "<script>alert(1)</script>"
	m.Text = "First & last\n\n<img src=x>"
	if err := p.Send(t.Context(), m); err != nil {
		t.Fatal(err)
	}
	body := inbox(p).Body.String()
	for _, want := range []string{m.From, m.To, "&lt;script&gt;alert(1)&lt;/script&gt;", "First &amp; last\n\n&lt;img src=x&gt;"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "<script") || strings.Contains(body, "<img") || strings.Count(body, "<article>") != 1 {
		t.Fatal(body)
	}
}

func TestPreviewHistory(t *testing.T) {
	p := NewPreview()
	var readers sync.WaitGroup
	for i := range 51 {
		readers.Go(func() { inbox(p) })
		m := sampleMessage()
		m.Subject = fmt.Sprintf("Reply %02d", i)
		if err := p.Send(t.Context(), m); err != nil {
			t.Fatal(err)
		}
	}
	readers.Wait()
	body := inbox(p).Body.String()
	if strings.Count(body, "<article>") != 50 || strings.Contains(body, "Reply 00") {
		t.Fatal("expected only the last 50 messages")
	}
	for i := 50; i > 0; i-- {
		var found bool
		_, body, found = strings.Cut(body, fmt.Sprintf("Reply %02d", i))
		if !found {
			t.Fatalf("missing or misplaced reply %d", i)
		}
	}
}

func TestPreviewLocalOnly(t *testing.T) {
	p := NewPreview()
	for _, tc := range []struct {
		method, host string
		status       int
	}{
		{"GET", "localhost:3000", 200}, {"GET", "127.0.0.1", 200}, {"HEAD", "[::1]:3000", 200},
		{"POST", "localhost", 405}, {"GET", "remote.test:3000", 404}, {"GET", "localhost.remote.test", 404},
	} {
		w := httptest.NewRecorder()
		p.ServeHTTP(w, httptest.NewRequest(tc.method, "http://"+tc.host+"/_tram/mail", nil))
		if w.Code != tc.status {
			t.Errorf("%s %s got %d, want %d", tc.method, tc.host, w.Code, tc.status)
		}
	}
}
