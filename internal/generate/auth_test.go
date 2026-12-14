package generate

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/project/starter"
)

func authApp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	const module = "example.com/forum"
	authWrite(t, dir, "go.mod", "module "+module+"\n")
	err := fs.WalkDir(starter.FS, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := starter.Render(name, module)
		if err != nil {
			return err
		}
		authWrite(t, dir, strings.TrimSuffix(name, ".tmpl"), data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func authWrite(t *testing.T, dir, name, data string) {
	t.Helper()
	file := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestAuthAndScaffold(t *testing.T) {
	for _, order := range []string{"auth first", "scaffold first", "custom root"} {
		t.Run(order, func(t *testing.T) {
			dir := authApp(t)
			scaffold := func() {
				t.Helper()
				if _, err := Scaffold(t.Context(), dir, "Account", []string{"name:string"}, noRegistrations); err != nil {
					t.Fatal(err)
				}
			}
			if order == "scaffold first" {
				scaffold()
			}
			const file = "config/routes.go"
			config := seedSnapshot(t, dir)[file]
			if order == "custom root" {
				config = strings.Replace(config, `"pages"`, `"welcomes"`, 1)
			}
			config = strings.ReplaceAll(config, ",\n}", ", // keep } here\n}")
			config = lineEndings(strings.ReplaceAll(config, "\r\n", "\n"), "\r\n")
			authWrite(t, dir, file, config)
			authWrite(t, dir, "app/controllers/broken.go", "package controllers\nfunc unfinished(")
			authWrite(t, dir, "apptest/account_fixtures_test.go", "package apptest_test\n// custom account tests\n")
			before := seedSnapshot(t, dir)
			if _, err := Auth(t.Context(), dir, false); err != nil {
				t.Fatal(err)
			}
			got := seedSnapshot(t, dir)
			addedViews := map[string]bool{}
			for name := range got {
				if _, existed := before[name]; !existed && strings.HasPrefix(name, "app/views/") {
					addedViews[name] = true
				}
			}
			wantViews := map[string]bool{
				"app/views/sessions/index.html":        true,
				"app/views/passwords/index.html":       true,
				"app/views/password_resets/index.html": true,
			}
			if !maps.Equal(addedViews, wantViews) {
				t.Errorf("generate auth added views %v, want %v", addedViews, wantViews)
			}
			if !strings.HasPrefix(got[file], strings.TrimSuffix(config, "}\r\n")) ||
				strings.Contains(strings.ReplaceAll(got[file], "\r\n", ""), "\n") {
				t.Fatalf("changed routes or line endings:\n%s", got[file])
			}
			for name, original := range before {
				switch name {
				case "main.go", "cmd/migrate/main.go", file:
				default:
					if got[name] != original {
						t.Errorf("modified %s", name)
					}
				}
			}
			if order != "scaffold first" {
				scaffold()
			}
			got = seedSnapshot(t, dir)
			root := "accounts"
			if order == "custom root" {
				root = "welcomes"
			}
			if !strings.Contains(got[file], `Name: "`+root+`", Root: true`) {
				t.Fatalf("expected root %s, got %s", root, got[file])
			}
		})
	}
}

func TestAuthPreflight(t *testing.T) {
	for _, name := range []string{
		"app/controllers/password_resets.go", "app/views/passwords/index.html", "app/mailers/passwords.go",
		"apptest/auth.go", "apptest/auth_test.go", "internal/router/router_gen.go", "app/views/sessions/index_gen.go", "db/schema.json",
		"internal/router/internal/controllers/aliases_gen.go", "config/routes.go", "repeat",
	} {
		t.Run(name, func(t *testing.T) {
			dir := authApp(t)
			want := name
			switch name {
			case "repeat":
				if _, err := Auth(t.Context(), dir, false); err != nil {
					t.Fatal(err)
				}
				authWrite(t, dir, "app/controllers/sessions.go", "edited")
				want = "sessions"
			case "db/schema.json":
				authWrite(t, dir, name, `{"passwords":[]}`)
			case "config/routes.go":
				config := strings.Replace(seedSnapshot(t, dir)[name], `"pages"`, `"sign_outs"`, 1)
				authWrite(t, dir, name, config)
			default:
				authWrite(t, dir, name, "edited")
			}
			before := seedSnapshot(t, dir)
			for _, keep := range []bool{false, true} {
				if _, err := Auth(t.Context(), dir, keep); err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("keep=%t: expected %s conflict, got %v", keep, want, err)
				}
				if !maps.Equal(before, seedSnapshot(t, dir)) {
					t.Fatal("changed files on conflict")
				}
			}
		})
	}
}

func TestAuthKeepsCustomStartup(t *testing.T) {
	dir := authApp(t)
	original := seedSnapshot(t, dir)
	for _, name := range []string{"main.go", "cmd/migrate/main.go"} {
		custom := strings.Replace(original[name], "func main() {", "func main() {\n\tstartMetrics()", 1)
		authWrite(t, dir, name, lineEndings(strings.ReplaceAll(custom, "\r\n", "\n"), "\r\n"))
	}
	authWrite(t, dir, "db/setup/setup.go", "package setup\n// custom schemas\n")
	before := seedSnapshot(t, dir)
	if _, err := Auth(t.Context(), dir, false); err == nil || !strings.Contains(err.Error(), "main.go") {
		t.Fatalf("expected main.go conflict, got %v", err)
	}
	if !maps.Equal(before, seedSnapshot(t, dir)) {
		t.Fatal("changed files on startup conflict")
	}
	result, err := Auth(t.Context(), dir, true)
	if err != nil {
		t.Fatal(err)
	}
	after := seedSnapshot(t, dir)
	examples := map[string]string{}
	for _, example := range result.StartupExamples {
		examples[example.Name] = example.Source
	}
	for name, hint := range map[string]string{
		"main.go":             "usage: forum",
		"cmd/migrate/main.go": "example.com/forum/db/setup",
		"db/setup/setup.go":   "auth.Schema",
	} {
		if after[name] != before[name] || !strings.Contains(examples[name], hint) {
			t.Errorf("expected %s preserved with example containing %q", name, hint)
		}
	}
}

func TestAuthStartupPaths(t *testing.T) {
	for _, name := range []string{"main.go", "cmd/migrate/main.go", "db/setup"} {
		t.Run(name, func(t *testing.T) {
			dir := authApp(t)
			file := filepath.Join(dir, name)
			if name == "db/setup" {
				if err := os.Symlink("migrate", file); err != nil {
					t.Skip(err)
				}
			} else if err := os.Remove(file); err != nil {
				t.Fatal(err)
			}
			for _, keep := range []bool{false, true} {
				if _, err := Auth(t.Context(), dir, keep); err == nil || !strings.Contains(err.Error(), name) {
					t.Fatalf("keep=%t: expected refusal for %s, got %v", keep, name, err)
				}
			}
		})
	}
}
