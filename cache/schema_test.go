package cache

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

type revisionContext struct {
	context.Context
	executor db.Executor
}

func (c revisionContext) DB() db.Executor { return c.executor }

func revisionDB(t *testing.T) *db.Database {
	t.Helper()
	d, err := db.Open(t.Context(), testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.Apply(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "CREATE TABLE comments (post_id BIGINT, body TEXT)")
	return d
}

func revisionExec(t *testing.T, d db.Executor, stmt string) {
	t.Helper()
	if _, err := d.ExecContext(t.Context(), stmt); err != nil {
		t.Fatalf("%s: %v", stmt, err)
	}
}

func TestGroupRevisions(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	g := Group{Table: "comments", By: "post_id"}
	ctx := revisionContext{t.Context(), d}
	revisionExec(t, d, "INSERT INTO comments VALUES (1,'old')")
	install := func() {
		t.Helper()
		names, err := Schema(g)(ctx, d)
		if err != nil || strings.Join(names, ",") != "_tram_cache_entries,_tram_cache_revisions" {
			t.Fatalf("install: %v, %v", names, err)
		}
	}
	install()
	if _, err := (Group{Table: "comments", By: "other_id"}).revision(ctx, 1); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unregistered group: %v", err)
	}
	check := func(ctx db.Context, first, second int64) {
		t.Helper()
		for id, want := range map[int64]int64{1: first, 2: second} {
			if got, err := g.revision(ctx, id); err != nil || got != want {
				t.Fatalf("post %d revision = %d, %v, want %d", id, got, err, want)
			}
		}
	}
	check(ctx, 0, 0)
	revisionExec(t, d, "UPDATE comments SET body='changed'")
	check(ctx, 1, 0)
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	revisionExec(t, tx, "UPDATE comments SET post_id=2")
	check(revisionContext{ctx, tx}, 2, 1)
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	check(ctx, 1, 0)
	revisionExec(t, d, "UPDATE comments SET post_id=2")
	check(ctx, 2, 1)
	install()
	check(ctx, 2, 1)
	revisionExec(t, d, "DELETE FROM comments")
	check(ctx, 2, 2)
	revisionExec(t, d, "INSERT INTO comments VALUES (NULL,'none'),(-1,'negative'),(0,'zero'),(1,'new')")
	check(ctx, 3, 2)
	revisionExec(t, d, "UPDATE comments SET post_id=2 WHERE post_id IS NULL")
	check(ctx, 3, 3)
	revisionExec(t, d, "UPDATE comments SET post_id=NULL WHERE post_id=1")
	check(ctx, 4, 3)
	if !d.IsPostgres() {
		revisionExec(t, d, "INSERT INTO comments VALUES ('bad','text'),(1.5,'real')")
	}
	var total int
	if err := d.QueryRowContext(ctx, "SELECT count(*) FROM _tram_cache_revisions").Scan(&total); err != nil || total != 2 {
		t.Fatalf("got %d rows, want 2: %v", total, err)
	}
}

