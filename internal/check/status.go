package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tramhq/tram/db"
)

// An existing app's migration program ignores arguments and writes by default.
func blogStatus(ctx context.Context, dir, tram, url string) (string, string, error) {
	guard := filepath.Join(dir, "cmd/migrate/guard.go")
	if err := os.WriteFile(guard, []byte("package main\nfunc init(){ panic(\"ran cmd/migrate\") }\n"), 0644); err != nil {
		return "", "", err
	}
	cmd := command(ctx, dir, tram, "db:status")
	cmd.Env = append(cmd.Env, "DATABASE_URL="+url)
	var out, diagnostic bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &diagnostic
	err := cmd.Run()
	return out.String(), diagnostic.String(), errors.Join(err, os.Remove(guard))
}

// The controller is broken, the dump and generated files are absent, and
// the extra registration deliberately has a filename unlike its version.
func checkStatus(ctx context.Context, dir, tram, url string, empty bool) error {
	d, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer d.Close()
	snapshot := func() (state [2]sql.NullString, err error) {
		err = d.QueryRowContext(ctx, schemaSnapshot(d)).Scan(&state[0])
		if err == nil && !empty {
			err = d.QueryRowContext(ctx, "SELECT string_agg(version, ',' ORDER BY version) FROM tram_migrations").Scan(&state[1])
		}
		return state, err
	}
	before, err := snapshot()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "db/migrate/labels.go")
	if err := os.WriteFile(path, []byte(labelsMigration), 0644); err != nil {
		return err
	}
	out, diagnostic, err := blogStatus(ctx, dir, tram, url)
	if err := errors.Join(err, os.Remove(path)); err != nil {
		return err
	}
	state := "applied"
	if empty {
		state = "pending"
	}
	var want strings.Builder
	for _, version := range []string{
		"2026121101_create_blog",
		"2026121102_add_byline",
		"2026121103_add_author_id",
		"2026121104_index_posts_by_author",
		"2026121105_add_reading_minutes",
		"2026121201_add_title_revision",
		"2026121202_create_drafts",
		"2026121203_add_replies_closed",
		"2026121204_create_bookmarks",
		"2026121301_keep_comment_ids",
		"2026121302_index_comments_by_post",
		"2026121303_keep_post_ids",
		"2026121401_reply_receipts",
	} {
		fmt.Fprintf(&want, "%s %q\n", state, version)
	}
	want.WriteString("pending \"9999123101_create_labels\"\n")
	if diagnostic != "" || out != want.String() {
		return fmt.Errorf("expected every %s blog migration in order and pending labels", state)
	}
	after, err := snapshot()
	if err != nil {
		return err
	}
	if before != after {
		return errors.New("changed the schema or migration history")
	}
	files, err := migrationOutputs(dir)
	if err != nil {
		return err
	}
	if len(files) != 0 {
		return errors.New("created a dump or generated files")
	}
	fmt.Printf("db:status found %s blog migrations and pending labels without changing the schema, history or generated files\n", state)
	return nil
}
