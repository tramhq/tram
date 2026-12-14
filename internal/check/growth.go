package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/tramhq/tram/internal/schema"
)

// Compare the same edits in independent SQLite apps built from this checkout.
// Keep collecting evidence at larger sizes after a missed save budget.
func growth(ctx context.Context) error {
	return growthAtSizes(ctx, "growth", []int{1, 8, 32, 64, 128}, growApp)
}

func growthAtSizes(ctx context.Context, name string, sizes []int, trial func(context.Context, string, string, int) error) (err error) {
	root, err := os.MkdirTemp("", "tram-growth-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, removeTemp(root)) }()
	tram, err := buildTram(ctx, root)
	if err != nil {
		return err
	}
	for _, n := range sizes {
		fmt.Printf("SQLite resources including Post: %d\n", n)
		parent, setupErr := os.MkdirTemp(root, "app-*")
		if setupErr != nil {
			return errors.Join(err, setupErr)
		}
		if failure := trial(ctx, parent, tram, n); failure != nil {
			fmt.Printf("FAIL %s at size %d: %v\n", name, n, failure)
			err = errors.Join(err, fmt.Errorf("size %d: %w", n, failure))
		}
	}
	return err
}

func growApp(ctx context.Context, parent, tram string, n int) error {
	if err := command(ctx, parent, tram, "new", "blog").Run(); err != nil {
		return err
	}
	dir := filepath.Join(parent, "blog")
	for i := range n {
		name := fmt.Sprintf("Note%02d", i)
		if i == 0 {
			name = "Post"
		}
		cmd := command(ctx, dir, tram, "generate", "scaffold", name, "title:string", "body:text")
		cmd.Stdout = nil
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("scaffold %s: %w", name, err)
		}
	}
	if err := command(ctx, dir, tram, "db:migrate").Run(); err != nil {
		return fmt.Errorf("initial db:migrate: %w", err)
	}
	before, err := growthFiles(dir)
	if err != nil {
		return err
	}
	live := liveEdits(ctx, dir, tram)
	edited, err := growthFiles(dir)
	if err != nil {
		return errors.Join(live, err)
	}
	if err := growthChanges(before, edited, controllerEdit.file, viewEdit.file, "app/views/posts/index_gen.go"); err != nil {
		return errors.Join(live, err)
	}
	if err := command(ctx, dir, tram, "generate", "--check").Run(); err != nil {
		return errors.Join(live, err)
	}
	return errors.Join(live, growPost(ctx, dir, tram, edited, n))
}

func growPost(ctx context.Context, dir, tram string, edited map[string]string, n int) error {
	const dump = "db/schema.json"
	want, err := readingSchema(edited[dump], n)
	if err != nil {
		return err
	}

	// Warm the scaffold's controller test after the live heading edits.
	if err := growthTest(ctx, dir, "TestCreatePost", ""); err != nil {
		return err
	}
	const migration = "db/migrate/add_reading_minutes.go"
	edited[migration] = readingMigration
	if err := os.WriteFile(filepath.Join(dir, migration), []byte(readingMigration), 0644); err != nil {
		return err
	}
	start := time.Now()
	if err := command(ctx, dir, tram, "db:migrate").Run(); err != nil {
		return fmt.Errorf("add reading_minutes: %w", err)
	}
	fmt.Println("db:migrate including generation:", time.Since(start))
	migrated, err := growthFiles(dir)
	if err != nil {
		return err
	}
	if err := growthChanges(edited, migrated, "app/models/post_gen.go", dump); err != nil {
		return err
	}
	if migrated[dump] != want {
		return errors.New("expected only posts.reading_minutes integer NOT NULL DEFAULT 0 in schema delta")
	}
	for _, label := range []string{"after migration", "unchanged repeat"} {
		if err := growthTest(ctx, dir, "TestCreatePost", label); err != nil {
			return err
		}
	}
	// Check freshness before a second generation could repair stale output.
	if err := command(ctx, dir, tram, "generate", "--check").Run(); err != nil {
		return err
	}
	start = time.Now()
	if err := command(ctx, dir, tram, "generate").Run(); err != nil {
		return err
	}
	fmt.Println("generate unchanged:", time.Since(start))
	again, err := growthFiles(dir)
	if err != nil {
		return err
	}
	if err := growthChanges(migrated, again); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "app/controllers/reading_test.go"), []byte(readingTest), 0644); err != nil {
		return err
	}
	if err := growthTest(ctx, dir, "TestPostReadingMinutes", ""); err != nil {
		return err
	}
	fmt.Println("TestPostReadingMinutes saved and read back 4294967303")
	return nil
}

