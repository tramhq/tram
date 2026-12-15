// Package route describes public resources without importing application code.
// The declaration is input to tooling. HTTP dispatch uses typed Go calls.
package route

type Map []Resource

type Resource struct {
	Name    string // plural collection name, e.g. "comments"
	Under   string // optional parent collection, e.g. "posts"
	Segment string // public URL segment instead of Name, e.g. "replies"
	Only    Actions
	// Form makes Create use controller params even if a table shares the name.
	// Permit selects string fields. An empty list omits the params argument.
	Form bool
	// Permit selects the body fields Tram binds to Create’s parameters.
	// Context.Form still returns the full form.
	Permit      []string
	Path        string // explicit Show path, e.g. "/{year}/posts/{id}.md" (extension required when present)
	HTMLAliases bool   // also serve the path with .html, / or .html/
	Root        bool   // redirect GET / to this top-level collection's index
	// ControllerPackage selects one subpackage of app/controllers.
	// Omit this field to use app/controllers itself.
	ControllerPackage string
	// NotFound names a zero-argument HTML view in app/views/errors.
	// All actions of this resource use it for missing records and invalid IDs.
	NotFound string
}

type Actions uint8

const (
	Index Actions = 1 << iota
	Show
	Create
)
