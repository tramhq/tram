package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

func TestGenerateAuth(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"generate", "auth"}); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected generate auth to look for the app, got %v", err)
	}
	if err := run(t.Context(), []string{"generate", "auth", "Post"}); !errors.Is(err, usage) {
		t.Fatalf("expected usage for unexpected arguments, got %v", err)
	}
}

func TestGenerateAuthWithCustomStartup(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("DATABASE_URL", testdb.URL(t))
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"new", "gazette"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("gazette")
	readMain := func() string {
		t.Helper()
		src, err := os.ReadFile("main.go")
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}
	writeMain := func(src string) {
		t.Helper()
		if err := os.WriteFile("main.go", []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	const logLine = "log.Print(\"Starting Gazette\")\n\t"
	custom := strings.Replace(readMain(), "return app.Serve", logLine+"return app.Serve", 1)
	writeMain(custom)
	out, err := exec.CommandContext(t.Context(), "go", "tool", "tram", "generate", "auth").CombinedOutput()
	const retry = "go tool tram generate auth --keep-custom-startup"
	if err == nil || !strings.Contains(string(out), retry) || readMain() != custom {
		t.Fatalf("expected refusal with %q, got %v\n%s", retry, err, out)
	}
	command := func(line string) string {
		t.Helper()
		args := strings.Fields(line)
		out, err := exec.CommandContext(t.Context(), args[0], args[1:]...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", line, err, out)
		}
		return string(out)
	}
	output := command(retry)
	migrate, err := os.ReadFile("cmd/migrate/main.go")
	if err != nil || !strings.Contains(string(migrate), "setup.Systems...") {
		t.Fatalf("expected starter migration to install auth, got %s (%v)", migrate, err)
	}
	_, example, ok := strings.Cut(output, "// main.go\n")
	example, _, end := strings.Cut(example, "\n\nAfter merging")
	if !ok || !end || readMain() != custom || !strings.Contains(output, "before migrating") ||
		!strings.Contains(example, "example.com/gazette/db/setup") || !strings.Contains(example, "return jobs.Serve") {
		t.Fatalf("expected unchanged startup and merge instructions, got\n%s", output)
	}
	merged := strings.Replace(example, "return jobs.Serve", logLine+"return jobs.Serve", 1)
	writeMain(merged)
	for _, step := range []string{"go get ./cmd/migrate", "go tool tram db:migrate", "go tool tram test"} {
		if !strings.Contains(output, step) {
			t.Fatalf("missing %q in instructions", step)
		}
		command(step)
	}
	if readMain() != merged {
		t.Fatal("lost custom startup after migration and test")
	}
}

func TestGenerateDockerfile(t *testing.T) {
	want, err := os.ReadFile("../../blog/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("DATABASE_URL", "invalid://must-not-be-opened")
	t.Chdir(t.TempDir())
	args := []string{"generate", "dockerfile"}
	if err := run(t.Context(), args); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected generate dockerfile to look for the app, got %v", err)
	}
	if err := run(t.Context(), append(args, "--force")); !errors.Is(err, usage) || !strings.Contains(err.Error(), "dockerfile") {
		t.Fatalf("expected usage including dockerfile for extra arguments, got %v", err)
	}

	if err := run(t.Context(), []string{"new", "gazette"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("gazette")
	if err := run(t.Context(), []string{"generate"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat("Dockerfile"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unexpected Dockerfile before opt-in: %v", err)
	}
	if err := os.WriteFile("app/controllers/broken.go", []byte("package controllers\nfunc unfinished("), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove("db/schema.json"); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "go", "tool", "tram", "generate", "dockerfile").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "Dockerfile") {
		t.Fatalf("generate dockerfile: %v\n%s", err, out)
	}
	got, err := os.ReadFile("Dockerfile")
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("expected blog/Dockerfile, got %v\n%s", err, got)
	}
	if err := run(t.Context(), args); err == nil || !strings.Contains(err.Error(), "refusing to replace Dockerfile") {
		t.Fatalf("expected refusal on repeat generation, got %v", err)
	}
}

func TestBlogStarter(t *testing.T) {
	want, err := os.ReadFile("../../blog/README.md")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("DATABASE_URL", testdb.URL(t))
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"new", "blog"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("blog")
	guide, err := os.ReadFile("README.md")
	if err != nil || !bytes.Equal(guide, want) {
		t.Errorf("expected blog/README.md, got %v\n%s", err, guide)
	}
	ignore, err := os.ReadFile(".gitignore")
	if err != nil || !bytes.Contains(ignore, []byte("\n/var/storage/\n")) {
		t.Errorf("expected /var/storage/ in .gitignore, got %v\n%s", err, ignore)
	}
	edits := map[string]string{"README.md": "# Our blog\n", ".gitignore": "/our-data/\n"}
	for path, edit := range edits {
		if err := os.WriteFile(path, []byte(edit), 0644); err != nil {
			t.Fatal(err)
		}
	}
	tram := func(args ...string) (string, error) {
		out, err := exec.CommandContext(t.Context(), "go", append([]string{"tool", "tram"}, args...)...).CombinedOutput()
		return string(out), err
	}
	out, err := tram("generate", "scaffold", "Article", "title:string", "body:text")
	if err != nil || !strings.Contains(out, "go tool tram db:migrate") || !strings.Contains(out, "go tool tram test") {
		t.Errorf("expected pinned scaffold instructions, got %v\n%s", err, out)
	}
	if !strings.Contains(out, "Scaffold actions stay public. Anyone can submit forms and see saved values. Use go tool tram generate auth for credentials.") {
		t.Errorf("missing scaffold privacy notice in output:\n%s", out)
	}
	if out, err := tram("generate"); err == nil || !strings.Contains(out, "no tables for articles, run go tool tram db:migrate") {
		t.Errorf("expected a missing table and a migration command, got %v\n%s", err, out)
	}
	for _, step := range []string{"db:migrate", "generate", "test"} {
		if out, err := tram(step); err != nil {
			t.Fatalf("go tool tram %s: %v\n%s", step, err, out)
		}
	}
	checkEdits := func() {
		t.Helper()
		for path, edit := range edits {
			if got, err := os.ReadFile(path); err != nil || string(got) != edit {
				t.Errorf("app edit lost in %s: %v\n%s", path, err, got)
			}
		}
	}
	checkEdits()
	if err := os.WriteFile("app/controllers/broken.go", []byte("package controllers\nfunc unfinished("), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := tram("generate"); err != nil {
		t.Fatalf("generate with broken controller: %v\n%s", err, out)
	}
	checkEdits()
}

func TestMigrateRefusesDatabaseAtDumpPath(t *testing.T) {
	const dump = "db/schema.json"
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("DATABASE_URL", dump)
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"new", "blog"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("blog")
	if err := run(t.Context(), []string{"generate", "scaffold", "Post", "title:string"}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dump); err != nil {
		t.Fatal(err)
	}
	refuse := func() {
		t.Helper()
		out, err := exec.CommandContext(t.Context(), "go", "tool", "tram", "db:migrate").CombinedOutput()
		if err == nil || !bytes.Contains(out, []byte("DATABASE_URL")) || !bytes.Contains(out, []byte("schema.json")) {
			t.Errorf("expected a refusal naming DATABASE_URL and the dump, got %v\n%s", err, out)
		}
		if _, err := os.Stat("app/models/post_gen.go"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("unexpected Post model after refusal: %v", err)
		}
	}

	// A tracked database would pass the first-migration check.
	database, err := db.Open(t.Context(), dump)
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.ExecContext(t.Context(), `CREATE TABLE tram_migrations (version TEXT PRIMARY KEY);
		INSERT INTO tram_migrations VALUES ('before_posts');
		CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT NOT NULL);
		INSERT INTO notes VALUES (1, 'keep this')`)
	if closeErr := database.Close(); closeErr != nil || err != nil {
		t.Fatalf("seed database: %v, close: %v", err, closeErr)
	}
	before, err := os.ReadFile(dump)
	if err != nil {
		t.Fatal(err)
	}
	refuse()
	if after, err := os.ReadFile(dump); err != nil || !bytes.Equal(before, after) {
		t.Errorf("database changed despite a conflicting dump path: %v", err)
	}

	if err := os.Remove(dump); err != nil {
		t.Fatal(err)
	}
	refuse()
	if _, err := os.Stat(dump); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("migration created the missing dump: %v", err)
	}
}

func TestGenerateCheck(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"generate", "--check"}); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected generate --check to look for the app, got %v", err)
	}
	for _, args := range [][]string{
		{"generate", "--unknown"},
		{"generate", "--check", "auth"},
		{"generate", "--check", "--check"},
		{"generate", "dockerfile", "--check"},
	} {
		if err := run(t.Context(), args); !errors.Is(err, usage) || !strings.Contains(err.Error(), "--check") {
			t.Errorf("%v: expected usage including --check, got %v", args, err)
		}
	}
}
