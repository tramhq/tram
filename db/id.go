package db

import (
	"database/sql"
	"fmt"
	"strings"
)

// NoIDReuse applies Table.NoIDReuse to an existing Tram table. SQLite
// rebuilds the table and starts the counter at the largest surviving ID.
// IDs deleted before this migration cannot be recovered. SQLite tables
// referenced by foreign keys cannot be rebuilt this way.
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
	if _, err := m.tx.ExecContext(m.ctx, `CREATE TABLE main."_tram_no_id_reuse"`+key+" AUTOINCREMENT"+tail); err != nil {
		return err
	}
	original := `main."` + table + `"`
	if _, err := m.tx.ExecContext(m.ctx, `INSERT OR ABORT INTO main."_tram_no_id_reuse" SELECT * FROM `+original); err != nil {
		return err
	}
	var copied bool
	counts := `SELECT (SELECT count(*) FROM main."_tram_no_id_reuse") = (SELECT count(*) FROM ` + original + `)`
	if err := m.tx.QueryRowContext(m.ctx, counts).Scan(&copied); err != nil {
		return err
	}
	if !copied {
		return fmt.Errorf("incomplete copy during rebuild")
	}

	steps := []string{
		"DROP TABLE " + original,
		`ALTER TABLE main."_tram_no_id_reuse" RENAME TO "` + table + `"`,
	}
	for _, stmt := range append(steps, restore...) {
		if _, err := m.tx.ExecContext(m.ctx, stmt); err != nil {
			return err
		}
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
	const checks = `SELECT
		EXISTS (SELECT 1 FROM main.sqlite_schema t JOIN pragma_foreign_key_list(t.name, 'main') f
		        WHERE t.type = 'table' AND f."table" = $1 COLLATE NOCASE),
		EXISTS (SELECT 1 FROM pragma_table_xinfo($1, 'main') WHERE hidden <> 0),
		EXISTS (SELECT 1 FROM temp.sqlite_schema)
		  OR EXISTS (SELECT 1 FROM main.sqlite_schema WHERE instr(lower(sql), '_tram_no_id_reuse'))`
	var referenced, hidden, conflict bool
	if err := m.tx.QueryRowContext(m.ctx, checks, table).Scan(&referenced, &hidden, &conflict); err != nil {
		return err
	}
	switch {
	case referenced:
		return fmt.Errorf("cannot rebuild a table referenced by a foreign key")
	case hidden:
		return fmt.Errorf("cannot rebuild a table with hidden or generated columns")
	case conflict:
		return fmt.Errorf("cannot rebuild with temporary objects or a conflicting _tram_no_id_reuse name")
	}
	return nil
}
