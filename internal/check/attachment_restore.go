package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

// The binary must finish without a web listener, scheduler or worker.
func checkRestoredAttachments(ctx context.Context, binary, database, root, key, post string) (err error) {
	dir, err := os.MkdirTemp(filepath.Dir(binary), "restore-*")
	if err != nil {
		return err
	}
	var digest string
	run := func(database, root string, success bool, message string, args ...string) error {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		cmd := command(ctx, dir, append([]string{binary, "attachments:check"}, args...)...)
		cmd.Env = append(cmd.Env, "DATABASE_URL="+database, "BLOG_STORAGE_ROOT="+root, "ADDR=invalid", "BLOG_DIGEST_CRON=invalid")
		var out, diagnostic strings.Builder
		cmd.Stdout, cmd.Stderr = &out, &diagnostic
		err := cmd.Run()
		if cmd.ProcessState == nil || !cmd.ProcessState.Exited() || (err == nil) != success {
			return fmt.Errorf("unexpected exit for %s", message)
		}
		if !success {
			// log.Fatal prefixes one timestamp. Don't echo unexpected output into CI.
			line := regexp.MustCompile(`^[0-9]{4}/[0-9]{2}/[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2} `).ReplaceAllString(diagnostic.String(), "")
			if out.Len() != 0 || line != "attachments:check: "+message+"\n" {
				return fmt.Errorf("expected diagnostic for %s", message)
			}
			return nil
		}
		if diagnostic.Len() != 0 {
			return errors.New("unexpected diagnostic on success")
		}
		if len(args) == 1 && args[0] == "--digest" {
			if !regexp.MustCompile("^[0-9a-f]{64}\n$").MatchString(out.String()) {
				return errors.New("expected one SHA-256 digest line")
			}
			digest = strings.TrimSuffix(out.String(), "\n")
		} else if out.String() != "attachments:check: "+message+"\n" {
			return fmt.Errorf("expected %s", message)
		}
		return nil
	}

	const good = "recorded attachments: 1 verified, 0 failed"
	if err := run(database, root, true, good); err != nil {
		return fmt.Errorf("original upload: %w", err)
	}
	if err := run(database, root, true, "digest", "--digest"); err != nil {
		return fmt.Errorf("before backup: %w", err)
	}
	store := filepath.Join(dir, "objects")
	if err := os.CopyFS(store, os.DirFS(root)); err != nil {
		return err
	}

	// Only damage disposable copies. PostgreSQL needs just the two
	// tables read by the command, in a second private test schema.
	source, err := db.Open(ctx, database)
	if err != nil {
		return errors.New("cannot open original database")
	}
	defer source.Close()
	restored := filepath.Join(dir, "restored.sqlite3")
	if source.IsPostgres() {
		var cleanup func() error
		restored, cleanup, err = testdb.Isolate(ctx, database)
		if err != nil {
			return errors.New("cannot create restore schema")
		}
		defer func() { err = errors.Join(err, cleanup()) }()
		u, err := url.Parse(restored)
		if err != nil {
			return errors.New("invalid restore URL")
		}
		schema := u.Query().Get("search_path")
		for _, table := range []string{"posts", "_tram_attachments_posts"} {
			if _, err := source.ExecContext(ctx, "CREATE TABLE "+schema+"."+table+" AS SELECT * FROM "+table); err != nil {
				return fmt.Errorf("cannot copy %s", table)
			}
		}
	} else if _, err := source.ExecContext(ctx, "VACUUM INTO $1", restored); err != nil {
		return errors.New("cannot copy SQLite database")
	}
	if err := run(restored, store, true, good, "--expect", digest); err != nil {
		return fmt.Errorf("matching restore: %w", err)
	}
	object := filepath.Join(store, key)
	body, err := os.ReadFile(object)
	if err != nil || len(body) == 0 {
		return errors.New("expected a nonempty copied object")
	}
	failure := "0 verified, 1 failed, first failure at post " + post
	if err := os.Remove(object); err != nil {
		return err
	}
	if err := run(restored, store, false, failure); err != nil {
		return fmt.Errorf("missing object: %w", err)
	}
	body[0] ^= 1
	if err := os.WriteFile(object, body, 0600); err != nil {
		return err
	}
	if err := run(restored, store, false, failure, "--digest"); err != nil {
		return fmt.Errorf("same-size damage: %w", err)
	}
	if err := run(restored, store, false, failure, "--expect", digest); err != nil {
		return fmt.Errorf("same-size damage with --expect: %w", err)
	}
	body[0] ^= 1
	if err := os.WriteFile(object, body, 0600); err != nil {
		return err
	}

	copyDB, err := db.Open(ctx, restored)
	if err != nil {
		return errors.New("cannot open restore")
	}
	defer copyDB.Close()
	if _, err := copyDB.ExecContext(ctx, "INSERT INTO posts (id,title,body) SELECT id+1,'Other','Another post' FROM posts"); err != nil {
		return errors.New("cannot add second post")
	}
	for _, trial := range []struct{ step, sql, summary string }{
		{"moved attachment", "UPDATE _tram_attachments_posts SET record_id=record_id+1", good},
		{"lost attachment", "DELETE FROM _tram_attachments_posts", "no attachments recorded, no files checked"},
	} {
		if _, err := copyDB.ExecContext(ctx, trial.sql); err != nil {
			return fmt.Errorf("cannot prepare %s", trial.step)
		}
		if err := run(restored, store, true, trial.summary); err != nil {
			return fmt.Errorf("%s: %w", trial.step, err)
		}
		if err := run(restored, store, false, "recorded attachments differ", "--expect", digest); err != nil {
			return fmt.Errorf("%s with --expect: %w", trial.step, err)
		}
	}
	if err := run(database, root, true, good, "--expect", digest); err != nil {
		return fmt.Errorf("original after restore trial: %w", err)
	}
	fmt.Println("Verified a matching restore and detected missing or changed bytes and moved or lost attachments")
	return nil
}
