package mail

import (
	"bytes"
	"context"
	_ "embed"
	"html/template"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// Preview keeps the latest 50 messages in memory for local development.
type Preview struct {
	mu       sync.Mutex
	messages []Message
}

func NewPreview() *Preview { return &Preview{} }

func (p *Preview) Send(ctx context.Context, m Message) error {
	if err := m.Validate(); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	const limit = 50
	if len(p.messages) == limit {
		p.messages = p.messages[:limit-1]
	}
	p.messages = slices.Insert(p.messages, 0, m)
	return nil
}

//go:embed preview.html
var previewHTML string

var previewPage = template.Must(template.New("preview").Parse(previewHTML))

func (p *Preview) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	if !strings.EqualFold(host, "localhost") && host != "[::1]" && !net.ParseIP(host).IsLoopback() {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	p.mu.Lock()
	messages := slices.Clone(p.messages)
	p.mu.Unlock()

	var page bytes.Buffer
	if err := previewPage.Execute(&page, messages); err != nil {
		http.Error(w, "Cannot display mail preview", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	w.Write(page.Bytes())
}
