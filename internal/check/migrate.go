package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var generatedFiles = []string{
	"app/models/post_gen.go",
	"app/models/comment_gen.go",
	"app/models/draft_gen.go",
	"app/models/bookmark_gen.go",
	"app/models/reply_receipt_gen.go",
	"routes/paths_gen.go",
	"internal/router/internal/controllers/aliases_gen.go",
	"internal/router/router_gen.go",
	"internal/router/history/group_gen.go",
	"internal/router/history/internal/controllers/aliases_gen.go",
	"apptest/app_gen.go",
	"app/views/layouts/page_gen.go",
	"app/views/partials/attachment_gen.go",
	"app/views/partials/saved_updates_gen.go",
	"app/views/archives/show_gen.go",
	"app/views/comments/discussion_gen.go",
	"app/views/comments/index_gen.go",
	"app/views/comments/maintenance_gen.go",
	"app/views/comments/maintenance_stream_gen.go",
	"app/views/comments/replies_gen.go",
	"app/views/corrections/index_gen.go",
	"app/views/drafts/index_gen.go",
	"app/views/errors/missing_post_gen.go",
	"app/views/posts/account_gen.go",
	"app/views/posts/index_gen.go",
	"app/views/posts/show_gen.go",
	"app/views/publications/index_gen.go",
	"app/views/reply_settings/index_gen.go",
	"app/views/saves/index_gen.go",
	"app/views/sessions/index_gen.go",
	"app/views/passwords/index_gen.go",
	"app/views/password_resets/index_gen.go",
}

func staleBuild(ctx context.Context, dir string) error {
	tram, err := buildTram(ctx, dir)
	if err != nil {
		return err
	}
	stale := filepath.Join(dir, "app", "controllers", "stale.go")
	src := `package controllers
import "example.com/blog/app/models"
var _ = models.Post{}.RemovedTramColumn
`
	if err := os.WriteFile(stale, []byte(src), 0644); err != nil {
		return err
	}
	build := func() error {
		return command(ctx, dir, "go", "build", "-o", filepath.Join(dir, "blog.exe"), ".").Run()
	}
	cmd := command(ctx, dir, "go", "build", ".")
	var output bytes.Buffer
	cmd.Stderr = &output
	if err := cmd.Run(); err == nil || !bytes.Contains(output.Bytes(), []byte("RemovedTramColumn")) {
		return fmt.Errorf("expected a stale field compile error, got %v %s", err, &output)
	}
	fmt.Println("Confirmed app build fails on RemovedTramColumn")
	if err := checkIsolatedTests(ctx, dir); err != nil {
		return err
	}
	// Route tooling must be able to read its input in the same stale state.
	if err := command(ctx, dir, "go", "build", "./config").Run(); err != nil {
		return fmt.Errorf("route declaration depends on stale app: %w", err)
	}
	want, err := os.ReadFile("blog/db/schema.json")
	if err != nil {
		return err
	}
	// Keep the stale field, and make the file unparseable as well.
	if err := os.WriteFile(stale, []byte(src+"func unfinished("), 0644); err != nil {
		return err
	}
	if err := checkSubmittedView(ctx, dir, tram); err != nil {
		return err
	}
	if err := failedMigration(ctx, dir, tram); err != nil {
		return err
	}
	err = databases(ctx, dir, func(url string) error {
		path := filepath.Join(dir, "db", "schema.json")
		for pass := range 3 {
			for _, name := range generatedFiles {
				if err := os.Remove(filepath.Join(dir, name)); err != nil {
					return err
				}
			}
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if pass < 2 {
				if err := checkStatus(ctx, dir, tram, url, pass == 0); err != nil {
					return fmt.Errorf("db:status: %w", err)
				}
			}
			switch pass {
			case 0:
				// First migration, with no model files or working controllers.
				migrate := command(ctx, dir, tram, "db:migrate")
				migrate.Env = append(migrate.Env, "DATABASE_URL="+url)
				if err := migrate.Run(); err != nil {
					return err
				}
			case 1:
				// A no-op migration still refreshes the dump. If generation
				// fails, the developer must be able to fix just the HTML.
				if err := recoverView(ctx, dir, tram, url); err != nil {
					return err
				}
			case 2:
				// Preserve coverage of the standalone entry point and pinned tool.
				migrate := command(ctx, dir, "go", "run", "./cmd/migrate")
				migrate.Env = append(migrate.Env, "DATABASE_URL="+url)
				if err := migrate.Run(); err != nil {
					return err
				}
				if err := command(ctx, dir, "go", "tool", "tram", "generate").Run(); err != nil {
					return err
				}
			}
			got, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if !bytes.Equal(got, want) {
				return fmt.Errorf("migration differs from blog/db/schema.json:\n%s", got)
			}
			for _, name := range generatedFiles {
				expected, err := os.ReadFile(filepath.Join("blog", name))
				if err != nil {
					return err
				}
				actual, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					return err
				}
				if !bytes.Equal(expected, actual) {
					return fmt.Errorf("regenerated %s differs from blog", name)
				}
			}
		}
		fmt.Printf("Regenerated %d targets three times with an unparseable controller\n", len(generatedFiles))
		return nil
	})
	if err != nil {
		return err
	}
	if err := os.Remove(stale); err != nil {
		return err
	}
	if err := build(); err != nil {
		return err
	}

	if err := testCommand(ctx, dir, tram); err != nil {
		return err
	}
	return checkRefusal(ctx, dir, tram, filepath.Join(dir, "blog.exe"))
}

