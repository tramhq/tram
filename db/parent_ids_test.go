package db

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestUpgradeParentIDs(t *testing.T) {
	t.Parallel()
	ctx, d := t.Context(), isolated(t)
	if d.IsPostgres() {
		t.Skip("SQLite parent rebuild")
	}
	runSQL(t, d,
		`CREATE TABLE "posts" (id INTEGER PRIMARY KEY, "title" TEXT NOT NULL)`,
		"CREATE UNIQUE INDEX by_title ON posts(title)",
		"INSERT INTO posts VALUES (7,'old'),(21,'latest')",
		"CREATE TABLE replies(id INTEGER PRIMARY KEY, post_id BIGINT REFERENCES PoStS(id))",
		"INSERT INTO replies VALUES(11,7),(12,21)",
		"CREATE INDEX partial_replies ON replies(post_id) WHERE id=11",
		"CREATE TABLE _files(post_id BIGINT REFERENCES posts(id) ON DELETE RESTRICT, field TEXT, PRIMARY KEY(post_id,field))",
		"INSERT INTO _files VALUES(7,'story.txt')",
		"CREATE TABLE audit(title TEXT)",
		"CREATE TRIGGER track AFTER INSERT ON posts BEGIN INSERT INTO audit VALUES(new.title); END")

	check := func(upgraded bool) {
		t.Helper()
		const query = `SELECT
			EXISTS (SELECT 1 FROM posts JOIN _files ON post_id=id WHERE title='old' AND id=7 AND field='story.txt')
			AND (SELECT count(*) FROM replies WHERE (id,post_id) IN ((11,7),(12,21))) = 2
			AND EXISTS (SELECT 1 FROM posts WHERE id=21 AND title='latest')
			AND NOT EXISTS (SELECT 1 FROM audit)
			AND NOT EXISTS (SELECT 1 FROM sqlite_schema WHERE name GLOB '_tram_no_id_reuse*')
			AND (SELECT foreign_keys FROM pragma_foreign_keys)
			AND NOT (SELECT defer_foreign_keys FROM pragma_defer_foreign_keys)
			AND NOT EXISTS (SELECT 1 FROM pragma_foreign_key_check),
			EXISTS (SELECT 1 FROM tram_migrations WHERE version='01'),
			EXISTS (SELECT 1 FROM sqlite_schema WHERE name='posts' AND sql LIKE '%AUTOINCREMENT%')`
		var intact, recorded, counter bool
		err := d.QueryRowContext(ctx, query).Scan(&intact, &recorded, &counter)
		if err != nil || !intact || recorded != upgraded || counter != upgraded {
			t.Fatalf("intact=%v recorded=%v counter=%v after upgrade=%v: %v", intact, recorded, counter, upgraded, err)
		}
	}
	// A failed deferred check at COMMIT must roll back both the rebuild
	// and its version, and leave the pooled connection ready for a retry.
	step := migration{"01", func(m *Migrator) error {
		if err := m.NoIDReuse("posts"); err != nil {
			return err
		}
		if _, err := m.tx.ExecContext(ctx, "INSERT INTO replies VALUES(13,99)"); err != nil {
			t.Fatalf("expected deferred check, insert failed early: %v", err)
		}
		return nil
	}}
	if err := apply(ctx, d, []migration{step}); err == nil || !strings.Contains(err.Error(), "FOREIGN KEY") {
		t.Fatalf("expected foreign key failure at commit: %v", err)
	}
	check(false)
	step.up = func(m *Migrator) error { return m.NoIDReuse("posts") }
	if err := apply(ctx, d, []migration{step}); err != nil {
		t.Fatal(err)
	}
	check(true)
	for _, stmt := range []string{"DELETE FROM posts WHERE id=21", "INSERT INTO posts(title) VALUES('old')"} {
		if _, err := d.ExecContext(ctx, stmt); err == nil {
			t.Fatalf("accepted %s", stmt)
		}
	}
	runSQL(t, d, "DELETE FROM replies", "DELETE FROM posts WHERE id=21", "INSERT INTO posts(title) VALUES('new')")
	if _, err := d.ExecContext(ctx, "DELETE FROM posts WHERE id=7"); err == nil {
		t.Fatal("lost restricting key")
	}
	var id int
	if err := d.QueryRowContext(ctx, "SELECT id FROM posts JOIN audit USING(title) WHERE title='new'").Scan(&id); err != nil || id != 22 {
		t.Fatalf("trigger or counter lost, got %d: %v", id, err)
	}
}

