package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/generate"
	"github.com/tramhq/tram/internal/testdb"
)

func TestUpgradeFromDeclarationOrder(t *testing.T) {
	parent := t.TempDir()
	if err := New(t.Context(), parent, "journal"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "journal")
	write := func(path, source string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, path), []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
	}
	database := testdb.URL(t)
	run := func(args ...string) (string, error) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "DATABASE_URL="+database)
		b, err := cmd.CombinedOutput()
		return strings.ReplaceAll(string(b), database, "[database]"), err
	}
	write("db/migrate/posts.go", `package migrate
import "github.com/tramhq/tram/db"
func init() {
	db.Migration("01", func(m *db.Migrator) error {
		return m.CreateTable("posts", func(t *db.Table) {
			t.String("title").Null(false)
			t.String("body").Null(false)
		})
	})
}
`)
	write("db/schema.json", `{"posts":[{"name":"id","type":"integer","primary_key":true},{"name":"title","type":"text"},{"name":"body","type":"text"}]}`)
	if err := generate.Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	const model = "app/models/post.go"
	const validate = `package models
func (PostParams) Validate() error { return nil }
`
	// Both positional literals and either half of an old query can silently
	// swap two strings. Require a compiler error at each use, even in models.
	write(model, validate+`var _ = Post{1, "headline", "contents"}
var _ = PostParams{"headline", "contents"}
var _ = postColumns
var _ = scanPost
var _ = scanPostProjection // Old scanner for post_projections must never read posts.
`)
	// Refresh just the dump. Generation from the old dump must already match.
	if out, err := run("run", "./cmd/migrate"); err != nil {
		t.Fatalf("migration through stale model: %v\n%s", err, out)
	}
	if err := generate.Check(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	out, err := run("build", "./app/models")
	for _, want := range []string{
		"post.go:3:", "post.go:4:",
		"undefined: postColumns", "undefined: scanPost\n", "undefined: scanPostProjection",
	} {
		if err == nil || !strings.Contains(out, want) {
			t.Fatalf("missing %q in build failure: %v\n%s", want, err, out)
		}
	}
	write(model, validate)
	write("app/models/post_test.go", `package models_test
import (
	"testing"
	"example.com/journal/app/models"
	"example.com/journal/apptest"
)
func TestNamedFields(t *testing.T) {
	s := apptest.New(t)
	p, err := models.Posts().Create(s, models.PostParams{Title: "headline", Body: "contents"})
	if err != nil || p != (models.Post{ID: 1, Title: "headline", Body: "contents"}) {
		t.Fatalf("create returned %+v, %v", p, err)
	}
	var title, body string
	err = s.DB().QueryRowContext(s, "SELECT title, body FROM posts").Scan(&title, &body)
	if err != nil || title != "headline" || body != "contents" {
		t.Fatalf("stored %q, %q, %v", title, body, err)
	}
}
`)
	if out, err := run("test", "./app/models"); err != nil {
		t.Fatalf("named fields: %v\n%s", err, out)
	}
}
