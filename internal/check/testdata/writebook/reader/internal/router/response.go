package router

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"

	"github.com/tramhq/tram/db"
)

func Reader(database *db.Database) http.Handler {
	next := New(database)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		response := &leafResponse{header: w.Header(), status: http.StatusOK}
		next.ServeHTTP(response, r)
		response.send(w, r.Header.Values("If-None-Match"))
	})
}

// Buffer a single leaf to compute the validator before committing headers.
type leafResponse struct {
	bytes.Buffer
	header http.Header
	status int
}

func (r *leafResponse) Header() http.Header  { return r.header }
func (r *leafResponse) WriteHeader(code int) { r.status = code }

func (r *leafResponse) send(w http.ResponseWriter, validators []string) {
	if r.status == http.StatusOK {
		setPublisherHeaders(r.header, r.Bytes())
		// The publisher recognizes only its exact weak tag on these requests.
		if len(validators) == 1 && validators[0] == r.header.Get("ETag") {
			r.header.Del("Content-Type")
			r.header.Del("Content-Length")
			w.WriteHeader(http.StatusNotModified)
			return
		}
	} else {
		r.header.Set("Cache-Control", "no-store")
	}
	w.WriteHeader(r.status)
	w.Write(r.Bytes())
}

func setPublisherHeaders(h http.Header, body []byte) {
	digest := sha256.Sum256(body)
	h.Set("ETag", fmt.Sprintf(`W/"%x"`, digest[:16]))
	h.Set("Vary", "Sec-Fetch-Site")
	h.Set("Cache-Control", "max-age=0, private, must-revalidate")
}
