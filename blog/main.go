package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"

	blogjobs "example.com/blog/app/jobs"
	_ "example.com/blog/db/migrate"
	"example.com/blog/db/setup"
	"example.com/blog/internal/archive"
	"example.com/blog/internal/router"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/auth"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/jobs"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) > 0 && args[0] == "attachments:check" {
		return checkAttachments(ctx, os.Stdout, args[1:]...)
	}
	if len(args) > 0 && args[0] == "archive" {
		return archive.Run(ctx, args[1:], os.Stdout)
	}
	if slices.Equal(args, []string{"digest:remaining"}) {
		return digestRemaining(ctx, os.Stdout)
	}
	if slices.Equal(args, []string{"maintenance"}) {
		ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM)
		defer stop()
		return app.Serve(ctx, os.Getenv("ADDR"), http.HandlerFunc(maintenance))
	}
	if slices.Equal(args, []string{"migrate", "--check"}) {
		return checkMigrations(ctx, os.Stdout)
	}
	if slices.Equal(args, []string{"migrate"}) {
		return db.Migrate(ctx, "", setup.Systems...)
	}
	development := slices.Equal(args, []string{"author:add", "--dev"})
	addAuthor := development || slices.Equal(args, []string{"author:add"})
	if len(args) != 0 && !addAuthor {
		return fmt.Errorf("usage: blog [maintenance | migrate [--check] | author:add [--dev] | archive YYYY-MM | attachments:check | digest:remaining]")
	}
	live := os.Getenv("BLOG_LIVE")
	if !addAuthor && live != "" && live != "database" {
		return fmt.Errorf("BLOG_LIVE must be database or unset")
	}
	database, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer database.Close()
	if addAuthor {
		return auth.AddAccount(ctx, database, development)
	}
	store, err := attachmentStore(os.LookupEnv, "var/storage")
	if err != nil {
		return err
	}
	handler := app.WithStorage(router.New(database), store)
	switch os.Getenv("BLOG_CACHE") {
	case "", "memory":
		handler = cache.WithStore(handler, cache.Memory())
	case "database":
		handler = cache.WithStore(handler, cache.Database())
	default:
		return fmt.Errorf("BLOG_CACHE must be memory or database")
	}
	if live == "database" {
		handler = app.PollPublic(handler)
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM)
	defer stop()
	return jobs.Serve(ctx, os.Getenv("ADDR"), database, withIcons(handler),
		digestSchedule(blogjobs.DigestTrigger()))
}

func checkMigrations(ctx context.Context, stdout io.Writer) error {
	versions, err := db.MigrationStatus(ctx)
	if err != nil {
		return fmt.Errorf("migrate --check: %w", err)
	}
	if len(versions) == 0 {
		return fmt.Errorf("migrate --check: this build has no registered app migrations")
	}
	for _, version := range versions {
		if !version.Applied {
			return fmt.Errorf("pending app migration %q. Verify DATABASE_URL, the build and the migration history. If this step is expected, run ./blog migrate and retry ./blog migrate --check", version.Version)
		}
	}
	_, err = fmt.Fprintln(stdout, "App migration records match this build. Schema and framework installers were not checked.")
	return err
}

func digestSchedule(expression string) jobs.Schedule {
	if expression == blogjobs.OnPublication {
		return jobs.OnDemand(blogjobs.EditorDigest)
	}
	if expression == "drain" {
		return jobs.Drain(blogjobs.EditorDigest)
	}
	if expression == "" {
		expression = "0 8 * * *"
	}
	return jobs.Cron(expression, blogjobs.EditorDigest)
}

func digestRemaining(ctx context.Context, stdout io.Writer) error {
	database, err := db.OpenReader(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("digest:remaining: DATABASE_URL: %w", err)
	}
	defer database.Close()
	n, err := blogjobs.EditorDigest.Remaining(ctx, database)
	if err != nil {
		return fmt.Errorf("digest:remaining: check database access and that the deployment is running with BLOG_DIGEST_CRON=drain")
	}
	_, err = fmt.Fprintf(stdout, "%s deployment jobs remaining: %d\n", blogjobs.EditorDigest.Name(), n)
	return err
}
