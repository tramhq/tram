package db

import (
	"context"
	"encoding/json"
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
WHERE t.type = 'table' AND t.name NOT GLOB 'sqlite_*' AND t.name <> 'tram_migrations'
ORDER BY t.name, c.cid`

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
// transaction. Only dumping needs to interpret the database's column types.
func readColumns(ctx context.Context, database Executor, postgres bool) (map[string][]dumpformat.Column, error) {
	query := sqliteColumns
	if postgres {
		query = postgresColumns
	}
	rows, err := database.QueryContext(ctx, query)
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
		for i := range tables[table] {
			c := &tables[table][i]
			switch strings.ToLower(c.Type) {
			case "integer", "bigint":
				// PostgreSQL INTEGER is only 32 bits. Keep existing keys readable
				// without promising int64 writes to narrower value columns.
				if database.postgres && c.Type == "integer" && !c.PrimaryKey && c.References == "" {
					return nil, fmt.Errorf("%s.%s: use BIGINT for a signed 64-bit integer", table, c.Name)
				}
				c.Type = "integer"
			case "timestamp", "timestamp with time zone":
				c.Type = "timestamp"
			case "text":
				c.Type = "text"
				// PostgreSQL prints a cast on the empty string default from AddString.
				if c.Default == "''::text" {
					c.Default = "''"
				}
			default:
				return nil, fmt.Errorf("%s.%s: unsupported column type %q", table, c.Name, c.Type)
			}
		}
	}
	return json.MarshalIndent(tables, "", "  ")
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
