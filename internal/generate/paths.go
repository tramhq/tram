package generate

import (
	"fmt"
	"strings"

	"github.com/tramhq/tram/route"
)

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

func paths(in input, out files) error {
	var constants, helpers strings.Builder
	members := map[string]bool{}
	for _, r := range in.Routes {
		members[r.Name] = r.Only&route.Show != 0
	}

	seen := map[string]bool{}
	needIDs, needSegments := false, false
	for _, r := range in.Routes {
		n := namesFor(r)
		if (r.Path == "" && seen[n.collection]) || (members[r.Name] && seen[n.member]) {
			return fmt.Errorf("config/routes.go: conflicting path names for %s", r.Name)
		}
		if r.Path != "" {
			needSegments = true
			seen[n.member] = true
			showPath(&constants, &helpers, r, n.member)
			continue
		}
		seen[n.collection] = true
		args, params := "", ""
		path := n.collection + "Pattern"
		if r.Under == "" {
			fmt.Fprintf(&constants, "%sPattern = %q\n", n.collection, "/"+r.Name)
		} else {
			needIDs = true
			fmt.Fprintf(&constants, "%sSuffix = %q\n", r.Name, "/"+r.Name)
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
			seen[n.member] = true
			if args != "" {
				args += ", "
			}
			fmt.Fprintf(&constants, "%sPattern = %sPattern + \"/{id}\"\n", n.member, n.collection)
			fmt.Fprintf(&helpers, "\nfunc %sPath(%sid int64) string { return %s + \"/\" + strconv.FormatInt(id, 10) }\n", n.member, args, path)
		}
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
