package schema

import (
	"fmt"
	"go/token"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Identifier matches the lowercase names used in generated Go code.
var Identifier = regexp.MustCompile("^[a-z][a-z0-9]*(_[a-z][a-z0-9]*)*$")

func ValidColumnName(name string) bool {
	return len(name) <= 63 && Identifier.MatchString(name)
}

func ValidTableName(name string) bool {
	base, plural := strings.CutSuffix(name, "s")
	return plural && ValidColumnName(name) && Identifier.MatchString(base) && !token.Lookup(name).IsKeyword()
}

// Exported converts a valid identifier to its Go name.
func Exported(name string) string {
	var b strings.Builder
	for part := range strings.SplitSeq(name, "_") {
		if part == "id" {
			b.WriteString("ID")
		} else {
			b.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	return b.String()
}

// CheckIntegerName keeps plain integer values distinct from references
// and the validation method on generated parameters.
func CheckIntegerName(name string) error {
	return checkValueName(name, "integer", "amount_cents")
}

// CheckBooleanName reserves the same model names as for integer values.
func CheckBooleanName(name string) error {
	return checkValueName(name, "boolean", "replies_closed")
}

func checkValueName(name, kind, example string) error {
	if !ValidColumnName(name) {
		return fmt.Errorf("invalid %s column %q, use a name like %s up to 63 bytes", kind, name, example)
	}
	field := Exported(name)
	// Both owner_id and owner_i_d become OwnerID.
	if strings.HasSuffix(field, "ID") {
		return fmt.Errorf("%s column %q becomes %s, use References for IDs or rename the value", kind, name, field)
	}
	if field == "Validate" {
		return fmt.Errorf("rename %s column %q to avoid a conflict with Params.Validate", kind, name)
	}
	return nil
}

func hasID(c Column) bool { return c.Name == "id" && c.PrimaryKey }

// CheckModelNames checks package declarations in model.go.tmpl. Only
// CreateTable introduces names (its changed fields include the primary key).
// Generation passes nil to check the whole dump.
func CheckModelNames(tables map[string][]Column, changed map[string][]string) error {
	created := func(table string) bool { return slices.Contains(changed[table], "id") }
	seen := make(map[string]string)
	for _, table := range slices.Sorted(maps.Keys(tables)) {
		columns := tables[table]
		if !ValidTableName(table) || (changed != nil && !slices.ContainsFunc(columns, hasID)) {
			continue
		}
		model := Exported(strings.TrimSuffix(table, "s"))
		names := []string{model}
		refs := ReferenceCount(columns)
		if refs < 2 {
			names = append(names, model+"Query", model+"Params")
		}
		// With one reference the collection is a method, checked by CheckSelectors.
		if refs == 0 {
			names = append(names, Exported(table))
		}
		for _, name := range names {
			if prior, ok := seen[name]; ok && (changed == nil || created(prior) || created(table)) {
				return fmt.Errorf("%s and %s conflict on models.%s", prior, table, name)
			}
			seen[name] = table
		}
	}
	return nil
}

// CheckSelectors checks fields and child collection methods together.
// A migration checks only affected models, generation checks all (nil).
func CheckSelectors(tables map[string][]Column, changed map[string][]string) error {
	type selector struct{ table, name string }
	seen := make(map[selector]string)
	claim := func(table, name, source string) error {
		if _, ok := changed[table]; changed != nil && !ok {
			return nil
		}
		key := selector{table, Exported(name)}
		if prior, ok := seen[key]; ok {
			return fmt.Errorf("%s: %s and %s both generate %s, rename one", table, prior, source, key.name)
		}
		seen[key] = source
		return nil
	}
	for _, table := range slices.Sorted(maps.Keys(tables)) {
		// Raw migration catalogs can include system and unrelated tables.
		if !ValidTableName(table) || (changed != nil && !slices.ContainsFunc(tables[table], hasID)) {
			continue
		}
		scoped := ReferenceCount(tables[table]) == 1
		for _, c := range tables[table] {
			if !ValidColumnName(c.Name) {
				continue
			}
			source := table + "." + c.Name
			if err := claim(table, c.Name, source); err != nil {
				return err
			}
			if parent := c.References; scoped && parent != "" && c.Name == strings.TrimSuffix(parent, "s")+"_id" {
				if err := claim(parent, table, "association from "+source); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
