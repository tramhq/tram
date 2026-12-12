package generate

import (
	"fmt"
	"strings"

	"github.com/tramhq/tram/internal/schema"
	"github.com/tramhq/tram/route"
)

var identifier = schema.Identifier

func plural(name string) bool { return schema.ValidTableName(name) }

func singular(name string) string { return strings.TrimSuffix(name, "s") }

func exported(name string) string { return schema.Exported(name) }

func writable(c schema.Column) bool {
	if c.PrimaryKey || c.Name == "id" || c.References != "" || c.Nullable {
		return false
	}
	switch c.Type {
	case "text":
		return true
	case "integer":
		return schema.CheckIntegerName(c.Name) == nil && (c.Default == "" || c.Default == "0")
	}
	return false
}

func validateTables(tables map[string][]schema.Column, routes route.Map) error {
	if tables == nil {
		return fmt.Errorf("expected a table map")
	}
	if len(tables) == 0 {
		// Pages, named reads and controller forms can precede the first model.
		for _, r := range routes {
			if !r.Form && r.Path == "" && (r.Only != route.Index || r.Under != "") {
				return fmt.Errorf("no tables for %s, run go tool tram db:migrate", r.Name)
			}
		}
	}
	for name, cols := range tables {
		if !plural(name) {
			return fmt.Errorf("invalid plural table name %q", name)
		}
		seen := map[string]bool{}
		for _, c := range cols {
			if !schema.ValidColumnName(c.Name) || seen[c.Name] {
				return fmt.Errorf("%s: invalid or duplicate column %q", name, c.Name)
			}
			seen[c.Name] = true
			if c.References != "" && (tables[c.References] == nil || c.Name != singular(c.References)+"_id") {
				return fmt.Errorf("%s.%s: invalid reference to %q", name, c.Name, c.References)
			}
		}
	}
	return schema.CheckSelectors(tables, nil)
}
