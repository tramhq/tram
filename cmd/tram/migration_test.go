package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/testdb"
)

func TestMissingMigrationCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("go.mod", []byte("module example.com/news\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"db:status"},
		{"db:migrate"},
		{"generate", "scaffold", "Post", "title:string"},
		{"generate", "migration", "add", "posts", "reading_minutes:integer"},
		{"generate", "auth"},
		{"generate", "auth", "--keep-custom-startup"},
	} {
		err := run(t.Context(), args)
		if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "Readers") ||
			!strings.Contains(err.Error(), "restore cmd/migrate") {
			t.Errorf("%v: expected reader and recovery advice, got %v", args, err)
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 1 || files[0].Name() != "go.mod" {
		t.Fatalf("unexpected files after refusal: %v (%v)", files, err)
	}
}

func TestCustomMigrationCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("go.mod", []byte("module example.com/news\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("cmd/migrate", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("cmd/migrate/upgrade.go", []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := requireMigrationCommand(t.Context(), "db:migrate"); err != nil {
		t.Fatal(err)
	}
}

func TestStatusRegistrations(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"new", "gazette"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("gazette")
	target := testdb.URL(t)
	if target == ":memory:" {
		target = ""
		if err := os.WriteFile("tram.sqlite3", nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("DATABASE_URL", target)

	const source = `package migrate

import "github.com/tramhq/tram/db"

func init() {
	for _, v := range []string{"b\n\x1b", "a"} {
		db.Migration(v, func(*db.Migrator) error { panic("ran migration") })
	}
}
`
	if err := os.WriteFile("db/migrate/history.go", []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "tool", "tram", "db:status")
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "pending \"a\"\npending \"b\\n\\x1b\"\n" {
		t.Fatalf("expected one line per registered version, got %q (%v)", out, err)
	}
	checkStatusOutputError(t)
}

// Only the vendored dependency can build this app. Keep the fixture small
// so the test does not have to copy and recompile both database drivers.
func TestStatusVendored(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "")
	for _, dir := range []string{"cmd/migrate", "db/migrate", "vendor/github.com/tramhq/tram/db"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for path, body := range map[string]string{
		"go.mod":             "module example.com/news\n\ngo 1.26.0\n\nrequire github.com/tramhq/tram v0.0.0\n",
		"vendor/modules.txt": "# github.com/tramhq/tram v0.0.0\n## explicit; go 1.26.0\ngithub.com/tramhq/tram/db\n",
		"db/migrate/doc.go":  "package migrate\n",
		"vendor/github.com/tramhq/tram/db/status.go": `package db
import "context"
type MigrationVersion struct { Version string; Applied bool }
func MigrationStatus(context.Context) ([]MigrationVersion, error) { return nil, nil }
`,
	} {
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(t.Context(), []string{"db:status"}); err != nil {
		t.Fatal(err)
	}
	checkStatusOutputError(t)
}

func checkStatusOutputError(t *testing.T) {
	t.Helper()
	readOnly, err := os.Open("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close()
	output := os.Stdout
	os.Stdout = readOnly
	defer func() { os.Stdout = output }()
	if err := run(t.Context(), []string{"db:status"}); err == nil || !strings.Contains(err.Error(), "cannot write migration status") {
		t.Errorf("expected status output error, got %v", err)
	}
}

// Go can build a copied migration command from a subdirectory using the
// enclosing module. Waiting for regeneration to notice the missing go.mod
// would let the command migrate a different SQLite file first.
func TestMigrateFromControllers(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("DATABASE_URL", "private.sqlite3")
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"new", "journal"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("journal")
	if err := os.CopyFS("app/controllers/cmd", os.DirFS("cmd")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("app/controllers/db", 0755); err != nil {
		t.Fatal(err)
	}
	const probe = `package migrate
import "os"
func init() {
	if err := os.WriteFile("initialized", nil, 0600); err != nil { panic(err) }
}
`
	if err := os.WriteFile("db/migrate/probe.go", []byte(probe), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "-C", "app/controllers", "tool", "tram", "db:migrate")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "go tool tram db:migrate") ||
		!strings.Contains(string(out), "DATABASE_URL") || strings.Contains(string(out), "private.sqlite3") {
		t.Errorf("expected app root and database advice, got %v\n%s", err, out)
	}
	for _, file := range []string{
		"initialized", "private.sqlite3", "app/controllers/initialized",
		"app/controllers/private.sqlite3", "app/controllers/db/schema.json",
	} {
		if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("expected no %s, got %v", file, err)
		}
	}
}

func TestMigrationModuleLinks(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("journal", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("journal", "linked"); err != nil {
		t.Skipf("cannot create a directory symlink: %v", err)
	}
	t.Chdir("linked")
	if err := os.WriteFile("go.mod", []byte("module example.com/journal\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := requireAppRoot(t.Context(), "db:migrate"); err != nil {
		t.Fatalf("linked app directory: %v", err)
	}
	if err := os.Rename("go.mod", "../shared.mod"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../shared.mod", "go.mod"); err != nil {
		t.Fatal(err)
	}
	if err := requireAppRoot(t.Context(), "db:status"); err != nil {
		t.Fatalf("status can still read the linked module: %v", err)
	}
	if err := requireAppRoot(t.Context(), "db:migrate"); err == nil {
		t.Fatal("expected refusal before migration when generation cannot read go.mod")
	}
}
