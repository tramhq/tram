package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/storage"
)

func TestAttachmentsCheckRequiresDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	for _, args := range [][]string{nil, {"--digest"}, {"--expect", strings.Repeat("a", 64)}} {
		if err := run(t.Context(), append([]string{"attachments:check"}, args...)); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
			t.Fatalf("expected DATABASE_URL error, got %v", err)
		}
	}
}

func localAttachmentDatabase(t *testing.T) string {
	t.Helper()
	ctx := t.Context()
	dir := t.TempDir()
	name := filepath.Join(dir, "blog.sqlite3")
	t.Setenv("DATABASE_URL", name)
	t.Setenv("BLOG_STORAGE_ROOT", filepath.Join(dir, "uploads"))
	for _, key := range []string{"ENDPOINT", "BUCKET", "REGION", "ACCESS_KEY", "SECRET_KEY", "SESSION_TOKEN"} {
		key = "BLOG_S3_" + key
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(ctx, []string{"migrate"}); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestAttachmentsCheckRequiresRestoreStore(t *testing.T) {
	ctx := t.Context()
	t.Chdir(t.TempDir())
	source := localAttachmentDatabase(t)
	database, err := db.Open(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	const key = "0123456789abcdef0123456789abcdef"
	body := []byte("Original upload")
	original := storage.Local{Root: "var/storage"}
	if err := original.Put(ctx, key, body); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO posts (id,title,body) VALUES (1,'Notes','A walk')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `INSERT INTO _tram_attachments_posts
		(record_id,field,object_key,filename,media_type,size_bytes,digest)
		VALUES (1,'attachment',$1,'notes.txt','text/plain',$2,$3)`, key, len(body), fmt.Sprintf("%x", sha256.Sum256(body))); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BLOG_STORAGE_ROOT", original.Root)
	var digest strings.Builder
	if err := checkAttachments(ctx, &digest, "--digest"); err != nil {
		t.Fatal(err)
	}

	// Copy only the database. The source uploads remain in the working directory.
	if _, err := database.ExecContext(ctx, "VACUUM INTO 'restore.sqlite3'"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DATABASE_URL", "restore.sqlite3")
	baseline := strings.TrimSuffix(digest.String(), "\n")
	var out strings.Builder
	if err := checkAttachments(ctx, &out, "--expect", baseline); err != nil || !strings.Contains(out.String(), "1 verified, 0 failed") {
		t.Fatalf("explicit original store: %q, %v", out.String(), err)
	}

	reject := func(setting, problem string) {
		t.Helper()
		var out strings.Builder
		err := checkAttachments(ctx, &out, "--expect", baseline)
		if err == nil || !strings.Contains(err.Error(), problem) || out.Len() != 0 {
			t.Errorf("%s: expected %q error and empty stdout, got %v and %q", setting, problem, err, out.String())
		}
	}
	t.Setenv("BLOG_STORAGE_ROOT", "restore/var/storage")
	reject("missing restore", "1 failed")
	out.Reset()
	if err := checkAttachments(ctx, &out, "--digest"); err == nil || err.Error() != "attachments:check: 0 verified, 1 failed, first failure at post 1" || out.Len() != 0 {
		t.Fatalf("expected only a failure summary, got %q, %v", out.String(), err)
	}
	t.Setenv("BLOG_STORAGE_ROOT", "")
	reject("empty", "BLOG_STORAGE_ROOT")
	if err := os.Unsetenv("BLOG_STORAGE_ROOT"); err != nil {
		t.Fatal(err)
	}
	reject("unset", "BLOG_STORAGE_ROOT")
}

type brokenOutput struct{}

func (brokenOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestAttachmentsCheckOutput(t *testing.T) {
	ctx := t.Context()
	localAttachmentDatabase(t)
	var out strings.Builder
	if err := checkAttachments(ctx, &out); err != nil || out.String() != "attachments:check: no attachments recorded, no files checked\n" {
		t.Fatalf("empty check: %q, %v", out.String(), err)
	}
	out.Reset()
	if err := checkAttachments(ctx, &out, "--digest"); err != nil || !regexp.MustCompile("^[a-f0-9]{64}\n$").MatchString(out.String()) {
		t.Fatalf("expected a digest for the empty set, got %v", err)
	}
	baseline := strings.TrimSuffix(out.String(), "\n")
	out.Reset()
	if err := checkAttachments(ctx, &out, "--expect", baseline); err != nil || out.String() != "attachments:check: no attachments recorded, no files checked\n" {
		t.Fatalf("matching empty set: %q, %v", out.String(), err)
	}
	out.Reset()
	if err := checkAttachments(ctx, &out, "--expect", strings.Repeat("0", 64)); err == nil || err.Error() != "attachments:check: recorded attachments differ" || out.Len() != 0 {
		t.Fatalf("expected mismatch without disclosing either digest, got %v", err)
	}
	for _, args := range [][]string{nil, {"--digest"}, {"--expect", baseline}} {
		if err := checkAttachments(ctx, brokenOutput{}, args...); err == nil || !strings.Contains(err.Error(), "stdout") {
			t.Fatalf("expected stdout error, got %v", err)
		}
		out.Reset()
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if err := checkAttachments(canceled, &out, args...); err == nil || !strings.Contains(err.Error(), "canceled") || out.Len() != 0 {
			t.Fatalf("canceled check: %q, %v", out.String(), err)
		}
	}
	t.Setenv("BLOG_S3_ENDPOINT", "private")
	if err := checkAttachments(ctx, &out); err == nil || strings.Contains(err.Error(), "private") || out.Len() != 0 {
		t.Fatalf("expected safe configuration error, got %q, %v", out.String(), err)
	}
}

func TestAttachmentsCheckArguments(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	for _, args := range [][]string{
		{"--unknown"}, {"--digest", "extra"}, {"--expect"}, {"--expect", ""},
		{"--expect", strings.Repeat("a", 63)}, {"--expect", strings.Repeat("a", 65)},
		{"--expect", strings.Repeat("A", 64)}, {"--expect", strings.Repeat("g", 64)},
		{"--expect", strings.Repeat("a", 64), "--digest"},
	} {
		err := run(t.Context(), append([]string{"attachments:check"}, args...))
		if err == nil || err.Error() != "usage: blog attachments:check [--digest | --expect DIGEST]" {
			t.Fatalf("expected usage without argument values, got %v", err)
		}
	}
}
