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

// Each segment matches one literal or one wildcard. Reject even overlaps
// that ServeMux resolves by specificity. Otherwise a generated helper could
// point at another action for some values. Only aliases have a final slash,
// so their canonical paths already cover every possible overlap.
func checkPatterns(routes route.Map) error {
	type pattern struct {
		method, url, resource string
		parts                 []string
	}
	all := endpoints(routes)
	ordinary := make(map[string]int, len(all))
	seen := make([]pattern, 0, len(all))
	var custom []pattern
	for _, e := range all {
		// Compare the registered patterns but report the original declarations.
		path, _ := showPattern(e.url)
		current := pattern{e.method, e.url, e.resource.Name, strings.Split(path, "/")}
		conflict := func(prior pattern) error {
			return fmt.Errorf("overlapping %s patterns %q (%s) and %q (%s)", e.method, prior.url, prior.resource, e.url, e.resource.Name)
		}

		// Ordinary routes of the same length have wildcards in the same
		// positions. Only custom Show paths need pairwise comparisons.
		candidates := seen
		if e.resource.Path == "" {
			for i, part := range current.parts {
				if strings.HasPrefix(part, "{") {
					current.parts[i] = "{}"
				}
			}
			key := e.method + strings.Join(current.parts, "/")
			if prior, ok := ordinary[key]; ok {
				return conflict(seen[prior])
			}
			ordinary[key] = len(seen)
			candidates = custom
		} else {
			custom = append(custom, current)
		}
		for _, prior := range candidates {
			if prior.method == e.method && overlap(prior.parts, current.parts) {
				return conflict(prior)
			}
		}
		seen = append(seen, current)
	}
	return nil
}

func overlap(left, right []string) bool {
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
