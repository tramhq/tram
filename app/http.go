// Package app adapts typed controller actions to net/http.
package app

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/route"
	"github.com/tramhq/tram/storage"
	"github.com/tramhq/tram/view"
)

type Context struct {
	context.Context
	request       *http.Request
	response      http.ResponseWriter
	database      *db.Database
	txMu          sync.Mutex
	activeTx      *sql.Tx
	notFound      func() view.HTML
	wroteResponse bool
	failureScope  failureScope
	streams       *streams
	cancelStream  context.CancelFunc
}

func (c *Context) DB() db.Executor {
	c.txMu.Lock()
	defer c.txMu.Unlock()
	if c.activeTx != nil {
		return c.activeTx
	}
	return c.database.DB
}

// Invalid maps a validation failure from a model or action to HTTP 422.
type Invalid = db.Invalid

var (
	// Unauthorized and Forbidden let actions refuse a request without logging it as a server error.
	Unauthorized = errors.New("Unauthorized")
	Forbidden    = errors.New("Forbidden")

	largeForm = errors.New("form too large")
	badForm   = errors.New("invalid form")
	badQuery  = errors.New("invalid query")
	badID     = errors.New("invalid id")
)

func (c *Context) Method() string { return c.request.Method }

// LoopbackHTTP allows local testing without TLS only when both the
// browser's host and the direct peer are local. Ignore proxy headers.
func (c *Context) LoopbackHTTP() bool {
	peer, _, err := net.SplitHostPort(c.request.RemoteAddr)
	if err != nil || !net.ParseIP(peer).IsLoopback() || c.request.TLS != nil {
		return false
	}
	host := (&url.URL{Host: c.request.Host}).Hostname()
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

// Cookie returns an empty value for missing or ambiguous cookies.
func (c *Context) Cookie(name string) string {
	cookies := c.request.CookiesNamed(name)
	if len(cookies) != 1 {
		return ""
	}
	return cookies[0].Value
}

func (c *Context) SetCookie(cookie *http.Cookie) { http.SetCookie(c.response, cookie) }

func (c *Context) NoStore() { c.response.Header().Set("Cache-Control", "no-store") }

func (c *Context) ID(name string) (int64, error) {
	id, err := strconv.ParseInt(c.request.PathValue(name), 10, 64)
	if err != nil || id < 1 {
		return 0, badID
	}
	return id, nil
}

// LeadingSegment rejects the framework namespace even when URL-escaped.
func (c *Context) LeadingSegment(name string) (string, error) {
	value := c.request.PathValue(name)
	if !route.ValidLeadingSegment(value) {
		return "", sql.ErrNoRows
	}
	return value, nil
}

// SuffixedSegment removes exactly one required extension before validating
// the decoded value. A slug can itself end in the same extension.
func (c *Context) SuffixedSegment(name, suffix string) (string, error) {
	value, ok := strings.CutSuffix(c.request.PathValue(name), suffix)
	if !ok || !route.ValidSegment(value, false) {
		return "", sql.ErrNoRows
	}
	return value, nil
}

// Segment reads a single decoded path value. The final segment of an
// HTMLAliases route can carry one optional .html suffix.
func (c *Context) Segment(name string, htmlAlias bool) (string, error) {
	value := c.request.PathValue(name)
	if htmlAlias {
		// ServeMux can match an extra /%2F as the /{$} marker. Require
		// the literal trailing slash before accepting this alias.
		if strings.HasSuffix(c.request.Pattern, "/{$}") && !strings.HasSuffix(c.request.URL.EscapedPath(), "/") {
			return "", sql.ErrNoRows
		}
		value = strings.TrimSuffix(value, ".html")
	}
	if !route.ValidSegment(value, htmlAlias) {
		return "", sql.ErrNoRows
	}
	return value, nil
}

// Query parses the URL without reading the request body. Malformed
// queries return no partial values and an error that maps to HTTP 400.
func (c *Context) Query() (url.Values, error) {
	values, err := url.ParseQuery(c.request.URL.RawQuery)
	if err != nil {
		return nil, badQuery
	}
	return values, nil
}

// Form deliberately excludes URL query parameters.
func (c *Context) Form() (url.Values, error) {
	r := c.request
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if kind != "multipart/form-data" {
		r.Body = http.MaxBytesReader(c.response, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			return nil, badForm
		}
		return r.PostForm, nil
	}

	const limit = 6 << 20
	if r.ContentLength > limit {
		return nil, largeForm
	}
	if r.MultipartForm == nil {
		r.Body = http.MaxBytesReader(c.response, r.Body, limit)
		err := r.ParseMultipartForm(1 << 20)
		if err == nil {
			// Multipart parsing can stop before the end of the request.
			_, err = io.Copy(io.Discard, r.Body)
		}
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) || errors.Is(err, multipart.ErrMessageTooLarge) {
			return nil, largeForm
		}
		if err != nil {
			return nil, badForm
		}
	}
	return r.PostForm, nil
}

