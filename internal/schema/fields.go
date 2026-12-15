package schema

import (
	"fmt"
	"strings"
)

// Writable reports whether a model parameter supplies this column.
func (c Column) Writable() bool {
	if c.PrimaryKey || c.Name == "id" || c.References != "" || c.Nullable {
		return false
	}
	switch c.Type {
	case "text":
		return c.Name != "validate"
	case "boolean":
		return CheckBooleanName(c.Name) == nil && (c.Default == "" || c.Default == "false")
	case "integer":
		return CheckIntegerName(c.Name) == nil && (c.Default == "" || c.Default == "0")
	}
	return false
}

// CheckFields accepts a partial model. A later migration can add the
// first writable field, so only generation requires one.
func CheckFields(table string, columns []Column) error {
	if !ValidTableName(table) {
		return fmt.Errorf("invalid plural table name %q, use a name like posts", table)
	}
	seen := make(map[string]bool)
	var previous Column
	for _, c := range columns {
		name := table + "." + c.Name
		if !ValidColumnName(c.Name) || seen[c.Name] {
			return fmt.Errorf("%s: invalid or duplicate column, rename it using lowercase words like post_title", name)
		}
		seen[c.Name] = true
		switch {
		case c.Type == "integer" && c.References == "" && strings.HasSuffix(c.Name, "_id"):
			return fmt.Errorf("%s: use t.References(%q).Null(false).ForeignKey(true)", name, strings.TrimSuffix(c.Name, "_id"))
		case c.Nullable:
			return fmt.Errorf("%s: nullable columns are unsupported, add .Null(false)", name)
		case c.PrimaryKey || c.Name == "id":
			if !c.PrimaryKey || c.Name != "id" || c.Type != "integer" || c.References != "" {
				return fmt.Errorf("%s: expected integer primary key id", name)
			}
		case c.References != "":
			if previous.References != "" && (previous.References == table || c.References == table) {
				return fmt.Errorf("%s: cannot combine a self reference with another reference (%s)", name, previous.Name)
			}
			if c.Type != "integer" || c.Name != strings.TrimSuffix(c.References, "s")+"_id" {
				return fmt.Errorf("%s: invalid reference to %q", name, c.References)
			}
			previous = c
		case c.Name == "validate":
			return fmt.Errorf("%s: rename the field to avoid a conflict with Params.Validate", name)
		case c.Writable(), c.Type == "timestamp" && c.Default == "CURRENT_TIMESTAMP":
		default:
			return fmt.Errorf("%s: unsupported column type or default for %q", name, c.Type)
		}
	}
	return nil
}

// ReferenceCount counts the foreign keys on a model. One scopes a child
// collection. With more than one, the app provides its own queries.
func ReferenceCount(columns []Column) int {
	var n int
	for _, c := range columns {
		if c.References != "" {
			n++
		}
	}
	return n
}
