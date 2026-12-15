package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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
	if err != nil {
		t.Error(err)
	} else if !bytes.Equal(guide, want) {
		t.Error("blog/README.md differs from the guide generated by internal/project/starter/README.md.tmpl")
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
	out, err := tram("generate", "scaffold", "BookingWindow", "title:string", "body:text")
	if err != nil || !strings.Contains(out, "go tool tram db:migrate") || !strings.Contains(out, "go tool tram test") {
		t.Errorf("expected pinned scaffold instructions, got %v\n%s", err, out)
	}
	if !strings.Contains(out, "Scaffold actions stay public. Anyone can submit forms and see saved values. Use go tool tram generate auth for credentials.") {
		t.Errorf("missing scaffold privacy notice in output:\n%s", out)
	}
	if out, err := tram("generate"); err == nil || !strings.Contains(out, "booking_windows.Create needs a table. If this Tram app owns the schema, run go tool tram db:migrate") {
		t.Errorf("expected a missing table and a migration command, got %v\n%s", err, out)
	}
	// A maintainer moved a future-dated parent into an ordinary Go file.
	// The first install still has to create it before the child.
	files, err := filepath.Glob("db/migrate/*_create_booking-windows.go")
	if err != nil || len(files) != 1 {
		t.Fatalf("expected one parent migration, got %v (%v)", files, err)
	}
	parent, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	stamp, _, _ := strings.Cut(filepath.Base(files[0]), "_")
	parent = bytes.Replace(parent, []byte(stamp), []byte("20991231235959"), 1)
	if err := os.WriteFile(files[0], parent, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(files[0], "db/migrate/history.go"); err != nil {
		t.Fatal(err)
	}
	if out, err := tram("generate", "scaffold", "RobotArm", "booking_window:references", "name:string"); err != nil {
		t.Fatalf("nested scaffold: %v\n%s", err, out)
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

func newMigrationApp(t *testing.T) {
	t.Helper()
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Chdir(t.TempDir())
	database := testdb.URL(t)
	if database == ":memory:" {
		database = "test.sqlite3"
	}
	t.Setenv("DATABASE_URL", database)
	if err := run(t.Context(), []string{"new", "journal"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("journal")
}

func TestMigrateRequiresNewDump(t *testing.T) {
	newMigrationApp(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		must(err)
		return b
	}
	must(run(t.Context(), []string{"generate", "scaffold", "Label", "name:string"}))
	must(run(t.Context(), []string{"db:migrate"}))
	const model = "app/models/label_gen.go"
	before := read(model)
	must(run(t.Context(), []string{"generate", "migration", "add", "labels", "color:string"}))

	recorded := func(want bool) {
		t.Helper()
		database, err := db.Open(t.Context(), os.Getenv("DATABASE_URL"))
		if err != nil {
			t.Fatal(testdb.Diagnostic("open database", err))
		}
		var applied bool
		const query = "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version LIKE '%_add_color_to_labels')"
		err = database.QueryRowContext(t.Context(), query).Scan(&applied)
		if closeErr := database.Close(); err != nil || closeErr != nil {
			t.Fatal(testdb.Diagnostic("check recorded version", errors.Join(err, closeErr)))
		}
		if applied != want {
			t.Fatalf("add_color_to_labels recorded = %t, want %t", applied, want)
		}
	}
	must(os.Rename("db", "history"))
	must(os.Symlink("history", "db"))
	if err := run(t.Context(), []string{"db:migrate"}); err == nil || !strings.Contains(err.Error(), "link") {
		t.Fatalf("expected a linked db directory error, got %v", err)
	}
	recorded(false)
	must(os.Remove("db"))
	must(os.Rename("history", "db"))

	// Regeneration from the stale dump could leave the model unchanged.
	const view = "app/views/labels/index_gen.go"
	must(os.Remove(view))

	// A deployment can skip the dump. Development needs a fresh one.
	const path = "cmd/migrate/main.go"
	development := read(path)
	deploy := bytes.Replace(development, []byte(`"db/schema.json"`), []byte(`""`), 1)
	must(os.WriteFile(path, deploy, 0644))
	err := run(t.Context(), []string{"db:migrate"})
	for _, part := range []string{"cmd/migrate", "db/schema.json", "db:status", "recorded", "db.Migrate", "retry"} {
		if err == nil || !strings.Contains(err.Error(), part) {
			t.Errorf("expected %q in missing dump advice, got %v", part, err)
		}
	}
	if !bytes.Equal(before, read(model)) {
		t.Fatal("changed the model without a new dump")
	}
	if _, err := os.Lstat(view); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected %s to stay missing without a new dump, got %v", view, err)
	}
	recorded(true)

	must(os.WriteFile(path, development, 0644))
	must(run(t.Context(), []string{"db:migrate"}))
	if !bytes.Contains(read(model), []byte("Color")) {
		t.Fatal("retry missed the committed column")
	}
	must(run(t.Context(), []string{"generate", "--check"}))
}

func TestMigrationRecordedNullableField(t *testing.T) {
	newMigrationApp(t)
	// A previous deployment recorded 01. Even a corrected 01 is skipped.
	database, err := db.Open(t.Context(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(testdb.Diagnostic("open database", err))
	}
	_, err = database.ExecContext(t.Context(), `CREATE TABLE tram_migrations (version TEXT PRIMARY KEY);
		INSERT INTO tram_migrations VALUES ('01');
		CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT);
		INSERT INTO posts VALUES (1, NULL)`)
	if closeErr := database.Close(); closeErr != nil || err != nil {
		t.Fatal(testdb.Diagnostic("seed recorded migration", errors.Join(err, closeErr)))
	}
	const corrected = `package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("01", func(m *db.Migrator) error {
		return m.CreateTable("posts", func(t *db.Table) { t.String("title").Null(false) })
	})
}
`
	if err := os.WriteFile("db/migrate/01.go", []byte(corrected), 0644); err != nil {
		t.Fatal(err)
	}
	err = run(t.Context(), []string{"db:migrate"})
	for _, part := range []string{"database migrated and schema saved", "posts.title", "nullable", "recorded schema", "recorded version", "no effect", "repair on a copy"} {
		if err == nil || !strings.Contains(err.Error(), part) || strings.Contains(err.Error(), "go tool tram generate") {
			t.Fatalf("expected %q and no generate advice, got %v", part, err)
		}
	}
}

func TestMigrationRecoveryAdvice(t *testing.T) {
	newMigrationApp(t)
	write := func(path, source string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("db/migrate/01.go", `package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("01", func(m *db.Migrator) error {
		if err := m.CreateTable("posts", func(t *db.Table) { t.String("title").Null(false) }); err != nil {
			return err
		}
		return m.CreateTable("comments", func(t *db.Table) {
			t.References("post").Null(false).ForeignKey(true)
		})
	})
}
`)
	for _, command := range []string{"db:migrate", "generate"} {
		err := run(t.Context(), []string{command})
		if err == nil {
			t.Fatalf("%s generated a model with no writable field", command)
		}
		want := []string{"comments", "writable", "new migration", `m.AddString("comments", "body")`, "go tool tram db:migrate"}
		if command == "db:migrate" {
			want = append(want, "database migrated and schema saved")
		}
		for _, part := range want {
			if !strings.Contains(err.Error(), part) || strings.Contains(err.Error(), "go tool tram generate") {
				t.Fatalf("%s: expected %q and no generate advice, got %v", command, part, err)
			}
		}
	}
	write("db/migrate/02.go", `package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("02", func(m *db.Migrator) error { return m.AddString("comments", "body") })
}
`)
	routes, err := os.ReadFile("config/routes.go")
	if err != nil {
		t.Fatal(err)
	}
	write("config/routes.go", "package config\nvar Routes =")
	err = run(t.Context(), []string{"db:migrate"})
	if err == nil || !strings.Contains(err.Error(), "config/routes.go") || !strings.Contains(err.Error(), "run go tool tram generate") {
		t.Fatalf("expected a route error and generation advice, got %v", err)
	}
	write("config/routes.go", string(routes))
	if err := run(t.Context(), []string{"generate"}); err != nil {
		t.Fatal(err)
	}
}

func TestRoutes(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"routes"}); !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "routes.go") {
		t.Fatalf("expected a missing route declaration, got %v", err)
	}
	if err := run(t.Context(), []string{"routes", "posts"}); !errors.Is(err, usage) || !strings.Contains(err.Error(), "routes") {
		t.Fatalf("expected usage including routes for extra arguments, got %v", err)
	}
	if err := os.Mkdir("config", 0755); err != nil {
		t.Fatal(err)
	}
	const declaration = `package config
import "github.com/tramhq/tram/route"
var Routes = route.Map{{Name:"pages", Root:true, Only:route.Index}}
`
	if err := os.WriteFile("config/routes.go", []byte(declaration), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"routes"}); err != nil {
		t.Fatalf("routes with only config/routes.go: %v", err)
	}
}

func TestOutsideAppRoot(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("ADDR", "invalid")
	t.Setenv("DATABASE_URL", "private.sqlite3")
	for _, command := range []string{
		"routes", "dev", "test", "generate", "generate --check", "generate dockerfile",
		"generate scaffold Private title:string", "generate migration add posts private:integer",
		"generate auth", "generate auth --keep-custom-startup", "db:status", "db:migrate",
	} {
		err := run(t.Context(), strings.Fields(command))
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: expected missing file, got %v", command, err)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, "go.mod") || !strings.Contains(msg, "app folder") ||
			!strings.Contains(msg, "go tool tram ") || strings.Contains(msg, "restore cmd/migrate") ||
			strings.Contains(strings.ToLower(msg), "private") {
			t.Errorf("%s: expected app folder advice, got %v", command, err)
		}
		if strings.HasPrefix(command, "db:") && (!strings.Contains(msg, "DATABASE_URL") ||
			!strings.Contains(msg, "go tool tram "+command)) {
			t.Errorf("%s: expected database advice, got %v", command, err)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Fatalf("unexpected files after refusal: %v (%v)", files, err)
	}
}

func TestAppOutsideWorkspace(t *testing.T) {
	t.Setenv("GOENV", "off")
	t.Setenv("GOWORK", "") // Discover the parent go.work.
	t.Setenv("GOFLAGS", "")
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("new copy/config", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("old", 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	const module = "module example.com/news\n\ngo 1.26.0\n"
	write("old/go.mod", module)
	write("new copy/go.mod", module)
	write("new copy/config/routes.go", "package config\n")
	write("go.work", "go 1.26.0\nuse ./old\n")
	t.Chdir("new copy")

	for _, command := range []string{"generate dockerfile", "generate --check", "db:status", "db:migrate"} {
		err := run(t.Context(), strings.Fields(command))
		if err == nil || !strings.Contains(err.Error(), "go list -m") || !strings.Contains(err.Error(), "GOWORK=off go tool tram") ||
			(strings.HasPrefix(command, "db:") && !strings.Contains(err.Error(), "DATABASE_URL")) {
			t.Errorf("%s: expected workspace recovery advice, got %v", command, err)
		}
	}
	write("../go.work", "go 1.26.0\nuse ./private\n")
	args := []string{"generate", "dockerfile"}
	if err := run(t.Context(), args); err == nil || !strings.Contains(err.Error(), "cannot verify") || strings.Contains(err.Error(), "private") {
		t.Errorf("unreadable member: %v", err)
	}
	// Go sees both folders but resolves the on-disk module path to old.
	const library = "module example.com/library\n\ngo 1.26.0\n"
	write("../go.work", "go 1.26.0\nuse ./old\nuse \"./new copy\"\n")
	write("alternate.mod", library)
	write("overlay.json", `{"Replace":{"go.mod":"alternate.mod"}}`)
	t.Setenv("GOFLAGS", "-overlay=overlay.json")
	if err := run(t.Context(), args); err == nil || !strings.Contains(err.Error(), "module path") {
		t.Errorf("overlaid module: %v", err)
	}
	if _, err := os.Stat("Dockerfile"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unexpected Dockerfile after refusal: %v", err)
	}

	t.Setenv("GOFLAGS", "")
	write("../old/go.mod", library)
	if err := run(t.Context(), args); err != nil {
		t.Fatalf("included app: %v", err)
	}
	if _, err := os.Stat("Dockerfile"); err != nil {
		t.Fatal(err)
	}
}
