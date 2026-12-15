package generate

import (
	"cmp"
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/tramhq/tram/internal/schema"
	"github.com/tramhq/tram/route"
)

//go:embed seed/*.tmpl
var seeds embed.FS

var seedTemplates = template.Must(template.New("seed").Delims("[[", "]]").ParseFS(seeds, "seed/*.tmpl"))

type seedField struct {
	Key, Name, Label, Column, Sample string
}

func (f seedField) Integer() bool { return f.Column == "Integer" }

// Scaffold fields are public. Leave common credential controls empty even
// when their names appear on an ordinary resource instead of an auth form.
func (f seedField) Refill() bool {
	switch f.Key {
	case "password", "password_confirmation", "current_password", "new_password", "token", "secret", "api_key":
		return false
	}
	return true
}

type scaffold struct {
	ModelPackage, ModelQualifier        string
	ControllerPackage, GoPackage        string
	Module, Version                     string
	Name, Key, Table, Collection        string
	Label, PluralLabel, SingularLabel   string
	Parent, ParentKey, ParentCollection string
	ParentLabel                         string
	Fields                              []seedField
}

// A resource called Item, for example, should not lose its name to a
// local slice named items. Only alias the imports that would collide.
func (s scaffold) pagePackage(table string) string {
	switch table {
	case s.ModelPackage, "models", "routes", "items", "messages", "errors":
		return "pageViews"
	}
	return table
}

func (s scaffold) Pages() string  { return s.pagePackage(s.Table) }
func (s scaffold) Models() string { return cmp.Or(s.ModelPackage, "models") }

// Render named imports with an alias first. Keep the ordinary package
// spelling unless another identifier in this file could shadow it.
func (s scaffold) render(name string) (string, error) {
	render := func() (string, error) {
		var b strings.Builder
		err := seedTemplates.ExecuteTemplate(&b, name+".tmpl", s)
		return b.String(), err
	}
	s.ModelQualifier = s.Models()
	if s.ModelPackage == "" {
		return render()
	}
	s.ModelQualifier += "Models"
	code, err := render()
	if err != nil || !strings.Contains(code, s.ModelImport()) {
		return code, err
	}
	file, err := parser.ParseFile(token.NewFileSet(), "", code, parser.SkipObjectResolution)
	if err != nil {
		return "", err
	}
	for n := range ast.Preorder(file) {
		if id, ok := n.(*ast.Ident); ok && id != file.Name && id.Name == s.ModelPackage {
			return code, nil
		}
	}
	s.ModelQualifier = s.ModelPackage
	return render()
}

func (s scaffold) ModelImport() string {
	path := strconv.Quote(s.Module + "/" + modelDir(s.ModelPackage))
	if s.ModelQualifier != s.Models() {
		return s.ModelQualifier + " " + path
	}
	return path
}

func (s scaffold) ListHelper() string {
	return strings.ToLower(s.Name[:1]) + s.Name[1:] + "List"
}

// An existing index may use any "_on_" as the table/column separator.
// Check for overlapping separators too, as in orders_on_on_account_id_and_id.
func (s scaffold) ExplicitIndexName() string {
	name := s.Table + "_on_" + s.ParentKey + "_id_and_id"
	if len("index_")+len(name) <= 63 && strings.Index(name, "_on_") == strings.LastIndex(name, "_on_") {
		return ""
	}
	sum := sha256.Sum256([]byte(s.Table + "\x00" + s.ParentKey))
	return fmt.Sprintf("index_%.40s_%x", s.Table, sum[:8])
}

func (s scaffold) RefillInteger() bool {
	return slices.ContainsFunc(s.Fields, func(f seedField) bool { return f.Integer() && f.Refill() })
}

func (s scaffold) First() seedField  { return s.Fields[0] }
func (s scaffold) Rest() []seedField { return s.Fields[1:] }

func (s scaffold) StringFields() []seedField {
	var fields []seedField
	for _, f := range s.Fields {
		if !f.Integer() {
			fields = append(fields, f)
		}
	}
	return fields
}

