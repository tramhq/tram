package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"

	"example.com/reader/internal/router"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

func main() {
	if len(os.Args) != 1 || os.Getenv("LIBRARY_DB") == "" {
		log.Fatal("usage: LIBRARY_DB=<SQLite path or PostgreSQL reader URL> reader")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func openLibrary(ctx context.Context) (*db.Database, error) {
	return db.OpenReader(ctx, os.Getenv("LIBRARY_DB"))
}

func run(ctx context.Context) error {
	library, err := openLibrary(ctx)
	if err != nil {
		return err
	}
	defer library.Close()
	handler := router.New(library)
	return app.Serve(ctx, os.Getenv("ADDR"), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Library-App", "Tram")
		handler.ServeHTTP(w, r)
	}))
}
