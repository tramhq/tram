package generate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"

	"github.com/tramhq/tram/route"
)

// Locate the literal by syntax so even braces in a comment or a one-line
// declaration cannot move a resource outside the route map.
func appendRoutes(src string, routes route.Map, topLevel bool, entries func(root bool) string) (string, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "config/routes.go", src, 0)
	if err != nil {
		return "", err
	}
	var lit *ast.CompositeLit
	ast.Inspect(file, func(n ast.Node) bool {
		if x, ok := n.(*ast.CompositeLit); ok && selector(x.Type) == "Map" {
			lit = x
			return false
		}
		return true
	})
	if lit == nil || len(lit.Elts) != len(routes) {
		return "", fmt.Errorf("config/routes.go: expected one literal route.Map")
	}

	last := lit.Elts[len(lit.Elts)-1]
	end := set.Position(last.End()).Offset
	close := set.Position(lit.Rbrace).Offset
	root := true
	for _, r := range routes {
		root = root && !r.Root
	}
	prefix := src[:end]
	// Only the starter welcome page yields its root to a scaffold.
	// Installing account forms first leaves that page in place.
	first := lit.Elts[0]
	start, stop := set.Position(first.Pos()).Offset, set.Position(first.End()).Offset
	if topLevel && src[start:stop] == `{Name: "pages", Root: true, Only: route.Index}` && onlyAccountForms(routes[1:]) {
		prefix = src[:start] + `{Name: "pages", Only: route.Index}` + src[stop:end]
		root = true
	}
	tail := src[end:close]
	if !strings.HasPrefix(strings.TrimSpace(tail), ",") {
		prefix += ","
	}
	prefix += tail
	if !strings.HasSuffix(prefix, "\n") {
		prefix += lineEndings("\n", src)
	}
	next := prefix + lineEndings(entries(root), src) + src[close:]
	parsed, err := readRoutes([]byte(next))
	if err != nil {
		return "", fmt.Errorf("config/routes.go: %w", err)
	}
	if err := paths(input{Routes: parsed}, files{}); err != nil {
		return "", err
	}
	return next, nil
}

func (s scaffold) routeEntry(root bool) string {
	var names []string
	for _, f := range s.Fields {
		names = append(names, strconv.Quote(f.Key))
	}
	extra, actions := "", "route.Index | route.Show | route.Create"
	if s.Parent != "" {
		extra, actions = fmt.Sprintf("Under: %q, ", s.ParentKey+"s"), "route.Index | route.Create"
	} else if root {
		extra = "Root: true, "
	}
	if s.ControllerPackage != "" {
		extra += fmt.Sprintf("ControllerPackage: %q, ", s.ControllerPackage)
	}
	return fmt.Sprintf("\t{Name: %q, %sOnly: %s, Permit: []string{%s}},\n", s.Table, extra, actions, strings.Join(names, ", "))
}

// The view uses routes for links, even when the child is a Route.
func childArgument(table string) string {
	if table == "routes" {
		return "routeItems"
	}
	return table
}

// A child may have replaced its generated slice with a named model such
// as models.InvoicePage. Keep the scaffold's names, order and parent type.
func matchesShow(sig, pkg string, params []string) bool {
	fields, ok := strings.CutPrefix(sig, "{{ view Show(")
	if !ok {
		return false
	}
	fields, ok = strings.CutSuffix(fields, ") }}")
	got := strings.Split(fields, ", ")
	if !ok || len(got) != len(params) || got[0] != params[0] {
		return false
	}
	for i, want := range params {
		if got[i] == want {
			continue
		}
		name, _, _ := strings.Cut(want, " ")
		model, ok := strings.CutPrefix(got[i], name+" "+pkg+".")
		if !ok || !token.IsIdentifier(model) || !ast.IsExported(model) {
			return false
		}
	}
	return true
}

