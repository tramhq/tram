package db

import (
	"database/sql"
	"fmt"
	"strings"
)

// NoIDReuse applies Table.NoIDReuse to an existing Tram table. SQLite
// rebuilds the table and starts the counter at the largest surviving ID.
// IDs deleted before this migration cannot be recovered.
//
// Each incoming SQLite foreign key must explicitly reference id from a
// single INTEGER or BIGINT column. Self-references are unsupported.
// Updates require NO ACTION and deletes require NO ACTION or RESTRICT.
// Run this in its own migration version because rebuilding a parent
// defers foreign key checks until the version commits.
func (m *Migrator) NoIDReuse(table string) error {
	if m.failed != nil {
		return m.failed
	}
	var err error
	switch {
	case !identifier.MatchString(table):
		err = fmt.Errorf("invalid table name %q", table)
	case m.postgres:
		err = m.checkIdentity(table)
	default:
		err = m.rebuildWithCounter(table)
	}
	if err != nil {
		m.failed = fmt.Errorf("NoIDReuse(%q): %w", table, err)
	}
	return m.failed
}

// The identity already has a counter. Never reset it to MAX(id).
func (m *Migrator) checkIdentity(table string) error {
	const query = `SELECT s.seqcache FROM pg_catalog.pg_class t
		JOIN pg_catalog.pg_namespace n ON n.oid = t.relnamespace
		JOIN pg_catalog.pg_attribute a ON a.attrelid = t.oid
		JOIN pg_catalog.pg_constraint p ON p.conrelid = t.oid AND p.contype = 'p'
		JOIN pg_catalog.pg_depend d ON d.refobjid = t.oid AND d.refobjsubid = a.attnum
		JOIN pg_catalog.pg_sequence s ON s.seqrelid = d.objid
		WHERE n.nspname = current_schema() AND t.relname = $1 AND t.relkind = 'r' AND t.relpersistence = 'p'
		  AND pg_table_is_visible(t.oid) AND a.attname = 'id' AND a.attidentity = 'a'
		  AND a.atttypid = 'pg_catalog.int8'::regtype AND p.conkey = ARRAY[a.attnum]
		  AND d.classid = 'pg_catalog.pg_class'::regclass AND d.refclassid = d.classid
		  AND d.deptype = 'i' AND s.seqmin > 0 AND s.seqincrement = 1 AND NOT s.seqcycle`
	var cache int64
	err := m.tx.QueryRowContext(m.ctx, query, table).Scan(&cache)
	if err == sql.ErrNoRows {
		return fmt.Errorf("expected Tram's positive, increasing bigint identity primary key")
	}
	if err != nil {
		return err
	}
	// A connection can still hold smaller IDs from its reserved block
	// after another connection commits and deletes a larger ID.
	if cache != 1 {
		return fmt.Errorf("set the identity sequence to CACHE 1 and reconnect all writers before retrying")
	}
	return nil
}

const idStage = `main."_tram_no_id_reuse"`

