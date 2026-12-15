package generate

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"text/template"

	"github.com/tramhq/tram/internal/schema"
)

// ErrModelFields identifies schema problems that require a database repair after migration.
var ErrModelFields = errors.New("invalid model schema")

// ErrNoWritableField means regeneration alone cannot finish the model.
var ErrNoWritableField = errors.New("expected at least one writable text, integer or boolean field")

//go:embed model.go.tmpl
var modelSource string

var modelTemplate = template.Must(template.New("model").Funcs(template.FuncMap{
	"join": func(parts []string) string { return strings.Join(parts, ", ") },
	// Identifiers have already passed schema.CheckFields. Quote even simple
	// ones to match the DDL when a column name is also an SQL keyword.
	"columns": func(parts []string) string { return `"` + strings.Join(parts, `", "`) + `"` },
}).Parse(modelSource))

type model struct {
	Marker, Package, Guard, Routes           string
	Table, Name, Collection, Var, Projection string
	Parent, ParentID, ForeignKey             string
	Fields, Params, TextArgs, Names, Scan    []string
	Insert, Placeholders, Args               []string
	HasTime, ProjectionOnly                  bool
}

func models(in input, out files) error {
	for _, table := range slices.Sorted(maps.Keys(in.Tables)) {
		m, err := describeModel(table, in.Tables[table])
		if err != nil {
			return fmt.Errorf("db/schema.json: %w", err)
		}
		m.Package = in.ModelPackages[table]
		target := modelDir(m.Package) + "/" + singular(table) + "_gen.go"
		if m.Package != "" {
			m.Routes = in.Module + "/routes"
			m.Marker = groupMarker(target)
			m.Guard = modelField(m.Package, table)
		}
		var b strings.Builder
		if err := modelTemplate.Execute(&b, m); err != nil {
			return err
		}
		out[target] = b.String()
	}
	return nil
}

// Even a renamed child model can still add a method to its parent that
// queries a table missing from the restored schema.
func checkModelOutputs(ctx context.Context, src fs.FS, out files) error {
	return checkModelDir(ctx, src, out, "app/models")
}

func checkModelDir(ctx context.Context, src fs.FS, out files, dir string) error {
	const rootMarker = header + "package models\n"
	const namedMarker = header + "// app/models/"
	limit := int64(max(len(rootMarker), len(namedMarker)) + 3) // allow for CRLF
	if err := checkDirs(src, dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	entries, err := fs.ReadDir(src, dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := dir + "/" + entry.Name()
		if dir == "app/models" && entry.IsDir() {
			// A mapping may have disappeared. Inspect one level even when the map is empty.
			if err := checkModelDir(ctx, src, out, name); err != nil {
				return err
			}
			continue
		}
		if _, live := out[name]; live || !entry.Type().IsRegular() || !strings.HasSuffix(name, "_gen.go") {
			continue
		}
		f, err := src.Open(name)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(f, limit))
		f.Close()
		if err != nil {
			return err
		}
		// Recognize a renamed or converted copy without granting ownership.
		prefix := strings.ReplaceAll(string(data), "\r\n", "\n")
		if strings.HasPrefix(prefix, namedMarker) || (dir == "app/models" && strings.HasPrefix(prefix, rootMarker)) {
			return fmt.Errorf("%s: Tram does not generate this file from db/schema.json. Restore the matching files or move this file outside the app if the model is gone. Rerun go tool tram generate", name)
		}
	}
	return nil
}

// Keep the projection and scan destinations in dump order. A lone reference
// contributes to INSERT through the association. With multiple references
// the app writes its own queries.
func describeModel(table string, columns []schema.Column) (model, error) {
	if err := schema.CheckFields(table, columns); err != nil {
		return model{}, fmt.Errorf("%w: %w", ErrModelFields, err)
	}
	m := model{
		Table: table, Name: exported(singular(table)), Collection: exported(table),
		Var: table[:1], Projection: singular(table) + "Projection",
	}
	hasID := false
	m.ProjectionOnly = schema.ReferenceCount(columns) > 1
	for _, c := range columns {
		field := exported(c.Name)
		m.Names = append(m.Names, c.Name)
		m.Scan = append(m.Scan, "&"+m.Var+"."+field)
		switch {
		case c.PrimaryKey:
			hasID = true
			m.Fields = append(m.Fields, field+" int64")
			continue
		case c.References != "":
			m.Fields = append(m.Fields, field+" int64")
			if m.ProjectionOnly {
				continue
			}
			m.Parent = exported(singular(c.References))
			m.ParentID = singular(c.References) + "ID"
			m.ForeignKey = c.Name
			m.Args = append(m.Args, "q."+m.ParentID)
		case c.Writable():
			arg := "params." + field
			switch c.Type {
			case "integer":
				field += " int64"
			case "boolean":
				field += " bool"
			case "text":
				m.TextArgs = append(m.TextArgs, arg)
				field += " string"
			}
			m.Fields = append(m.Fields, field)
			m.Params = append(m.Params, field)
			m.Args = append(m.Args, arg)
		default: // timestamp with a database default
			m.HasTime = true
			m.Fields = append(m.Fields, field+" time.Time")
			continue
		}
		m.Insert = append(m.Insert, c.Name)
		m.Placeholders = append(m.Placeholders, fmt.Sprintf("$%d", len(m.Insert)))
	}
	if !hasID {
		return m, fmt.Errorf("%w: %s: expected integer primary key id", ErrModelFields, table)
	}
	if !m.ProjectionOnly && len(m.Params) == 0 {
		return m, fmt.Errorf("%s: %w. If Tram manages this table, add a new migration in db/migrate with an unused field name (for example m.AddString(%q, \"body\")) and run go tool tram db:migrate", table, ErrNoWritableField, table)
	}
	return m, nil
}
