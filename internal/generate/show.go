package generate

import (
	"fmt"
	"go/token"
	"regexp"
	"strings"

	"github.com/tramhq/tram/route"
)

var fixedSegment = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

var showExtension = regexp.MustCompile(`^\.[a-zA-Z0-9]+$`)

// ServeMux matches whole segments. The final capture includes any
// required extension, which the generated action checks before Show.
func showPattern(path string) (pattern, suffix string) {
	if i := strings.IndexByte(path, '.'); i >= 0 {
		return path[:i], path[i:]
	}
	return path, ""
}

func validatePath(path string) error {
	if !strings.HasPrefix(path, "/") {
		return fmt.Errorf("expected a literal Path starting with /")
	}
	pattern, suffix := showPattern(path)
	if suffix != "" {
		if !strings.HasSuffix(pattern, "}") || !showExtension.MatchString(suffix) {
			return fmt.Errorf("Path %q allows one alphanumeric extension on the final named segment", path)
		}
		if strings.EqualFold(suffix, ".html") {
			return fmt.Errorf("Path %q reserves .html for HTMLAliases", path)
		}
	}
	if strings.HasPrefix(pattern, "/{") && !strings.Contains(pattern[1:], "/") {
		return fmt.Errorf("Path %q needs another segment after a leading capture", path)
	}
	// The helper arguments must not shadow its imports or literals.
	seen := map[string]bool{"url": true, "route": true, "string": true, "true": true, "false": true}
	hasCapture := false
	for part := range strings.SplitSeq(pattern[1:], "/") {
		if fixedSegment.MatchString(part) {
			continue
		}
		if !strings.HasPrefix(part, "{") || !strings.HasSuffix(part, "}") {
			return fmt.Errorf("invalid segment %q in Path %q (expected a literal or {name})", part, path)
		}
		name := part[1 : len(part)-1]
		if !identifier.MatchString(name) || token.Lookup(name).IsKeyword() || seen[name] {
			return fmt.Errorf("invalid, reserved or duplicate segment name %q in Path %q", name, path)
		}
		seen[name] = true
		hasCapture = true
	}
	if !hasCapture {
		return fmt.Errorf("Path %q needs a named segment", path)
	}
	return nil
}

func (e endpoint) url() string {
	r := e.resource
	if e.action == "Redirect" {
		return "/"
	}
	if r.Path != "" {
		return r.Path
	}
	path := "/" + r.Name
	if r.Under != "" {
		path = "/" + r.Under + "/{" + namesFor(r).parentKey + "}" + path
	}
	if e.action == "Show" {
		path += "/{id}"
	}
	return path
}

// Each segment matches one literal or one wildcard. Reject even overlaps
// that ServeMux resolves by specificity. Otherwise a generated helper could
// point at another action for some values. Only aliases have a final slash,
// so their canonical paths already cover every possible overlap.
func checkReadPatterns(routes route.Map) error {
	var reads, custom []string
	for _, e := range endpoints(routes) {
		if e.method != "GET" || e.action == "Redirect" {
			continue
		}
		if e.resource.Path != "" {
			custom = append(custom, e.url())
		} else {
			reads = append(reads, e.url())
		}
	}
	for _, path := range custom {
		for _, existing := range reads {
			if overlap(path, existing) {
				return fmt.Errorf("overlapping GET patterns %q and %q", path, existing)
			}
		}
		reads = append(reads, path)
	}
	return nil
}

func overlap(a, b string) bool {
	// Compare the registered patterns but report the original declarations.
	a, _ = showPattern(a)
	b, _ = showPattern(b)
	left, right := strings.Split(a, "/"), strings.Split(b, "/")
	if len(left) != len(right) {
		return false
	}
	for i, part := range left {
		if part != right[i] && !strings.HasPrefix(part, "{") && !strings.HasPrefix(right[i], "{") {
			return false
		}
	}
	return true
}

func segmentNames(path string) []string {
	var names []string
	for part := range strings.SplitSeq(path, "/") {
		if strings.HasPrefix(part, "{") {
			names = append(names, part[1:len(part)-1])
		}
	}
	return names
}

func showPath(constants, helpers *strings.Builder, r route.Resource, member string) {
	pattern, _ := showPattern(r.Path)
	fmt.Fprintf(constants, "%sPattern = %q\n", member, pattern)
	names := segmentNames(pattern)
	fmt.Fprintf(helpers, "\nfunc %sPath(%s string) string {\n", member, strings.Join(names, ", "))
	var checks, expr []string
	rest := r.Path
	for i, name := range names {
		if i == 0 && strings.HasPrefix(pattern, "/{") {
			checks = append(checks, fmt.Sprintf("!route.ValidLeadingSegment(%s)", name))
		} else {
			checks = append(checks, fmt.Sprintf("!route.ValidSegment(%s, %t)", name, r.HTMLAliases && i == len(names)-1))
		}
		prefix, tail, _ := strings.Cut(rest, "{"+name+"}")
		expr = append(expr, fmt.Sprintf("%q + url.PathEscape(%s)", prefix, name))
		rest = tail
	}
	if rest != "" {
		expr = append(expr, fmt.Sprintf("%q", rest))
	}
	fmt.Fprintf(helpers, "if %s { return \"\" }\nreturn %s\n}\n", strings.Join(checks, " || "), strings.Join(expr, " + "))
}

func showAction(src *strings.Builder, r route.Resource, member string) {
	fmt.Fprintf(src, "show%s := func(ctx *app.Context) error {\n", member)
	pattern, suffix := showPattern(r.Path)
	names := segmentNames(pattern)
	args := "ctx"
	for i, name := range names {
		local := fmt.Sprintf("arg%d", i+1)
		switch {
		case i == 0 && strings.HasPrefix(pattern, "/{"):
			fmt.Fprintf(src, "%s, err := ctx.LeadingSegment(%q)\n", local, name)
		case i == len(names)-1 && suffix != "":
			fmt.Fprintf(src, "%s, err := ctx.SuffixedSegment(%q, %q)\n", local, name, suffix)
		default:
			fmt.Fprintf(src, "%s, err := ctx.Segment(%q, %t)\n", local, name, r.HTMLAliases && i == len(names)-1)
		}
		src.WriteString("if err != nil { return err }\n")
		args += ", " + local
	}
	fmt.Fprintf(src, "return %s.Show(%s)\n}\n", controllerVar(r), args)
	fmt.Fprintf(src, "handle(\"GET \"+routes.%sPattern, show%s)\n", member, member)
	if r.HTMLAliases {
		fmt.Fprintf(src, "handle(\"GET \"+routes.%sPattern+\"/{$}\", show%s)\n", member, member)
	}
}