func readingSchema(before string, n int) (string, error) {
	var tables map[string]json.RawMessage
	if err := json.Unmarshal([]byte(before), &tables); err != nil {
		return "", err
	}
	if string(tables["$tram"]) != "2" {
		return "", errors.New("expected schema version 2")
	}
	if len(tables) != n+1 || tables["posts"] == nil {
		return "", fmt.Errorf("expected %d tables including posts, got %d", n, len(tables)-1)
	}
	// Predict the scaffold's new field position independently of the dumper.
	var posts []schema.Column
	if err := json.Unmarshal(tables["posts"], &posts); err != nil {
		return "", err
	}
	title := slices.IndexFunc(posts, func(c schema.Column) bool { return c.Name == "title" })
	if title < 0 {
		return "", errors.New("expected posts.title in scaffold")
	}
	posts = slices.Insert(posts, title, schema.Column{Name: "reading_minutes", Type: "integer", Default: "0"})
	updated, err := json.Marshal(posts)
	if err != nil {
		return "", err
	}
	tables["posts"] = updated
	want, err := json.MarshalIndent(tables, "", "  ")
	return string(want) + "\n", err
}

func growthTest(ctx context.Context, dir, name, label string) error {
	cmd := command(ctx, dir, "go", "test", "-count=1", "-v", "-run", "^"+name+"$", "./app/controllers")
	cmd.Stdout = nil
	start := time.Now()
	out, err := cmd.Output()
	elapsed := time.Since(start)
	if err != nil {
		return fmt.Errorf("%s failed after %v: %w\n%s", name, elapsed, err, out)
	}
	if !bytes.Contains(out, []byte("\n--- PASS: "+name+" (")) {
		return fmt.Errorf("missing pass for %s in test output:\n%s", name, out)
	}
	if label != "" {
		fmt.Println(name, label, elapsed)
	}
	return nil
}

// Compare file contents. Exclude the check's database and dev log.
func growthFiles(dir string) (map[string]string, error) {
	src := os.DirFS(dir)
	log := regexp.MustCompile(`^dev-[0-9]+\.log$`)
	files := make(map[string]string)
	err := fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		switch name {
		case "test.sqlite3", "test.sqlite3-wal", "test.sqlite3-shm", "test.sqlite3-journal":
			return nil
		}
		if log.MatchString(name) {
			return nil
		}
		b, err := fs.ReadFile(src, name)
		files[name] = string(b)
		return err
	})
	return files, err
}

func growthChanges(before, after map[string]string, want ...string) error {
	var changed []string
	for name, old := range before {
		if data, ok := after[name]; !ok {
			changed = append(changed, "-"+name)
		} else if data != old {
			changed = append(changed, name)
		}
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			changed = append(changed, "+"+name)
		}
	}
	slices.Sort(changed)
	slices.Sort(want)
	if !slices.Equal(changed, want) {
		return fmt.Errorf("content changed in %v, want %v", changed, want)
	}
	fmt.Printf("content changed in %d of %d files: %v\n", len(changed), len(before), changed)
	return nil
}

const readingMigration = `package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("add_reading_minutes", func(m *db.Migrator) error {
		return m.AddInteger("posts", "reading_minutes")
	})
}
`

const readingTest = `package controllers_test

import (
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/apptest"
)

func TestPostReadingMinutes(t *testing.T) {
	s := apptest.New(t)
	const minutes int64 = 1<<32 + 7
	params := models.PostParams{Title: "A walk", Body: "Text", ReadingMinutes: minutes}
	var _ int64 = params.ReadingMinutes
	post, err := models.Posts().Create(s, params)
	if err != nil {
		t.Fatal(err)
	}
	got, err := models.Posts().Find(s, post.ID)
	var _ int64 = got.ReadingMinutes
	if err != nil || got.ReadingMinutes != minutes {
		t.Fatalf("read back %+v, %v", got, err)
	}
}
`
