package generate

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/project/starter"
)

func bootPlan(t *testing.T) *seedPlan {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "cmd/migrate"), 0755); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	for _, file := range []string{"main.go", "cmd/migrate/main.go"} {
		src, err := starter.Render(file+".tmpl", "example.com/blog")
		if err != nil {
			t.Fatal(err)
		}
		if err := root.WriteFile(filepath.FromSlash(file), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return newSeedPlan(root)
}

func TestAuthBoot(t *testing.T) {
	plan := bootPlan(t)
	src, err := plan.root.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	crlf := lineEndings(strings.ReplaceAll(string(src), "\r\n", "\n"), "\r\n")
	if err := plan.root.WriteFile("main.go", []byte(crlf), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := authBoot(plan, "example.com/blog", false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ReplaceAll(plan.next["main.go"], "\r\n", ""), "\n") {
		t.Fatal("lost CRLF in main.go")
	}
	for file, want := range map[string][]string{
		"main.go":             {"account:add", "auth.AddAccount(ctx, database, development)", "jobs.Serve(", "setup.Systems..."},
		"cmd/migrate/main.go": {"setup.Systems..."},
		"db/setup/setup.go":   {"jobs.Schema", "auth.Schema"},
	} {
		for _, part := range want {
			if !strings.Contains(plan.next[file], part) {
				t.Errorf("%s: missing %s", file, part)
			}
		}
	}
	if _, err := plan.apply(t.Context(), "example.com/blog"); err != nil {
		t.Fatal(err)
	}
	next := newSeedPlan(plan.root)
	if _, err := authBoot(next, "example.com/blog", false); err != nil || len(next.next) != 0 {
		t.Fatalf("second plan %v, %v", next.next, err)
	}
}

func TestAuthBootBeforeSIGTERM(t *testing.T) {
	// Pin both 48abc44 originals without duplicating the templates.
	previous := func(src, serve, digest, ending string) string {
		t.Helper()
		src = strings.ReplaceAll(src, "\r\n", "\n")
		if !strings.Contains(src, "signal.NotifyContext(ctx, syscall.SIGTERM)\n\tdefer stop()\n\treturn "+serve) {
			t.Fatalf("missing SIGTERM handling before %s", serve)
		}
		old := beforeSIGTERM(src)
		if fmt.Sprintf("%x", sha256.Sum256([]byte(old))) != digest {
			t.Fatal("no longer reproduces main.go from 48abc44")
		}
		return lineEndings(old, ending)
	}
	for _, ending := range []string{"\n", "\r\n"} {
		plan := bootPlan(t)
		src, err := plan.root.ReadFile("main.go")
		if err != nil {
			t.Fatal(err)
		}
		old := previous(string(src), "app.Serve", "53292974f0c8bdf1ed301597d285b1c8b225d11ece5fc305118981a14fdfc2a4", ending)
		if err := plan.root.WriteFile("main.go", []byte(old), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := authBoot(plan, "example.com/blog", false); err != nil {
			t.Fatal(err)
		}
		auth := plan.next["main.go"]
		if auth != lineEndings(strings.ReplaceAll(auth, "\r\n", "\n"), ending) {
			t.Fatal("changed line endings during auth installation")
		}
		if _, err := plan.apply(t.Context(), "example.com/blog"); err != nil {
			t.Fatal(err)
		}
		installed := previous(auth, "jobs.Serve", "cbfaa517f789d08e46eb198fd8084973d4cb26f6ced46267f4924f0bbc1d1821", ending)
		if err := plan.root.WriteFile("main.go", []byte(installed), 0644); err != nil {
			t.Fatal(err)
		}
		next := newSeedPlan(plan.root)
		if _, err := authBoot(next, "example.com/blog", false); err != nil || len(next.next) != 0 {
			t.Fatalf("second plan %v, %v", next.next, err)
		}
		for _, custom := range []string{old, installed} {
			if err := plan.root.WriteFile("main.go", []byte(custom+"// mine"+ending), 0644); err != nil {
				t.Fatal(err)
			}
			expectCustomStartup(t, plan.root, "main.go", "syscall.SIGTERM")
		}
	}
}

func expectCustomStartup(t *testing.T, root *os.Root, name, hint string) {
	t.Helper()
	if _, err := authBoot(newSeedPlan(root), "example.com/blog", false); err == nil ||
		!strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "--keep-custom-startup") {
		t.Fatalf("expected guidance for %s, got %v", name, err)
	}
	next := newSeedPlan(root)
	examples, err := authBoot(next, "example.com/blog", true)
	if err != nil || len(next.next) != 0 || len(examples) != 1 || examples[0].Name != name ||
		!strings.Contains(examples[0].Source, hint) {
		t.Fatalf("expected only an example with %s, got edits %v, examples %v, error %v", hint, next.next, examples, err)
	}
}

func TestAuthBootCustom(t *testing.T) {
	plan := bootPlan(t)
	if _, err := authBoot(plan, "example.com/blog", false); err != nil {
		t.Fatal(err)
	}
	if _, err := plan.apply(t.Context(), "example.com/blog"); err != nil {
		t.Fatal(err)
	}
	for file, expected := range plan.next {
		blog, err := os.ReadFile(filepath.Join("../../blog", file))
		if err != nil {
			t.Fatal(err)
		}
		// Only the blog installs storage and caching alongside the generated auth systems.
		if file == "db/setup/setup.go" {
			blog = []byte(strings.NewReplacer(
				"\t\"github.com/tramhq/tram/cache\"\n", "",
				"\t\"github.com/tramhq/tram/storage\"\n", "",
				`auth.Schema, storage.Schema("posts"), cache.Schema(Discussion)}`, "auth.Schema}",
			).Replace(string(blog)))
		}
		if file != "main.go" && string(blog) != expected {
			t.Errorf("%s differs from blog", file)
		}
		if err := plan.root.WriteFile(filepath.FromSlash(file), blog, 0644); err != nil {
			t.Fatal(err)
		}
	}
	expectCustomStartup(t, plan.root, "main.go", "jobs.Serve")
	if err := plan.root.WriteFile("main.go", []byte(plan.next["main.go"]), 0644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ name, find, replace, hint string }{
		{"main.go", "package main", "//go:build ignore\n\npackage main", "jobs.Serve"},
		{"main.go", "return jobs.Serve", "return nil\n\treturn jobs.Serve", "jobs.Serve"},
		{"main.go", "return jobs.Serve", "startMetrics()\n\treturn jobs.Serve", "jobs.Serve"},
		{"main.go", "return jobs.Serve", "schedule := custom()\n\treturn jobs.Serve", "jobs.Serve"},
		{"main.go", "tram/jobs", "other/jobs", "jobs.Serve"},
		{"main.go", "router.New(database)", "nil", "router.New(database)"},
		{"main.go", "database, development)", "database, true)", "auth.AddAccount"},
		{"main.go", "setup.Systems...", "jobs.Schema", "setup.Systems..."},
		{"cmd/migrate/main.go", "setup.Systems...", "jobs.Schema", "setup.Systems..."},
		{"db/setup/setup.go", "jobs.Schema, ", "/* jobs.Schema */ ", "jobs.Schema"},
	} {
		src := plan.next[tc.name]
		file := filepath.FromSlash(tc.name)
		custom := strings.Replace(src, tc.find, tc.replace, 1)
		if err := plan.root.WriteFile(file, []byte(custom), 0644); err != nil {
			t.Fatal(err)
		}
		expectCustomStartup(t, plan.root, tc.name, tc.hint)
		if err := plan.root.WriteFile(file, []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAuthBootKeepsExtraSystems(t *testing.T) {
	plan := bootPlan(t)
	if _, err := authBoot(plan, "example.com/blog", false); err != nil {
		t.Fatal(err)
	}
	const file = "db/setup/setup.go"
	plan.next[file] = strings.NewReplacer(
		"import (", "import (\n\t\"example.com/blog/search\"",
		"jobs.Schema,", "jobs.Schema, search.Schema,",
	).Replace(plan.next[file])
	if _, err := plan.apply(t.Context(), "example.com/blog"); err != nil {
		t.Fatal(err)
	}
	expectCustomStartup(t, plan.root, file, "auth.Schema")
}
