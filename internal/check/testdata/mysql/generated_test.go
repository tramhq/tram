package mysqltest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestGeneratedReply uses the stock app and its SQLite schema dump twice.
// Only the temporary Go builds for this experiment see the MySQL overlay.
func TestGeneratedReply(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("TRAM_TEST_POSTGRES_URL", "")
	root, err := filepath.Abs("../../../..")
	check(t, err)
	dir, err := filepath.Abs(t.TempDir())
	check(t, err)
	story := filepath.Join(dir, "story")
	fixture := filepath.Join(root, "internal/check/testdata/mysql/testdata/generated")
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		check(t, err)
		return string(data)
	}
	write := func(path, contents string) {
		t.Helper()
		check(t, os.MkdirAll(filepath.Dir(path), 0700))
		check(t, os.WriteFile(path, []byte(contents), 0600))
	}
	run := func(cwd, name string, args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), name, args...)
		cmd.Dir = cwd
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
		return string(out)
	}
	stock := func(args ...string) {
		t.Helper()
		run(story, "go", append([]string{"tool", "tram"}, args...)...)
	}
	cli := filepath.Join(dir, "tram")
	run(root, "go", "build", "-o", cli, "./cmd/tram")
	run(dir, cli, "new", "story")
	stock("generate", "scaffold", "Post", "title:string", "body:text")
	stock("generate", "scaffold", "Comment", "post:references", "body:text")
	stock("db:migrate")
	stock("generate", "--check")
	stock("test")
	originals := map[string]string{}
	for _, name := range []string{"app/controllers/posts_test.go", "app/controllers/comments_test.go", "app/controllers/pages_test.go", "go.mod", "go.sum"} {
		path := filepath.Join(story, name)
		originals[path] = read(path)
	}

	assertOriginals := func() {
		t.Helper()
		for path, original := range originals {
			if read(path) != original {
				t.Fatalf("experiment changed %s", path)
			}
		}
	}

	// Patch only these copies. Keep the generator's field discovery and
	// db.InsertReturning's transaction ownership and wrapper binding.
	files := map[string]string{}
	for _, name := range []string{"db/insert.go", "internal/generate/models.go", "internal/generate/model.go.tmpl"} {
		from, to := filepath.Join(root, name), filepath.Join(dir, name)
		write(to, read(from))
		files[from] = to
	}
	run(dir, "patch", "--batch", "--forward", "--fuzz=0", "-p0", "-i", filepath.Join(fixture, "mysql.patch"))

	// Borrow this module's driver requirements only for the app tests.
	_, deps, ok := strings.Cut(read("go.mod"), "\nrequire ")
	if !ok {
		t.Fatal("missing driver requirements")
	}
	mod := filepath.Join(dir, "mysql.mod")
	write(mod, read(filepath.Join(story, "go.mod"))+"\nrequire "+deps)
	write(filepath.Join(dir, "mysql.sum"), read(filepath.Join(story, "go.sum"))+read("go.sum"))

	d, socket := startMySQL(t)
	const dates = `,
        created_at DATETIME(6) NOT NULL DEFAULT '2026-01-02 03:04:05.123456',
        updated_at DATETIME(6) NOT NULL DEFAULT '2026-01-03 04:05:06.654321') ENGINE=InnoDB`
	execSQL(t, d, `CREATE TABLE posts(
        id BIGINT PRIMARY KEY AUTO_INCREMENT, title TEXT NOT NULL,
        body TEXT NOT NULL`+dates+" AUTO_INCREMENT=9107199254740993")
	execSQL(t, d, `CREATE TABLE comments(
        id BIGINT PRIMARY KEY AUTO_INCREMENT, post_id BIGINT NOT NULL,
        body TEXT NOT NULL, FOREIGN KEY(post_id) REFERENCES posts(id)`+dates+" AUTO_INCREMENT=9007199254740993")
	// Compile this server's private socket into this test setup. No URL or
	// environment setting can select an application database.
	setup := filepath.Join(dir, "database.go")
	write(setup, read(filepath.Join(fixture, "database.go"))+"\nconst replaySocket = "+strconv.Quote(socket)+"\n")
	files[filepath.Join(root, "apptest/database.go")] = setup
	controllers := filepath.Join(story, "app/controllers")
	files[filepath.Join(controllers, "common_test.go")] = filepath.Join(fixture, "common_test.go")
	replay := func(stage string, tests ...string) {
		t.Helper()
		files[filepath.Join(controllers, "replay_test.go")] = filepath.Join(fixture, stage+"_test.go")
		data, err := json.Marshal(map[string]any{"Replace": files})
		check(t, err)
		overlay := filepath.Join(dir, "overlay.json")
		write(overlay, string(data))
		run(story, "go", "tool", "-overlay", overlay, "tram", "generate")
		run(story, "go", "tool", "-overlay", overlay, "tram", "generate", "--check")
		assertOriginals()
		out := run(story, "go", "test", "-overlay", overlay, "-modfile", mod, "-count=1", "-v", "./app/controllers")
		for _, name := range append(tests, "TestCreatePost", "TestCreateComment", "TestWelcome", "TestIsolation") {
			if !strings.Contains(out, "--- PASS: "+name+" (") {
				t.Fatalf("%s: missing pass for %s\n%s", stage, name, out)
			}
		}
		t.Log(stage, out)
	}
	replay("before", "TestSeed")
	stock("generate", "migration", "add", "comments", "caption:string")
	stock("generate", "migration", "add", "comments", "rank:integer")
	stock("db:migrate")
	execSQL(t, d, "ALTER TABLE comments ADD caption TEXT NOT NULL DEFAULT (''), ADD `rank` BIGINT NOT NULL DEFAULT 0")
	replay("after", "TestReadBack/pool/good", "TestReadBack/pool/bad", "TestReadBack/caller/good", "TestReadBack/caller/bad")

	// Leaving the overlay must be detectable and reversible by the stock tool.
	cmd := exec.CommandContext(t.Context(), "go", "tool", "tram", "generate", "--check")
	cmd.Dir = story
	out, err := cmd.CombinedOutput()
	const stale = `tram: generated files are out of date
update app/models/comment_gen.go
update app/models/post_gen.go
run go tool tram generate`
	if err == nil || strings.TrimSpace(string(out)) != stale {
		t.Fatalf("expected two stale models, got %v\n%s", err, out)
	}
	stock("generate")
	stock("generate", "--check")
	stock("test")
	assertOriginals()
}
