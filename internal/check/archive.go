package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/tramhq/tram/db"
)

func archive(ctx context.Context, binary, dir, source, month string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := command(ctx, dir, binary, "archive", month)
	// Reject accidental startup of the HTTP server, worker or storage.
	cmd.Env = append(cmd.Env, "ADDR=invalid", "BLOG_DIGEST_CRON=invalid", "BLOG_S3_BUCKET=incomplete")
	if source == "" {
		cmd.Env = slices.DeleteFunc(cmd.Env, func(entry string) bool {
			key, _, _ := strings.Cut(entry, "=")
			return strings.EqualFold(key, "DATABASE_URL")
		})
	} else {
		cmd.Env = append(cmd.Env, "DATABASE_URL="+source)
	}
	var out, diagnostic strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if source != "" && (strings.Contains(out.String(), source) || strings.Contains(diagnostic.String(), source)) {
		return "", errors.New("archive exposed DATABASE_URL")
	}
	return out.String(), err
}

func compareArchive(ctx context.Context, s *server, binary, database string) error {
	index, err := s.page(ctx, "/posts")
	if err != nil {
		return err
	}
	link := regexp.MustCompile(`href="/archive/([0-9]{4})/([0-9]{2})"`).FindStringSubmatch(index)
	if link == nil {
		return errors.New("published post has no monthly archive link")
	}
	page, err := s.page(ctx, "/archive/"+link[1]+"/"+link[2])
	if err != nil {
		return err
	}
	html, err := archive(ctx, binary, filepath.Dir(binary), database, link[1]+"-"+link[2])
	if err != nil {
		return fmt.Errorf("blog archive for published post: %w", err)
	}
	if html != page {
		return errors.New("blog archive differs from the linked HTTP page")
	}
	return nil
}

func checkArchiveSource(ctx context.Context, dir, binary string) error {
	scratch, err := os.MkdirTemp(dir, "archive-")
	if err != nil {
		return err
	}
	for _, source := range []string{"", filepath.Join(scratch, "absent.sqlite3")} {
		out, err := archive(ctx, binary, scratch, source, "2024-02")
		var exit *exec.ExitError
		if !errors.As(err, &exit) || out != "" {
			return fmt.Errorf("expected archive to reject a missing source with empty stdout, got %v", err)
		}
	}
	files, err := os.ReadDir(scratch)
	if err != nil {
		return err
	}
	if len(files) != 0 {
		return errors.New("archive created files without an existing source")
	}
	return databases(ctx, scratch, func(source string) error {
		d, err := db.Open(ctx, source)
		if err != nil {
			return errors.New("could not open archive check database")
		}
		defer d.Close()
		date := time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC)
		timestamp := "TIMESTAMP"
		if d.IsPostgres() {
			timestamp = "TIMESTAMPTZ"
		}
		if _, err := d.ExecContext(ctx, "CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT, created_at "+timestamp+")"); err != nil {
			return err
		}
		if _, err := d.ExecContext(ctx, "INSERT INTO posts VALUES (7, 'News & events', $1)", date); err != nil {
			return err
		}
		var before, after string
		if err := d.QueryRowContext(ctx, schemaSnapshot(d)).Scan(&before); err != nil {
			return err
		}
		check := func(title string) error {
			page, err := archive(ctx, binary, scratch, source, "2024-02")
			if err != nil {
				return fmt.Errorf("blog archive with only public posts: %w", err)
			}
			if !strings.Contains(page, "February 2024") || !strings.Contains(page, `href="/posts/7">`+html.EscapeString(title)+"</a>") {
				return errors.New("archive missed the current title or public post link")
			}
			var intact bool
			if err := d.QueryRowContext(ctx, "SELECT count(*)=1 AND min(id)=7 AND min(title)=$1 AND min(created_at)=$2 FROM posts", title, date).Scan(&intact); err != nil {
				return err
			}
			if err := d.QueryRowContext(ctx, schemaSnapshot(d)).Scan(&after); err != nil {
				return err
			}
			if !intact || before != after {
				return errors.New("archive changed the source row or schema")
			}
			return nil
		}
		if err := check("News & events"); err != nil {
			return err
		}
		if _, err := d.ExecContext(ctx, "UPDATE posts SET title = 'Updated' WHERE id = 7"); err != nil {
			return err
		}
		return check("Updated")
	})
}
