package generate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strconv"
	"strings"

	"github.com/tramhq/tram/route"
	"golang.org/x/mod/module"
)

func loadRoutes(src fs.FS) (route.Map, error) {
	return loadConfig(src, modelPackages{})
}

func loadConfig(src fs.FS, owners modelPackages) (route.Map, error) {
	data, err := fs.ReadFile(src, "config/routes.go")
	if err != nil {
		return nil, err
	}
	routes, err := readConfig(data, owners)
	if err != nil {
		return nil, fmt.Errorf("config/routes.go: %w", err)
	}
	return routes, nil
}

// Accept the literal declaration only. Never load packages, run init, or
// inspect a controller to decide which endpoints are public.
func readRoutes(src []byte) (route.Map, error) {
	return readConfig(src, modelPackages{})
}

func readConfig(src []byte, owners modelPackages) (route.Map, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "routes.go", src, 0)
	if err != nil {
		return nil, err
	}
	if f.Name.Name != "config" || len(f.Imports) != 1 || f.Imports[0].Name != nil || literal(f.Imports[0].Path) != "github.com/tramhq/tram/route" {
		return nil, fmt.Errorf("expected package config importing only github.com/tramhq/tram/route")
	}
	var routes route.Map
	var hasOwners bool
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if ok && d.Tok == token.IMPORT {
			continue
		}
		if !ok || d.Tok != token.VAR || len(d.Specs) != 1 {
			return nil, fmt.Errorf("expected only var Routes = route.Map{...}")
		}
		spec := d.Specs[0].(*ast.ValueSpec)
		if len(spec.Names) != 1 || len(spec.Values) != 1 || spec.Type != nil {
			return nil, fmt.Errorf("expected var Routes = route.Map{...}")
		}
		m, ok := spec.Values[0].(*ast.CompositeLit)
		if ok && spec.Names[0].Name == "ModelPackages" && !hasOwners {
			if err := owners.parse(m); err != nil {
				return nil, err
			}
			hasOwners = true
			continue
		}
		if spec.Names[0].Name != "Routes" || routes != nil {
			return nil, fmt.Errorf("expected only var Routes and optional ModelPackages")
		}
		if !ok || selector(m.Type) != "Map" {
			return nil, fmt.Errorf("expected route.Map literal")
		}
		routes = route.Map{}
		for i, elt := range m.Elts {
			r, err := resource(elt)
			if err != nil {
				return nil, fmt.Errorf("resource %d: %w", i+1, err)
			}
			routes = append(routes, r)
		}
	}
	if len(routes) == 0 {
		return nil, fmt.Errorf("expected nonempty Routes")
	}
	names := map[string]route.Resource{}
	controllers := map[string]route.Resource{}
	root := ""
	for _, r := range routes {
		if _, ok := names[r.Name]; ok {
			return nil, fmt.Errorf("duplicate resource %q", r.Name)
		}
		names[r.Name] = r
		controller := exported(r.Name) + "Controller"
		if prior, ok := controllers[controller]; ok && (prior.Path != "" || r.Path != "") {
			return nil, fmt.Errorf("%s and %s both use %s", prior.Name, r.Name, controller)
		}
		controllers[controller] = r
		if r.Root {
			if root != "" || r.Under != "" || r.Only&route.Index == 0 {
				return nil, fmt.Errorf("Root must select a single top-level index")
			}
			root = r.Name
		}
	}
	for _, r := range routes {
		if r.Under != "" {
			parent, ok := names[r.Under]
			if parent.Form {
				return nil, fmt.Errorf("%s: form %q cannot be a parent", r.Name, r.Under)
			}
			if !ok || parent.Under != "" || parent.Path != "" {
				return nil, fmt.Errorf("%s: expected a top-level parent, got %q", r.Name, r.Under)
			}
		}
	}
	return routes, checkPatterns(routes)
}

func literal(x ast.Expr) string {
	if l, ok := x.(*ast.BasicLit); ok && l.Kind == token.STRING {
		s, _ := strconv.Unquote(l.Value)
		return s
	}
	return ""
}

func selector(x ast.Expr) string {
	if s, ok := x.(*ast.SelectorExpr); ok && ident(s.X) == "route" {
		return s.Sel.Name
	}
	return ""
}

func ident(x ast.Expr) string {
	if n, ok := x.(*ast.Ident); ok {
		return n.Name
	}
	return ""
}

func actions(x ast.Expr) route.Actions {
	switch e := x.(type) {
	case *ast.ParenExpr:
		return actions(e.X)
	case *ast.BinaryExpr:
		if e.Op == token.OR {
			a, b := actions(e.X), actions(e.Y)
			if a != 0 && b != 0 && a&b == 0 {
				return a | b
			}
		}
	}
	return map[string]route.Actions{"Index": route.Index, "Show": route.Show, "Create": route.Create}[selector(x)]
}

