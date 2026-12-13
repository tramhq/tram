package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"
)

func TestReferenceBoundaries(t *testing.T) {
	targets := map[string]bool{}
	for _, name := range generatedFiles {
		targets[name] = true
	}
	blog := os.DirFS("../../blog")
	err := fs.WalkDir(blog, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if isView(name) && !targets[strings.TrimSuffix(name, ".html")+"_gen.go"] {
			t.Errorf("%s: missing view target in the regeneration check", name)
		}
		if !strings.HasSuffix(name, ".go") {
			return err
		}
		src, err := fs.ReadFile(blog, name)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return err
		}
		if ast.IsGenerated(f) != targets[name] || strings.HasSuffix(name, "_gen.go") != targets[name] {
			t.Errorf("%s: generated header, filename and target list must agree", name)
		}
		delete(targets, name)
		for _, spec := range f.Imports {
			pkg, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			first, _, _ := strings.Cut(pkg, "/")
			app := strings.HasPrefix(pkg, "example.com/blog/")
			tram := strings.HasPrefix(pkg, "github.com/tramhq/tram/")
			switch {
			case strings.Contains(first, ".") && !app && !tram:
				t.Errorf("%s: external dependency %s leaked into the app", name, pkg)
			case path.Dir(name) == "db/migrate" && pkg != "github.com/tramhq/tram/db":
				t.Errorf("%s: migration depends on %s", name, pkg)
			case name == "config/routes.go" && pkg != "github.com/tramhq/tram/route":
				t.Errorf("%s: route input depends on %s", name, pkg)
			case pkg == "example.com/blog/config" && !strings.HasSuffix(name, "_test.go"):
				t.Errorf("%s: the server must use the compiled route outputs", name)
			case path.Dir(name) == "routes" && app:
				t.Errorf("%s: path helpers depend on %s", name, pkg)
			case pkg == "example.com/blog/internal/router" &&
				name != "main.go" && name != "apptest/app_gen.go" && name != "testdata/pressure/service_test.go":
				t.Errorf("%s: only server and test boot may import router", name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range targets {
		t.Errorf("missing generator target %s", name)
	}
}