// Scaffold reads routes and registered migrations. It needs neither a
// schema dump nor a working controller, even for a pending parent.
func Scaffold(ctx context.Context, dir, name string, fields []string, registered func(context.Context) ([]string, error)) ([]string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	module, err := modulePath(root.FS())
	if err != nil {
		return nil, err
	}
	plan := newSeedPlan(root)
	config, err := plan.read("config/routes.go")
	if err != nil {
		return nil, err
	}
	owners := modelPackages{}
	routes, err := readConfig([]byte(config), owners)
	if err != nil {
		return nil, fmt.Errorf("config/routes.go: %w", err)
	}
	pkg, baseName, named := strings.Cut(name, ".")
	if named {
		if !validModelPackage(pkg) {
			return nil, fmt.Errorf("invalid model package %q, use a name like calendar.Event", pkg)
		}
		name = baseName
	}
	s, err := describeScaffold(name, fields, routes)
	if err != nil {
		return nil, err
	}
	if owners[s.Table] != "" {
		return nil, fmt.Errorf("config/routes.go: ModelPackages already declares %s", s.Table)
	}
	if s.Parent != "" {
		s.ModelPackage = owners[s.ParentKey+"s"]
		if named && pkg != s.ModelPackage {
			return nil, fmt.Errorf("scaffold %s without a package to follow %s in %s", s.Name, s.Parent, modelDir(s.ModelPackage))
		}
	} else if named {
		s.ModelPackage = pkg
		s.ControllerPackage = pkg
	}
	dirs := moduleDirs{}
	for _, dir := range []string{modelDir(s.ModelPackage), path.Join("app/controllers", s.ControllerPackage), "db/migrate"} {
		if err := dirs.check(root.FS(), dir); err != nil {
			return nil, err
		}
	}
	s.Module = module
	s.GoPackage = cmp.Or(s.ControllerPackage, "controllers")
	if s.ModelPackage != "" {
		if _, err := scaffoldPackage(root.FS(), modelDir(s.ModelPackage), s.ModelPackage); err != nil {
			return nil, err
		}
		if s.Parent == "" {
			s.GoPackage, err = scaffoldPackage(root.FS(), "app/controllers/"+s.ControllerPackage, "")
			if err != nil {
				return nil, err
			}
		}
	}
	config, err = appendRoutes(config, routes, s.Parent == "", s.routeEntry)
	if err != nil {
		return nil, err
	}
	if s.ModelPackage != "" {
		owners[s.Table] = s.ModelPackage
		plan.owners = owners
		config, err = appendModelPackage(config, s.Table, s.ModelPackage)
		if err != nil {
			return nil, err
		}
	}
	plan.next["config/routes.go"] = config

	model, err := modelStem(root.FS(), s.ModelPackage, s.Key)
	if err != nil {
		return nil, err
	}
	// Creation tests use the app's fixtures and full router even when
	// the controller has a smaller router of its own.
	test, err := controllerStem(root.FS(), "", s.Table)
	if err != nil {
		return nil, err
	}
	controller := test
	if s.ControllerPackage != "" {
		controller, err = controllerStem(root.FS(), s.ControllerPackage, s.Table)
		if err != nil {
			return nil, err
		}
	}
	base := "app/views/" + s.Table + "/"
	files := map[string]string{
		model + ".go":                       "model",
		"apptest/" + s.Key + "_fixtures.go": "fixtures",
		controller + ".go":                  "controller",
		test + "_test.go":                   "controller_test",
		base + "input.go":                   "input",
	}
	if s.Parent == "" {
		files[base+"index.html"] = "index"
		files[base+"show.html"] = "show"
	} else {
		files[base+"index.html"] = "nested"
		files[base+"list.html"] = "partial"
		parent := "app/views/" + s.ParentKey + "s"
		files[parent+"/"+s.Key+"_list.go"] = "list_helper"
		if err := checkOldPath(root.FS(), "app/views/partials/"+s.Key+"_input.go", base+"input.go"); err != nil {
			return nil, err
		}
		if err := checkOldPath(root.FS(), "app/views/partials/"+s.Table+".html", base+"list.html"); err != nil {
			return nil, err
		}
		if err := checkViewNames(root.FS(), parent, s.Pages(), s.ListHelper()); err != nil {
			return nil, err
		}
		if err := checkViewNames(root.FS(), "app/views/"+s.Table, "",
			"Input", "Index", "List", templateName("Index"), templateName("List")); err != nil {
			return nil, err
		}
		if err := s.connectParent(plan, routes); err != nil {
			return nil, err
		}
	}
	if err := checkMigrationPaths(root.FS(), s.Table); err != nil {
		return nil, err
	}
	// Reject conflicts before executing app initialization. apply checks
	// the paths again after the inspector exits.
	if err := plan.checkTarget("config/routes.go", dirs); err != nil {
		return nil, err
	}
	for _, path := range slices.Sorted(maps.Keys(files)) {
		if err := plan.checkTarget(path, dirs); err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	versions, err := registered(ctx)
	if err != nil {
		return nil, err
	}
	s.Version, err = createTableVersion(s.Table, versions, time.Now())
	if err != nil {
		return nil, err
	}
	files["db/migrate/"+scaffoldStem(s.Version)+".go"] = "migration"
	for _, path := range slices.Sorted(maps.Keys(files)) {
		src, err := s.render(files[path])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		src = strings.TrimRight(src, "\n") + "\n"
		if strings.HasSuffix(path, ".go") {
			code, err := format.Source([]byte(src))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			src = string(code)
		}
		plan.next[path] = src
	}
	return plan.apply(ctx, module)
}

var modelName = regexp.MustCompile(`^[A-Z][a-zA-Z0-9]*$`)

func describeScaffold(name string, args []string, routes route.Map) (scaffold, error) {
	var s scaffold
	if !modelName.MatchString(name) {
		return s, fmt.Errorf("expected a singular model name like BlogPost, got %q", name)
	}
	var key strings.Builder
	for i, c := range name {
		if i > 0 && c >= 'A' && c <= 'Z' {
			key.WriteByte('_')
		}
		key.WriteRune(c)
	}
	s.Key = strings.ToLower(key.String())
	s.Name, s.Table = name, s.Key+"s"
	if !plural(s.Table) || exported(s.Key) != name {
		return s, fmt.Errorf("unsupported model name %q", name)
	}
	s.Collection = exported(s.Table)
	s.SingularLabel = strings.ReplaceAll(s.Key, "_", " ")
	s.PluralLabel = s.SingularLabel + "s"
	s.Label = label(s.Table)
	switch s.Table {
	case "partials", "layouts":
		return s, fmt.Errorf("%s is reserved for shared views", s.Table)
	}
	for _, r := range routes {
		if r.Name == s.Table {
			return s, fmt.Errorf("resource %s already exists", s.Table)
		}
	}
	seen := map[string]bool{"ID": true, "CreatedAt": true, "UpdatedAt": true, "Published": true, "Validate": true}
	for _, arg := range args {
		key, kind, ok := strings.Cut(arg, ":")
		if !ok || len(key) > 63 || !identifier.MatchString(key) {
			return s, fmt.Errorf("expected a field like title:string, got %q", arg)
		}
		f := seedField{Key: key, Name: exported(key), Label: label(key)}
		switch kind {
		case "string", "text", "integer":
			f.Column = exported(kind)
			if f.Integer() {
				if err := schema.CheckIntegerName(key); err != nil {
					return s, err
				}
				// Distinct values catch swapped fields in the generated test.
				f.Sample = fmt.Sprint(4900 + len(s.Fields))
			} else {
				f.Sample = "Sample " + f.Label
			}
			s.Fields = append(s.Fields, f)
		case "references":
			if !schema.ValidColumnName(key + "_id") {
				return s, fmt.Errorf("invalid reference column %q, use up to 63 bytes", key+"_id")
			}
			if seen[f.Name+"ID"] {
				return s, fmt.Errorf("duplicate or reserved field %q", key)
			}
			if s.Parent != "" {
				if key == s.Key {
					return s, fmt.Errorf("cannot combine a self reference to %s with %s", name, s.Parent)
				}
				return s, fmt.Errorf("scaffold supports one parent. For multiple references, write a migration in db/migrate using t.References, run go tool tram db:migrate and write your queries in app/models")
			}
			s.Parent, s.ParentKey = f.Name, key
			s.ParentCollection, s.ParentLabel = exported(key+"s"), strings.ReplaceAll(key, "_", " ")
			parent := slices.IndexFunc(routes, func(r route.Resource) bool {
				return r.Name == key+"s" && r.Under == "" && r.Only&route.Show != 0 && len(r.Permit) > 0
			})
			if parent < 0 {
				return s, fmt.Errorf("scaffold %s as a top-level resource before %s", s.Parent, name)
			}
			s.ControllerPackage = routes[parent].ControllerPackage
			// Before migration, Permit tells us which parent fields already
			// exist. The migration checks all columns, including private ones.
			for _, field := range routes[parent].Permit {
				if exported(field) == s.Collection {
					return s, fmt.Errorf("parent field %q conflicts with %s.%s(). Rename the field or choose another model name", field, s.Parent, s.Collection)
				}
			}
			f.Name += "ID"
		default:
			return s, fmt.Errorf("unsupported field %q, use string, text, integer or references", arg)
		}
		if seen[f.Name] {
			return s, fmt.Errorf("duplicate or reserved field %q", key)
		}
		seen[f.Name] = true
	}
	if len(s.Fields) == 0 {
		return s, fmt.Errorf("expected at least one string, text or integer field")
	}
	return s, nil
}

func label(key string) string {
	return strings.ToUpper(key[:1]) + strings.ReplaceAll(key[1:], "_", " ")
}

// Check both spellings, including files the Go build might skip.
// Only registrations determine migration order.
func checkMigrationPaths(src fs.FS, table string) error {
	if err := checkDirs(src, "db/migrate"); err != nil {
		return err
	}
	entries, err := fs.ReadDir(src, "db/migrate")
	if err != nil {
		return err
	}
	legacy := "_create_" + table + ".go"
	current := "_" + scaffoldStem("create_"+table) + ".go"
	for _, e := range entries {
		if matchesMigration(e.Name(), legacy) || matchesMigration(e.Name(), current) {
			return fmt.Errorf("migration for %s already exists", table)
		}
	}
	return nil
}

func createTableVersion(table string, versions []string, now time.Time) (string, error) {
	suffix := "_create_" + table
	for _, version := range versions {
		if matchesMigration(version, suffix) {
			return "", fmt.Errorf("migration to create %s already registered, check db/migrate", table)
		}
	}
	return migrationVersion(suffix, versions, now)
}