// A typed field accepts at most one text value and no uploads.
func (c *Context) singleFormValue(form url.Values, name string) (string, error) {
	if parts := c.request.MultipartForm; parts != nil && len(parts.File[name]) != 0 {
		return "", badForm
	}
	if len(form[name]) > 1 {
		return "", badForm
	}
	return form.Get(name), nil
}

// FormBool reads one literal true or false from the body returned by Form.
// With a false default, an unchecked checkbox can omit the field entirely.
func (c *Context) FormBool(form url.Values, name string, falseDefault bool) (bool, error) {
	raw, err := c.singleFormValue(form, name)
	if err != nil {
		return false, err
	}
	if falseDefault && !form.Has(name) {
		return false, nil
	}
	switch raw {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, badForm
	}
}

// FormInt64 reads one signed decimal from the body returned by Form.
// With a zero default, missing or empty input also yields zero.
func (c *Context) FormInt64(form url.Values, name string, zeroDefault bool) (int64, error) {
	raw, err := c.singleFormValue(form, name)
	if err != nil {
		return 0, err
	}
	if zeroDefault && raw == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, badForm
	}
	return value, nil
}

// TextStatus writes a plain-text response without adding a newline.
func (c *Context) TextStatus(status int, text string) error {
	return c.writeText(status, "text/plain", text)
}

func (c *Context) writeText(status int, mediaType, text string) error {
	c.wroteResponse = true
	c.response.Header().Set("Content-Type", mediaType+"; charset=utf-8")
	c.response.Header().Set("X-Content-Type-Options", "nosniff")
	c.response.WriteHeader(status)
	_, err := io.WriteString(c.response, text)
	return err
}

func (c *Context) HTML(result view.HTML) error {
	return c.HTMLStatus(http.StatusOK, result)
}

// HTMLStatus renders a complete page before committing the response status.
func (c *Context) HTMLStatus(status int, result view.HTML) error {
	page, err := result.Content()
	if err != nil {
		return err
	}
	c.wroteResponse = true
	c.response.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.response.WriteHeader(status)
	_, err = io.WriteString(c.response, page)
	return err
}

func (c *Context) Redirect(path string) error {
	c.wroteResponse = true
	http.Redirect(c.response, c.request, path, http.StatusSeeOther)
	return nil
}

type registerAction = func(string, func(*Context) error)

// WithNotFound gives one resource a page for missing records and invalid
// path values. Register before binding IDs so the page covers stale links.
func WithNotFound(register registerAction, page func() view.HTML) registerAction {
	return func(pattern string, action func(*Context) error) {
		register(pattern, func(c *Context) error {
			c.notFound = page
			return action(c)
		})
	}
}

type Router struct {
	http.Handler
	mux      *http.ServeMux
	streams  streams
	database *db.Database
}

