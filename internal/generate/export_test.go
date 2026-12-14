package generate_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tramhq/tram/internal/generate"
	"github.com/tramhq/tram/internal/project"
)

func TestGeneratedExport(t *testing.T) {
	parent := t.TempDir()
	if err := project.New(t.Context(), parent, "reader"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "reader")
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("config/routes.go", `package config
import "github.com/tramhq/tram/route"
var Routes = route.Map{
	{Name:"leaf_exports", Only:route.Show, Path:"/{book_id}/{book_slug}/{id}/{slug}.md"},
	{Name:"books", Only:route.Show, Path:"/{id}/{slug}"},
}`)
	// An existing controller helper here must not acquire an import
	// back to app/controllers when Tram generates its aliases.
	if err := os.MkdirAll(filepath.Join(dir, "internal/router/controllers"), 0755); err != nil {
		t.Fatal(err)
	}
	write("internal/router/controllers/heading.go", `package controllers
func Heading(id, slug string) string { return id+"|"+slug }
`)
	write("app/controllers/books.go", "broken controller")
	if err := generate.Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	write("app/controllers/books.go", `package controllers
import (
	helpers "example.com/reader/internal/router/controllers"
	"github.com/tramhq/tram/app"
)
type LeafExportsController struct{}
func (*LeafExportsController) Show(ctx *app.Context, bookID, bookSlug, id, slug string) error {
	return ctx.TextStatus(200, bookID+"|"+bookSlug+"|"+id+"|"+slug)
}
type BooksController struct{}
// A direct call accepts a variadic tail even though an exact method type would not.
func (*BooksController) Show(ctx *app.Context, id, slug string, extras ...string) error {
	return ctx.TextStatus(200, helpers.Heading(id, slug))
}`)
	write("internal/router/export_test.go", `package router
import (
	"net/http/httptest"
	"strings"
	"testing"
	"example.com/reader/routes"
)
func TestExport(t *testing.T) {
	handler := New(nil)
	check := func(path string, status int, body string) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if strings.HasSuffix(path, ".js") && w.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
			t.Errorf("%s lost its embedded module", path)
		}
		if w.Code != status || body != "" && w.Body.String() != body {
			t.Errorf("%s got %d %.80q", path, w.Code, w.Body.String())
		}
	}
	path := routes.LeafExportPath("1", "雨", "2", "a b.md")
	if path != "/1/%E9%9B%A8/2/a%20b.md.md" {
		t.Fatal(path)
	}
	check(path, 200, "1|雨|2|a b.md")
	check("/1/b/2/a%2Emd", 200, "1|b|2|a")
	check(routes.BookPath("1", "_tram"), 200, "1|_tram")
	for _, value := range []string{"", ".", "..", "a/b", "a\\b"} {
		if routes.LeafExportPath("1", "b", "2", value) != "" {
			t.Errorf("invalid slug %q", value)
		}
	}
	for _, slug := range []string{"intro", "intro.MD", "intro.txt", "intro.md/", ".md", "..md", "...md", "%FF.md", "a%2fb.md", "a%5cb.md", "%00.md"} {
		check("/1/b/2/"+slug, 404, "")
	}
	if routes.BookPath("_tram", "mail") != "" || routes.LeafExportPath("_tram", "b", "2", "a") != "" {
		t.Error("linked to reserved path")
	}
	for _, prefix := range []string{"/_tram", "/%5ftram"} {
		check(prefix+"/mail", 404, "")
		check(prefix+"/b/2/a.md", 404, "")
		check(prefix+"/turbo.js", 200, "")
		check(prefix+"/streams.js", 200, "")
	}
}`)
	cmd := exec.CommandContext(t.Context(), "go", "test", "./internal/router")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
