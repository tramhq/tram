package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReaderPosts(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("SOURCE_DATABASE_URL", "")
	t.Setenv("DATABASE_URL", "ambient.sqlite3")
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"new", "--reader", "library"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("library")
	write := func(file, data string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("config/routes.go", `package config
import "github.com/tramhq/tram/route"
var Routes = route.Map{
	{Name: "pages", Root: true, Only: route.Index},
	{Name: "posts", Only: route.Show},
}
`)
	write("app/controllers/posts.go", `package controllers
import "github.com/tramhq/tram/app"
type PostsController struct{}
func (*PostsController) Show(ctx *app.Context, id int64) error {
	var title string
	if err := ctx.DB().QueryRowContext(ctx, "SELECT title FROM posts WHERE id = $1 AND published = TRUE", id).Scan(&title); err != nil {
		return err
	}
	return ctx.TextStatus(200, title)
}
`)
	write("app/controllers/posts_test.go", `package controllers_test
import (
	"os"
	"testing"
	"example.com/library/apptest"
	"example.com/library/routes"
)
func TestPosts(t *testing.T) {
	reader, source := apptest.NewReader(t)
	source.Exec("CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, published BOOLEAN)")
	source.Exec("INSERT INTO posts VALUES (7, 'News', TRUE), (8, 'Draft', FALSE), (9, 'Unknown', NULL)")
	reader.Get(routes.PostPath(7)).AssertStatus(200).AssertBody("News")
	reader.Get("/posts/8").AssertStatus(404)
	reader.Get("/posts/9").AssertStatus(404)
	source.Exec("UPDATE posts SET published = FALSE WHERE id = 7")
	reader.Get(routes.PostPath(7)).AssertStatus(404)
	if os.Getenv("TRAM_TEST_POSTGRES_URL") == "" {
		// SQLite accepts non-boolean values in a BOOLEAN column.
		source.Exec("INSERT INTO posts VALUES (10, 'Invalid', 2), (11, 'Malformed', '1x')")
		reader.Get("/posts/10").AssertStatus(404)
		reader.Get("/posts/11").AssertStatus(404)
	}
	source.Exec("INSERT INTO posts VALUES (12, NULL, TRUE)")
	reader.Get("/posts/12").AssertStatus(500).AssertBody("Internal Server Error\n")
	reader.Get("/posts/invalid").AssertStatus(404)
	reader.Request("POST", "/posts/7").AssertStatus(405)
}
`)
	bin := filepath.Join(t.TempDir(), "library.exe")
	for _, args := range [][]string{
		{"tool", "tram", "test"},
		{"tool", "tram", "generate", "--check"},
		{"build", "-o", bin, "."},
	} {
		if out, err := exec.CommandContext(t.Context(), "go", args...).CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
	if data, err := os.ReadFile("db/schema.json"); err != nil || strings.TrimSpace(string(data)) != "{}" {
		t.Fatalf("expected an empty Tram schema, got %s (%v)", data, err)
	}

	// Even a broken reader that starts serving should exit immediately.
	t.Setenv("ADDR", "invalid")
	refuse := func(name string, args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(t.Context(), name, args...).CombinedOutput()
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatalf("expected %s %v to exit unsuccessfully, got %v", name, args, err)
		}
		return string(out)
	}
	if out := refuse(bin); !strings.Contains(out, "SOURCE_DATABASE_URL") {
		t.Errorf("missing source advice: %s", out)
	}
	t.Setenv("SOURCE_DATABASE_URL", "private-source.sqlite3")
	if out := refuse(bin); strings.Contains(out, "private-source") {
		t.Error("disclosed source path")
	}
	if out := refuse(bin, "migrate"); !strings.Contains(out, "usage") {
		t.Errorf("expected usage for migrate, got %s", out)
	}
	if out := refuse("go", "tool", "tram", "db:migrate"); !strings.Contains(out, "Readers") {
		t.Errorf("missing reader advice: %s", out)
	}
	for _, name := range []string{"ambient.sqlite3", "private-source.sqlite3", "tram.sqlite3"} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Errorf("reader created %s or could not check it: %v", name, err)
		}
	}
}
