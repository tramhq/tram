package db

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	dumpformat "github.com/tramhq/tram/internal/schema"
)

func TestBooleanMigration(t *testing.T) {
	for _, start := range []string{"fresh", "upgrade"} {
		t.Run(start, func(t *testing.T) {
			t.Parallel()
			ctx, d := t.Context(), isolated(t)
			// SQLite can resolve TRUE and FALSE to columns instead of literals.
			create := migration{"01", func(m *Migrator) error {
				return m.CreateTable("posts", func(t *Table) {
					t.String("false").Null(false)
					t.Boolean("true").Null(false)
				})
			}}
			add := migration{"02", func(m *Migrator) error {
				return m.AddBoolean("posts", "replies_closed")
			}}
			const oldInsert = `INSERT INTO posts ("false", "true") VALUES ($1, $2)`
			labels := []string{"old writer"}
			if start == "upgrade" {
				labels = append(labels, "existing")
				if err := applySteps(ctx, d, []migration{create}, nil, true); err != nil {
					t.Fatal(err)
				}
				if _, err := d.ExecContext(ctx, oldInsert, "existing", true); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				if err := applySteps(ctx, d, []migration{create, add}, nil, true); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := d.ExecContext(ctx, oldInsert, "old writer", true); err != nil {
				t.Fatal(err)
			}
			for _, label := range labels {
				var required, closed bool
				err := d.QueryRowContext(ctx, `SELECT "true", replies_closed FROM posts WHERE "false" = $1`, label).Scan(&required, &closed)
				if err != nil || !required || closed {
					t.Fatalf("%s: expected true and false, got %v and %v, %v", label, required, closed, err)
				}
			}
			for _, value := range []bool{true, false} {
				var got bool
				err := d.QueryRowContext(ctx, `UPDATE posts SET replies_closed = $1 WHERE "false" = 'old writer' RETURNING replies_closed`, value).Scan(&got)
				if err != nil || got != value {
					t.Fatalf("wrote %v, got %v, %v", value, got, err)
				}
			}
			for _, stmt := range []string{
				`INSERT INTO posts ("false") VALUES ('missing')`,
				`UPDATE posts SET "true" = 2`,
				`UPDATE posts SET replies_closed = -1`,
				`UPDATE posts SET replies_closed = 'maybe'`,
				`UPDATE posts SET replies_closed = NULL`,
			} {
				if _, err := d.ExecContext(ctx, stmt); err == nil {
					t.Errorf("accepted %s", stmt)
				}
			}

			data, err := schema(ctx, d)
			if err != nil {
				t.Fatal(err)
			}
			var tables map[string][]dumpformat.Column
			if err := json.Unmarshal(data, &tables); err != nil {
				t.Fatal(err)
			}
			want := []dumpformat.Column{
				{Name: "id", Type: "integer", PrimaryKey: true},
				{Name: "false", Type: "text"},
				{Name: "true", Type: "boolean"},
				{Name: "replies_closed", Type: "boolean", Default: "false"},
			}
			if !slices.Equal(tables["posts"], want) {
				t.Fatalf("unexpected boolean columns: %s", data)
			}
		})
	}
}

func TestBooleanMigrationRetry(t *testing.T) {
	t.Parallel()
	ctx, d := t.Context(), isolated(t)
	create := migration{"01", func(m *Migrator) error {
		return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
	}}
	if err := applySteps(ctx, d, []migration{create}, nil, true); err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, "INSERT INTO posts (title) VALUES ('saved')")
	add := migration{"02", func(m *Migrator) error { return m.AddBoolean("posts", "replies_closed") }}
	reject := func(up func(*Migrator) error, reason string) {
		t.Helper()
		broken := migration{"02", func(m *Migrator) error {
			if err := add.up(m); err != nil {
				return err
			}
			return up(m)
		}}
		err := applySteps(ctx, d, []migration{create, broken}, nil, true)
		if err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("expected %q, got %v", reason, err)
		}
		var versions int
		if err := d.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&versions); err != nil || versions != 1 {
			t.Fatalf("expected only version 01, got %d versions, %v", versions, err)
		}
	}
	reject(func(m *Migrator) error { return m.AddBoolean(`posts"`, "hidden") }, "invalid table")
	reject(func(m *Migrator) error { return m.AddBoolean("posts", `hidden"`) }, "invalid boolean column")
	for _, name := range []string{"id", "owner_id", "owner_i_d", "validate", "bad__name", "closed'", strings.Repeat("x", 64)} {
		reject(func(m *Migrator) error { return m.AddBoolean("posts", name) }, name)
		reject(func(m *Migrator) error {
			return m.CreateTable("notes", func(t *Table) { t.Boolean(name).Null(false) })
		}, name)
	}
	reject(func(m *Migrator) error {
		return m.CreateTable("notes", func(t *Table) { t.Boolean("hidden") })
	}, "Null(false)")
	reject(func(m *Migrator) error {
		return m.addColumn("posts", "hidden", "BOOLEAN NOT NULL DEFAULT TRUE")
	}, "unsupported column type or default")
	if err := applySteps(ctx, d, []migration{create, add}, nil, true); err != nil {
		t.Fatal(err)
	}
	var closed bool
	if err := d.QueryRowContext(ctx, "SELECT replies_closed FROM posts WHERE title = 'saved'").Scan(&closed); err != nil || closed {
		t.Fatalf("saved post after retry: closed = %v, %v", closed, err)
	}
}
