package generate

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

// ListRoutes reads only the route declaration, even during an incomplete edit.
func ListRoutes(ctx context.Context, dir string, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	routes, err := loadRoutes(root.FS())
	if err != nil {
		return err
	}
	if err := checkPathNames(routes); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, `Declared in config/routes.go (app, schema and live routes unchecked)
PERMIT lists declared body fields Tram binds. A dash in this column means
no generated binding. Check the controller for other inputs, including uploads.`); err != nil {
		return err
	}

	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "METHOD\tURL\tACTION\tHELPER\tPERMIT")
	for _, e := range endpoints(routes) {
		r := e.resource
		action := exported(r.Name) + "Controller." + e.action
		if r.ControllerPackage != "" {
			action = "app/controllers/" + r.ControllerPackage + "." + action
		}
		permit := "-"
		if e.action == "Redirect" {
			action = "Redirect to /" + segment(r)
		}
		if e.action == "Create" && len(r.Permit) > 0 {
			permit = strings.Join(r.Permit, ", ")
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", e.method, e.url, action, e.helper(), permit)
		if r.HTMLAliases {
			// Only the canonical URL has a helper.
			for _, suffix := range []string{".html", "/", ".html/"} {
				fmt.Fprintf(table, "%s\t%s%s\t%s\t-\t-\n", e.method, r.Path, suffix, action)
			}
		}
	}
	return table.Flush()
}

func (e endpoint) helper() string {
	r := e.resource
	var args []string
	if r.Path != "" {
		pattern, _ := showPattern(r.Path)
		args = segmentNames(pattern)
	} else {
		if r.Under != "" {
			args = append(args, namesFor(r).parentID)
		}
		if e.action == "Show" {
			args = append(args, "id")
		}
	}
	return e.pattern + "Path(" + strings.Join(args, ", ") + ")"
}
