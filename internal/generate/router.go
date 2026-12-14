package generate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/tramhq/tram/internal/schema"
	"github.com/tramhq/tram/route"
)

// Both the generated registrations and the route listing use this order
// and these names. A redirect calls the collection helper directly.
type endpoint struct {
	resource                     route.Resource
	method, action, pattern, url string
}

func endpoints(routes route.Map) []endpoint {
	var result []endpoint
	segments := make(map[string]string, len(routes))
	for _, r := range routes {
		segments[r.Name] = segment(r)
		if r.Root {
			result = append(result, endpoint{r, "GET", "Redirect", namesFor(r).collection, "/"})
		}
	}
	for _, r := range routes {
		n := namesFor(r)
		path := "/" + segments[r.Name]
		if r.Under != "" {
			path = "/" + segments[r.Under] + "/{" + n.parentKey + "}" + path
		}
		if r.Only&route.Index != 0 {
			result = append(result, endpoint{r, "GET", "Index", n.collection, path})
		}
		if r.Only&route.Show != 0 {
			show := r.Path
			if show == "" {
				show = path + "/{id}"
			}
			result = append(result, endpoint{r, "GET", "Show", n.member, show})
		}
		if r.Only&route.Create != 0 {
			result = append(result, endpoint{r, "POST", "Create", n.collection, path})
		}
	}
	return result
}

const controllerAliases = "internal/router/internal/controllers/aliases_gen.go"

func router(in input, out files) error {
	// Keep direct Go calls, but let Go reuse the compiled router when
	// editing a controller leaves the package of aliases unchanged.
	var aliases strings.Builder
	fmt.Fprintf(&aliases, "package controllers\n\nimport appcontrollers %q\n\n", in.Module+"/app/controllers")
	seen := make(map[string]bool)
	controllerType := func(name string) string {
		if !seen[name] {
			fmt.Fprintf(&aliases, "type %s = appcontrollers.%s\n", name, name)
			seen[name] = true
		}
		return "controllers." + name
	}

	var src strings.Builder
	fmt.Fprintf(&src, `package router

import (
	"net/http"

	%q
`, in.Module+"/internal/router/internal/controllers")
	for _, r := range in.Routes {
		if !r.Form && r.Only&route.Create != 0 {
			fmt.Fprintf(&src, "\t%q\n", in.Module+"/app/models")
			break
		}
	}
	fmt.Fprintf(&src, `	%q
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

func New(database *db.Database) http.Handler {
	r := app.NewRouter(database)
	draw(r.Handle)
	return r
}

func draw(handle func(string, func(*app.Context) error)) {
`, in.Module+"/routes")
	var functions strings.Builder
	var current string
	for _, e := range endpoints(in.Routes) {
		if e.action == "Redirect" {
			fmt.Fprintf(&src, `handle("GET /{$}", func(ctx *app.Context) error {
	return ctx.Redirect(routes.%sPath())
})
`, e.pattern)
			continue
		}
		r := e.resource
		if r.Name != current {
			// Endpoints are grouped by resource. Its first pattern already
			// has a unique Go name, even when controller names coincide.
			if current != "" {
				functions.WriteString("}\n")
			}
			current = r.Name
			fmt.Fprintf(&src, "draw%s(handle)\n", e.pattern)
			fmt.Fprintf(&functions, "\nfunc draw%s(handle func(string, func(*app.Context) error)) {\n", e.pattern)
			fmt.Fprintf(&functions, "%s := new(%s)\n", controllerVar(r), controllerType(exported(r.Name)+"Controller"))
		}
		switch {
		case e.action == "Index" && r.Under == "":
			fmt.Fprintf(&functions, "handle(\"GET \"+routes.%sPattern, %s.Index)\n", e.pattern, controllerVar(r))
		case r.Path != "":
			showAction(&functions, r, e.pattern)
		case e.action == "Create":
			fields, err := permittedFields(in, r)
			if err != nil {
				return err
			}
			var params string
			name := exported(singular(r.Name)) + "Params"
			if !r.Form {
				params = "models." + name
			} else if len(fields) > 0 {
				params = controllerType(name)
			}
			action(&functions, e, params, fields)
		default:
			action(&functions, e, "", nil)
		}
	}
	src.WriteString("}\n")
	functions.WriteString("}\n")
	out[controllerAliases] = aliases.String()
	out["internal/router/router_gen.go"] = src.String() + functions.String()
	return nil
}

func controllerVar(r route.Resource) string {
	switch r.Name {
	case "controllers", "models", "routes":
		return r.Name + "Controller"
	}
	return r.Name
}

// A new column must never expand the request allowlist on its own.
func permittedFields(in input, r route.Resource) ([]schema.Column, error) {
	var fields []schema.Column
	columns, ok := in.Tables[r.Name]
	if r.Form {
		if ok {
			return nil, fmt.Errorf("config/routes.go: %s has a table, remove Form or choose a different form name", r.Name)
		}
		for _, name := range r.Permit {
			fields = append(fields, schema.Column{Name: name, Type: "text"})
		}
		return fields, nil
	}
	if !ok {
		return nil, fmt.Errorf("config/routes.go: %s.Create needs a table in db/schema.json", r.Name)
	}
	for _, name := range r.Permit {
		i := slices.IndexFunc(columns, func(c schema.Column) bool { return c.Name == name })
		if i < 0 || !columns[i].Writable() {
			return nil, fmt.Errorf("config/routes.go: %s.Permit: %q is not a writable column", r.Name, name)
		}
		fields = append(fields, columns[i])
	}
	return fields, nil
}

func action(src *strings.Builder, e endpoint, params string, fields []schema.Column) {
	r := e.resource
	fmt.Fprintf(src, "handle(%q+routes.%sPattern, func(ctx *app.Context) error {\n", e.method+" ", e.pattern)
	args := "ctx"
	id := func(variable, key string) {
		fmt.Fprintf(src, `%s, err := ctx.ID(%q)
if err != nil {
	return err
}
`, variable, key)
		args += ", " + variable
	}
	if r.Under != "" {
		n := namesFor(r)
		id(n.parentID, n.parentKey)
	}
	if e.action == "Show" {
		id("id", "id")
	}
	if e.action == "Create" {
		assignment := "form, err :="
		if len(r.Permit) == 0 {
			assignment = "_, err :="
			if r.Under != "" {
				assignment = "_, err ="
			}
		}
		fmt.Fprintf(src, `%s ctx.Form()
if err != nil {
	return err
}
`, assignment)
		for _, field := range fields {
			var method string
			var optional bool
			switch field.Type {
			case "integer":
				method, optional = "FormInt64", field.Default == "0"
			case "boolean":
				method, optional = "FormBool", field.Default == "false"
			default:
				continue
			}
			fmt.Fprintf(src, `form%s, err := ctx.%s(form, %q, %t)
if err != nil {
	return err
}
`, exported(field.Name), method, field.Name, optional)
		}
	}

	fmt.Fprintf(src, "return %s.%s(%s", controllerVar(r), e.action, args)
	if params != "" {
		fmt.Fprintf(src, ", %s{\n", params)
		for _, field := range fields {
			name := exported(field.Name)
			if field.Type != "text" {
				fmt.Fprintf(src, "%s: form%s,\n", name, name)
			} else {
				fmt.Fprintf(src, "%s: form.Get(%q),\n", name, field.Name)
			}
		}
		src.WriteString("}")
	}
	src.WriteString(")\n})\n")
}
