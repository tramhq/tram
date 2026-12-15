package generate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/tramhq/tram/internal/schema"
)

// Model ownership belongs to tables, including ones without HTTP resources.
type modelPackages map[string]string

func modelDir(pkg string) string          { return path.Join("app/models", pkg) }
func modelField(pkg, table string) string { return capitalized(pkg) + capitalized(table) }

func validModelPackage(pkg string) bool {
	// A view can already import these packages or use these builtins.
	switch pkg {
	case "models", "routes", "layouts", "partials", "view", "init", "string", "int64", "error", "nil", "true", "false", "len":
		return false
	}
	return validControllerPackage(pkg)
}

func (m modelPackages) parse(lit *ast.CompositeLit) error {
	typ, ok := lit.Type.(*ast.MapType)
	if !ok || ident(typ.Key) != "string" || ident(typ.Value) != "string" {
		return fmt.Errorf("expected var ModelPackages = map[string]string{...}")
	}
	for _, elt := range lit.Elts {
		pair, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return fmt.Errorf("ModelPackages: expected a table and package")
		}
		table, pkg := literal(pair.Key), literal(pair.Value)
		if !plural(table) || !validModelPackage(pkg) {
			return fmt.Errorf("ModelPackages: invalid table %q or package %q, use a pair like \"events\": \"calendar\"", table, pkg)
		}
		if m[table] != "" {
			return fmt.Errorf("ModelPackages: duplicate table %q", table)
		}
		m[table] = pkg
	}
	return nil
}

func (in input) checkModelPackages() error {
	if len(in.ModelPackages) == 0 {
		return nil
	}
	for _, table := range slices.Sorted(maps.Keys(in.ModelPackages)) {
		if _, ok := in.Tables[table]; !ok {
			return fmt.Errorf("config/routes.go: ModelPackages: %s is absent from db/schema.json. Check pending migrations and the table name", table)
		}
	}
	// Only a single reference generates a method on the parent type.
	for _, table := range slices.Sorted(maps.Keys(in.Tables)) {
		cols := in.Tables[table]
		if schema.ReferenceCount(cols) != 1 {
			continue
		}
		for _, c := range cols {
			if c.References != "" && in.ModelPackages[table] != in.ModelPackages[c.References] {
				return fmt.Errorf("config/routes.go: ModelPackages: keep %s with %s in %s for the generated association", table, c.References, modelDir(in.ModelPackages[c.References]))
			}
		}
	}
	return nil
}

// The literal was validated by readConfig. Preserve comments and unrelated text.
func appendModelPackage(src, table, pkg string) (string, error) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "config/routes.go", src, 0)
	if err != nil {
		return "", err
	}
	entry := fmt.Sprintf("\t%q: %q,\n", table, pkg)
	for _, decl := range f.Decls {
		d := decl.(*ast.GenDecl)
		if d.Tok != token.VAR {
			continue
		}
		spec := d.Specs[0].(*ast.ValueSpec)
		if spec.Names[0].Name != "ModelPackages" {
			continue
		}
		lit := spec.Values[0].(*ast.CompositeLit)
		pos := set.Position(lit.Lbrace).Offset + 1
		insert := "\n" + entry
		if strings.HasPrefix(strings.TrimPrefix(src[pos:], "\r"), "\n") {
			insert = strings.TrimSuffix(insert, "\n")
		}
		return src[:pos] + lineEndings(insert, src) + src[pos:], nil
	}
	return src + lineEndings("\nvar ModelPackages = map[string]string{\n"+entry+"}\n", src), nil
}

// A controller variable named events must not shadow package events.
type modelImports map[string]string

func (imports modelImports) add(pkg string) string {
	if pkg == "" {
		imports[pkg] = ""
		return "models"
	}
	name := "model" + capitalized(pkg)
	imports[pkg] = name + " "
	return name
}

func (imports modelImports) source(module string) string {
	var b strings.Builder
	for _, pkg := range slices.Sorted(maps.Keys(imports)) {
		fmt.Fprintf(&b, "%s%q\n", imports[pkg], module+"/"+modelDir(pkg))
	}
	return b.String()
}