// Add explicit typed arguments only at the original scaffold's two seams.
// All unrelated bytes stay as they were. No application package is loaded.
func (s *scaffold) connectParent(plan *seedPlan, routes route.Map) error {
	table := s.ParentKey + "s"
	stem, err := controllerStem(plan.root.FS(), s.ControllerPackage, table)
	if err != nil {
		return err
	}
	code := stem + ".go"
	view := "app/views/" + table + "/show.html"
	controller, err := plan.read(code)
	if err != nil {
		return err
	}
	html, err := plan.read(view)
	if err != nil {
		return err
	}
	args, params := "record", []string{"record " + s.Models() + "." + s.Parent}
	for _, r := range routes {
		if r.Under == table {
			args += ", " + childArgument(r.Name)
			params = append(params, childArgument(r.Name)+" []"+s.Models()+"."+exported(singular(r.Name)))
		}
	}
	sig, _, newline := strings.Cut(html, "\n")
	sig = strings.TrimSuffix(sig, "\r")
	if !newline || !matchesShow(sig, s.Models(), params) {
		hint := ""
		if len(params) > 1 {
			hint = " (each child can also use an exported type from " + s.Models() + ")"
		}
		return fmt.Errorf("%s: expected scaffold signature {{ view Show(%s) }}%s, leaving your custom view untouched", view, strings.Join(params, ", "), hint)
	}
	call := "return ctx.HTML(" + s.pagePackage(table) + ".Show(" + args + "))"
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, code, controller, parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("cannot safely edit %s: %w", code, err)
	}
	// The controller directory and its Go package name can differ.
	if s.ControllerPackage != "" {
		s.GoPackage = file.Name.Name
	}
	at, noStore, err := showReturn(set, file, code, controller, s.ParentCollection+"Controller", call)
	if err != nil {
		return err
	}
	policy := ""
	if !noStore {
		policy = "ctx.NoStore()\n\t"
	}
	child := childArgument(s.Table)
	body := fmt.Sprintf(`%s, err := record.%s().All(ctx)
	if err != nil {
		return err
	}
	%sreturn ctx.HTML(%s.Show(%s, %s))`, child, s.Collection, policy, s.pagePackage(table), args, child)
	controller = controller[:at] + lineEndings(body, controller) + controller[at+len(call):]
	sigNext := strings.TrimSuffix(sig, ") }}") + ", " + child + " []" + s.Models() + "." + s.Name + ") }}"
	markup := fmt.Sprintf(`<h2><a href="{{ routes.%s%sPath(record.ID) }}">%s</a></h2>
{{ render %s(record, %s) }}
`, s.Parent, s.Collection, s.Label, s.ListHelper(), child)
	if !strings.HasSuffix(html, "\n") {
		markup = "\n" + markup
	}
	plan.next[view] = sigNext + html[len(sig):] + lineEndings(markup, html)
	plan.next[code] = controller
	return nil
}

func lineEndings(addition, original string) string {
	if strings.Contains(original, "\r\n") {
		return strings.ReplaceAll(addition, "\n", "\r\n")
	}
	return addition
}

// A matching line in a comment, example string or different method is never
// an edit point. Only the scaffold command reads the file it is about to edit.
func showReturn(set *token.FileSet, file *ast.File, path, src, receiver, call string) (int, bool, error) {
	at := -1
	noStore := false
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "Show" || fn.Recv == nil || len(fn.Recv.List) != 1 || fn.Body == nil || len(fn.Body.List) == 0 {
			continue
		}
		ptr, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
		if !ok || ident(ptr.X) != receiver {
			continue
		}
		ret, ok := fn.Body.List[len(fn.Body.List)-1].(*ast.ReturnStmt)
		if !ok || at >= 0 {
			return 0, false, fmt.Errorf("%s: expected one scaffold Show action", path)
		}
		// An earlier child or the app author may already protect this page.
		// Count only unconditional calls in this action.
		for _, stmt := range fn.Body.List {
			if src[set.Position(stmt.Pos()).Offset:set.Position(stmt.End()).Offset] == "ctx.NoStore()" {
				noStore = true
				break
			}
		}
		at = set.Position(ret.Pos()).Offset
		if src[at:set.Position(ret.End()).Offset] != call {
			return 0, false, fmt.Errorf("%s: expected %s, leaving your custom action untouched", path, call)
		}
	}
	if at < 0 {
		return 0, false, fmt.Errorf("%s: missing %s.Show", path, receiver)
	}
	return at, noStore, nil
}
