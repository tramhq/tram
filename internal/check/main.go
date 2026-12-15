// Command check runs Tram's repository checks from the module root.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tramhq/tram/internal/testdb"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	names := os.Args[1:]
	if len(names) == 0 {
		names = []string{"test", "d3", "cgo", "devloop", "viewloop", "watchloop", "browser", "benchmark", "notifications", "consumer", "scheduled", "authors", "recovery", "attachments", "live", "cache"}
	}
	if len(names) > 0 && names[0] == "_container-probe" {
		return probeContainer(ctx, names[1:])
	}
	if slices.Contains(names, "phase3") && strings.TrimSpace(os.Getenv("TRAM_TEST_POSTGRES_URL")) == "" {
		return errors.New("set TRAM_TEST_POSTGRES_URL to run phase3 on both databases")
	}
	for _, name := range []string{"copies", "overlap"} {
		if slices.Contains(names, name) && strings.TrimSpace(os.Getenv("TRAM_TEST_POSTGRES_URL")) == "" {
			return fmt.Errorf("set TRAM_TEST_POSTGRES_URL to a dedicated PostgreSQL test database to run %s", name)
		}
	}
	if os.Getenv("TRAM_TEST_POSTGRES_URL") == "" && slices.ContainsFunc(names, func(name string) bool {
		return name != "container" && name != "growth" && name != "related" && name != "modelgrowth" && name != "deskmodel" && name != "editions" && name != "deskform"
	}) {
		fmt.Println("SQLite only. Set TRAM_TEST_POSTGRES_URL to also check PostgreSQL.")
	}
	var failed []error
	for _, name := range names {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fmt.Println("==>", name)
		var err error
		switch name {
		case "test":
			err = tests(ctx)
		case "d3":
			err = inBlog(ctx, staleBuild)
		case "container":
			err = inBlog(ctx, checkContainer)
		case "cgo":
			err = inBlog(ctx, standalone)
		case "devloop":
			err = inBlog(ctx, devloop)
		case "viewloop":
			err = inBlog(ctx, viewloop)
		case "watchloop", "watchtrace":
			check := liveCheck{checkRename: true, trace: name == "watchtrace"}
			err = inBlog(ctx, check.watchloop)
		case "browser":
			err = inBlog(ctx, browser)
		case "consumer":
			err = consumer(ctx)
		case "benchmark":
			err = benchmark(ctx)
		case "growth":
			err = growth(ctx)
		case "related", "modelgrowth", "deskmodel", "editions", "deskform":
			sizes := []int{4, 32, 64, 128}
			switch name {
			case "editions":
				sizes = []int{128}
			case "deskform":
				sizes = []int{192}
			}
			err = growthAtSizes(ctx, name, sizes, func(ctx context.Context, parent, tram string, n int) error {
				return growRelated(ctx, parent, tram, n, name)
			})
		case "overlap":
			err = inBlog(ctx, pressure("TestReplyOverlap"))
		case "jobwait":
			err = inBlog(ctx, pressure("TestJobWait"))
		case "queued":
			err = inBlog(ctx, pressure("TestQueuedReplies"))
		case "restoreaccount":
			err = inBlog(ctx, pressure("TestRestoredAccount"))
		case "restoreguest":
			err = inBlog(ctx, pressure("TestRestoredReply"))
		case "pressure":
			err = inBlog(ctx, pressure("TestReplyPressure"))
		case "backfill":
			err = inBlog(ctx, pressure("backfill"))
		case "takeover":
			err = inBlog(ctx, pressure("TestMailTakeover"))
		case "burst":
			err = inBlog(ctx, pressure("TestMailBurst"))
		case "copies":
			err = inBlog(ctx, pressure("copies"))
		case "notifications":
			err = inBlog(ctx, notifications)
		case "authors":
			err = inBlog(ctx, authors)
		case "recovery":
			err = inBlog(ctx, recovery)
		case "attachments":
			err = inBlog(ctx, attachments)
		case "live":
			err = inBlog(ctx, live)
		case "cache":
			err = inBlog(ctx, checkCache)
		case "attachments-s3":
			err = attachmentsS3(ctx)
		case "phase2":
			if os.Getenv("TRAM_TEST_POSTGRES_URL") == "" {
				err = errors.New("set TRAM_TEST_POSTGRES_URL to run phase2 on both databases")
			} else {
				err = inBlog(ctx, phase2)
			}
		case "phase3":
			err = phase3(ctx)
		case "scheduled":
			err = inBlog(ctx, scheduled)
		default:
			return fmt.Errorf("unknown check %q", name)
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", name, err))
			fmt.Println("FAIL", name, err)
		} else {
			fmt.Println("PASS", name)
		}
	}
	return errors.Join(failed...)
}

