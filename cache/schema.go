package cache

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"regexp"

	"github.com/tramhq/tram/db"
)

// Group tracks changes to the rows of Table sharing a positive integer By
// value. For example, Group{Table: "comments", By: "post_id"} tracks replies
// separately for each post. Install the group with Schema during migration.
type Group struct {
	Table, By string
}

func (g Group) name() string    { return g.Table + "." + g.By }
func (g Group) version() string { return "tram:cache:" + g.name() + ":v1" }

// A registered group can have pre-existing rows but no writes since setup.
// No migration marker means we cannot trust even a cached empty list.
func (g Group) revision(ctx db.Context, id int64) (int64, error) {
	var revision int64
	err := ctx.DB().QueryRowContext(ctx, `
		SELECT COALESCE((SELECT revision FROM _tram_cache_revisions
		                 WHERE group_name = $1 AND parent_id = $2), 0)
		FROM tram_migrations WHERE version = $3`, g.name(), id, g.version()).Scan(&revision)
	return revision, err
}

// Schema installs the database cache and tracks writes in the same
// transaction as the changed rows. Pass it to db.Migrate.
//
// On PostgreSQL each tracked table and _tram_cache_revisions must be
// ordinary, logged tables without inheritance children. Crash recovery can
// empty an unlogged table without invalidating entries. A partition leaf can
// track its own rows. Schema checks the layout once for the revisions table
// and once per group. Keep it stable during migration and while
// serving. Rechecking after a schema change cannot repair stale entries.
func Schema(groups ...Group) db.SystemSchema {
	return func(ctx context.Context, d *db.Database) ([]string, error) {
		tx, err := d.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		if err := installTables(ctx, tx); err != nil {
			return nil, fmt.Errorf("cache: install tables: %w", err)
		}
		if d.IsPostgres() {
			if _, err := checkPostgresTable(ctx, tx, "_tram_cache_revisions"); err != nil {
				return nil, fmt.Errorf("cache: check _tram_cache_revisions: %w", err)
			}
		}
		for _, g := range groups {
			if err := g.install(ctx, tx, d.IsPostgres()); err != nil {
				return nil, fmt.Errorf("cache: install %q: %w", g.name(), err)
			}
		}
		return []string{"_tram_cache_entries", "_tram_cache_revisions"}, tx.Commit()
	}
}

// Only create objects after claiming their migration marker. A name already
// used by the app must fail the migration and roll back the marker.
func claim(ctx context.Context, tx *sql.Tx, version string) (bool, error) {
	result, err := tx.ExecContext(ctx, "INSERT INTO tram_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING", version)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n != 0, err
}

