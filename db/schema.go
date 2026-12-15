package db

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	dumpformat "github.com/tramhq/tram/internal/schema"
)

// Read the actual schema even when no migrations ran. Both queries return one
// row per column in declaration order, for the subset supported by Table.
const sqliteColumns = `
SELECT t.name, c.name, c.type, c."notnull" = 0 AND c.pk = 0, c.pk > 0,
       coalesce(c.dflt_value, ''), coalesce(f."table", '')
FROM sqlite_schema t
JOIN pragma_table_info(t.name) c
LEFT JOIN pragma_foreign_key_list(t.name) f ON f."from" = c.name
WHERE t.type = 'table' AND t.name NOT GLOB 'sqlite_*' AND t.name <> 'tram_migrations'`

const sqliteColumnOrder = ` ORDER BY t.name, c.cid`

const postgresColumns = `
SELECT t.relname, c.attname, format_type(c.atttypid, c.atttypmod), NOT c.attnotnull,
       EXISTS (SELECT FROM pg_constraint p WHERE p.conrelid = t.oid AND p.contype = 'p' AND c.attnum = ANY(p.conkey)),
       coalesce(pg_get_expr(d.adbin, d.adrelid), ''), coalesce(target.relname, '')
FROM pg_class t
JOIN pg_namespace n ON n.oid = t.relnamespace
JOIN pg_attribute c ON c.attrelid = t.oid AND c.attnum > 0 AND NOT c.attisdropped
LEFT JOIN pg_attrdef d ON d.adrelid = t.oid AND d.adnum = c.attnum
LEFT JOIN pg_constraint f ON f.conrelid = t.oid AND f.contype = 'f' AND c.attnum = ANY(f.conkey)
LEFT JOIN pg_class target ON target.oid = f.confrelid
WHERE n.nspname = current_schema() AND t.relkind = 'r' AND t.relname <> 'tram_migrations'
ORDER BY t.relname COLLATE "C", c.attnum`

// Read raw catalog data on either a connection or the pending migration's
// transaction. Normalize types only for the fields under review.
func readColumns(ctx context.Context, database Executor, postgres bool) (map[string][]dumpformat.Column, error) {
	query := sqliteColumns + sqliteColumnOrder
	if postgres {
		query = postgresColumns
	}
	return queryColumns(ctx, database, query)
}

// Cache raw columns only within one checked SQLite migration run. Every
// operation changing columns or references must list the affected tables
// in m.changed or invalidate the catalog. NoIDReuse preserves both.
type sqliteCatalog struct {
	tables  map[string][]dumpformat.Column
	version int
}

func (c *sqliteCatalog) read(m *Migrator, checkApp bool) (map[string][]dumpformat.Column, error) {
	if m.postgres || !checkApp {
		return readColumns(m.ctx, m.tx, m.postgres)
	}
	// Keep one catalog query per version, even when a callback creates many tables.
	if table := m.singleChangedTable(); c.tables != nil && table != "" {
		const query = sqliteColumns + " AND t.name = ?" + sqliteColumnOrder
		updated, err := queryColumns(m.ctx, m.tx, query, table)
		if err != nil {
			return nil, err
		}
		c.tables[table] = updated[table]
	} else {
		tables, err := readColumns(m.ctx, m.tx, false)
		if err != nil {
			return nil, err
		}
		c.tables = tables
	}
	if err := m.tx.QueryRowContext(m.ctx, "PRAGMA main.schema_version").Scan(&c.version); err != nil {
		return nil, err
	}
	return c.tables, nil
}

// A new child collection method adds no columns to its parent.
func (m *Migrator) singleChangedTable() string {
	var name string
	for table, fields := range m.changed {
		if len(fields) == 0 {
			continue
		}
		if name != "" {
			return ""
		}
		name = table
	}
	return name
}

func queryColumns(ctx context.Context, database Executor, query string, args ...any) (map[string][]dumpformat.Column, error) {
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tables := make(map[string][]dumpformat.Column)
	for rows.Next() {
		var table string
		var c dumpformat.Column
		if err := rows.Scan(&table, &c.Name, &c.Type, &c.Nullable, &c.PrimaryKey, &c.Default, &c.References); err != nil {
			return nil, err
		}
		tables[table] = append(tables[table], c)
	}
	return tables, rows.Err()
}

