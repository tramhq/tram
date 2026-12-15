package generate

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/tramhq/tram/route"
)

func segment(r route.Resource) string { return cmp.Or(r.Segment, r.Name) }

// Helpers and registrations share the names, including the disambiguating
// parent prefix and path value on a nested resource.
type routeNames struct {
	collection, member  string
	parentKey, parentID string
}

func namesFor(r route.Resource) routeNames {
	n := routeNames{collection: exported(r.Name), member: exported(singular(r.Name))}
	if r.Under != "" {
		parent := singular(r.Under)
		n.collection = exported(parent) + n.collection
		n.member = exported(parent) + n.member
		n.parentKey = parent + "_id"
		n.parentID = parent + "ID"
	}
	return n
}

func checkPathNames(routes route.Map) error {
	seen := map[string]bool{}
	for _, r := range routes {
		n := namesFor(r)
		if (r.Path == "" && seen[n.collection]) || (r.Only&route.Show != 0 && seen[n.member]) {
			return fmt.Errorf("config/routes.go: conflicting path names for %s", r.Name)
		}
		if r.Path == "" {
			seen[n.collection] = true
		}
		if r.Only&route.Show != 0 {
			seen[n.member] = true
		}
	}
	return nil
}

func paths(in input, out files) error {
	if err := checkPathNames(in.Routes); err != nil {
		return err
	}
	var constants, helpers, packages strings.Builder
	members := map[string]bool{}
	for _, r := range in.Routes {
		members[r.Name] = r.Only&route.Show != 0
		if r.ControllerPackage != "" {
			fmt.Fprintf(&packages, "%s struct{}\n", controllerField(r))
		}
	}

	needIDs, needSegments := false, false
	for _, r := range in.Routes {
		n := namesFor(r)
		if r.Path != "" {
			needSegments = true
			showPath(&constants, &helpers, r, n.member)
			continue
		}
		args, params := "", ""
		path := n.collection + "Pattern"
		if r.Under == "" {
			fmt.Fprintf(&constants, "%sPattern = %q\n", n.collection, "/"+segment(r))
		} else {
			needIDs = true
			fmt.Fprintf(&constants, "%sSuffix = %q\n", r.Name, "/"+segment(r))
			fmt.Fprintf(&constants, "%sPattern = %sPattern + %q + %sSuffix\n",
				n.collection, exported(r.Under), "/{"+n.parentKey+"}", r.Name)
			if members[r.Under] {
				path = fmt.Sprintf("%sPath(%s) + %sSuffix", exported(singular(r.Under)), n.parentID, r.Name)
			} else {
				path = fmt.Sprintf(`%sPattern + "/" + strconv.FormatInt(%s, 10) + %sSuffix`, exported(r.Under), n.parentID, r.Name)
			}
			args, params = n.parentID, n.parentID+" int64"
		}

		if r.Only&(route.Index|route.Create) != 0 {
			fmt.Fprintf(&helpers, "\nfunc %sPath(%s) string { return %s }\n", n.collection, params, path)
			path = n.collection + "Path(" + args + ")"
		}
		if members[r.Name] {
			needIDs = true
			if args != "" {
				args += ", "
			}
			fmt.Fprintf(&constants, "%sPattern = %sPattern + \"/{id}\"\n", n.member, n.collection)
			fmt.Fprintf(&helpers, "\nfunc %sPath(%sid int64) string { return %s + \"/\" + strconv.FormatInt(id, 10) }\n", n.member, args, path)
		}
	}

	if packages.Len() != 0 {
		fmt.Fprintf(&helpers, "\n// ControllerPackages lets Go reject stale router packages after a move or downgrade.\ntype ControllerPackages struct {\n%s}\n", packages.String())
	}
	if len(in.ModelPackages) > 0 {
		helpers.WriteString("\n// ModelPackages lets Go reject stale model packages after a move or downgrade.\ntype ModelPackages struct {\n")
		for _, table := range slices.Sorted(maps.Keys(in.ModelPackages)) {
			fmt.Fprintf(&helpers, "%s struct{}\n", modelField(in.ModelPackages[table], table))
		}
		helpers.WriteString("}\n")
	}
	imports := ""
	if needSegments {
		imports = "import (\n\"net/url\"\n"
		if needIDs {
			imports += "\"strconv\"\n"
		}
		imports += "\n\"github.com/tramhq/tram/route\"\n)\n\n"
	} else if needIDs {
		imports = "import \"strconv\"\n\n"
	}
	out["routes/paths_gen.go"] = "package routes\n\n" + imports + "const (\n" + constants.String() + ")\n" + helpers.String()
	return nil
}
