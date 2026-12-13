package db

import (
	"encoding/json"
	"strings"
	"testing"

	dumpformat "github.com/tramhq/tram/internal/schema"
)

func TestOrderedDumpVersion(t *testing.T) {
	t.Parallel()
	ctx, d := t.Context(), isolated(t)
	runSQL(t, d, "CREATE TABLE jobs (id BIGINT PRIMARY KEY)")
	if empty, err := schema(ctx, d, "jobs"); err != nil || string(empty) != "{}" {
		t.Fatalf("empty dump: %s, %v", empty, err)
	}

	runSQL(t, d, "CREATE TABLE posts (id BIGINT PRIMARY KEY, title TEXT, body TEXT)")
	data, err := schema(ctx, d, "jobs")
	if err != nil {
		t.Fatal(err)
	}
	// Match the old generator. It would remove the positional literal
	// guard from models if it could read a reordered dump.
	var legacy map[string][]dumpformat.Column
	if json.Unmarshal(data, &legacy) == nil {
		t.Fatalf("old generator accepted %s", data)
	}
	got, err := dumpformat.Decode(data)
	if err != nil || len(got) != 1 || len(got["posts"]) != 3 || got["posts"][1].Name != "body" {
		t.Fatalf("unexpected dump %s: %v", data, err)
	}

	runSQL(t, d, `CREATE TABLE "$tram" (id BIGINT PRIMARY KEY)`)
	if _, err := schema(ctx, d); err == nil || !strings.Contains(err.Error(), "$tram") {
		t.Fatalf("expected a table name conflict, got %v", err)
	}
}
