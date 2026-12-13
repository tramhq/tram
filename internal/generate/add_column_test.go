package generate

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAddColumn(t *testing.T) {
	dir := t.TempDir()
	migrate := filepath.Join(dir, "db/migrate")
	if err := os.MkdirAll(migrate, 0755); err != nil {
		t.Fatal(err)
	}
	const dump = `{
		"posts":[{"name":"id","type":"integer","primary_key":true},{"name":"title","type":"text"}],
		"comments":[{"name":"id","type":"integer","primary_key":true},{"name":"post_id","type":"integer","references":"posts"}],
		"windows":[{"name":"id","type":"integer","primary_key":true}]
	}`
	if err := os.WriteFile(filepath.Join(dir, "db/schema.json"), []byte(dump), 0644); err != nil {
		t.Fatal(err)
	}
	noBuild := func(context.Context) ([]string, error) {
		t.Fatal("invalid input ran migration initialization")
		return nil, nil
	}
	for _, tc := range []struct{ table, field string }{
		{"Posts", "tag:string"}, {"missing", "tag:string"}, {"../posts", "tag:string"},
		{"posts", "title:text"}, {"posts", "id:integer"}, {"posts", "i_d:string"},
		{"posts", "owner_i_d:boolean"}, {"posts", "owner_id:integer"}, {"posts", "comments:string"},
		{"posts", "published:boolean"},
		{"posts", "validate:string"}, {"posts", "owner:references"}, {"posts", "bad-name:string"},
		{"posts", "title"}, {"posts", strings.Repeat("a", 64) + ":text"}, {"posts", "x:string:y"},
	} {
		if _, err := AddColumn(t.Context(), dir, tc.table, tc.field, noBuild); err == nil {
			t.Errorf("accepted %q %q", tc.table, tc.field)
		}
	}
	versions := func(context.Context) ([]string, error) {
		return []string{"20991231235959_create_windows"}, nil
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := AddColumn(ctx, dir, "posts", "tag:string", versions); err == nil {
		t.Fatal("ignored cancellation")
	}
	if files, err := os.ReadDir(migrate); err != nil || len(files) != 0 {
		t.Fatalf("unexpected files after refusal: %v (%v)", files, err)
	}
	for _, tc := range []struct{ field, method string }{
		{"tag:string", "AddString"}, {"body:text", "AddString"}, {"visible:boolean", "AddBoolean"},
	} {
		path, err := AddColumn(t.Context(), dir, "windows", tc.field, versions)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Join(dir, path)
		body, err := os.ReadFile(name)
		if err != nil || !strings.Contains(string(body), "return m."+tc.method+"(") || strings.HasSuffix(name, "_windows.go") {
			t.Fatalf("unexpected %s: %s (%v)", name, body, err)
		}
		if err := os.WriteFile(name, []byte("keep"), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := AddColumn(t.Context(), dir, "windows", tc.field, versions); err == nil {
			t.Fatal("expected refusal to overwrite")
		}
		if body, err := os.ReadFile(name); err != nil || string(body) != "keep" {
			t.Fatal("lost existing migration")
		}
	}
}

func TestAddColumnVersion(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("east", 3600))
	got, err := addColumnVersion("posts", "title", []string{"01"}, now)
	if err != nil || got != "20251231230000_add_title_to_posts" {
		t.Fatalf("wrong UTC version %q (%v)", got, err)
	}
	for _, version := range []string{"zz_create_posts", "99991231235959_last", "2999_custom"} {
		if _, err := addColumnVersion("posts", "title", []string{version}, now); err == nil || !strings.Contains(err.Error(), "by hand") {
			t.Errorf("expected manual migration advice for %s, got %v", version, err)
		}
	}
}

func TestAmbiguousAdditions(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ name, table, otherName, otherTable string }{
		{"clicks", "links_to_posts", "clicks_to_links", "posts"},
		{"sent", "to_posts", "sent_to", "posts"},
	} {
		legacy := "20250101000000_add_" + tc.name + "_to_" + tc.table
		for _, pair := range [][2]string{{tc.name, tc.table}, {tc.otherName, tc.otherTable}} {
			name, table := pair[0], pair[1]
			first, err := addColumnVersion(table, name, nil, now)
			if err != nil || first != "20260101000000_add_"+name+"__to__"+table {
				t.Fatalf("unexpected version %q (%v)", first, err)
			}
			if _, err := addColumnVersion(table, name, []string{first}, now); err == nil || !strings.Contains(err.Error(), "already registered") {
				t.Fatalf("expected duplicate %s.%s, got %v", table, name, err)
			}
			if _, err := addColumnVersion(table, name, []string{legacy}, now); err == nil || !strings.Contains(err.Error(), "ambiguous") || !strings.Contains(err.Error(), legacy) {
				t.Fatalf("expected ambiguous legacy version warning, got %v", err)
			}
			otherName, otherTable := tc.name, tc.table
			if name == otherName {
				otherName, otherTable = tc.otherName, tc.otherTable
			}
			second, err := addColumnVersion(otherTable, otherName, []string{first}, now)
			if err != nil || second != "20260101000001_add_"+otherName+"__to__"+otherTable {
				t.Fatalf("unexpected second version %q (%v)", second, err)
			}
		}
	}
}

func TestAddInColumnName(t *testing.T) {
	now := time.Now()
	for _, name := range []string{"clicks", "clicks_to_links"} {
		first, err := addColumnVersion("posts", "count_add_"+name, nil, now)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := addColumnVersion("posts", name, []string{first}, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, version := range []string{"01_manual_add_clicks_to_posts", "21000101000000_manual_add_clicks_to_posts", "21000101000000_add_1_add_clicks_to_posts"} {
		if _, err := addColumnVersion("posts", "clicks", []string{version}, now); err == nil {
			t.Errorf("ignored existing registration %q", version)
		}
	}
}
