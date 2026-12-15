package main

import (
	"embed"
	"net/http"
)

//go:embed icons/tram.svg icons/favicon.svg icons/apple-touch-icon.png
var icons embed.FS

func withIcons(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	for _, name := range []string{"tram.svg", "favicon.svg", "apple-touch-icon.png"} {
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, icons, "icons/"+name)
		})
	}
	mux.Handle("/", next)
	return mux
}