func NewRouter(database *db.Database) *Router {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /_tram/turbo.js", serveTurbo)
	mux.HandleFunc("GET /_tram/streams.js", serveStreams)
	return &Router{Handler: http.NewCrossOriginProtection().Handler(mux), mux: mux, database: database}
}

// Handle logs unexpected action failures and errors after a response starts.
// Log only the registered pattern, failure stage and observed cancellation.
// Request values and error messages can contain private data.
func (r *Router) Handle(pattern string, action func(*Context) error) {
	r.mux.HandleFunc(pattern, func(w http.ResponseWriter, req *http.Request) {
		ctx := &Context{Context: req.Context(), request: req, response: w, database: r.database, streams: &r.streams}
		// A driver may retain ctx after an authorization query. Set up
		// disconnect cancellation before the action shares it with anyone.
		if req.Method == http.MethodGet && len(req.Header.Values("Upgrade")) > 0 {
			ctx.Context, ctx.cancelStream = context.WithCancel(req.Context())
			defer ctx.cancelStream()
		}
		ctx.Context = context.WithValue(ctx.Context, beginTxErrorKey{}, errRequestTx)
		defer func() {
			if req.MultipartForm != nil {
				req.MultipartForm.RemoveAll()
			}
		}()
		if err := action(ctx); err != nil {
			if ctx.wroteResponse {
				ctx.serverError(pattern, err)
				return
			}
			var invalid Invalid
			switch {
			case errors.Is(err, sql.ErrNoRows), errors.Is(err, badID):
				if ctx.notFound == nil {
					http.NotFound(w, req)
					return
				}
				w.Header().Set("X-Content-Type-Options", "nosniff")
				if err := ctx.HTMLStatus(http.StatusNotFound, ctx.notFound()); err != nil {
					ctx.serverError(pattern, err)
				}
			case errors.Is(err, Unauthorized):
				http.Error(w, Unauthorized.Error(), http.StatusUnauthorized)
			case errors.Is(err, Forbidden):
				http.Error(w, Forbidden.Error(), http.StatusForbidden)
			case errors.Is(err, storage.ErrConflict):
				http.Error(w, "Conflict", http.StatusConflict)
			case errors.Is(err, largeForm):
				http.Error(w, "Form too large", http.StatusRequestEntityTooLarge)
			case errors.Is(err, badQuery):
				http.Error(w, "Invalid query", http.StatusBadRequest)
			case errors.Is(err, badForm):
				http.Error(w, "Invalid form", http.StatusBadRequest)
			case errors.As(err, &invalid):
				http.Error(w, invalid.Error(), http.StatusUnprocessableEntity)
			default:
				ctx.serverError(pattern, err)
			}
		}
	})
}

func (c *Context) serverError(pattern string, err error) {
	c.logActionError(pattern, err)
	if !c.wroteResponse {
		http.Error(c.response, "Internal Server Error", http.StatusInternalServerError)
	}
}

type failureScope uint8

const (
	requestFailure failureScope = iota
	closedStream
	independentRead
)

func (c *Context) logActionError(pattern string, err error) {
	stage := ": HTTP 500"
	if c.wroteResponse {
		stage = " after response started"
	}
	// The action may have replaced c.Context or canceled a child.
	event, detail := "controller error", ""
	canceled := c.request.Context().Err() == context.Canceled
	switch {
	case c.failureScope == closedStream && cancellationOnly(err):
		event = "stream canceled"
	case canceled && c.failureScope == requestFailure && cancellationOnly(err):
		event = "request canceled"
	case canceled:
		detail = " (request canceled)"
	}
	log.Printf("%s on %q%s%s", event, pattern, stage, detail)
}

// errors.Is would also match a cancellation joined with a real failure.
// Follow only single-error wrappers to the exact sentinel.
func cancellationOnly(err error) bool {
	for ; err != nil; err = errors.Unwrap(err) {
		if err == context.Canceled {
			return true
		}
	}
	return false
}
