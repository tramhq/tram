package main

import (
	"encoding/json"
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
	const before = `{"posts":[{"name":"title","type":"text"}],"note01s":[{"name":"id","type":"integer"}]}`
	want, err := readingSchema(before, 2)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string][]schema.Column
	if err := json.Unmarshal([]byte(want), &got); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got["posts"], []schema.Column{{Name: "title", Type: "text"}, {Name: "reading_minutes", Type: "integer", Default: "0"}}) ||
		!slices.Equal(got["note01s"], []schema.Column{{Name: "id", Type: "integer"}}) {
		t.Fatalf("unexpected schema %s", want)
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
