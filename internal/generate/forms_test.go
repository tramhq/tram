package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormRoutes(t *testing.T) {
	dir := t.TempDir()
	const config = `package config
import "github.com/tramhq/tram/route"
var Routes = route.Map{
 {Name:"pages", Root:true, Only:route.Index},
 {Name:"books", Only:route.Show},
 {Name:"chapters", Under:"books", Only:route.Index|route.Show},
 {Name:"sessions", Form:true, Only:route.Index|route.Create, Permit:[]string{"email","password"}},
 {Name:"sign_outs", Form:true, Only:route.Create},
 {Name:"attachments", Under:"pages", Form:true, Only:route.Index|route.Create},
 {Name:"renewals", Form:true, Only:route.Create, Permit:[]string{}},
}
`
	for name, data := range map[string]string{
		"go.mod":                        "module test.example/site\n",
		"config/routes.go":              config,
		"db/schema.json":                "{}",
		"db/migrate/doc.go":             "package migrate\n",
		"app/controllers/sessions.go":   "broken app",
		"internal/router/router_gen.go": header + "broken router",
	} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func() map[string]string {
		t.Helper()
		if err := Run(t.Context(), dir); err != nil {
			t.Fatal(err)
		}
		return seedSnapshot(t, dir)
	}
	files := run()
	paths := files["routes/paths_gen.go"]
	for _, want := range []string{
		"func BookPath(id int64)",
		"func BookChaptersPath(bookID int64)",
		"func BookChapterPath(bookID, id int64)",
	} {
		if !strings.Contains(paths, want) {
			t.Errorf("missing %q in %s", want, paths)
		}
	}
	aliases := files["internal/router/internal/controllers/aliases_gen.go"]
	if !strings.Contains(aliases, `appcontrollers "test.example/site/app/controllers"`) ||
		!strings.Contains(aliases, "type SessionParams = appcontrollers.SessionParams") || strings.Count(aliases, "Params =") != 1 {
		t.Errorf("expected only the permitted form's params in %s", aliases)
	}
	router := files["internal/router/router_gen.go"]
	for _, want := range []string{
		`books.Show(ctx, id)`, `chapters.Index(ctx, bookID)`, `chapters.Show(ctx, bookID, id)`,
		`routes.SessionsPattern, sessions.Index`,
		`sessions.Create(ctx, controllers.SessionParams{`,
		`form.Get("email")`, `form.Get("password")`,
		`sign_outs.Create(ctx)`,
		`renewals.Create(ctx)`,
		`attachments.Index(ctx, pageID)`, `attachments.Create(ctx, pageID)`,
		`_, err = ctx.Form()`,
	} {
		if !strings.Contains(router, want) {
			t.Errorf("missing %q in %s", want, router)
		}
	}
	if strings.Contains(router, "/app/models") || strings.Count(router, "ctx.Form()") != 4 ||
		strings.Count(router, "_, err := ctx.Form()") != 2 || strings.Count(router, "form.Get(") != 2 {
		t.Errorf("unexpected binding in %s", router)
	}

	const adapter = "apptest/app_gen.go"
	plain := files[adapter]
	if !strings.Contains(plain, "apptest.NewWithSQLCounts(t, router.New)") {
		t.Error("missing SQL counts without setup")
	}
	if strings.Contains(plain, "/db/setup") || strings.Contains(plain, "session:") || !strings.Contains(plain, "apptest.New(t, router.New)") {
		t.Fatalf("unexpected adapter without setup: %s", plain)
	}
	setup := filepath.Join(dir, "db/setup/setup.go")
	if err := os.Mkdir(filepath.Dir(setup), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(setup, []byte("broken setup"), 0644); err != nil {
		t.Fatal(err)
	}
	got := run()[adapter]
	for _, want := range []string{
		`"test.example/site/db/setup"`,
		"apptest.New(t, router.New, setup.Systems...)",
		"apptest.NewWithSQLCounts(t, router.New, setup.Systems...)",
		"session *apptest.Session",
		"session: s,",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if err := os.Remove(setup); err != nil {
		t.Fatal(err)
	}
	if run()[adapter] != plain {
		t.Error("stale adapter after removing setup")
	}
	if _, err := Scaffold(t.Context(), dir, "Note", []string{"body:text"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(seedSnapshot(t, dir)["config/routes.go"], strings.TrimSuffix(config, "}\n")) {
		t.Error("scaffold changed form routes")
	}
	if err := Check(t.Context(), dir); err == nil || !strings.Contains(err.Error(), "notes.Create needs a table. If this Tram app owns the schema, run go tool tram db:migrate") {
		t.Fatalf("expected migration advice for the scaffold, got %v", err)
	}
}

func TestFormKeepsControllerParamsWhenTableAppears(t *testing.T) {
	dir := authApp(t)
	writeSegmentRoutes(t, dir, `
		{Name:"bookmarks", Only:route.Index|route.Create, Form:true, Permit:[]string{"address","position"}},
	`)
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	before := seedSnapshot(t, dir)
	const router = "internal/router/router_gen.go"
	binding := strings.Join(strings.Fields(before[router]), " ")
	for _, want := range []string{
		`"GET "+routes.BookmarksPattern, bookmarks.Index`,
		`"POST "+routes.BookmarksPattern`,
		`bookmarks.Create(ctx, controllers.BookmarkParams{`,
		`Address: form.Get("address")`, `Position: form.Get("position")`,
	} {
		if !strings.Contains(binding, want) {
			t.Errorf("missing %q in %s", want, before[router])
		}
	}

	// Address has no column. Position is now an integer on the model only.
	authWrite(t, dir, "db/schema.json", `{"$tram":2,"bookmarks":[
		{"name":"id","type":"integer","primary_key":true},
		{"name":"position","type":"integer"},
		{"name":"reader_id","type":"text"}
	]}`)
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	after := seedSnapshot(t, dir)
	if !strings.Contains(after["app/models/bookmark_gen.go"], "type BookmarkParams struct") ||
		!strings.Contains(after[controllerAliases], "type BookmarkParams = appcontrollers.BookmarkParams") {
		t.Error("expected separate model and controller params")
	}
	for _, file := range []string{router, controllerAliases, "routes/paths_gen.go"} {
		if after[file] != before[file] {
			t.Errorf("adding a table changed %s:\n%s", file, after[file])
		}
	}

	// The same resource without Form still requires writable model fields.
	for _, field := range []string{"address", "id"} {
		writeSegmentRoutes(t, dir, `{Name:"bookmarks", Only:route.Index|route.Create, Permit:[]string{"`+field+`"}},`)
		want := `bookmarks.Permit: "` + field + `" is not a writable column`
		if err := Run(t.Context(), dir); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("expected model Create to reject %q, got %v", field, err)
		}
	}
}

func TestLinkedInputs(t *testing.T) {
	for _, name := range []string{"db/setup", "db/setup/setup.go", "apptest", "apptest/inherited_database.go"} {
		t.Run(name, func(t *testing.T) {
			dir := copyBlog(t)
			link := filepath.Join(dir, name)
			if err := os.RemoveAll(link); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("missing", link); err != nil {
				t.Skip(err)
			}
			if err := Run(t.Context(), dir); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("expected rejection of %s, got %v", name, err)
			}
		})
	}
}

func TestInheritedAdapter(t *testing.T) {
	dir := copyBlog(t)
	file := filepath.Join(dir, "apptest/inherited_database.go")
	if err := os.WriteFile(file, []byte("package apptest\nfunc unfinished("), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	adapter, err := os.ReadFile(filepath.Join(dir, "apptest/app_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"type InheritedDatabase = apptest.InheritedDatabase",
		"inheritedDatabase().New(t, router.New, setup.Systems...)",
		"inheritedDatabase().NewWithSQLCounts(t, router.New, setup.Systems...)",
	} {
		if !strings.Contains(string(adapter), want) {
			t.Errorf("missing %s", want)
		}
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../blog/apptest/app_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "apptest/app_gen.go"))
	if err != nil || string(got) != string(want) {
		t.Fatalf("did not restore blog adapter: %v", err)
	}
}
