package db

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrateRejectsUnsupportedFields(t *testing.T) {
	for _, command := range []string{"development", "standalone"} {
		t.Run(command, func(t *testing.T) {
			ctx, d := t.Context(), migrationTarget(t)
			original := migrations
			defer func() { migrations = original }()
			dump := filepath.Join(t.TempDir(), "schema.json")
			Migration("01", func(m *Migrator) error {
				return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
			})
			if err := Migrate(ctx, dump); err != nil {
				t.Fatal(err)
			}
			runSQL(t, d, "INSERT INTO posts (title) VALUES ('saved')")
			before, err := os.ReadFile(dump)
			if err != nil {
				t.Fatal(err)
			}
			path := dump
			if command == "standalone" {
				path = ""
			}
			var define func(*Table)
			Migration("02", func(m *Migrator) error {
				if err := m.AddString("posts", "byline"); err != nil {
					return err
				}
				return m.CreateTable("comments", define)
			})
			reject := func(fields func(*Table), name, hint string) {
				t.Helper()
				define = fields
				err := Migrate(ctx, path)
				for _, part := range []string{"migration 02", "comments." + name, hint} {
					if err == nil || !strings.Contains(err.Error(), part) {
						t.Fatalf("expected error containing %q, got %v", part, err)
					}
				}
				got, err := os.ReadFile(dump)
				if err != nil || !bytes.Equal(got, before) {
					t.Fatalf("dump changed: %s, %v", got, err)
				}
				live, err := schema(ctx, d)
				if err != nil || !bytes.Equal(live, bytes.TrimSpace(before)) {
					t.Fatalf("schema changed: %s, %v", live, err)
				}
				var versions int
				if err := d.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&versions); err != nil || versions != 1 {
					t.Fatalf("expected only version 01, got %d versions, %v", versions, err)
				}
			}
			reject(func(t *Table) { t.String("title") }, "title", "Null(false)")
			reject(func(t *Table) { t.Text("body").Null(true) }, "body", "Null(false)")
			reject(func(t *Table) { t.References("post").ForeignKey(true) }, "post_id", "Null(false)")
			reject(func(t *Table) { t.References("post") }, "post_id", "Null(false).ForeignKey(true)")
			reject(func(t *Table) { t.References("post").Null(false) }, "post_id", "ForeignKey(true)")
			reject(func(t *Table) {
				t.References("post").Null(false).ForeignKey(true)
				t.References("comment").Null(false).ForeignKey(true)
			}, "comment_id", "post_id")
			reject(func(t *Table) { t.String("bad__name").Null(false) }, "bad__name", "rename")
			reject(func(t *Table) { t.String("validate").Null(false) }, "validate", "Params.Validate")
			define = func(t *Table) {
				t.References("post").Null(false).ForeignKey(true)
				t.Text("body").Null(false)
				t.Timestamps()
			}
			for range 2 {
				if err := Migrate(ctx, path); err != nil {
					t.Fatal(err)
				}
			}
			runSQL(t, d, "INSERT INTO comments (post_id, body) SELECT id, 'reply' FROM posts")
			var title string
			if err := d.QueryRowContext(ctx, "SELECT title FROM posts JOIN comments ON posts.id = comments.post_id WHERE byline = ''").Scan(&title); err != nil || title != "saved" {
				t.Fatalf("lost saved post after retry: %q, %v", title, err)
			}
		})
	}
}

// A later version can finish a model. Existing fields on a parent and
// indexes on unrelated tables do not need to produce Go fields.
func TestMigrateChecksNewFieldsOnly(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	runSQL(t, d,
		"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('01')",
		"CREATE TABLE posts (id INTEGER PRIMARY KEY, legacy REAL)",
		"INSERT INTO posts VALUES (1, 1.5)",
		"CREATE TABLE legacy (flag REAL)")
	Migration("01", alreadyApplied)
	Migration("02", func(m *Migrator) error {
		if err := m.AddIndex("legacy", "flag"); err != nil {
			return err
		}
		return m.CreateTable("comments", func(t *Table) {
			t.References("post").Null(false).ForeignKey(true)
		})
	})
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO comments (post_id) VALUES (1)")
	Migration("03", func(m *Migrator) error { return m.AddString("comments", "body") })
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	var body string
	if err := d.QueryRowContext(ctx, "SELECT body FROM comments WHERE post_id = 1").Scan(&body); err != nil || body != "" {
		t.Fatalf("expected original comment with an empty body, got %q, %v", body, err)
	}
}

