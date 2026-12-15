package db

import (
	"strings"
	"testing"
)

func createComments(m *Migrator) error {
	return m.CreateTable("comments", func(t *Table) {
		t.References("post").Null(false).ForeignKey(true)
	})
}

func TestForeignKeyOrder(t *testing.T) {
	for _, command := range []string{"Migrate", "Apply"} {
		for _, order := range []string{"same version", "later version"} {
			t.Run(command+"/"+order, func(t *testing.T) {
				ctx, d := t.Context(), migrationTarget(t)
				original := migrations
				defer func() { migrations = original }()
				run := func() error {
					if command == "Apply" {
						return Apply(ctx, d)
					}
					return Migrate(ctx, "")
				}
				Migration("01", func(m *Migrator) error {
					return m.CreateTable("authors", func(t *Table) {
						t.String("name").Null(false)
						t.References("author").Null(false).ForeignKey(true)
					})
				})
				if err := run(); err != nil {
					t.Fatal(err)
				}
				runSQL(t, d, "INSERT INTO authors (name, author_id) VALUES ('saved', 1)")
				posts := func(m *Migrator) error {
					return m.CreateTable("posts", func(t *Table) { t.String("title").Null(false) })
				}
				first, second := createComments, posts
				Migration("02", func(m *Migrator) error {
					if err := m.AddString("authors", "byline"); err != nil {
						return err
					}
					if err := first(m); err != nil {
						return err
					}
					if order == "same version" {
						return second(m)
					}
					return nil
				})
				if order == "later version" {
					Migration("03", func(m *Migrator) error { return second(m) })
				}
				err := run()
				if err == nil || !strings.Contains(err.Error(), "migration 02") || !strings.Contains(err.Error(), "posts") {
					t.Fatalf("expected missing posts in version 02, got %v", err)
				}
				var versions int
				if err := d.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&versions); err != nil || versions != 1 {
					t.Fatalf("expected only version 01, got %d versions, %v", versions, err)
				}
				first, second = posts, createComments
				for range 2 {
					if err := run(); err != nil {
						t.Fatal(err)
					}
				}
				runSQL(t, d, "INSERT INTO posts (title) SELECT name FROM authors WHERE name = 'saved' AND byline = ''", "INSERT INTO comments (post_id) VALUES (1)")
			})
		}
	}
}

func TestApplyForeignKeyTarget(t *testing.T) {
	for _, def := range []string{"other INTEGER PRIMARY KEY", "id INTEGER", "id INTEGER, other INTEGER, UNIQUE(id, other)"} {
		t.Run(def, func(t *testing.T) {
			d := isolated(t)
			runSQL(t, d, "CREATE TABLE posts ("+def+")")
			if err := apply(t.Context(), d, []migration{{"01", createComments}}); err == nil {
				t.Fatal("accepted invalid posts.id")
			}
		})
	}
}

func TestApplyRawForeignKey(t *testing.T) {
	d := isolated(t)
	runSQL(t, d, "CREATE TABLE posts (id BIGINT UNIQUE, legacy REAL)", "INSERT INTO posts (id) VALUES (8)")
	if err := apply(t.Context(), d, []migration{{"01", func(m *Migrator) error {
		return m.CreateTable("comments", func(t *Table) {
			t.References("post").ForeignKey(true)
			t.String("body")
		})
	}}}); err != nil {
		t.Fatal(err)
	}
	var count, id int
	if err := d.QueryRowContext(t.Context(), "SELECT count(*) FROM comments").Scan(&count); err != nil || count != 0 {
		t.Fatalf("expected empty comments after migration, got %d rows, %v", count, err)
	}
	if err := d.QueryRowContext(t.Context(), "INSERT INTO comments (post_id) VALUES (8) RETURNING id").Scan(&id); err != nil || id != 1 {
		t.Fatalf("expected first comment id 1, got %d, %v", id, err)
	}
	runSQL(t, d, "INSERT INTO comments (post_id) VALUES (NULL)")
}

func TestApplyCannotRecordIgnoredForeignKeyFailure(t *testing.T) {
	d := isolated(t)
	step := migration{"01", func(m *Migrator) error {
		_ = createComments(m)
		return nil
	}}
	if err := apply(t.Context(), d, []migration{step}); err == nil {
		t.Fatal("recorded a version with an invalid foreign key")
	}
}

