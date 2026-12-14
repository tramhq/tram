package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/tramhq/tram/db"
)

// Reuse the executables from the stale build, but give each attempt a fresh
// target and fresh app files even if another command wrongly accepted it.
func checkRefusal(ctx context.Context, dir, tram, blog string) error {
	check := func(newer string) error {
		return errors.Join(
			checkTarget(ctx, dir, tram, "db:migrate", newer),
			checkTarget(ctx, dir, blog, "migrate", newer),
		)
	}
	return errors.Join(check(""), inBlog(ctx, func(ctx context.Context, next string) error {
		newer := filepath.Join(next, "newer.exe")
		if err := buildNewerBlog(ctx, next, newer); err != nil {
			return err
		}
		return errors.Join(check(newer), databases(ctx, next, func(url string) error {
			return checkDeploymentMigrations(ctx, next, blog, newer, url)
		}))
	}))
}

func checkDeploymentMigrations(ctx context.Context, dir, blog, newer, url string) error {
	migrate := func(binary string) error {
		cmd := command(ctx, dir, binary, "migrate")
		cmd.Env = append(cmd.Env, "DATABASE_URL="+url)
		return cmd.Run()
	}
	check := func(binary, wantError string) error {
		cmd := command(ctx, dir, binary, "migrate", "--check")
		cmd.Env = append(cmd.Env, "DATABASE_URL="+url)
		var out, diagnostic strings.Builder
		cmd.Stdout, cmd.Stderr = &out, &diagnostic
		err := cmd.Run()
		if strings.Contains(out.String(), url) || strings.Contains(diagnostic.String(), url) {
			return errors.New("migrate --check exposed DATABASE_URL")
		}
		if binary == blog && strings.Contains(diagnostic.String(), "create_labels") {
			return errors.New("migrate --check exposed an unknown stored version")
		}
		if wantError != "" {
			if err == nil || out.Len() != 0 || !strings.Contains(diagnostic.String(), wantError) {
				return fmt.Errorf("migrate --check failed to report %q", wantError)
			}
		} else if err != nil || diagnostic.Len() != 0 || !strings.Contains(out.String(), "App migration records match") {
			return errors.New("migrate --check did not confirm matching app versions")
		}
		return nil
	}
	if err := migrate(blog); err != nil {
		return fmt.Errorf("migrate original blog: %w", err)
	}
	if err := check(newer, `pending app migration "9999123101_create_labels"`); err != nil {
		return err
	}
	// A check that applied the pending version would now stop the old build.
	if err := check(blog, ""); err != nil {
		return err
	}
	if err := migrate(newer); err != nil {
		return fmt.Errorf("upgrade blog: %w", err)
	}
	if err := check(newer, ""); err != nil {
		return err
	}
	return check(blog, "lacks an applied migration")
}

func checkTarget(ctx context.Context, dir, binary, action, newer string) error {
	target := "untracked tables"
	if newer != "" {
		target = "a newer blog"
	}
	scratch, err := os.MkdirTemp(dir, "refusal-")
	if err != nil {
		return err
	}
	var failed error
	err = databases(ctx, scratch, func(url string) error {
		err := inBlog(ctx, func(ctx context.Context, app string) error {
			return refuseMigration(ctx, app, binary, action, url, newer)
		})
		if err != nil {
			engine := "SQLite"
			if strings.HasPrefix(url, "postgres") {
				engine = "PostgreSQL"
			}
			failed = errors.Join(failed, fmt.Errorf("%s %s (%s): %w", engine, action, target, err))
		} else {
			fmt.Printf("%s refused %s and preserved the schema, row, dump and generated files\n", action, target)
		}
		return nil
	})
	return errors.Join(err, failed)
}

const labelsMigration = `package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("9999123101_create_labels", func(m *db.Migrator) error {
		return m.CreateTable("labels", func(t *db.Table) {
			t.String("title").Null(false)
		})
	})
}
`

// Migrate a newer checkout. Leave the older app's dump and generated files
// untouched so an accidental refresh will import the new model.
func buildNewerBlog(ctx context.Context, dir, binary string) error {
	if err := os.WriteFile(filepath.Join(dir, "db/migrate/labels.go"), []byte(labelsMigration), 0644); err != nil {
		return err
	}
	return command(ctx, dir, "go", "build", "-o", binary, ".").Run()
}

func refuseMigration(ctx context.Context, dir, binary, action, url, newer string) error {
	if newer != "" {
		migrate := command(ctx, dir, newer, "migrate")
		migrate.Env = append(migrate.Env, "DATABASE_URL="+url)
		if err := migrate.Run(); err != nil {
			return fmt.Errorf("migrate newer blog: %w", err)
		}
	}
	d, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer d.Close()
	// Tram can dump this table and generate a working model for it.
	diagnostic := "lacks an applied migration"
	if newer == "" {
		diagnostic = "no Tram migration history"
		if _, err := d.ExecContext(ctx, `CREATE TABLE labels (id INTEGER PRIMARY KEY DEFAULT 1, title TEXT NOT NULL)`); err != nil {
			return err
		}
	}
	if _, err := d.ExecContext(ctx, "INSERT INTO labels (title) VALUES ('Original')"); err != nil {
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
	if action == "db:migrate" && newer != "" {
		out, message, err := blogStatus(ctx, dir, binary, url)
		if err == nil || out != "" || !strings.Contains(message, "lacks an applied migration") ||
			strings.Contains(message, "create_labels") || strings.Contains(message, url) {
			return errors.New("db:status did not safely refuse a newer blog")
		}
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
	case !bytes.Contains(output.Bytes(), []byte(diagnostic)):
		failed = fmt.Errorf("missing migration history diagnostic: %w", err)
	}
	if err := d.QueryRowContext(ctx, schema).Scan(&after); err != nil {
		return err
	}
	if after != before {
		failed = errors.Join(failed, errors.New("changed the existing schema"))
	}
	var intact bool
	if err := d.QueryRowContext(ctx, `SELECT count(*)=1 AND min(id)=1 AND min(title)='Original' FROM labels`).Scan(&intact); err != nil {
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
