package generate

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"
	"text/template"

	"github.com/tramhq/tram/internal/schema"
)

//go:embed model.go.tmpl
var modelSource string

var modelTemplate = template.Must(template.New("model").Funcs(template.FuncMap{
	"join": func(parts []string) string { return strings.Join(parts, ", ") },
	// Identifiers have already passed validateTables. Quote even simple
	// ones to match the DDL when a column name is also an SQL keyword.
	"columns": func(parts []string) string { return `"` + strings.Join(parts, `", "`) + `"` },
}).Parse(modelSource))

type model struct {
	Table, Name, Collection, Var, Columns string
	Parent, ParentID, ForeignKey          string
	Fields, Params, TextArgs, Names, Scan []string
	Insert, Placeholders, Args            []string
	HasTime                               bool
}

func models(in input, out files) error {
	for _, table := range slices.Sorted(maps.Keys(in.Tables)) {
		m, err := describeModel(table, in.Tables[table])
		if err != nil {
			return fmt.Errorf("db/schema.json: %s: %w", table, err)
		}
		var b strings.Builder
		if err := modelTemplate.Execute(&b, m); err != nil {
			return err
		}
		out["app/models/"+singular(table)+"_gen.go"] = b.String()
	}
	return nil
}

// Keep the projection and scan destinations in dump order. A reference
// contributes to INSERT through the association, never through Params.
func describeModel(table string, columns []schema.Column) (model, error) {
	m := model{
		Table: table, Name: exported(singular(table)), Collection: exported(table),
		Var: table[:1], Columns: singular(table) + "Columns",
	}
	hasID := false
	for _, c := range columns {
		field := exported(c.Name)
		m.Names = append(m.Names, c.Name)
		m.Scan = append(m.Scan, "&"+m.Var+"."+field)
		switch {
		case c.Nullable:
			return m, fmt.Errorf("%s: nullable columns are unsupported", c.Name)
		case c.PrimaryKey || c.Name == "id":
			if !c.PrimaryKey || c.Name != "id" || c.Type != "integer" || c.References != "" {
				return m, fmt.Errorf("%s: expected integer primary key id", c.Name)
			}
			hasID = true
			m.Fields = append(m.Fields, field+" int64")
			continue
		case c.References != "":
			if m.Parent != "" || c.Type != "integer" {
				return m, fmt.Errorf("%s: expected at most one integer reference", c.Name)
			}
			m.Parent = exported(singular(c.References))
			m.ParentID = singular(c.References) + "ID"
			m.ForeignKey = c.Name
			m.Fields = append(m.Fields, field+" int64")
			m.Args = append(m.Args, "q."+m.ParentID)
		case writable(c):
			arg := "params." + field
			if c.Type == "integer" {
				field += " int64"
			} else {
				m.TextArgs = append(m.TextArgs, arg)
				field += " string"
			}
			m.Fields = append(m.Fields, field)
			m.Params = append(m.Params, field)
			m.Args = append(m.Args, arg)
		case c.Type == "timestamp" && c.Default == "CURRENT_TIMESTAMP":
			m.HasTime = true
			m.Fields = append(m.Fields, field+" time.Time")
			continue
		default:
			return m, fmt.Errorf("%s: unsupported column type or default for %q", c.Name, c.Type)
		}
		m.Insert = append(m.Insert, c.Name)
		m.Placeholders = append(m.Placeholders, fmt.Sprintf("$%d", len(m.Insert)))
	}
	if !hasID || len(m.Params) == 0 {
		return m, fmt.Errorf("expected integer primary key id and at least one writable text or integer field")
	}
	return m, nil
}
