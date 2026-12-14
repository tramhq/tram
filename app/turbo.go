package app

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"net/http"
	"strings"
	"time"
)

//go:embed assets/turbo.js
var turboSource string

//go:embed assets/TURBO-LICENSE
var turboLicense string

//go:embed assets/integer.js
var integerSource string

//go:embed assets/submit.js
var submitSource string

//go:embed assets/streams.js
var streamsSource string

var serveTurbo = serveModule("turbo.js", "/*\n"+turboLicense+"*/\n"+turboSource+"\n"+integerSource+"\n"+submitSource)
var serveStreams = serveModule("streams.js", streamsSource)

// Keep one URL across upgrades. Revalidate the embedded content so a cached
// module never silently outlives a deployment.
func serveModule(name, module string) http.HandlerFunc {
	etag := fmt.Sprintf(`"%x"`, sha256.Sum256([]byte(module)))
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("ETag", etag)
		http.ServeContent(w, r, name, time.Time{}, strings.NewReader(module))
	}
}