// Do not pass a developer's storage, live or cache settings to builds, tests, deployed
// apps or Chrome. An empty setting still counts as configured at boot.
func checkEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		key = strings.ToUpper(key)
		return key == "BLOG_CACHE" || key == "BLOG_LIVE" || key == "BLOG_STORAGE_ROOT" || strings.HasPrefix(key, "BLOG_S3_")
	})
}

func command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(checkEnv(), "CGO_ENABLED=0", "GOWORK=off", "ADDR=127.0.0.1:0",
		"TRAM_TEST_POSTGRES_URL=", "DATABASE_URL="+filepath.Join(dir, "test.sqlite3"),
		// Keep the digest outside the check window, even across 08:00 UTC.
		"BLOG_DIGEST_CRON=@every 24h", "_TRAM_DEV_MARKER=", "_TRAM_DEV_LOCAL=",
		"TRAM_SMTP_ADDR=", "TRAM_SMTP_USERNAME=", "TRAM_SMTP_PASSWORD=")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd
}

func tests(ctx context.Context) error {
	// Check the submitted files before any command can refresh them.
	if err := command(ctx, "blog", "go", "tool", "tram", "generate", "--check").Run(); err != nil {
		return fmt.Errorf("blog: go tool tram generate --check: %w", err)
	}
	run := func(postgres string) error {
		for _, dir := range []string{".", "blog"} {
			cmd := command(ctx, dir, "go", "test", "-count=1", "./...")
			if dir == "blog" {
				// Go excludes testdata from ./...
				cmd.Args = append(cmd.Args, "./testdata/rails_editor", "./testdata/readingorder", "./testdata/retry")
			}
			cmd.Env = append(cmd.Env, "TRAM_TEST_POSTGRES_URL="+postgres)
			if err := cmd.Run(); err != nil {
				return err
			}
		}
		return nil
	}
	fmt.Println("SQLite")
	if err := run(""); err != nil {
		return err
	}
	if url := os.Getenv("TRAM_TEST_POSTGRES_URL"); url != "" {
		fmt.Println("PostgreSQL")
		if err := run(url); err != nil {
			return err
		}
	}
	// Go skips testdata. Give each short pressure check its own disposable blog.
	for _, test := range []string{"TestRestoredReply", "TestRestoredAccount", "TestQueuedReplies"} {
		if err := inBlog(ctx, pressure(test)); err != nil {
			return err
		}
	}
	return nil
}

func databases(ctx context.Context, dir string, run func(string) error) error {
	fmt.Println("SQLite")
	if err := run(filepath.Join(dir, "test.sqlite3")); err != nil {
		return err
	}
	if os.Getenv("TRAM_TEST_POSTGRES_URL") != "" {
		return postgresTrial(ctx, run)
	}
	return nil
}

func postgresTrial(ctx context.Context, run func(string) error) (err error) {
	fmt.Println("PostgreSQL")
	url, cleanup, err := testdb.Isolate(ctx, os.Getenv("TRAM_TEST_POSTGRES_URL"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, cleanup()) }()
	return run(url)
}

// Windows can hold a just-exited executable open briefly after Wait.
// Only retry cleanup of our private MkdirTemp directories, outside timing.
func removeTemp(dir string) error {
	err := os.RemoveAll(dir)
	for delay := 50 * time.Millisecond; err != nil && delay <= time.Second; delay *= 2 {
		time.Sleep(delay)
		err = os.RemoveAll(dir)
	}
	return err
}

// Copy only app sources and the files listed below. Never copy a developer's
// database, secrets or compiled files.
func inBlog(ctx context.Context, check func(context.Context, string) error) (err error) {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "tram-check-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, removeTemp(dir)) }()
	src := os.DirFS("blog")
	files := []string{
		"Dockerfile", notesFile, "db/schema.json", "go.mod", "go.sum",
		"icons/tram.svg", "icons/favicon.svg", "icons/apple-touch-icon.png",
	}
	err = fs.WalkDir(src, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() || (filepath.Ext(name) != ".go" && !isView(name) && !slices.Contains(files, name)) {
			return nil
		}
		data, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		dest := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		return os.WriteFile(dest, data, 0644)
	})
	if err != nil {
		return err
	}
	if err := command(ctx, dir, "go", "mod", "edit", "-replace=github.com/tramhq/tram="+root).Run(); err != nil {
		return err
	}
	return check(ctx, dir)
}

func isView(name string) bool {
	return strings.HasPrefix(name, "app/views/") && strings.HasSuffix(name, ".html")
}

// Build the actual CLI outside the timed section. A user installs it once.
func buildTram(ctx context.Context, dir string) (string, error) {
	binary := filepath.Join(dir, "tram.exe")
	return binary, command(ctx, ".", "go", "build", "-o", binary, "./cmd/tram").Run()
}