func TestMigrateRetryFirstField(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	dump := filepath.Join(t.TempDir(), "schema.json")
	nullable := true
	Migration("01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) {
			t.String("title").Null(nullable)
		})
	})
	err := Migrate(ctx, dump)
	if err == nil || !strings.Contains(err.Error(), "posts.title") || !strings.Contains(err.Error(), "Null(false)") {
		t.Errorf("expected advice about posts.title, got %v", err)
	}
	if _, err := os.Stat(dump); !os.IsNotExist(err) {
		t.Errorf("unexpected schema dump after failure: %v", err)
	}
	if live, err := schema(ctx, d); err != nil || string(live) != "{}" {
		t.Errorf("unexpected app schema after failure: %s, %v", live, err)
	}
	var versions int
	if err := d.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&versions); err != nil || versions != 0 {
		t.Fatalf("expected empty history, got %d versions, %v", versions, err)
	}
	nullable = false
	for range 2 {
		if err := Migrate(ctx, dump); err != nil {
			t.Fatal(err)
		}
	}
	runSQL(t, d, "INSERT INTO posts (title) VALUES ('published')")
	if _, err := d.ExecContext(ctx, "INSERT INTO posts (title) VALUES (NULL)"); err == nil {
		t.Fatal("corrected field still allows NULL")
	}
}

func TestMigrateRejectsInvalidAddedFields(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	Migration("01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
	})
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO posts (title) VALUES ('saved')")
	var table, field string
	Migration("02", func(m *Migrator) error { return m.AddString(table, field) })
	for _, pair := range [][2]string{{"posts", "validate"}, {"posts", "bad__name"}, {"tram_migrations", "validate"}} {
		table, field = pair[0], pair[1]
		err := Migrate(ctx, "")
		if err == nil || !strings.Contains(err.Error(), "migration 02") || !strings.Contains(err.Error(), table+"."+field) {
			t.Fatalf("expected rejection of %s.%s, got %v", table, field, err)
		}
	}
	table, field = "posts", "byline"
	for range 2 {
		if err := Migrate(ctx, ""); err != nil {
			t.Fatal(err)
		}
	}
	var title string
	if err := d.QueryRowContext(ctx, "SELECT title FROM posts WHERE byline = ''").Scan(&title); err != nil || title != "saved" {
		t.Fatalf("lost saved post after retry: %q, %v", title, err)
	}
}

func TestMigrateModelNames(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	fields := func(t *Table) { t.String("title").Null(false) }
	Migration("01", func(m *Migrator) error { return m.CreateTable("posts", fields) })
	name := "post_params"
	Migration("02", func(m *Migrator) error { return m.CreateTable(name, fields) })
	err := Migrate(ctx, "")
	if err == nil || err.Error() != "migration 02: post_params and posts conflict on models.PostParams. Choose a different table name in this migration" {
		t.Fatalf("expected conflicting declarations, got %v", err)
	}
	name = "post_options"
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO post_options (title) VALUES ('retry')")
	// Raw callers can own both names. A later app migration adding a
	// field or a parent method introduces no new package conflict.
	Migration("03", func(m *Migrator) error { return m.CreateTable("post_params", fields) })
	if err := Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	Migration("04", func(m *Migrator) error {
		if err := m.AddString("post_params", "label"); err != nil {
			return err
		}
		return m.CreateTable("comments", func(t *Table) {
			t.References("post").Null(false).ForeignKey(true)
			fields(t)
		})
	})
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateCustomSystemTable(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	dump := filepath.Join(t.TempDir(), "schema.json")
	install := func(ctx context.Context, d *Database) ([]string, error) {
		_, err := d.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS _myapp_posts (id INTEGER PRIMARY KEY, title TEXT NOT NULL)")
		return []string{"_myapp_posts"}, err
	}
	fields := func(t *Table) { t.String("title").Null(false) }
	Migration("01", func(m *Migrator) error { return m.CreateTable("pages", fields) })
	if err := Migrate(ctx, dump, install); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO _myapp_posts VALUES (1, 'saved')")
	Migration("02", func(m *Migrator) error { return m.CreateTable("post_params", fields) })
	if err := Migrate(ctx, dump, install); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dump)
	if err != nil || bytes.Contains(data, []byte("_myapp_posts")) || !bytes.Contains(data, []byte("post_params")) {
		t.Fatalf("unexpected schema after upgrade: %s, %v", data, err)
	}
}