func TestUnsafeParentIDs(t *testing.T) {
	t.Parallel()
	ctx, d := t.Context(), isolated(t)
	if d.IsPostgres() {
		t.Skip("SQLite parent rebuild")
	}
	runSQL(t, d, `CREATE TABLE "posts" (id INTEGER PRIMARY KEY, "other" INTEGER UNIQUE, UNIQUE(id,other))`,
		"INSERT INTO posts VALUES (7,7)")
	step := migration{"01", func(m *Migrator) error { _ = m.NoIDReuse("posts"); return nil }}
	for _, key := range []string{
		"p BIGINT REFERENCES PoStS(id) ON DELETE SET NULL",
		"p BIGINT DEFAULT 7 REFERENCES posts(id) ON DELETE SET DEFAULT",
		"p BIGINT REFERENCES posts(id) ON UPDATE CASCADE",
		"p BIGINT REFERENCES posts(other)",
		"p BIGINT REFERENCES posts",
		"p BIGINT,q BIGINT DEFAULT 7,FOREIGN KEY(p,q) REFERENCES posts(id,other)",
		"p TEXT REFERENCES posts(id)",
		"p BIGINT REFERENCES posts(id) REFERENCES PoStS(id) ON DELETE CASCADE",
	} {
		runSQL(t, d, "CREATE TABLE child("+key+")", "INSERT INTO child(p) VALUES(7)")
		if err := apply(ctx, d, []migration{step}); err == nil || !strings.Contains(err.Error(), "foreign key") {
			t.Fatalf("expected refusal of %s: %v", key, err)
		}
		var ok bool
		if err := d.QueryRowContext(ctx, "SELECT p=7 AND NOT EXISTS(SELECT 1 FROM tram_migrations) FROM child").Scan(&ok); err != nil || !ok {
			t.Fatalf("changed rows or history with %s: %v", key, err)
		}
		runSQL(t, d, "DROP TABLE child")
	}
	// A table can shadow the table-valued form of the pragma.
	runSQL(t, d, "CREATE TABLE pragma_foreign_key_check(dummy INTEGER)", "CREATE TABLE child(p BIGINT REFERENCES posts(id) DEFERRABLE INITIALLY DEFERRED)")
	broken := migration{"01", func(m *Migrator) error {
		if _, err := m.tx.ExecContext(ctx, "INSERT INTO child VALUES (99)"); err != nil {
			return err
		}
		_ = m.NoIDReuse("posts")
		return nil
	}}
	if err := apply(ctx, d, []migration{broken}); err == nil || !strings.Contains(err.Error(), "foreign key violation") {
		t.Fatalf("missed pre-existing violation: %v", err)
	}
	if err := apply(ctx, d, []migration{step}); err != nil {
		t.Fatal(err)
	}
}

func TestShadowedParentMetadata(t *testing.T) {
	t.Parallel()
	ctx, d := t.Context(), isolated(t)
	if d.IsPostgres() {
		t.Skip("SQLite parent rebuild")
	}
	runSQL(t, d, `CREATE TABLE "posts" (id INTEGER PRIMARY KEY)`, "INSERT INTO posts VALUES (7)",
		"CREATE TABLE replies(post_id BIGINT REFERENCES posts(id))", "INSERT INTO replies VALUES (7)",
		"CREATE TABLE pragma_table_xinfo(dummy INTEGER)")
	step := migration{"01", func(m *Migrator) error { return m.NoIDReuse("posts") }}
	err := apply(ctx, d, []migration{step})
	if err == nil || !strings.Contains(err.Error(), "conflicting") || !strings.Contains(err.Error(), "pragma_table_xinfo") {
		t.Fatalf("expected diagnostic naming the conflicting table: %v", err)
	}
	var intact bool
	const query = `SELECT NOT EXISTS (SELECT 1 FROM tram_migrations)
		AND EXISTS (SELECT 1 FROM posts JOIN replies ON id=post_id WHERE id=7)`
	if err := d.QueryRowContext(ctx, query).Scan(&intact); err != nil || !intact {
		t.Fatalf("changed history or lost rows: %v", err)
	}
}

// The reader-first index cannot look up bookmarks by post during the rebuild.
func BenchmarkUpgradeParentIDs(b *testing.B) {
	const seed = `
		CREATE TABLE tram_migrations(version TEXT PRIMARY KEY);
		CREATE TABLE "posts" (id INTEGER PRIMARY KEY);
		CREATE TABLE replies(id INTEGER PRIMARY KEY, post_id BIGINT REFERENCES posts(id));
		CREATE INDEX by_post ON replies(post_id,id);
		CREATE TABLE bookmarks(reader_id INTEGER, post_id BIGINT REFERENCES posts(id), UNIQUE(reader_id,post_id));
		WITH RECURSIVE ids(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM ids WHERE n < $1)
			INSERT INTO posts SELECT n FROM ids;
		INSERT INTO replies SELECT 2*id-1,id FROM posts;
		INSERT INTO replies SELECT 2*id,id FROM posts;
		INSERT INTO bookmarks SELECT id,id FROM posts`
	const verify = `SELECT
		(SELECT count(*) FROM posts p JOIN replies r ON r.post_id=p.id WHERE (r.id+1)/2=p.id) = 2*$1
		AND (SELECT count(*) FROM posts p JOIN bookmarks b ON b.post_id=p.id WHERE b.reader_id=p.id) = $1
		AND EXISTS (SELECT 1 FROM sqlite_sequence WHERE name='posts' AND seq=$1)
		AND NOT EXISTS (SELECT 1 FROM sqlite_schema WHERE name GLOB '_tram_no_id_reuse*')`
	steps := []migration{{"01", func(m *Migrator) error { return m.NoIDReuse("posts") }}}
	for _, n := range []int{1000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			ctx, path := b.Context(), filepath.Join(b.TempDir(), "blog.sqlite3")
			for b.Loop() {
				b.StopTimer()
				d, err := Open(ctx, path)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := d.ExecContext(ctx, seed, n); err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
				err = apply(ctx, d, steps)
				b.StopTimer()
				if err != nil {
					b.Fatal(err)
				}
				var ok bool
				if err := d.QueryRowContext(ctx, verify, n).Scan(&ok); err != nil || !ok {
					b.Fatalf("incorrect relationships, counter or staging objects: %v", err)
				}
				if err := d.Close(); err != nil {
					b.Fatal(err)
				}
				if err := os.Remove(path); err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
			}
		})
	}
}
