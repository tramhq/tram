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

func validateTables(tables map[string][]schema.Column, routes route.Map) error {
	if tables == nil {
		return fmt.Errorf("expected a table map")
	}
	if len(tables) == 0 {
		// Only a model-backed Create needs a table to bind parameters.
		for _, r := range routes {
			if !r.Form && r.Only&route.Create != 0 {
				return fmt.Errorf("%s.Create needs a table. If this Tram app owns the schema, run go tool tram db:migrate", r.Name)
			}
		}
	}
	for name, cols := range tables {
		for _, c := range cols {
			if c.References != "" && tables[c.References] == nil {
				return fmt.Errorf("%w: %s.%s: invalid reference to %q", ErrModelFields, name, c.Name, c.References)
			}
		}
	}
	if err := schema.CheckModelNames(tables, nil); err != nil {
		return fmt.Errorf("%w: %w", ErrModelFields, err)
	}
	if err := schema.CheckSelectors(tables, nil); err != nil {
		return fmt.Errorf("%w: %w", ErrModelFields, err)
	}
	return nil
}