// Keep the stale controller throughout both tests. The disposable app is
// discarded on failure. Remove each extra fault before testing its dependents.
func checkIsolatedTests(ctx context.Context, dir string) error {
	month, err := breakPackage(ctx, dir, "app/models/monthly", "unfinishedMonthQuery")
	if err != nil {
		return err
	}
	packages := []string{"./app/jobs", "./app/models", "./app/mailers"}
	if err := command(ctx, dir, append([]string{"go", "test", "-count=1"}, packages...)...).Run(); err != nil {
		return fmt.Errorf("job, model and mailer tests with a stale controller and monthly query: %w", err)
	}
	// A direct or indirect view import can still compile with a broken controller.
	list := command(ctx, dir, append([]string{"go", "list", "-deps", "-test"}, packages...)...)
	var deps strings.Builder
	list.Stdout = &deps
	if err := list.Run(); err != nil {
		return fmt.Errorf("list job, model and mailer test dependencies: %w", err)
	}
	for dep := range strings.Lines(deps.String()) {
		if strings.HasPrefix(dep, "example.com/blog/app/views/") {
			return fmt.Errorf("job, model or mailer tests depend on %s", strings.TrimSpace(dep))
		}
	}
	if err := os.Remove(month); err != nil {
		return err
	}

	bookmark, err := breakPackage(ctx, dir, "app/models", "unfinishedBookmark")
	if err != nil {
		return err
	}
	migration, err := breakPackage(ctx, dir, "db/migrate", "unfinishedMigration")
	if err != nil {
		return err
	}
	examples := []string{"TestArchiveCommand", "TestArchiveErrors", "TestArchiveRenderError", "TestArchiveRailsSQLite"}
	if err := requireExamples(ctx, dir, examples, "./internal/archive"); err != nil {
		return fmt.Errorf("archive tests with a stale controller, model and migration: %w", err)
	}
	if err := requireExamples(ctx, dir, []string{"TestArchiveReader", "TestArchiveReadsWhileSQLiteWriterActive"}, "./app/controllers/history"); err != nil {
		return fmt.Errorf("archive page with a stale controller, model and migration: %w", err)
	}
	fmt.Println("Verified archive export and page with a stale controller, model and migration")
	return errors.Join(os.Remove(bookmark), os.Remove(migration))
}

func breakPackage(ctx context.Context, dir, pkg, name string) (string, error) {
	path := filepath.Join(dir, pkg, "stale.go")
	src := fmt.Sprintf("package %s\nvar _ = %s\n", filepath.Base(pkg), name)
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		return "", err
	}
	cmd := command(ctx, dir, "go", "build", "./"+pkg)
	var output bytes.Buffer
	cmd.Stderr = &output
	if err := cmd.Run(); err == nil || !strings.Contains(output.String(), "undefined: "+name) {
		return "", fmt.Errorf("expected %s to fail on %s, got %v %s", pkg, name, err, &output)
	}
	return path, nil
}