func schema(ctx context.Context, database *Database, internal ...string) ([]byte, error) {
	tables, err := readColumns(ctx, database, database.postgres)
	if err != nil {
		return nil, err
	}
	for _, table := range internal {
		delete(tables, table)
	}
	for _, table := range slices.Sorted(maps.Keys(tables)) {
		if err := normalize(table, tables[table], database.postgres); err != nil {
			return nil, err
		}
		dumpformat.SortColumns(tables[table])
	}
	return dumpformat.Encode(tables)
}

// Inspect only the new fields. A parent gaining a collection method may
// have old columns, and the same catalog includes framework tables.
func (m *Migrator) checkFields(tables map[string][]dumpformat.Column) error {
	for _, table := range slices.Sorted(maps.Keys(m.changed)) {
		var fields []dumpformat.Column
		for _, name := range m.changed[table] {
			// The migration tracker is deliberately absent from the model
			// catalog. Adding a column to it would break the next retry.
			i := slices.IndexFunc(tables[table], func(c dumpformat.Column) bool { return c.Name == name })
			if i < 0 {
				return fmt.Errorf("%s.%s: add fields only to application tables", table, name)
			}
			c := tables[table][i]
			if parent := c.References; parent != "" {
				if err := m.checkParentKey(parent, tables[parent]); err != nil {
					return fmt.Errorf("%s.%s: %w", table, c.Name, err)
				}
			}
			fields = append(fields, c)
		}
		if err := normalize(table, fields, m.postgres); err != nil {
			return err
		}
		if err := dumpformat.CheckFields(table, fields); err != nil {
			return err
		}
	}
	return nil
}

// A foreign key can target a UNIQUE column that is not the model's id.
// Check just the primary key, leaving unrelated legacy columns alone.
func (m *Migrator) checkParentKey(table string, columns []dumpformat.Column) error {
	var key []dumpformat.Column
	for _, c := range columns {
		if c.PrimaryKey {
			key = append(key, c)
		}
	}
	if len(key) != 1 || normalize(table, key, m.postgres) != nil || dumpformat.CheckFields(table, key) != nil {
		return fmt.Errorf("expected %s.id to be the single integer primary key without a reference", table)
	}
	if !m.postgres {
		// SQLite allows NULL in an indexed primary key unless NOT NULL
		// is set. A rowid alias has no separate primary key index.
		const query = `SELECT "notnull" = 0 AND EXISTS (
			SELECT 1 FROM pragma_index_list(?1, 'main') WHERE origin = 'pk'
		) FROM pragma_table_info(?1, 'main') WHERE name = 'id'`
		var nullable bool
		if err := m.tx.QueryRowContext(m.ctx, query, table).Scan(&nullable); err != nil {
			return err
		}
		if nullable {
			return fmt.Errorf("expected %s.id to be a non-null integer primary key", table)
		}
	}
	return nil
}

func normalize(table string, columns []dumpformat.Column, postgres bool) error {
	for i := range columns {
		c := &columns[i]
		switch strings.ToLower(c.Type) {
		case "integer", "bigint":
			// PostgreSQL INTEGER is only 32 bits. Keep existing keys readable
			// without promising int64 writes to narrower value columns.
			if postgres && c.Type == "integer" && !c.PrimaryKey && c.References == "" {
				return fmt.Errorf("%s.%s: use BIGINT for a signed 64-bit integer", table, c.Name)
			}
			c.Type = "integer"
		case "boolean":
			c.Type = "boolean"
			if c.Default == "FALSE" {
				c.Default = "false"
			}
		case "timestamp", "timestamp with time zone":
			c.Type = "timestamp"
		case "text":
			c.Type = "text"
			// PostgreSQL prints a cast on the empty string default from AddString.
			if c.Default == "''::text" {
				c.Default = "''"
			}
		default:
			return fmt.Errorf("%s.%s: unsupported column type %q", table, c.Name, c.Type)
		}
	}
	return nil
}

func dump(ctx context.Context, database *Database, path string, internal []string) error {
	data, err := schema(ctx, database, internal...)
	if err != nil {
		return err
	}
	dir, _ := splitPath(path)
	temp, err := os.CreateTemp(dir, ".schema-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(append(data, '\n'))
	if closeErr := temp.Close(); closeErr != nil {
		return closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
