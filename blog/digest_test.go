package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
)

func TestDigestRemainingNeedsDeploymentDatabase(t *testing.T) {
	ctx := t.Context()
	fail := func(name, want string) {
		t.Helper()
		t.Setenv("DATABASE_URL", name)
		var output strings.Builder
		err := digestRemaining(ctx, &output)
		if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "private") || output.Len() != 0 {
			t.Fatalf("want safe error containing %q and no count, got %v and %d bytes", want, err, output.Len())
		}
	}
	fail("", "DATABASE_URL")
	fail("postgres://private.invalid/%ZZ", "DATABASE_URL")
	name := filepath.Join(t.TempDir(), "private.sqlite3")
	fail(name, "DATABASE_URL")
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Fatal("checking a missing deployment created a database")
	}
	database, err := db.Open(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	t.Setenv("BLOG_DIGEST_CRON", "drain")
	fail(name, "BLOG_DIGEST_CRON=drain")
}
