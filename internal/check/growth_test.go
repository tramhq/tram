package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/schema"
)

func TestGrowthChanges(t *testing.T) {
	before := map[string]string{"posts.go": "edited", "note.go": "original", "post_gen.go": "old"}
	for _, tc := range []struct {
		after map[string]string
		want  string
	}{
		{map[string]string{"posts.go": "edited", "note.go": "original", "post_gen.go": "new"}, ""},
		{map[string]string{"posts.go": "reset", "note.go": "original", "post_gen.go": "new"}, "posts.go"},
		{map[string]string{"posts.go": "edited", "post_gen.go": "new", "other.go": ""}, "+other.go -note.go"},
		{map[string]string{"posts.go": "edited", "note.go": "original"}, "-post_gen.go"},
		{before, "post_gen.go"},
	} {
		err := growthChanges(before, tc.after, "post_gen.go")
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("want %q, got %v", tc.want, err)
		}
	}
}

func TestReadingSchema(t *testing.T) {
	const before = `{"$tram":2,"posts":[
		{"name":"id","type":"integer","primary_key":true},
		{"name":"body","type":"text"},
		{"name":"created_at","type":"timestamp","default":"CURRENT_TIMESTAMP"},
		{"name":"title","type":"text"},
		{"name":"updated_at","type":"timestamp","default":"CURRENT_TIMESTAMP"}
	],"note01s":[{"name":"id","type":"integer"}]}`
	want, err := readingSchema(before, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(want, `"$tram": 2,`) {
		t.Fatal(want)
	}
	got, err := schema.Decode([]byte(want))
	if err != nil {
		t.Fatal(err)
	}
	posts := []schema.Column{
		{Name: "id", Type: "integer", PrimaryKey: true},
		{Name: "body", Type: "text"},
		{Name: "created_at", Type: "timestamp", Default: "CURRENT_TIMESTAMP"},
		{Name: "reading_minutes", Type: "integer", Default: "0"},
		{Name: "title", Type: "text"},
		{Name: "updated_at", Type: "timestamp", Default: "CURRENT_TIMESTAMP"},
	}
	if !slices.Equal(got["posts"], posts) ||
		!slices.Equal(got["note01s"], []schema.Column{{Name: "id", Type: "integer"}}) {
		t.Fatalf("unexpected schema %s", want)
	}
	for _, marker := range []string{"", `"version":2,`, `"$tram":1,`} {
		if _, err := readingSchema(strings.Replace(before, `"$tram":2,`, marker, 1), 2); err == nil {
			t.Errorf("accepted marker %q", marker)
		}
	}
	if _, err := readingSchema(`{"$tram":2,"posts":[]}`, 1); err == nil {
		t.Fatal("accepted missing posts.title")
	}
	if _, err := readingSchema(before, 32); err == nil {
		t.Fatal("accepted undersized app")
	}
}

func TestGrowthFiles(t *testing.T) {
	dir := t.TempDir()
	want := map[string]string{"test.sqlite3-notes.go": "keep", "dev-changes.log": "keep", "go.mod": "keep"}
	for _, file := range []string{"test.sqlite3", "test.sqlite3-shm", "test.sqlite3-wal", "test.sqlite3-journal", "dev-123.log", "dev-changes.log", "go.mod", "test.sqlite3-notes.go"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("keep"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := growthFiles(dir)
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("snapshot %v, %v", got, err)
	}
}

func TestRelatedFamilies(t *testing.T) {
	tables := map[string][]schema.Column{"posts": {{Name: "id"}}}
	for _, child := range []string{"comments", "bookmarks", "reviews"} {
		tables[child] = []schema.Column{{Name: "post_id", References: "posts"}}
	}
	check := func(n int) error {
		dump, err := schema.Encode(tables)
		if err != nil {
			t.Fatal(err)
		}
		return checkFamilies(string(dump), n, []string{""})
	}
	if err := check(4); err != nil {
		t.Fatal(err)
	}
	if err := check(32); err == nil {
		t.Fatal("accepted an undersized app")
	}
	tables["reviews"][0].References = ""
	if err := check(4); err == nil || !strings.Contains(err.Error(), "reviews") {
		t.Fatalf("expected missing review reference, got %v", err)
	}
}

func TestRelatedRequiresEachCreateTest(t *testing.T) {
	const passes = `=== RUN   TestCreatePost31
--- PASS: TestCreatePost31 (0.01s)
--- PASS: TestCreateComment31 (0.01s)
--- PASS: TestCreateReview31 (0.01s)
--- PASS: TestCreateBookmark31 (0.01s)
`
	check := func(out string) error { return checkCreateTests([]byte(out), []string{"31"}) }
	if err := check(passes); err != nil {
		t.Fatal(err)
	}
	for _, replacement := range []string{"SKIP: TestCreateReview31", "PASS: TestCreateReview", "PASS: TestCreateReview310"} {
		if err := check(strings.Replace(passes, "PASS: TestCreateReview31", replacement, 1)); err == nil || !strings.Contains(err.Error(), "TestCreateReview31") {
			t.Errorf("accepted replacement %q or wrong error: %v", replacement, err)
		}
	}
}

func TestRelatedBrokenTestDiagnostic(t *testing.T) {
	const diagnostic = "app/views/comments/repair_test.go:1:1: expected 'package', found 'EOF'\n"
	const waiting = "tram dev: go build: exit status 1 (waiting for an edit)\n"
	if !brokenTestReported([]byte(diagnostic+waiting), "repair_test.go") {
		t.Fatal("missed the broken test")
	}
	for _, output := range []string{
		waiting + diagnostic, // A previous controller edit already failed.
		strings.Replace(diagnostic, "repair", "other", 1) + waiting,
		"repair_test.go:1:1: another error\nother_test.go:1:1: expected 'package'\n" + waiting,
	} {
		if brokenTestReported([]byte(output), "repair_test.go") {
			t.Errorf("accepted %q", output)
		}
	}
}
