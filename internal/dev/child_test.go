package dev

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strings"
	"testing"
	"time"
)

// Let the child receive every byte. Hold any extra read by the transport
// until the browser sees headers and net/http has closed the incoming body.
type pauseAfterForm struct {
	io.ReadCloser
	remaining int64
	resume    <-chan struct{}
}

func (b *pauseAfterForm) Read(p []byte) (int, error) {
	if b.remaining == 0 {
		<-b.resume
	}
	n, err := b.ReadCloser.Read(p)
	b.remaining -= int64(n)
	return n, err
}

func TestChildProxyCompletesValidationResponse(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	const form = "body=+++"
	const page = "Please enter a reply."
	finish := make(chan struct{})
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || string(data) != form {
			t.Errorf("child received %q, %v", data, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.(http.Flusher).Flush()
		select {
		case <-finish:
			io.WriteString(w, page)
		case <-ctx.Done():
		}
	}))
	defer app.Close()
	proxy := childProxy(app.Listener.Addr().String())
	resume := make(chan struct{})
	wrote := make(chan error, 1)
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = &pauseAfterForm{r.Body, r.ContentLength, resume}
		trace := &httptrace.ClientTrace{WroteRequest: func(info httptrace.WroteRequestInfo) { wrote <- info.Err }}
		proxy.ServeHTTP(w, r.WithContext(httptrace.WithClientTrace(r.Context(), trace)))
	}))
	defer front.Close()
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", front.URL, strings.NewReader(form))
	if err != nil {
		t.Fatal(err)
	}
	res, err := front.Client().Do(req)
	close(resume)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	select {
	case err := <-wrote:
		if err != nil {
			t.Fatalf("forwarding form after %d: %v", res.StatusCode, err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	close(finish)
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusUnprocessableEntity || string(body) != page {
		t.Fatalf("got %d %q, %v", res.StatusCode, body, err)
	}
}