func installTables(ctx context.Context, tx *sql.Tx) error {
	fresh, err := claim(ctx, tx, "tram:cache:v1")
	if err != nil {
		return err
	}
	if fresh {
		if _, err := tx.ExecContext(ctx, `CREATE TABLE _tram_cache_entries (
			slot INTEGER PRIMARY KEY, cache_key TEXT NOT NULL,
			expires_at BIGINT NOT NULL, payload TEXT NOT NULL
		)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `CREATE TABLE _tram_cache_revisions (
			group_name TEXT NOT NULL, parent_id BIGINT NOT NULL, revision BIGINT NOT NULL,
			PRIMARY KEY (group_name, parent_id)
		)`); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `SELECT slot, cache_key, expires_at, payload, group_name, parent_id, revision
		FROM _tram_cache_entries CROSS JOIN _tram_cache_revisions WHERE false`)
	return err
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

const sqliteColumn = `SELECT EXISTS (
 SELECT 1 FROM sqlite_schema t JOIN pragma_table_info(t.name) c
 WHERE t.type='table' AND t.name=$1 AND c.name=$2 AND upper(c.type) IN ('BIGINT','INTEGER')
)`

const postgresColumn = `SELECT EXISTS (
 SELECT 1 FROM information_schema.columns
 WHERE table_schema=current_schema() AND table_name=$1 AND column_name=$2 AND data_type IN ('bigint','integer')
)`

func (g Group) install(ctx context.Context, tx *sql.Tx, postgres bool) error {
	if !identifier.MatchString(g.Table) || !identifier.MatchString(g.By) {
		return fmt.Errorf("expected lowercase Tram identifiers of at most 63 bytes")
	}
	query := sqliteColumn
	if postgres {
		query = postgresColumn
	}
	var valid bool
	if err := tx.QueryRowContext(ctx, query, g.Table, g.By).Scan(&valid); err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("expected an existing integer column")
	}
	fresh, err := claim(ctx, tx, g.version())
	if err != nil {
		return err
	}
	// PostgreSQL truncates names at 63 bytes. Hash the exact pair, keeping
	// room for SQLite's separate insert, update and delete triggers.
	sum := sha256.Sum256([]byte(g.name()))
	name := fmt.Sprintf("_tram_cache_%x", sum[:16])
	if postgres {
		return g.postgres(ctx, tx, name, fresh)
	}
	return g.sqlite(ctx, tx, name, fresh)
}

// All interpolated names are validated by install. Ordinary updates bump
// once. Moving a row must invalidate both the old list and the new list.
func (g Group) bump(id, condition string) string {
	return fmt.Sprintf(`
      INSERT INTO _tram_cache_revisions (group_name, parent_id, revision)
      SELECT '%s', %s, 1 WHERE %s > 0%s
      ON CONFLICT (group_name, parent_id)
      DO UPDATE SET revision = _tram_cache_revisions.revision + 1;`,
		g.name(), id, id, condition)
}

func (g Group) ids() (string, string) {
	return `OLD."` + g.By + `"`, `NEW."` + g.By + `"`
}

func (g Group) sqlite(ctx context.Context, tx *sql.Tx, name string, fresh bool) error {
	// SQLite accepts non-integer values even in a BIGINT column.
	oldID, newID := g.ids()
	add := g.bump(newID, " AND typeof("+newID+") = 'integer'")
	remove := g.bump(oldID, " AND typeof("+oldID+") = 'integer'")
	move := g.bump(oldID, " AND typeof("+oldID+") = 'integer' AND "+oldID+" IS NOT "+newID)
	for _, event := range []struct{ op, body string }{
		{"insert", add}, {"update", move + add}, {"delete", remove},
	} {
		trigger := name + "_" + event.op
		stmt := fmt.Sprintf(`CREATE TRIGGER %s AFTER %s ON "%s" FOR EACH ROW BEGIN%s END`, trigger, event.op, g.Table, event.body)
		if fresh {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				return err
			}
		} else {
			var installed string
			const check = `SELECT sql FROM sqlite_schema WHERE type = 'trigger' AND name = $1 AND tbl_name = $2`
			if err := tx.QueryRowContext(ctx, check, trigger, g.Table).Scan(&installed); err != nil {
				return fmt.Errorf("check %s trigger: %w", event.op, err)
			}
			if installed != stmt {
				return fmt.Errorf("unexpected %s trigger definition", event.op)
			}
		}
	}
	return nil
}

// Return the quoted schema for the trigger function's search path.
// A writer can have a different search path than the migration.
func checkPostgresTable(ctx context.Context, tx *sql.Tx, table string) (string, error) {
	const query = `SELECT quote_ident(n.nspname), c.relkind, c.relpersistence = 'p',
		EXISTS (SELECT FROM pg_catalog.pg_inherits WHERE inhparent = c.oid)
		FROM pg_catalog.pg_class c
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND c.relname = $1 AND pg_table_is_visible(c.oid)`
	var schema, kind string
	var logged, children bool
	err := tx.QueryRowContext(ctx, query, table).Scan(&schema, &kind, &logged, &children)
	switch {
	case err == sql.ErrNoRows:
		return "", fmt.Errorf("expected a visible table in the current schema")
	case err != nil:
		return "", err
	case kind == "p":
		return "", fmt.Errorf("cannot use a partitioned table because TRUNCATE can clear a partition independently")
	case kind != "r":
		return "", fmt.Errorf("expected an ordinary PostgreSQL table")
	case !logged:
		return "", fmt.Errorf("expected a logged table because crash recovery can empty an unlogged table")
	case children:
		return "", fmt.Errorf("cannot use an inheritance parent because reads can include rows from child tables")
	}
	return schema, nil
}

func (g Group) postgres(ctx context.Context, tx *sql.Tx, name string, fresh bool) error {
	schema, err := checkPostgresTable(ctx, tx, g.Table)
	if err != nil {
		return err
	}
	path := "pg_catalog, " + schema + ", pg_temp"
	oldID, newID := g.ids()
	// TRUNCATE skips row triggers. Read affected groups before the rows
	// disappear, including groups that predate installation. Reject a
	// filtered or old snapshot that could silently miss some of them.
	body := fmt.Sprintf(`
 BEGIN
   IF TG_OP = 'TRUNCATE' THEN
      IF row_security_active(TG_RELID) OR current_setting('transaction_isolation') IN ('repeatable read', 'serializable') THEN
         RAISE EXCEPTION 'cache: TRUNCATE requires all rows visible at READ COMMITTED';
      END IF;
      INSERT INTO _tram_cache_revisions (group_name, parent_id, revision)
      SELECT DISTINCT '%s', "%s", 1 FROM "%s" WHERE "%s" > 0
      ON CONFLICT (group_name, parent_id)
      DO UPDATE SET revision = _tram_cache_revisions.revision + 1;
      RETURN NULL;
   END IF;
   IF TG_OP = 'DELETE' OR (TG_OP = 'UPDATE' AND %s IS DISTINCT FROM %s) THEN%s
   END IF;
   IF TG_OP <> 'DELETE' THEN%s
   END IF;
   RETURN NULL;
 END;
 `, g.name(), g.By, g.Table, g.By, oldID, newID, g.bump(oldID, ""), g.bump(newID, ""))
	if !fresh {
		var valid bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS (
			SELECT 1 FROM pg_trigger t
			JOIN pg_class c ON c.oid=t.tgrelid
			JOIN pg_namespace n ON n.oid=c.relnamespace
			JOIN pg_proc p ON p.oid=t.tgfoid
			JOIN pg_trigger tr ON tr.tgrelid=c.oid AND tr.tgfoid=p.oid
			WHERE n.nspname=current_schema() AND c.relname=$1 AND t.tgname=$2
			  AND t.tgenabled IN ('O','A') AND p.pronamespace=n.oid AND p.proname=$2
			  AND NOT p.prosecdef AND p.prosrc=$3 AND p.proconfig=ARRAY[$4]::text[]
			  AND t.tgtype = 29 -- row (1), after (0), insert (4), delete (8), update (16)
			  AND t.tgqual IS NULL AND t.tgattr = ''::int2vector
			  AND tr.tgname=$5 AND tr.tgenabled IN ('O','A')
			  AND tr.tgtype = 34 -- statement (0), before (2), truncate (32)
		)`, g.Table, name, body, "search_path="+path, name+"_truncate").Scan(&valid)
		if err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("expected enabled revision triggers and original function")
		}
		return nil
	}
	function := fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger
 LANGUAGE plpgsql SET search_path = %s AS $$%s$$`, name, path, body)
	if _, err := tx.ExecContext(ctx, function); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`CREATE TRIGGER %[1]s AFTER INSERT OR UPDATE OR DELETE
 ON "%[2]s" FOR EACH ROW EXECUTE FUNCTION %[1]s()`, name, g.Table)); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, fmt.Sprintf(`CREATE TRIGGER %[1]s_truncate BEFORE TRUNCATE
 ON "%[2]s" FOR EACH STATEMENT EXECUTE FUNCTION %[1]s()`, name, g.Table))
	return err
}