// Older SQLite apps could have recorded the child before the parent.
// An upgrade must leave both versions and their data alone.
func TestRecordedForeignKeyOrder(t *testing.T) {
	ctx, d := t.Context(), migrationTarget(t)
	original := migrations
	defer func() { migrations = original }()
	runSQL(t, d,
		"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('01'), ('02')",
		"CREATE TABLE posts (id INTEGER PRIMARY KEY)",
		"CREATE TABLE comments (id INTEGER PRIMARY KEY, post_id BIGINT NOT NULL REFERENCES posts(id))",
		"INSERT INTO posts VALUES (7)",
		"INSERT INTO comments VALUES (1, 7)")
	Migration("01", createComments)
	Migration("02", func(m *Migrator) error { return m.CreateTable("posts", func(*Table) {}) })
	Migration("03", func(m *Migrator) error { return m.AddString("comments", "body") })
	if err := Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	var id int
	if err := d.QueryRowContext(ctx, "SELECT post_id FROM comments WHERE body = ''").Scan(&id); err != nil || id != 7 {
		t.Fatalf("expected original comment on post 7, got %d, %v", id, err)
	}
}

func TestMigrateParentKey(t *testing.T) {
	for _, tc := range []struct {
		def              string
		sqlite, postgres bool
	}{
		{"id INTEGER PRIMARY KEY", true, true},
		{"id BIGINT NOT NULL PRIMARY KEY", true, true},
		{"id BIGINT PRIMARY KEY", false, true}, // SQLite allows NULL.
		{"id INTEGER PRIMARY KEY DESC", false, false},
		{"id TEXT PRIMARY KEY", false, false},
		{"id BIGINT UNIQUE", false, false},
		{"id BIGINT NOT NULL UNIQUE", false, false},
		{"id INTEGER NOT NULL UNIQUE, part TEXT, PRIMARY KEY (id, part)", false, false},
		{"id INTEGER PRIMARY KEY REFERENCES authors(id)", false, false},
		{`"ID" INTEGER PRIMARY KEY`, false, false},
	} {
		t.Run(tc.def, func(t *testing.T) {
			ctx, d := t.Context(), migrationTarget(t)
			valid := tc.sqlite
			if d.IsPostgres() {
				if strings.HasSuffix(tc.def, " DESC") {
					t.Skip("SQLite descending key")
				}
				valid = tc.postgres
			}
			original := migrations
			defer func() { migrations = original }()
			runSQL(t, d,
				"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
				"INSERT INTO tram_migrations VALUES ('01')",
				"CREATE TABLE authors (id INTEGER PRIMARY KEY)",
				"CREATE TABLE posts (legacy REAL, "+tc.def+")")
			Migration("01", alreadyApplied)
			addReference := true
			Migration("02", func(m *Migrator) error {
				if err := m.AddString("posts", "byline"); err != nil {
					return err
				}
				return m.CreateTable("comments", func(t *Table) {
					if addReference {
						t.References("post").Null(false).ForeignKey(true)
					}
					t.Text("body").Null(false)
				})
			})
			err := Migrate(ctx, "")
			if valid {
				if err != nil {
					t.Fatal(err)
				}
				runSQL(t, d, "INSERT INTO posts (id) VALUES (7)", "INSERT INTO comments (post_id, body) VALUES (7, 'saved')")
				return
			}
			if err == nil || !strings.Contains(err.Error(), "migration 02") {
				t.Fatalf("expected incompatible parent key, got %v", err)
			}
			if !d.IsPostgres() && (!strings.Contains(err.Error(), "comments.post_id") || !strings.Contains(err.Error(), "posts.id")) {
				t.Fatalf("expected both ends of the reference, got %v", err)
			}
			var versions int
			if err := d.QueryRowContext(ctx, "SELECT count(*) FROM tram_migrations").Scan(&versions); err != nil || versions != 1 {
				t.Fatalf("expected only version 01, got %d versions, %v", versions, err)
			}
			addReference = false
			for range 2 {
				if err := Migrate(ctx, ""); err != nil {
					t.Fatal(err)
				}
			}
			runSQL(t, d, "INSERT INTO comments (body) VALUES ('saved')")
		})
	}
}

func TestMigrateMultipleReferences(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	ctx, d := t.Context(), isolated(t)
	// The legacy fields collide in Go. A link adds no method to posts.
	runSQL(t, d,
		"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
		"INSERT INTO tram_migrations VALUES ('01')",
		"CREATE TABLE posts (id INTEGER PRIMARY KEY, item_id TEXT, item_i_d TEXT)",
		"CREATE TABLE sources (id INTEGER PRIMARY KEY)",
		"CREATE TABLE drafts (id INTEGER NOT NULL UNIQUE)")
	Migration("01", alreadyApplied)
	var refs [2]string
	Migration("02", func(m *Migrator) error {
		return m.CreateTable("citations", func(t *Table) {
			for _, key := range refs {
				t.References(key).Null(false).ForeignKey(true)
			}
		})
	})
	for _, refs = range [][2]string{{"draft", "post"}, {"post", "draft"}} {
		if err := d.Migrate(ctx); err == nil || !strings.Contains(err.Error(), "drafts.id") {
			t.Fatalf("expected an invalid parent key for %v, got %v", refs, err)
		}
		checkVersions(t, d, []string{"01"})
	}
	refs = [2]string{"source", "post"}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	checkVersions(t, d, []string{"01", "02"})
}