func TestGroupSchemaErrors(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	g := Group{"comments", "post_id"}
	for _, bad := range []Group{
		{"comments", "body"}, {"missing", "post_id"}, {"comments", "bad"},
		{"Comments", "post_id"}, {"comments", "POST_ID"}, {"comments", "post_id'"},
		{"comments;", "post_id"}, {strings.Repeat("a", 64), "post_id"},
	} {
		if _, err := Schema(g, bad)(t.Context(), d); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	revisionExec(t, d, "CREATE TABLE _tram_cache_entries (id INTEGER)")
	if _, err := Schema(g)(t.Context(), d); err == nil {
		t.Fatal("claimed an app table")
	}
	revisionExec(t, d, "DROP TABLE _tram_cache_entries")
	if _, err := Schema(g)(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "DROP TABLE comments")
	revisionExec(t, d, "CREATE TABLE comments (post_id BIGINT)")
	if _, err := Schema(g)(t.Context(), d); err == nil {
		t.Fatal("accepted missing triggers")
	}
}

func TestIndependentGroups(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	ctx := revisionContext{t.Context(), d}
	// Names that differ only in the last byte must not share a trigger.
	prefix := strings.Repeat("a", 62)
	first := Group{"comments", prefix + "x"}
	second := Group{"comments", prefix + "y"}
	for _, g := range []Group{first, second} {
		revisionExec(t, d, "ALTER TABLE comments ADD COLUMN "+g.By+" BIGINT")
		if _, err := Schema(g)(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	revisionExec(t, d, "INSERT INTO comments ("+first.By+","+second.By+") VALUES (1,2)")
	for _, test := range []struct {
		group    Group
		id, want int64
	}{{first, 1, 1}, {first, 2, 0}, {second, 1, 0}, {second, 2, 1}} {
		if got, err := test.group.revision(ctx, test.id); err != nil || got != test.want {
			t.Errorf("revision of %v for %d = %d, %v, want %d", test.group, test.id, got, err, test.want)
		}
	}
	revisionExec(t, d, "DROP TABLE _tram_cache_entries")
	if _, err := Schema(first, second)(ctx, d); err == nil {
		t.Fatal("accepted missing cache table")
	}
}

func TestGroupUpsert(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	ctx := revisionContext{t.Context(), d}
	g := Group{"comments", "post_id"}
	revisionExec(t, d, "CREATE UNIQUE INDEX comment_body ON comments (body)")
	revisionExec(t, d, "INSERT INTO comments VALUES (1,'move')")
	if _, err := Schema(g)(ctx, d); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "INSERT INTO comments VALUES (3,'move') ON CONFLICT (body) DO NOTHING")
	revisionExec(t, d, "INSERT INTO comments VALUES (2,'move') ON CONFLICT (body) DO UPDATE SET post_id=excluded.post_id")
	for id, want := range map[int64]int64{1: 1, 2: 1, 3: 0} {
		if got, err := g.revision(ctx, id); err != nil || got != want {
			t.Errorf("post %d revision = %d, %v, want %d", id, got, err, want)
		}
	}
}

func TestGroupTruncate(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	if !d.IsPostgres() {
		t.Skip("PostgreSQL TRUNCATE")
	}
	ctx := revisionContext{t.Context(), d}
	g := Group{"comments", "post_id"}
	revisionExec(t, d, "INSERT INTO comments VALUES (1,'old'), (1,'another'), (NULL,'none')")
	if _, err := Schema(g)(ctx, d); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "INSERT INTO comments VALUES (2,'new')")
	tx, err := d.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "TRUNCATE comments"); err == nil || !strings.Contains(err.Error(), "READ COMMITTED") {
		t.Fatalf("expected rejection of a stale snapshot, got %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "TRUNCATE comments")
	for id, want := range map[int64]int64{1: 1, 2: 2, 3: 0} {
		if got, err := g.revision(ctx, id); err != nil || got != want {
			t.Errorf("post %d revision = %d, %v, want %d", id, got, err, want)
		}
	}
}

func TestGroupFunctionDrift(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	if !d.IsPostgres() {
		t.Skip("PostgreSQL trigger function")
	}
	g := Group{"comments", "post_id"}
	if _, err := Schema(g)(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	var name, schema string
	if err := d.QueryRowContext(t.Context(), `SELECT quote_ident(tgname), quote_ident(current_schema())
		FROM pg_trigger WHERE tgrelid='comments'::regclass AND tgtype=29`).Scan(&name, &schema); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "CREATE OR REPLACE FUNCTION "+name+"() RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, "+schema+", pg_temp AS $$ BEGIN RETURN NULL; END; $$")
	if _, err := Schema(g)(t.Context(), d); err == nil {
		t.Fatal("accepted a no-op trigger function")
	}
}

func checkCacheRollback(t *testing.T, d *db.Database) {
	t.Helper()
	var clean bool
	err := d.QueryRowContext(t.Context(), `SELECT NOT EXISTS (SELECT FROM tram_migrations)
		AND to_regclass('_tram_cache_entries') IS NULL
		AND to_regclass('_tram_cache_revisions') IS NULL`).Scan(&clean)
	if err != nil || !clean {
		t.Errorf("expected rollback of cache tables and markers, got %v, %v", clean, err)
	}
}

func TestGroupPostgresParents(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	if !d.IsPostgres() {
		t.Skip("PostgreSQL inheritance and partitioning")
	}
	ctx := revisionContext{t.Context(), d}
	g := Group{"comments", "post_id"}
	reject := func(group Group, reason string) {
		t.Helper()
		_, err := Schema(group)(ctx, d)
		if err == nil || !strings.Contains(err.Error(), group.name()) || !strings.Contains(err.Error(), reason) {
			t.Errorf("expected %s error for %s, got %v", reason, group.name(), err)
		}
	}

	revisionExec(t, d, "CREATE TABLE archive () INHERITS (comments)")
	reject(g, "inheritance")
	checkCacheRollback(t, d)
	// A past child can leave pg_class.relhassubclass set.
	revisionExec(t, d, "ALTER TABLE archive NO INHERIT comments")
	if _, err := Schema(g)(ctx, d); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "ALTER TABLE archive INHERIT comments")
	reject(g, "inheritance")
	revisionExec(t, d, "ALTER TABLE archive NO INHERIT comments")
	if _, err := Schema(g)(ctx, d); err != nil {
		t.Fatal(err)
	}

	root := Group{"replies", "post_id"}
	revisionExec(t, d, "CREATE TABLE replies (post_id BIGINT) PARTITION BY LIST (post_id)")
	reject(root, "partition")
	revisionExec(t, d, "CREATE TABLE recent PARTITION OF replies DEFAULT")
	reject(root, "partition")
	// A group reading the leaf alone can track its own changes.
	leaf := Group{"recent", "post_id"}
	if _, err := Schema(leaf)(ctx, d); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "INSERT INTO replies VALUES (1)")
	revisionExec(t, d, "TRUNCATE replies")
	if got, err := leaf.revision(ctx, 1); err != nil || got != 2 {
		t.Fatalf("leaf revision = %d, %v, want 2", got, err)
	}

	revisionExec(t, d, "CREATE TABLE old_revisions () INHERITS (_tram_cache_revisions)")
	_, err := Schema(g)(ctx, d)
	if err == nil || !strings.Contains(err.Error(), "_tram_cache_revisions") || !strings.Contains(err.Error(), "reads") {
		t.Fatalf("expected a warning about reading child revisions, got %v", err)
	}
}

