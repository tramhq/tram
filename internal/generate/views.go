package generate

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"html/template"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Scan just the package level. Glob ignores directory read errors, which
// would leave us unable to distinguish missing views from unreadable ones.
func (p pass) views(in input, out, obsolete files) error {
	const dir = "app/views"
	// Check the current HTML declarations even on a cache hit. An obsolete
	// generated file must never satisfy a new route declaration.
	errorPages := make(map[string]bool)
	if err := checkDirs(in.Source, dir); errors.Is(err, fs.ErrNotExist) {
		return checkNotFoundViews(in, nil)
	} else if err != nil {
		return err
	}
	packages, err := fs.ReadDir(in.Source, dir)
	if err != nil {
		return err
	}
	for _, pkg := range packages {
		folder := dir + "/" + pkg.Name()
		if pkg.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("refusing to generate through %s", folder)
		}
		if !pkg.IsDir() {
			continue
		}
		entries, err := fs.ReadDir(in.Source, folder)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := folder + "/" + entry.Name()
			switch {
			case strings.HasSuffix(name, ".html"):
				if !entry.Type().IsRegular() {
					return fmt.Errorf("refusing to compile %s", name)
				}
				src, err := fs.ReadFile(in.Source, name)
				if err != nil {
					return err
				}
				key := viewKey{in.Module, name, string(src)}
				code, ok := p.previous.compiled[key]
				if !ok {
					code, err = in.ModelPackages.compileView(key.module, key.name, key.source)
					if err != nil {
						return fmt.Errorf("%s: %w", name, err)
					}
				}
				if p.next.compiled != nil {
					p.next.compiled[key] = code
				}
				if pkg.Name() == "errors" {
					first, _, _ := strings.Cut(key.source, "\n")
					signature, _ := directive(first, "view")
					fn, params, _ := strings.Cut(signature, "(")
					errorPages[fn] = strings.TrimSpace(params) == ")"
				}
				out[strings.TrimSuffix(name, ".html")+"_gen.go"] = code
			case strings.EqualFold(path.Ext(name), ".html"):
				return fmt.Errorf("%s: use a lowercase .html extension", name)
			case strings.HasSuffix(name, "_gen.go"):
				// ReadDir sorts name.html before name_gen.go.
				if _, live := out[name]; live {
					continue
				}
				old, err := readOutput(in.Source, name)
				if err != nil {
					return err
				}
				if generatedViewPackage(name, old) == pkg.Name() {
					obsolete[name] = old
				}
			}
		}
	}
	return checkNotFoundViews(in, errorPages)
}

func checkNotFoundViews(in input, pages map[string]bool) error {
	for _, r := range in.Routes {
		if r.NotFound != "" && !pages[r.NotFound] {
			return fmt.Errorf("config/routes.go: %s.NotFound needs {{ view %s() }} in app/views/errors with no parameters", r.Name, r.NotFound)
		}
	}
	return nil
}

// A matching source marker can identify a moved output, but only the
// original package may replace or remove it.
func generatedViewPackage(name, data string) string {
	body, marked := strings.CutPrefix(data, header+"package ")
	pkg, _, _ := strings.Cut(body, "\n")
	base := strings.TrimSuffix(path.Base(name), "_gen.go")
	_, line, _ := strings.Cut(body, "\n//line ")
	if marked && identifier.MatchString(pkg) && identifier.MatchString(base) &&
		strings.HasPrefix(line, base+".html:1\nfunc ") {
		return pkg
	}
	return ""
}

