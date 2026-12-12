package s3_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tramhq/tram/storage"
	"github.com/tramhq/tram/storage/s3"
)

const key = "0123456789abcdef0123456789abcdef"

func config(endpoint string) s3.Config {
	return s3.Config{
		Endpoint: endpoint, Bucket: "attachments", Region: "us-east-1",
		AccessKey: "example-access", SecretKey: "example-secret", SessionToken: "example-token",
	}
}

func TestEndpoint(t *testing.T) {
	for _, endpoint := range []string{"https://objects.example/", "http://127.0.0.1:9000", "http://[::1]:9000"} {
		if _, err := s3.New(config(endpoint)); err != nil {
			t.Errorf("%q: %v", endpoint, err)
		}
	}
	for _, endpoint := range []string{
		"", "objects.example", "https://", "ftp://127.0.0.1",
		"http://localhost", "http://127.0.0.1.example", "http://192.0.2.1",
		"https://example-access:example-secret@objects.example", "https://objects.example/bucket",
		"https://objects.example?example-token", "https://objects.example#example-token",
	} {
		if _, err := s3.New(config(endpoint)); err == nil || strings.Contains(err.Error(), "example") {
			t.Errorf("%q: expected sanitized endpoint error, got %v", endpoint, err)
		}
	}
}

func testStore(t *testing.T, handler http.HandlerFunc) storage.Store {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	store, err := s3.New(config(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestSignedRequests(t *testing.T) {
	const content = "a small file"
	var requests atomic.Int32
	store := testStore(t, func(w http.ResponseWriter, r *http.Request) {
		if n := requests.Add(1); n > 3 || r.Method != [...]string{"PUT", "GET", "DELETE"}[n-1] {
			t.Errorf("unexpected request %d: %s", n, r.Method)
		}
		if r.URL.RequestURI() != "/attachments/"+key {
			t.Errorf("unexpected request: %s", r.URL.RequestURI())
		}
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=example-access/") ||
			!strings.Contains(auth, "/us-east-1/s3/aws4_request") ||
			!strings.Contains(auth, "Signature=") || r.Header.Get("X-Amz-Security-Token") != "example-token" {
			t.Error("expected signed request with session token")
		}
		switch r.Method {
		case http.MethodPut:
			if r.Header.Get("If-None-Match") != "*" || !strings.Contains(auth, "if-none-match") {
				t.Error("expected signed conditional create")
			}
			body, err := io.ReadAll(r.Body)
			if err != nil || string(body) != content || r.Header.Get("X-Amz-Content-Sha256") != fmt.Sprintf("%x", sha256.Sum256(body)) {
				t.Errorf("unexpected upload or digest: %q, %v", body, err)
			}
		case http.MethodGet:
			w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
			fmt.Fprint(w, content)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})
	ctx := t.Context()
	if err := store.Put(ctx, key, []byte(content)); err != nil {
		t.Fatal(err)
	}
	body, err := store.Get(ctx, key, int64(len(content)))
	if err != nil || string(body) != content {
		t.Fatalf("get: %q, %v", body, err)
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 3 {
		t.Fatal("expected PUT, GET and DELETE")
	}
}

func TestFailures(t *testing.T) {
	store := testStore(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPreconditionFailed)
		fmt.Fprint(w, "<Error><Code>PreconditionFailed</Code><Message>example-token</Message></Error>")
	})
	ctx := t.Context()
	body, getErr := store.Get(ctx, key, 10)
	if body != nil {
		t.Fatal("received bytes for failed request")
	}
	for _, err := range []error{getErr, store.Put(ctx, key, []byte("file")), store.Delete(ctx, key)} {
		if err == nil || strings.Contains(err.Error(), "example") || !strings.Contains(err.Error(), "412") {
			t.Errorf("expected sanitized status error, got %v", err)
		}
	}
}

func TestBoundedRead(t *testing.T) {
	store := testStore(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		fmt.Fprint(w, "too long")
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
			t.Error("client did not close oversized response")
		}
	})
	if b, err := store.Get(t.Context(), key, 7); b != nil || err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("expected read limit error, got %q, %v", b, err)
	}
}

func TestRejectBeforeNetwork(t *testing.T) {
	store := testStore(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("unexpected request")
	})
	ctx := t.Context()
	for _, bad := range []string{"", key[1:], strings.ToUpper(key), "../" + key} {
		_, getErr := store.Get(ctx, bad, 10)
		if getErr == nil || store.Put(ctx, bad, nil) == nil || store.Delete(ctx, bad) == nil {
			t.Errorf("accepted invalid key %q", bad)
		}
	}
	for _, limit := range []int64{-1, 0, math.MaxInt64} {
		if _, err := store.Get(ctx, key, limit); err == nil {
			t.Errorf("accepted invalid limit %d", limit)
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	_, getErr := store.Get(ctx, key, 10)
	for _, err := range []error{getErr, store.Put(ctx, key, []byte("file")), store.Delete(ctx, key)} {
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected cancellation, got %v", err)
		}
	}
}

func TestTruncatedRead(t *testing.T) {
	store := testStore(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		w.Header().Set("Content-Length", "20")
		fmt.Fprint(w, "partial")
	})
	if body, err := store.Get(t.Context(), key, 20); err == nil || body != nil {
		t.Fatalf("accepted truncated response: %q, %v", body, err)
	}
}

func TestRefuseRedirect(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("followed redirect")
	}))
	defer other.Close()
	store := testStore(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	})
	if _, err := store.Get(t.Context(), key, 10); err == nil {
		t.Fatal("accepted unexpected redirect")
	}
}