func (m *Migrator) rebuildWithCounter(table string) error {
	// Change only CreateTable's exact key declaration. Retain the rest of
	// SQLite's definition, including checks, defaults and outgoing keys.
	const definition = `SELECT sql FROM main.sqlite_schema WHERE type = 'table' AND name = $1`
	var ddl string
	if err := m.tx.QueryRowContext(m.ctx, definition, table).Scan(&ddl); err != nil {
		return err
	}
	const key = " (id INTEGER PRIMARY KEY"
	tail, ok := strings.CutPrefix(ddl, `CREATE TABLE "`+table+`"`+key)
	tail, already := strings.CutPrefix(tail, " AUTOINCREMENT")
	if !ok || (tail != ")" && !strings.HasPrefix(tail, `, "`)) ||
		!strings.HasSuffix(tail, ")") || strings.Contains(tail, ";") {
		return fmt.Errorf("expected a table created by Tram with id INTEGER PRIMARY KEY")
	}
	if already {
		return nil
	}

	if err := m.checkRebuild(table); err != nil {
		return err
	}

	children, err := m.childKeys(table)
	if err != nil {
		return err
	}

	// Only replay SQLite's own DDL for objects dropped with the table.
	// Copy first, so the existing rows do not fire the insert triggers.
	const objects = `SELECT sql FROM main.sqlite_schema
		WHERE tbl_name = $1 COLLATE NOCASE AND type IN ('index', 'trigger') AND sql IS NOT NULL
		ORDER BY rowid`
	rows, err := m.tx.QueryContext(m.ctx, objects, table)
	if err != nil {
		return err
	}
	restore, err := Collect(rows, func(row Scanner) (string, error) {
		var stmt string
		err := row.Scan(&stmt)
		return stmt, err
	})
	if err != nil {
		return err
	}
	original := `main."` + table + `"`
	def := key + " AUTOINCREMENT" + tail
	if _, err := m.tx.ExecContext(m.ctx, "CREATE TABLE "+idStage+def); err != nil {
		return err
	}
	if err := m.copyRows(original, idStage); err != nil {
		return err
	}

	if len(children) == 0 {
		if _, err := m.tx.ExecContext(m.ctx, "DROP TABLE "+original); err != nil {
			return err
		}
		if _, err := m.tx.ExecContext(m.ctx, `ALTER TABLE `+idStage+` RENAME TO "`+table+`"`); err != nil {
			return err
		}
	} else if err := m.refillParent(original, def, children); err != nil {
		return err
	}
	for _, stmt := range restore {
		if _, err := m.tx.ExecContext(m.ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func (m *Migrator) copyRows(from, to string) error {
	stmt := "INSERT OR ABORT INTO " + to + " SELECT * FROM " + from
	if from == idStage {
		// ORDER BY prevents SQLite's direct transfer between identical tables.
		// Each reinserted parent must settle its deferred foreign key violations.
		stmt += " ORDER BY id"
	}
	if _, err := m.tx.ExecContext(m.ctx, stmt); err != nil {
		return err
	}
	var copied bool
	counts := "SELECT (SELECT count(*) FROM " + to + ") = (SELECT count(*) FROM " + from + ")"
	if err := m.tx.QueryRowContext(m.ctx, counts).Scan(&copied); err != nil {
		return err
	}
	if !copied {
		return fmt.Errorf("incomplete copy during rebuild")
	}
	return nil
}

func (m *Migrator) checkRebuild(table string) error {
	// DROP TABLE runs an implicit DELETE with foreign key actions, even
	// with no explicit DELETE in this migration. Never turn enforcement off.
	// A table named pragma_foreign_keys can shadow the table-valued form.
	var enforced bool
	if err := m.tx.QueryRowContext(m.ctx, "PRAGMA foreign_keys").Scan(&enforced); err != nil {
		return err
	}
	if !enforced {
		return fmt.Errorf("rebuilding requires foreign key enforcement")
	}
	// Check for shadowing before preparing any table-valued pragma.
	const conflicts = `SELECT name FROM temp.sqlite_schema
		UNION ALL SELECT name FROM main.sqlite_schema
		WHERE instr(lower(sql), '_tram_no_id_reuse')
		   OR lower(name) IN ('pragma_foreign_key_list','pragma_table_xinfo','pragma_index_list','pragma_index_xinfo')
		LIMIT 1`
	var name string
	err := m.tx.QueryRowContext(m.ctx, conflicts).Scan(&name)
	if err == nil {
		return fmt.Errorf("cannot rebuild with temporary or conflicting object %q", name)
	}
	if err != sql.ErrNoRows {
		return err
	}
	const columns = `SELECT EXISTS (SELECT 1 FROM pragma_table_xinfo($1, 'main') WHERE hidden <> 0)`
	var hidden bool
	if err := m.tx.QueryRowContext(m.ctx, columns, table).Scan(&hidden); err != nil {
		return err
	}
	if hidden {
		return fmt.Errorf("cannot rebuild a table with hidden or generated columns")
	}
	return nil
}

type childKey struct {
	table, column string
	indexed       bool
}

func (m *Migrator) childKeys(table string) ([]childKey, error) {
	// Deferral postpones enforcement, not CASCADE or SET actions. Inspect
	// every column of every incoming key, including mixed-case references.
	const query = `SELECT DISTINCT t.name, f."from",
		t.name <> $1 COLLATE NOCASE AND f.seq = 0 AND f."to" IS 'id' COLLATE NOCASE
		 AND f.on_delete IN ('NO ACTION','RESTRICT') AND f.on_update = 'NO ACTION'
		 AND EXISTS (SELECT 1 FROM pragma_table_xinfo(t.name,'main') c
		             WHERE c.name = f."from" COLLATE NOCASE AND c.hidden = 0
		               AND upper(c.type) IN ('INTEGER','BIGINT')),
		EXISTS (SELECT 1 FROM pragma_index_list(t.name,'main') i
		        JOIN pragma_index_xinfo(i.name,'main') k
		        WHERE NOT i.partial AND k.seqno = 0 AND k.name = f."from" COLLATE NOCASE
		          AND k.coll = 'BINARY' COLLATE NOCASE)
		FROM main.sqlite_schema t JOIN pragma_foreign_key_list(t.name,'main') f
		WHERE t.type = 'table' AND f."table" = $1 COLLATE NOCASE`
	rows, err := m.tx.QueryContext(m.ctx, query, table)
	if err != nil {
		return nil, err
	}
	return Collect(rows, func(row Scanner) (childKey, error) {
		var key childKey
		var safe bool
		if err := row.Scan(&key.table, &key.column, &safe, &key.indexed); err != nil {
			return key, err
		}
		if !safe || !identifier.MatchString(strings.TrimPrefix(key.table, "_")) || !identifier.MatchString(key.column) {
			return key, fmt.Errorf("cannot rebuild with foreign key from %q.%q", key.table, key.column)
		}
		return key, nil
	})
}

func (m *Migrator) checkForeignKeys() error {
	// Use the statement, so a table named pragma_foreign_key_check cannot hide a violation.
	rows, err := m.tx.QueryContext(m.ctx, "PRAGMA main.foreign_key_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		return fmt.Errorf("foreign key violation during rebuild")
	}
	return rows.Err()
}

func (m *Migrator) refillParent(original, def string, children []childKey) error {
	if err := m.checkForeignKeys(); err != nil {
		return err
	}
	// Otherwise each parent row can scan the entire child table twice.
	var cleanup []string
	for i, key := range children {
		if key.indexed {
			continue
		}
		name := fmt.Sprintf("main._tram_no_id_reuse_%d", i)
		stmt := `CREATE INDEX ` + name + ` ON "` + key.table + `" ("` + key.column + `" COLLATE BINARY)`
		if _, err := m.tx.ExecContext(m.ctx, stmt); err != nil {
			return err
		}
		cleanup = append(cleanup, "DROP INDEX "+name)
	}
	// Renaming the populated copy leaves SQLite's deferred violation
	// count outstanding even if foreign_key_check finds nothing. Reinsert
	// under the original name. Only COMMIT or ROLLBACK ends deferral.
	for _, stmt := range []string{"PRAGMA defer_foreign_keys = ON", "DROP TABLE " + original, "CREATE TABLE " + original + def} {
		if _, err := m.tx.ExecContext(m.ctx, stmt); err != nil {
			return err
		}
	}
	if err := m.copyRows(idStage, original); err != nil {
		return err
	}
	for _, stmt := range append(cleanup, "DROP TABLE "+idStage) {
		if _, err := m.tx.ExecContext(m.ctx, stmt); err != nil {
			return err
		}
	}
	return m.checkForeignKeys()
}