func removeViews(ctx context.Context, root *os.Root, obsolete files) error {
	for name, old := range obsolete {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := unchanged(root.FS(), name, old); err != nil {
			return err
		}
		html := strings.TrimSuffix(name, "_gen.go") + ".html"
		if _, err := fs.Lstat(root.FS(), html); err == nil {
			return fmt.Errorf("%s appeared during generation, retry go tool tram generate", html)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := root.Remove(filepath.FromSlash(name)); err != nil {
			return err
		}
	}
	return nil
}

// Scaffolding checks both declarations even before a view has been compiled.
func viewFunction(signature string) string {
	fn, _, ok := strings.Cut(signature, "(")
	if !ok || !token.IsIdentifier(fn) || !ast.IsExported(fn) {
		return ""
	}
	return fn
}

func templateName(fn string) string { return "template" + fn }

// Keep Go expressions in the generated function. The standard HTML template
// sees only positional slots and ranges, never an application object.
func compileView(module, name, src string) (string, error) {
	return modelPackages(nil).compileView(module, name, src)
}

func (owners modelPackages) compileView(module, name, src string) (string, error) {
	file, pkg := path.Base(name), path.Base(path.Dir(name))
	if !identifier.MatchString(pkg) || !identifier.MatchString(strings.TrimSuffix(file, ".html")) {
		return "", fmt.Errorf("expected snake_case package and file")
	}
	first, body, ok := strings.Cut(src, "\n")
	signature, found := directive(first, "view")
	if !ok || !found {
		return "", fmt.Errorf("expected {{ view Name(parameters) }} on line 1")
	}
	fn := viewFunction(signature)
	if fn == "" {
		return "", fmt.Errorf("expected exported view name")
	}
	var code, markup strings.Builder
	line := 2
	layout := ""
	if second, rest, ok := strings.Cut(body, "\n"); ok {
		if call, found := directive(second, "layout"); found {
			expr, err := parser.ParseExpr(call)
			if _, ok := expr.(*ast.CallExpr); err != nil || !ok {
				return "", fmt.Errorf("line 2: expected layout call")
			}
			layout = strings.TrimSuffix(call, ")")
			if !strings.HasSuffix(layout, "(") {
				layout += ", "
			}
			body = rest
			line++
		}
	}
	local := viewLocals(signature, layout, body)
	root := local("data", 0)
	fmt.Fprintf(&code, "//line %s:1\nfunc %s view.HTML {\nvar %s view.Data\n", file, signature, root)

	// Each conditional branch is a zero-or-one row group. Loops add one
	// row per iteration. Slot numbers restart in the inner scope.
	type block struct {
		slots     int
		data, add string
		allowElse bool
	}
	stack := []block{{data: root}}
	group := 0
	for {
		text, tail, found := strings.Cut(body, "{{")
		markup.WriteString(text)
		if !found {
			break
		}
		line += strings.Count(text, "\n")
		raw, rest, closed := strings.Cut(tail, "}}")
		if !closed || strings.Contains(raw, "\n") || strings.TrimSpace(raw) == "" {
			return "", fmt.Errorf("line %d: expected one expression within {{ }}", line)
		}
		body = rest
		expr := strings.TrimSpace(raw)
		depth := len(stack) - 1
		current := &stack[depth]
		switch expr {
		case "end":
			if depth == 0 {
				return "", fmt.Errorf("line %d: unexpected end", line)
			}
			fmt.Fprintf(&code, "%s(%s)\n}\n", current.add, current.data)
			markup.WriteString("{{end}}")
			stack = stack[:depth]
			continue
		case "else":
			if !current.allowElse {
				return "", fmt.Errorf("line %d: unexpected else", line)
			}
			// Both arms need the same two slots in the parent. On the
			// true path reserve an empty group for the skipped else.
			parent := &stack[depth-1]
			group++
			fmt.Fprintf(&markup, "{{end}}{{range index . %d}}", parent.slots)
			parent.slots++
			fmt.Fprintf(&code, "%s(%s)\n%s.Group() // empty else branch\n} else {\n", current.add, current.data, parent.data)
			*current = block{data: current.data, add: local("add", group)}
			fmt.Fprintf(&code, "%s := %s.Group()\nvar %s view.Data\n", current.add, parent.data, current.data)
			continue
		}
		index := current.slots
		current.slots++
		isIf := strings.HasPrefix(expr, "if ")
		if isIf || strings.HasPrefix(expr, "for ") {
			group++
			child := block{data: local("data", depth+1), add: local("add", group), allowElse: isIf}
			stack = append(stack, child)
			fmt.Fprintf(&markup, "{{range index . %d}}", index)
			fmt.Fprintf(&code, "%s := %s.Group()\n//line %s:%d\n%s {\nvar %s view.Data\n", child.add, current.data, file, line, expr, child.data)
			continue
		}
		expr, render := strings.CutPrefix(expr, "render ")
		if _, err := parser.ParseExpr(expr); err != nil {
			return "", fmt.Errorf("line %d: %w", line, err)
		}
		fmt.Fprintf(&markup, "{{index . %d}}", index)
		fmt.Fprintf(&code, "//line %s:%d\n", file, line)
		if render {
			fmt.Fprintf(&code, "%s.Include(%s)\n", current.data, expr)
		} else {
			fmt.Fprintf(&code, "%s.Text(view.Text(%s))\n", current.data, expr)
		}
	}
	if len(stack) != 1 {
		return "", fmt.Errorf("missing {{ end }}")
	}
	result := templateName(fn) + ".Render(" + root + ")"
	if layout != "" {
		fmt.Fprintf(&code, "//line %s:2\n", file)
		result = layout + result + ")"
	}
	fmt.Fprintf(&code, "return %s\n}\n", result)
	// Trigger html/template's context analysis now, including both branches
	// of every range. Empty slices need no model values.
	tmpl, err := template.New(file).Parse(markup.String())
	if err != nil {
		return "", err
	}
	if err = tmpl.Execute(io.Discard, make([][]any, stack[0].slots)); err != nil {
		return "", err
	}
	literal := strconv.Quote(markup.String())
	if !strings.ContainsAny(markup.String(), "`\r\x00") {
		literal = "`" + markup.String() + "`"
	}
	fmt.Fprintf(&code, "\nvar %s = view.MustParse(%q, %s)\n", templateName(fn), file, literal)
	return owners.viewSource(module, pkg, code.String())
}

// Reserve identifiers from the author's Go before choosing temporary names.
// A later expression can refer to a parameter shadowed by an earlier group.
func viewLocals(signature, layout, body string) func(string, int) string {
	var src strings.Builder
	fmt.Fprintln(&src, signature)
	fmt.Fprintln(&src, layout)
	for {
		_, tail, ok := strings.Cut(body, "{{")
		if !ok {
			break
		}
		expr, rest, _ := strings.Cut(tail, "}}")
		fmt.Fprintln(&src, expr)
		body = rest
	}

	var scan scanner.Scanner
	file := token.NewFileSet().AddFile("", -1, src.Len())
	// The parser reports errors with HTML line numbers.
	scan.Init(file, []byte(src.String()), func(token.Position, string) {}, 0)
	used := map[string]bool{}
	for {
		_, tok, name := scan.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.IDENT {
			used[name] = true
		}
	}
	return func(base string, n int) string {
		name := base + strconv.Itoa(n)
		for used[name] {
			name += "_"
		}
		return name
	}
}

func directive(line, key string) (string, bool) {
	line, ok := strings.CutPrefix(strings.TrimSpace(line), "{{")
	if !ok {
		return "", false
	}
	line, ok = strings.CutSuffix(line, "}}")
	if !ok {
		return "", false
	}
	return strings.CutPrefix(strings.TrimSpace(line), key+" ")
}

func (owners modelPackages) viewSource(module, pkg, code string) (string, error) {
	prefix := "package " + pkg + "\n\n"
	f, err := parser.ParseFile(token.NewFileSet(), "", prefix+code, 0)
	if err != nil {
		return "", err
	}
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Obj == nil {
				used[id.Name] = true
			}
		}
		return true
	})
	var imports strings.Builder
	imports.WriteString("import (\n")
	for _, suffix := range []string{"/app/models", "/routes", "/app/views/layouts", "/app/views/partials"} {
		if used[path.Base(suffix)] {
			fmt.Fprintf(&imports, "%q\n", module+suffix)
		}
	}
	// Only parameter types opt in. A calendar.Style() in the body may
	// refer to an app helper and must not acquire a new import.
	if len(owners) > 0 {
		types := map[string]bool{}
		// compileView emits the view function first.
		fn := f.Decls[0].(*ast.FuncDecl)
		ast.Inspect(fn.Type.Params, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				types[ident(sel.X)] = true
			}
			return true
		})
		for _, name := range slices.Compact(slices.Sorted(maps.Values(owners))) {
			if types[name] {
				fmt.Fprintf(&imports, "%q\n", module+"/"+modelDir(name))
			}
		}
	}
	imports.WriteString("\"github.com/tramhq/tram/view\"\n)\n\n")
	return prefix + imports.String() + code, nil
}
