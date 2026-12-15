package generate

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tramhq/tram/route"
)

func controllerGroups(routes route.Map) map[string]route.Map {
	groups := map[string]route.Map{}
	for _, r := range routes {
		if pkg := r.ControllerPackage; pkg != "" {
			groups[pkg] = append(groups[pkg], r)
		}
	}
	return groups
}

// Both parts are lowercase ASCII identifiers. Capitalize only the first
// letter so the boundary is unambiguous and id stays distinct from i_d.
func capitalized(name string) string { return strings.ToUpper(name[:1]) + name[1:] }

func controllerField(r route.Resource) string {
	return capitalized(r.ControllerPackage) + capitalized(r.Name)
}

func groupFile(pkg string) string { return "internal/router/" + pkg + "/group_gen.go" }
func groupAliases(pkg string) string {
	return "internal/router/" + pkg + "/internal/controllers/aliases_gen.go"
}

func groupMarker(name string) string {
	return "// " + name + " from config/routes.go.\n"
}

// Check the destination as well as the package. Both files can have
// package controllers when the app chose that name for a group.
func groupDestination(name string) (group, pkg string) {
	rest, ok := strings.CutPrefix(name, "internal/router/")
	group, _, _ = strings.Cut(rest, "/")
	if ok && validControllerPackage(group) {
		switch name {
		case groupFile(group):
			return group, group
		case groupAliases(group):
			return group, "controllers"
		}
	}
	return "", ""
}

func groupOutput(name, pkg, data string) bool {
	return strings.HasPrefix(data, header+groupMarker(name)+"package "+pkg+"\n")
}

// A retired router can still serve the old action to an isolated test.
// Check the two known slots independently in case a write was interrupted.
func obsoleteRouters(src fs.FS, out files) (files, error) {
	const dir = "internal/router"
	if err := checkDirs(src, dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(src, dir)
	if err != nil {
		return nil, err
	}
	obsolete := files{}
	for _, entry := range entries {
		group := entry.Name()
		if !entry.IsDir() || !validControllerPackage(group) {
			continue
		}
		for _, name := range []string{groupFile(group), groupAliases(group)} {
			if _, active := out[name]; active {
				continue
			}
			data, err := readOutput(src, name)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			_, pkg := groupDestination(name)
			if groupOutput(name, pkg, data) {
				obsolete[name] = data
			}
		}
	}
	return obsolete, nil
}

func removeRouters(ctx context.Context, root *os.Root, obsolete files) error {
	if len(obsolete) == 0 {
		return nil
	}
	routes, err := loadRoutes(root.FS())
	if err != nil {
		return err
	}
	groups := controllerGroups(routes)
	for name, old := range obsolete {
		group, pkg := groupDestination(name)
		if group == "" || groups[group] != nil || !groupOutput(name, pkg, old) {
			return fmt.Errorf("refusing to remove %s: check config/routes.go and retry go tool tram generate", name)
		}
		if err := unchanged(root.FS(), name, old); err != nil {
			return err
		}
	}
	for name, old := range obsolete {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := unchanged(root.FS(), name, old); err != nil {
			return err
		}
		if err := root.Remove(filepath.FromSlash(name)); err != nil {
			return err
		}
	}
	return nil
}
