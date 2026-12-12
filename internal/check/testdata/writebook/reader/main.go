package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"example.com/reader/internal/router"
	"github.com/tramhq/tram/db"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) != 1 {
		return fmt.Errorf("usage: reader-server")
	}
	source := os.Getenv("LIBRARY_DB")
	info, err := os.Stat(source)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("LIBRARY_DB must name an existing local SQLite file")
	}
	filename, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	database, err := db.OpenReader(context.Background(), filename)
	if err != nil {
		return err
	}
	defer database.Close()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	server := http.Server{Handler: anonymous(router.Reader(database)), ReadHeaderTimeout: 5 * time.Second}
	fmt.Println(listener.Addr())
	return server.Serve(listener)
}

func anonymous(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "book.test" || len(r.Header.Values("Authorization")) > 0 || len(r.Header.Values("Cookie")) > 0 {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
