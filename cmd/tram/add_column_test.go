package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateMigrationAdd(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("DATABASE_URL", "unused.sqlite3")
	t.Chdir(t.TempDir())
	if err := run(t.Context(), []string{"new", "journal"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("journal")
	write := func(file, body string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("app/controllers/posts.go", "broken")
	write("config/routes.go", "broken")
	write("db/schema.json", `{"posts":[{"name":"id","type":"integer","primary_key":true},{"name":"title","type":"text"}]}`)
	write("db/migrate/history.go", `package migrate

import (
	"fmt"
	"github.com/tramhq/tram/db"
)

func init() {
	fmt.Println("[\"zz_fake\"]")
	for _, v := range []string{"20991231235959_create_posts", "001"} {
		db.Migration(v, func(*db.Migrator) error { panic("ran migration") })
	}
}
`)
	add := []string{"generate", "migration", "add", "posts", "reading_minutes:integer"}
	if err := run(t.Context(), add); err != nil {
		t.Fatal(err)
	}
	const version = "21000101000000_add_reading_minutes_to_posts"
	files, err := filepath.Glob("db/migrate/21*.go")
	if err != nil || len(files) != 1 {
		t.Fatalf("expected one new file, got %v (%v)", files, err)
	}
	data, err := os.ReadFile(files[0])
	if err != nil || string(data) != `package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("`+version+`", func(m *db.Migrator) error {
		return m.AddInteger("posts", "reading_minutes")
	})
}
` {
		t.Fatalf("unexpected migration %s (%v)", data, err)
	}
	if err := os.Rename(files[0], "db/migrate/renamed.go"); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), add); err == nil || !strings.Contains(err.Error(), "already") {
		t.Fatalf("expected duplicate addition error, got %v", err)
	}
	write("db/migrate/history.go", `package migrate
func init() { panic("private detail") }
`)
	if err := run(t.Context(), add); err == nil || strings.Contains(err.Error(), "private detail") {
		t.Fatalf("expected safe initialization error, got %v", err)
	}
	if files, err := filepath.Glob("db/migrate/2*.go"); err != nil || len(files) != 0 {
		t.Fatalf("unexpected files after refusal: %v (%v)", files, err)
	}
	if _, err := os.Stat("unused.sqlite3"); !os.IsNotExist(err) {
		t.Fatalf("expected no database: %v", err)
	}
}