// One importable path element shared by the controller and its router.
// internal is reserved for the router's own aliases. Go skips testdata
// and vendor in ./... and a main package cannot be imported.
// tram dev skips node_modules, so controller edits there would go unnoticed.
func validControllerPackage(name string) bool {
	switch name {
	case "internal", "main", "node_modules", "testdata", "vendor":
		return false
	}
	return identifier.MatchString(name) && !token.Lookup(name).IsKeyword() && module.CheckImportPath(name) == nil
}

func resource(x ast.Expr) (route.Resource, error) {
	var r route.Resource
	l, ok := x.(*ast.CompositeLit)
	if !ok || l.Type != nil && selector(l.Type) != "Resource" {
		return r, fmt.Errorf("expected resource literal")
	}
	seen := map[string]bool{}
	for _, elt := range l.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return r, fmt.Errorf("expected named fields")
		}
		key := ident(kv.Key)
		if seen[key] {
			return r, fmt.Errorf("duplicate %s", key)
		}
		seen[key] = true
		switch key {
		case "NotFound":
			r.NotFound = literal(kv.Value)
			if !token.IsIdentifier(r.NotFound) || !token.IsExported(r.NotFound) {
				return r, fmt.Errorf("expected NotFound to name an exported view in app/views/errors")
			}
		case "ControllerPackage":
			r.ControllerPackage = literal(kv.Value)
			if !validControllerPackage(r.ControllerPackage) {
				return r, fmt.Errorf("invalid ControllerPackage %q: choose one importable package name like history under app/controllers", r.ControllerPackage)
			}
		case "Name":
			r.Name = literal(kv.Value)
		case "Under":
			r.Under = literal(kv.Value)
			if !plural(r.Under) {
				return r, fmt.Errorf("invalid Under")
			}
		case "Segment":
			r.Segment = literal(kv.Value)
			if !fixedSegment.MatchString(r.Segment) {
				return r, fmt.Errorf("expected a literal Segment starting with a letter or digit and containing only ASCII letters, digits, - or _")
			}
		case "Path":
			r.Path = literal(kv.Value)
			if err := validatePath(r.Path); err != nil {
				return r, err
			}
		case "Root", "Form", "HTMLAliases":
			value := ident(kv.Value)
			if value != "true" && value != "false" {
				return r, fmt.Errorf("invalid %s", key)
			}
			switch key {
			case "HTMLAliases":
				r.HTMLAliases = value == "true"
			case "Root":
				r.Root = value == "true"
			default:
				r.Form = value == "true"
			}
		case "Only":
			r.Only = actions(kv.Value)
		case "Permit":
			list, ok := kv.Value.(*ast.CompositeLit)
			if !ok {
				return r, fmt.Errorf("expected Permit: []string{...}")
			}
			typ, ok := list.Type.(*ast.ArrayType)
			if !ok || typ.Len != nil || ident(typ.Elt) != "string" {
				return r, fmt.Errorf("expected []string")
			}
			fields := map[string]bool{}
			for _, item := range list.Elts {
				name := literal(item)
				if !identifier.MatchString(name) || fields[exported(name)] {
					return r, fmt.Errorf("invalid or duplicate field %q", name)
				}
				fields[exported(name)] = true
				r.Permit = append(r.Permit, name)
			}
		default:
			return r, fmt.Errorf("unexpected field %q", key)
		}
	}
	if !plural(r.Name) || r.Only == 0 {
		return r, fmt.Errorf("expected plural Name and explicit Only actions")
	}
	if r.Segment != "" && (r.Path != "" || seen["HTMLAliases"]) {
		return r, fmt.Errorf("%s: Segment cannot be combined with Path or HTMLAliases", r.Name)
	}
	if r.Path != "" && (r.Only != route.Show || r.Under != "" || r.Root || r.Form || seen["Permit"]) {
		return r, fmt.Errorf("%s: Path requires a standalone Show", r.Name)
	}
	if seen["HTMLAliases"] && !strings.HasSuffix(r.Path, "}") {
		return r, fmt.Errorf("%s: HTMLAliases requires a Path ending in a named segment", r.Name)
	}
	if r.Form && (r.Only&route.Create == 0 || r.Only&route.Show != 0) {
		return r, fmt.Errorf("%s: Form requires Create with optional Index", r.Name)
	}
	if len(r.Permit) > 0 && r.Only&route.Create == 0 {
		return r, fmt.Errorf("Permit requires Create")
	}
	return r, nil
}