// Keep the broken controller. Only the HTML changed in the submission.
func checkSubmittedView(ctx context.Context, dir, tram string) error {
	const target = "app/views/posts/index_gen.go"
	view := filepath.Join(dir, "app/views/posts/index.html")
	src, err := os.ReadFile(view)
	if err != nil {
		return err
	}
	edited := append(src, "<p>Your byline will be public.</p>\n"...)
	if err := os.WriteFile(view, edited, 0644); err != nil {
		return err
	}
	var stdout, stderr bytes.Buffer
	check := func() error {
		stdout.Reset()
		stderr.Reset()
		cmd := command(ctx, dir, tram, "generate", "--check")
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		return cmd.Run()
	}
	err = check()
	if exit, ok := errors.AsType[*exec.ExitError](err); !ok || exit.ExitCode() != 1 || stdout.Len() != 0 ||
		!bytes.Contains(stderr.Bytes(), []byte("update "+target+"\n")) ||
		!bytes.Contains(stderr.Bytes(), []byte("run go tool tram generate\n")) {
		return fmt.Errorf("expected stale view and repair command, got %v %s%s", err, &stdout, &stderr)
	}
	want, err := os.ReadFile(filepath.Join("blog", target))
	if err != nil {
		return err
	}
	for path, before := range map[string][]byte{view: edited, filepath.Join(dir, target): want} {
		after, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(before, after) {
			return fmt.Errorf("generate --check changed %s", path)
		}
	}
	if err := os.WriteFile(view, src, 0644); err != nil {
		return err
	}
	if err := check(); err != nil || stdout.Len()+stderr.Len() != 0 {
		return fmt.Errorf("expected silent agreement with broken controller, got %v %s%s", err, &stdout, &stderr)
	}
	return nil
}

func failedMigration(ctx context.Context, dir, tram string) error {
	var output bytes.Buffer
	// A failed migration must never regenerate from yesterday's dump.
	missing := filepath.Join(dir, generatedFiles[0])
	if err := os.Rename(missing, missing+".saved"); err != nil {
		return err
	}
	failed := command(ctx, dir, tram, "db:migrate")
	failed.Env = append(failed.Env, "DATABASE_URL=invalid://must-fail")
	failed.Stderr = &output
	if err := failed.Run(); err == nil || !bytes.Contains(output.Bytes(), []byte("retry go tool tram db:migrate")) {
		return fmt.Errorf("expected migration failure and retry instructions, got %v %s", err, &output)
	}
	if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed migration left unexpected model output: %v", err)
	}
	if err := os.Rename(missing+".saved", missing); err != nil {
		return err
	}
	return nil
}

func testCommand(ctx context.Context, dir, tram string) error {
	// A test run must rebuild a missing view and exercise the real app tests
	// without relying on the developer's database.
	if err := os.Remove(filepath.Join(dir, "app/views/posts/show_gen.go")); err != nil {
		return err
	}
	test := command(ctx, dir, tram, "test")
	test.Env = append(test.Env, "DATABASE_URL=invalid://must-not-open")
	if err := test.Run(); err != nil {
		return err
	}
	const failing = "package main\nimport \"testing\"\nfunc TestRed(t *testing.T) { t.Fatal(\"test failure reached CLI\") }\n"
	if err := os.WriteFile(filepath.Join(dir, "red_test.go"), []byte(failing), 0644); err != nil {
		return err
	}
	test = command(ctx, dir, tram, "test")
	var output bytes.Buffer
	test.Stdout, test.Stderr = &output, &output
	if err := test.Run(); err == nil || !bytes.Contains(output.Bytes(), []byte("test failure reached CLI")) {
		return fmt.Errorf("expected a failing tram test with original message, got %v %s", err, &output)
	}
	return nil
}

func recoverView(ctx context.Context, dir, tram, url string) error {
	const name = "app/views/posts/show.html"
	path := filepath.Join(dir, name)
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(src, "{{ broken."...), 0644); err != nil {
		return err
	}
	migrate := command(ctx, dir, tram, "db:migrate")
	migrate.Env = append(migrate.Env, "DATABASE_URL="+url)
	var output bytes.Buffer
	migrate.Stderr = &output
	if err := migrate.Run(); err == nil || !bytes.Contains(output.Bytes(), []byte(name)) ||
		!bytes.Contains(output.Bytes(), []byte("database migrated")) || !bytes.Contains(output.Bytes(), []byte("run go tool tram generate")) {
		return fmt.Errorf("expected a view error and recovery command after migrating, got %v %s", err, &output)
	}
	for _, target := range generatedFiles {
		if _, err := os.Stat(filepath.Join(dir, target)); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("unexpected target after failed generation: %s (%v)", target, err)
		}
	}
	if err := os.WriteFile(path, src, 0644); err != nil {
		return err
	}
	return command(ctx, dir, tram, "generate").Run()
}
