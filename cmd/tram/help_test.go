package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestHelpOutsideApp(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, command := range []string{
		"", "new", "new --reader", "routes", "generate", "generate --check",
		"generate auth", "generate migration", "generate migration add", "generate scaffold", "generate dockerfile",
		"db:status", "db:migrate", "dev", "test",
	} {
		for _, flag := range []string{"-h", "--help"} {
			args := append(strings.Fields(command), flag)
			if err := run(t.Context(), args); err != nil {
				t.Errorf("tram %v: %v", args, err)
			}
		}
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Fatalf("help left files %v (%v)", files, err)
	}
}

func TestHelpInBlog(t *testing.T) {
	for _, tc := range []struct {
		args string
		want []string
	}{
		{"--help", []string{"tram new --reader", "go tool tram routes", "go tool tram generate --check", "db:status", "db:migrate", "dev", "test"}},
		{"db:status --help", []string{"DATABASE_URL", "tram.sqlite3", "db/migrate", "pending", "Readers", "WAL", "version was recorded", "fresh install"}},
		{"new --help", []string{"lower_case", "--reader", "README.md", "SOURCE_DATABASE_URL"}},
		{"routes --help", []string{"config/routes.go", "schema", "PERMIT", "dash", "controller", "uploads"}},
		{"generate --help", []string{"--check", "auth", "scaffold", "dockerfile"}},
		{"generate scaffold --help", []string{"initializes db/migrate", "trusted code"}},
		{"generate migration add --help", []string{"db/schema.json", "db/migrate", "reading_minutes:integer", "db:migrate", "go tool tram test"}},
	} {
		cmd := exec.CommandContext(t.Context(), "go", append([]string{"-C", "../../blog", "tool", "tram"}, strings.Fields(tc.args)...)...)
		out, err := cmd.Output()
		if err != nil {
			t.Errorf("go tool tram %s: %v", tc.args, err)
			continue
		}
		for _, part := range tc.want {
			if !strings.Contains(string(out), part) {
				t.Errorf("go tool tram %s missing %q in\n%s", tc.args, part, out)
			}
		}
	}
}

func TestHelpOnlyForKnownCommands(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		nil, {"", "--help"}, {"unknown", "--help"}, {"--help", "extra"}, {"routes", "extra", "-h"},
		{"db:status", "extra"}, {"db:status", "extra", "--help"},
		{"generate", "migration", "add", "posts"},
		{"generate", "migration", "add", "posts", "tag:string", "slug:string"},
		{"generate", "migration", "drop", "posts", "tag:string"},
		{"generate", "unknown", "--help"}, {"generate auth", "--help"}, {"new", "--help", "blog"},
	} {
		if err := run(t.Context(), args); !errors.Is(err, usage) || !strings.Contains(err.Error(), "tram --help") {
			t.Errorf("tram %v: expected usage, got %v", args, err)
		}
	}
	if err := os.Mkdir("help", 0755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"new", "help"}, {"new", "--reader", "help"}} {
		if err := run(t.Context(), args); err == nil || !strings.Contains(err.Error(), "help already exists") {
			t.Errorf("tram %v: expected existing app error, got %v", args, err)
		}
	}
}
