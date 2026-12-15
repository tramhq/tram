package generate_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func TestControllerPackageSelection(t *testing.T) {
	parent := t.TempDir()
	if err := project.New(t.Context(), parent, "paper"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "paper")
	write := func(name, data string) {
		t.Helper()
		dst := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(pkg, want string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", pkg)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
		out, err := cmd.CombinedOutput()
		if (err == nil) != (want == "") || !strings.Contains(string(out), want) {
			t.Fatalf("%s: expected %q, got %v\n%s", pkg, want, err, out)
		}
	}
	const controller = `package history
import "github.com/tramhq/tram/app"
type ArchivesController struct{}
func (*ArchivesController) Show(c *app.Context, year, month string, extras ...string) error {
 return c.TextStatus(200,year+"-"+month)
}`
	const config = `package config
import "github.com/tramhq/tram/route"
var Routes = route.Map{
 {Name:"archives", ControllerPackage:"history", Only:route.Show, Path:"/archive/{year}/{month}"},
 {Name:"pages", ControllerPackage:"history", Only:route.Index, Root:true},
 {Name:"comments", ControllerPackage:"discussion", Under:"pages", Only:route.Create, Form:true, Permit:[]string{"body"}},
}`
	const test = `package router
import ("net/http/httptest";"testing")
func TestArchive(t *testing.T){
 w:=httptest.NewRecorder()
 New(nil).ServeHTTP(w,httptest.NewRequest("GET","/archive/2024/02",nil))
 if w.Code!=200||w.Body.String()!="2024-02"{t.Fatalf("archive got %d %s",w.Code,w.Body.String())}
}`
	write("config/routes.go", config)
	write("app/controllers/history/archives.go", controller+`
type PagesController struct{}
func (*PagesController) Index(c *app.Context) error { return c.TextStatus(200,"pages") }
`)
	write("app/controllers/discussion/comments.go", `package discussion
import ("fmt";"github.com/tramhq/tram/app")
type CommentsController struct{}
type CommentParams struct {Body string}
func (*CommentsController) Create(c *app.Context,id int64,p CommentParams) error {
 return c.TextStatus(200,fmt.Sprintf("%d %s",id,p.Body))
}`)
	write("internal/router/discussion/comments_test.go", `package discussion_test
import ("net/http";"net/http/httptest";"testing";"strings";"example.com/paper/internal/router";"example.com/paper/internal/router/discussion")
func TestNestedForm(t *testing.T) {
 for _,handler:=range []http.Handler{discussion.New(nil),router.New(nil)} {
 w:=httptest.NewRecorder()
 req:=httptest.NewRequest("POST","/pages/31/comments",strings.NewReader("body=One"))
 req.Header.Set("Content-Type","application/x-www-form-urlencoded")
 handler.ServeHTTP(w,req)
 if w.Code!=200||w.Body.String()!="31 One"{t.Fatalf("form got %d %s",w.Code,w.Body.String())}
 }
}`)
	write("app/controllers/archives.go", strings.NewReplacer("package history", "package controllers", "year, month", "month, year").Replace(controller))
	write("internal/router/archives_test.go", test)
	write("internal/router/history/archives_test.go", strings.Replace(test, "package router", "package history", 1))
	if err := generate.Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	check("./internal/router/...", "")
	// Simulate regeneration by a previous tool. It emits the ordinary flat
	// router and paths but knows nothing about the two leftover files.
	leftovers := map[string]string{}
	for _, name := range []string{"internal/router/history/group_gen.go", "internal/router/history/internal/controllers/aliases_gen.go"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		leftovers[name] = string(data)
	}
	write("config/routes.go", `package config
import "github.com/tramhq/tram/route"
var Routes=route.Map{{Name:"archives",Only:route.Show,Path:"/archive/{year}/{month}"}}`)
	if err := generate.Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	for name, data := range leftovers {
		write(name, data)
	}
	check("./internal/router/history", "undefined: routes.ControllerPackages")
	check("./internal/router", "archive got 200 02-2024")
}
