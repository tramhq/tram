package app

import (
	"context"
	"mime"
	"mime/multipart"
	"net/http"

	"github.com/tramhq/tram/storage"
)

type storageKey struct{}

// WithStorage connects requests to the application's object store.
func WithStorage(handler http.Handler, store storage.Store) http.Handler {
	if store == nil {
		return handler
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), storageKey{}, store)
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Storage returns nil if WithStorage has not configured a store.
func (c *Context) Storage() storage.Store {
	store, _ := c.Value(storageKey{}).(storage.Store)
	return store
}

// File returns a single upload from a parsed form, or nil for a missing or
// ambiguous field. Generated Create routes call Form before the controller.
func (c *Context) File(name string) *multipart.FileHeader {
	form := c.request.MultipartForm
	if form == nil || len(form.File[name]) != 1 || len(form.Value[name]) != 0 {
		return nil
	}
	return form.File[name][0]
}

// Download verifies the complete object before sending a forced download.
func (c *Context) Download(a storage.Attachment) error {
	info, body, err := a.Read(c)
	if err != nil {
		return err
	}
	h := c.response.Header()
	h.Set("Content-Type", "application/octet-stream")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": info.Name}))
	c.wroteResponse = true
	_, err = c.response.Write(body)
	return err
}
