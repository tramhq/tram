package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"strings"

	"github.com/tramhq/tram/db"
)

// Reuse the executables from the stale build, but give each attempt a fresh
// target and fresh app files even if another command wrongly accepted it.
func checkRefusal(ctx context.Context, dir, binary, action string) error {
	scratch, err := os.MkdirTemp(dir, "refusal-")
	if err != nil {
		return err
	}
	var failed error
	err = databases(ctx, scratch, func(url string) error {
		err := inBlog(ctx, func(ctx context.Context, app string) error {
			return refuseMigration(ctx, app, binary, action, url)
		})
		if err != nil {
			engine := "SQLite"
			if strings.HasPrefix(url, "postgres") {
				engine = "PostgreSQL"
			}
			failed = errors.Join(failed, fmt.Errorf("%s %s: %w", engine, action, err))
		} else {
			fmt.Printf("%s refused migration and preserved the schema, row, dump and generated files\n", action)
		}
		return nil
	})
	return errors.Join(err, failed)
}

func refuseMigration(ctx context.Context, dir, binary, action, url string) error {
	d, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer d.Close()
	// Tram can dump this table and generate a working model for it.
	if _, err := d.ExecContext(ctx, `
        CREATE TABLE labels (id INTEGER PRIMARY KEY, title TEXT NOT NULL);
        INSERT INTO labels VALUES (7, 'Original')`); err != nil {
		return err
	}
	schema := schemaSnapshot(d)
	var before, after string
	if err := d.QueryRowContext(ctx, schema).Scan(&before); err != nil {
		return err
	}
	files, err := migrationOutputs(dir)
	if err != nil {
		return err
	}
	cmd := command(ctx, dir, binary, action)
	cmd.Env = append(cmd.Env, "DATABASE_URL="+url)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	var failed error
	switch err := cmd.Run(); {
	case err == nil:
		failed = errors.New("unexpected migration success")
	case bytes.Contains(output.Bytes(), []byte(url)):
		failed = errors.New("migration output exposed DATABASE_URL")
	case !bytes.Contains(output.Bytes(), []byte("no Tram migration history")):
		failed = fmt.Errorf("missing migration history diagnostic: %w", err)
	}
	if err := d.QueryRowContext(ctx, schema).Scan(&after); err != nil {
		return err
	}
	if after != before {
		failed = errors.Join(failed, errors.New("changed the existing schema"))
	}
	var intact bool
	if err := d.QueryRowContext(ctx, `SELECT count(*)=1 AND min(id)=7 AND min(title)='Original' FROM labels`).Scan(&intact); err != nil {
		return err
	}
	if !intact {
		return errors.New("changed existing labels")
	}
	got, err := migrationOutputs(dir)
	if err != nil {
		return err
	}
	if !maps.Equal(files, got) {
		failed = errors.Join(failed, errors.New("changed schema dump or generated files"))
	}
	return failed
}

func migrationOutputs(dir string) (map[string]string, error) {
	app := os.DirFS(dir)
	files := make(map[string]string)
	err := fs.WalkDir(app, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || name != "db/schema.json" && !strings.HasSuffix(name, "_gen.go") {
			return err
		}
		data, err := fs.ReadFile(app, name)
		files[name] = string(data)
		return err
	})
	return files, err
}

func schemaSnapshot(d *db.Database) string {
	// Include new relations such as an empty tram_migrations left by a failed attempt.
	schema := `PRAGMA schema_version`
	if d.IsPostgres() {
		schema = `
            SELECT json_agg(ROW(c.oid, c.relname, c.relkind, a.attname, a.atttypid, a.attnotnull)
                            ORDER BY c.oid, a.attnum)::text
            FROM pg_class c LEFT JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0
            WHERE c.relnamespace = current_schema()::regnamespace`
	}
	return schema
}