// An UPDATE issued on an inheritance parent fires row triggers on the
// affected leaf. A statement trigger on the leaf alone misses the move.
func TestGroupPostgresInheritanceLeaf(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	if !d.IsPostgres() {
		t.Skip("PostgreSQL inheritance")
	}
	revisionExec(t, d, "CREATE TABLE archive () INHERITS (comments)")
	revisionExec(t, d, "INSERT INTO archive VALUES (1,'original')")
	leaf := Group{"archive", "post_id"}
	ctx := revisionContext{t.Context(), d}
	if _, err := Schema(leaf)(ctx, d); err != nil {
		t.Fatal(err)
	}
	check := func(c db.Context, post, revision int64) {
		t.Helper()
		var id int64
		if err := c.DB().QueryRowContext(c, "SELECT post_id FROM archive").Scan(&id); err != nil || id != post {
			t.Fatalf("leaf post = %d, %v, want %d", id, err, post)
		}
		for _, parent := range []int64{1, 2} {
			if got, err := leaf.revision(c, parent); err != nil || got != revision {
				t.Fatalf("post %d revision = %d, %v, want %d", parent, got, err, revision)
			}
		}
	}
	const move = "UPDATE comments SET post_id=2 WHERE post_id=1"
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	revisionExec(t, tx, move)
	check(revisionContext{ctx, tx}, 2, 1)
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	check(ctx, 1, 0)
	revisionExec(t, d, move)
	check(ctx, 2, 1)
}

func TestGroupPostgresPersistence(t *testing.T) {
	t.Parallel()
	d := revisionDB(t)
	if !d.IsPostgres() {
		t.Skip("PostgreSQL unlogged tables")
	}
	ctx := revisionContext{t.Context(), d}
	g := Group{"comments", "post_id"}
	reject := func(name string) {
		t.Helper()
		_, err := Schema(g)(ctx, d)
		if err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "logged") {
			t.Errorf("expected logged table error for %s, got %v", name, err)
		}
	}

	revisionExec(t, d, "ALTER TABLE comments SET UNLOGGED")
	reject(g.name())
	checkCacheRollback(t, d)
	revisionExec(t, d, "ALTER TABLE comments SET LOGGED")
	if _, err := Schema(g)(ctx, d); err != nil {
		t.Fatal(err)
	}
	revisionExec(t, d, "INSERT INTO comments VALUES (1, 'existing')")
	revisionExec(t, d, "ALTER TABLE comments SET UNLOGGED")
	reject(g.name())
	revisionExec(t, d, "ALTER TABLE comments SET LOGGED")
	revisionExec(t, d, "ALTER TABLE _tram_cache_revisions SET UNLOGGED")
	reject("_tram_cache_revisions")
	revisionExec(t, d, "ALTER TABLE _tram_cache_revisions SET LOGGED")
	if _, err := Schema(g)(ctx, d); err != nil {
		t.Fatal(err)
	}
	if got, err := g.revision(ctx, 1); err != nil || got != 1 {
		t.Fatalf("existing revision = %d, %v, want 1", got, err)
	}
}
