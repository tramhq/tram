package db

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	dumpformat "github.com/tramhq/tram/internal/schema"
)

type Table struct {
	columns   []*Column
	noIDReuse bool
}

// NoIDReuse keeps generated IDs above previously committed IDs after deletes.
// SQLite uses AUTOINCREMENT. PostgreSQL relies on the identity sequence's
// default CACHE 1. This does not order concurrent commits or cover explicit
// IDs, sequence resets or restoring older backups.
func (t *Table) NoIDReuse() { t.noIDReuse = true }

type Column struct {
	name, kind, target string
	nullable, foreign  bool
}

func (t *Table) add(name, kind string) *Column {
	c := &Column{name: name, kind: kind, nullable: true}
	t.columns = append(t.columns, c)
	return c
}

func (t *Table) String(name string) *Column { return t.add(name, "TEXT") }
func (t *Table) Text(name string) *Column   { return t.add(name, "TEXT") }

// Integer declares a signed 64-bit value with no default.
// Use t.Integer("amount_cents").Null(false) for a required value.
func (t *Table) Integer(name string) *Column { return t.add(name, "BIGINT") }

// Boolean declares a boolean with no default.
// Use t.Boolean("featured").Null(false) for a required value.
func (t *Table) Boolean(name string) *Column { return t.add(name, "BOOLEAN") }

func (t *Table) References(name string) *Column {
	c := t.Integer(name + "_id")
	c.target = name + "s"
	return c
}

func (t *Table) Timestamps() {
	t.add("created_at", "TIMESTAMP").Null(false)
	t.add("updated_at", "TIMESTAMP").Null(false)
}

func (c *Column) Null(allow bool) *Column    { c.nullable = allow; return c }
func (c *Column) ForeignKey(on bool) *Column { c.foreign = on; return c }

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

func (m *Migrator) CreateTable(name string, define func(*Table)) error {
	if !identifier.MatchString(name) {
		return fmt.Errorf("invalid table name %q", name)
	}
	t := new(Table)
	define(t)
	id := "id INTEGER PRIMARY KEY"
	if m.postgres {
		id = "id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY"
	} else if t.noIDReuse {
		id += " AUTOINCREMENT"
	}
	defs := []string{id}
	var foreignKeys []string
	var parent string
	fields := []string{"id"}
	for _, c := range t.columns {
		if !identifier.MatchString(c.name) {
			return fmt.Errorf("invalid column name %q", c.name)
		}
		if c.kind == "BIGINT" && c.target == "" {
			if err := dumpformat.CheckIntegerName(c.name); err != nil {
				return err
			}
			if c.nullable {
				return fmt.Errorf("nullable integers are unsupported, use t.Integer(%q).Null(false)", c.name)
			}
		}
		kind := c.kind
		if kind == "TIMESTAMP" {
			if m.postgres {
				kind = "TIMESTAMPTZ"
			}
			kind += " DEFAULT CURRENT_TIMESTAMP"
		}
		def := fmt.Sprintf(`"%s" %s`, c.name, kind)
		if !c.nullable {
			def += " NOT NULL"
		}
		if c.kind == "BOOLEAN" {
			if err := dumpformat.CheckBooleanName(c.name); err != nil {
				return err
			}
			if c.nullable {
				return fmt.Errorf("nullable booleans are unsupported, use t.Boolean(%q).Null(false)", c.name)
			}
			def += m.booleanCheck(c.name)
		}
		if c.foreign {
			if !identifier.MatchString(c.target) {
				return fmt.Errorf("%s requires References before ForeignKey", c.name)
			}
			foreignKeys = append(foreignKeys, name+"."+c.name)
			def += fmt.Sprintf(` REFERENCES "%s"(id)`, c.target)
			parent = c.target
		}
		fields = append(fields, c.name)
		defs = append(defs, def)
	}
	_, err := m.tx.ExecContext(m.ctx, fmt.Sprintf(`CREATE TABLE "%s" (%s)`, name, strings.Join(defs, ", ")))
	if err != nil {
		return err
	}
	m.changed[name] = fields
	// Only a single reference adds a method to its parent.
	if _, changed := m.changed[parent]; len(foreignKeys) == 1 && !changed {
		m.changed[parent] = nil
	}
	if m.postgres || len(foreignKeys) == 0 {
		return nil
	}
	// SQLite resolves parent keys when preparing a write. Our driver
	// prepares this statement immediately, so we never need to run it.
	stmt, err := m.tx.PrepareContext(m.ctx, fmt.Sprintf(`INSERT INTO main."%s" DEFAULT VALUES`, name))
	if err != nil {
		m.failed = fmt.Errorf("%s: create the referenced table with a unique id first: %w", strings.Join(foreignKeys, ", "), err)
		return m.failed
	}
	return stmt.Close()
}

