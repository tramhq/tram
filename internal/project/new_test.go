package project

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/generate"
)

func TestStarter(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "site with spaces")
	if err := os.Mkdir(parent, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DATABASE_URL", "invalid://must-not-be-opened")
	if err := New(t.Context(), parent, "travel_notes"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "travel_notes")
	for name, want := range map[string]string{
		"go.mod":                        "module example.com/travel_notes",
		".gitignore":                    "/travel_notes.exe",
		"README.md":                     "# Travel Notes\n",
		"app/views/pages/index.html":    "go tool tram generate scaffold Post title:string body:text\ngo tool tram db:migrate\ngo tool tram test",
		"app/views/layouts/page.html":   "Travel Notes",
		"app/controllers/pages.go":      "example.com/travel_notes/app/views/pages",
		"internal/router/router_gen.go": "pages.Index",
		"db/schema.json":                "{}",
	} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Contains(b, []byte(want)) {
			t.Errorf("%s: missing %q in %s (%v)", name, want, b, err)
		}
	}
	for _, name := range []string{"tram.sqlite3", "files.go", "db/setup/setup.go"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("unexpected starter file %s", name)
		}
	}
	main, err := os.ReadFile(filepath.Join(dir, "main.go"))
	if err != nil || !bytes.Contains(main, []byte("app.Serve(")) || bytes.Contains(main, []byte("jobs.")) || bytes.Contains(main, []byte("auth.")) {
		t.Errorf("expected a plain HTTP app, got %s (%v)", main, err)
	}
	t.Run("AutoCRLF", func(t *testing.T) {
		git, err := exec.LookPath("git")
		if err != nil {
			t.Skip("git unavailable")
		}
		tmp := t.TempDir()
		repo := filepath.Join(tmp, "repo")
		if err := os.CopyFS(repo, os.DirFS(dir)); err != nil {
			t.Fatal(err)
		}
		run := func(args ...string) string {
			t.Helper()
			cmd := exec.CommandContext(t.Context(), git, append([]string{"-c", "core.autocrlf=true"}, args...)...)
			cmd.Dir = repo
			cmd.Env = []string{"HOME=" + tmp, "GIT_CONFIG_NOSYSTEM=1", "GIT_ATTR_NOSYSTEM=1"}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			return string(out)
		}
		run("init", "--template=")
		run("add", ".")
		// Check out the staged starter without a commit or a user identity.
		run("checkout-index", "--all", "--prefix=../checkout/")
		checkout := filepath.Join(tmp, "checkout")
		if data, err := os.ReadFile(filepath.Join(checkout, "main.go")); err != nil || !bytes.Contains(data, []byte("\r\n")) {
			t.Fatalf("expected Git to check out main.go with CRLF (%v)", err)
		}
		if err := generate.Check(t.Context(), checkout); err != nil {
			t.Fatal(err)
		}
		if got := run("check-attr", "-a", "--", "var/storage/upload_gen.go", "var/storage/upload.html", "assets/photo.png"); got != "" {
			t.Fatalf("unexpected attributes outside generated code and views: %s", got)
		}
		for _, path := range []string{
			"app/models/post_gen.go",
			"app/models/calendar/event_gen.go",
			"internal/router/calendar/group_gen.go",
			"internal/router/calendar/internal/controllers/aliases_gen.go",
		} {
			if got := run("check-attr", "eol", "--", path); !strings.Contains(got, ": eol: lf") {
				t.Errorf("future scaffold: %s", got)
			}
		}
	})
	for _, args := range [][]string{
		{"build", "-o", filepath.Join(parent, "standalone.exe"), "."},
		{"tool", "tram", "test"},
	} {
		cmd := exec.CommandContext(t.Context(), "go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
}

func TestNewPreservesDestinations(t *testing.T) {
	parent := t.TempDir()
	existing := filepath.Join(parent, "existing")
	if err := os.Mkdir(existing, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(existing, "go.mod")
	if err := os.WriteFile(path, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "../escape", ".", "two/names", "Upper", "bad_", "existing"} {
		if err := New(t.Context(), parent, name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "original" {
		t.Fatalf("existing app changed: %q, %v", got, err)
	}
	// Fail dependency resolution after files have been created.
	t.Setenv("PATH", t.TempDir())
	if err := New(t.Context(), parent, "billing"); err == nil || !strings.Contains(err.Error(), "dependencies") {
		t.Fatalf("unexpected dependency failure: %v", err)
	}
	if files, err := os.ReadDir(parent); err != nil || len(files) != 1 || files[0].Name() != "existing" {
		t.Fatalf("incomplete app left behind: %v, %v", files, err)
	}
}

func TestFramework(t *testing.T) {
	const pseudo = "v0.0.0-20260102030405-abcdef123456"
	source := func(name string) string {
		t.Helper()
		root := filepath.Join(t.TempDir(), name)
		if err := os.MkdirAll(root, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+tram+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		return root
	}
	local := source("tram@work")
	cache := source(tram + "@" + pseudo)
	installed := debug.Module{Path: tram, Version: pseudo, Sum: "h1:example"}
	vcs := debug.Module{Path: tram, Version: pseudo}
	replaced := debug.Module{Path: tram, Version: "v0.0.0", Replace: &debug.Module{Path: "..", Version: "(devel)"}}
	remote := debug.Module{Path: tram, Version: "v0.1.0", Replace: &installed}
	tag := debug.Module{Path: tram, Version: "v0.1.0"}
	for _, tt := range []struct {
		name                    string
		main                    debug.Module
		root, version, checkout string
	}{
		{"installed", installed, cache, pseudo, ""},
		{"installed with trimpath", installed, tram + "@" + pseudo, pseudo, ""},
		{"installed with a matching local directory", installed, local, pseudo, ""},
		{"tag with trimpath", tag, tram, tag.Version, ""},
		{"tagged checkout", tag, local, "v0.0.0", local},
		{"VCS checkout", vcs, local, "v0.0.0", local},
		{"local replacement", replaced, local, "v0.0.0", local},
		{"remote replacement", remote, local, "", ""},
		{"replacement with trimpath", replaced, tram, "", ""},
		{"VCS with trimpath", vcs, tram, "", ""},
		{"cache without checksum", vcs, cache, "", ""},
		{"dirty checkout", debug.Module{Path: tram, Version: pseudo + "+dirty"}, local, "v0.0.0", local},
		{"dirty with trimpath", debug.Module{Path: tram, Version: pseudo + "+dirty"}, tram, "", ""},
		{"unknown module", debug.Module{Path: "example.com/other", Version: pseudo, Sum: installed.Sum}, local, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(tt.root, "internal", "project", "new.go")
			version, checkout, err := framework(&debug.BuildInfo{Main: tt.main}, file)
			if version != tt.version || checkout != tt.checkout || (err != nil) != (tt.version == "") {
				t.Fatalf("got (%q, %q, %v), want version %q and checkout %q", version, checkout, err, tt.version, tt.checkout)
			}
		})
	}
}