// AddString adds a non-null text column. Existing rows and writers that do
// not supply the new field receive the Go zero value on both databases.
func (m *Migrator) AddString(table, column string) error {
	return m.addColumn(table, column, "TEXT NOT NULL DEFAULT ''")
}

// AddInteger adds a non-null signed 64-bit column. Existing rows and
// writers that omit the column receive zero. Generated model routes also
// bind a missing or empty form value to zero. If zero must be explicit,
// use Context.FormInt64 with zeroDefault set to false in the action.
func (m *Migrator) AddInteger(table, column string) error {
	if err := dumpformat.CheckIntegerName(column); err != nil {
		return err
	}
	return m.addColumn(table, column, "BIGINT NOT NULL DEFAULT 0")
}

// AddBoolean adds a non-null boolean. Existing rows and writers that
// omit the column receive false.
func (m *Migrator) AddBoolean(table, column string) error {
	if err := dumpformat.CheckBooleanName(column); err != nil {
		return err
	}
	return m.addColumn(table, column, "BOOLEAN NOT NULL DEFAULT FALSE"+m.booleanCheck(column))
}

// SQLite has no native boolean type. Use numbers in the constraint
// because TRUE and FALSE can also name columns.
func (m *Migrator) booleanCheck(column string) string {
	if m.postgres {
		return ""
	}
	return fmt.Sprintf(` CHECK ("%s" IN (0, 1))`, column)
}

func (m *Migrator) addColumn(table, column, definition string) error {
	if !identifier.MatchString(table) || !identifier.MatchString(column) {
		return fmt.Errorf("invalid table or column name %q.%q", table, column)
	}
	m.changed[table] = append(m.changed[table], column)
	_, err := m.tx.ExecContext(m.ctx, fmt.Sprintf(`ALTER TABLE "%s" ADD COLUMN "%s" %s`, table, column, definition))
	return err
}

// AddIndex creates a non-unique index in the given column order.
// For example, AddIndex("posts", "author_id", "id") names the index
// index_posts_on_author_id_and_id.
func (m *Migrator) AddIndex(table string, columns ...string) error {
	return m.addIndex(table, "", columns, false)
}

// AddIndexAs creates a non-unique index with an explicit name when the
// conventional name would collide or exceed the 63-byte limit.
// The sqlite_ prefix is reserved on both databases.
func (m *Migrator) AddIndexAs(table, name string, columns ...string) error {
	if !identifier.MatchString(name) || strings.HasPrefix(name, "sqlite_") {
		return fmt.Errorf("invalid index name %q", name)
	}
	return m.addIndex(table, name, columns, false)
}

// AddUniqueIndex enforces uniqueness across the given columns together.
// Use non-null columns to prevent duplicates containing NULL.
// It uses the same name as AddIndex and fails if that name is taken
// or existing rows violate uniqueness.
func (m *Migrator) AddUniqueIndex(table string, columns ...string) error {
	return m.addIndex(table, "", columns, true)
}

func (m *Migrator) addIndex(table, name string, columns []string, unique bool) error {
	if !identifier.MatchString(table) {
		return fmt.Errorf("invalid table name %q", table)
	}
	if len(columns) == 0 {
		return fmt.Errorf("index on %q needs at least one column", table)
	}
	for i, column := range columns {
		if !identifier.MatchString(column) {
			return fmt.Errorf("invalid column name %q", column)
		}
		if slices.Contains(columns[:i], column) {
			return fmt.Errorf("repeated index column %q", column)
		}
	}
	if name == "" {
		name = "index_" + table + "_on_" + strings.Join(columns, "_and_")
	}
	if len(name) > 63 {
		return fmt.Errorf("index name %q exceeds 63 bytes", name)
	}

	// SQLite can interpret an unknown double-quoted column as a string.
	// Check the declared columns before creating the index.
	rows, err := m.tx.QueryContext(m.ctx, fmt.Sprintf(`SELECT * FROM "%s" LIMIT 0`, table))
	if err != nil {
		return err
	}
	declared, err := rows.Columns()
	if closeErr := rows.Close(); closeErr != nil {
		return closeErr
	}
	if err != nil {
		return err
	}
	for _, column := range columns {
		if !slices.Contains(declared, column) {
			return fmt.Errorf("unknown index column %q on %q", column, table)
		}
	}
	statement := "CREATE INDEX"
	if unique {
		statement = "CREATE UNIQUE INDEX"
	}
	_, err = m.tx.ExecContext(m.ctx, fmt.Sprintf(`%s "%s" ON "%s" ("%s")`, statement, name, table, strings.Join(columns, `", "`)))
	return err
}
