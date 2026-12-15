package project

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSharedSourceWorkflow(t *testing.T) {
	app := newWorkflow(t, "journal")
	app.tram("generate", "scaffold", "Post", "title:string")
	const stamp = "20060102150405"
	posts, err := fs.Glob(os.DirFS(app.dir), "db/migrate/*_create_posts.go")
	if err != nil || len(posts) != 1 {
		t.Fatalf("expected one Post migration, got %v, %v", posts, err)
	}
	post, err := time.Parse("db/migrate/"+stamp+"_create_posts.go", posts[0])
	if err != nil {
		t.Fatal(err)
	}
	next := post.Add(time.Second).Format(stamp)
	migration, err := os.ReadFile("testdata/journal/db/migrate/create_citations.go")
	if err != nil {
		t.Fatal(err)
	}
	app.write("db/migrate/"+next+"_create_citations.go", strings.Replace(string(migration), stamp, next, 1))

	for _, path := range []string{
		"app/models/citation.go",
		"app/controllers/citations.go",
		"app/controllers/citations_test.go",
	} {
		data, err := os.ReadFile("testdata/journal/" + path)
		if err != nil {
			t.Fatal(err)
		}
		app.write(path, string(data))
	}
	const routes = "config/routes.go"
	app.write(routes, strings.Replace(app.read(routes), "route.Map{", `route.Map{
	{Name: "citations", Under: "posts", Only: route.Create, Form: true, Permit: []string{"choice", "caption"}},`, 1))
	const pages = "app/controllers/pages.go"
	original := app.read(pages)
	app.write(pages, original+"\nfunc unfinished(")
	app.tram("db:migrate")
	app.tram("generate", "--check")
	app.write(pages, original)
	docs := app.run("doc", "-all", "./app/models")
	for _, unexpected := range []string{"type CitationParams ", "type CitationQuery ", "func Citations("} {
		if strings.Contains(docs, unexpected) {
			t.Fatalf("unexpected model declaration %q", unexpected)
		}
	}
	if out := app.run("test", "-count=1", "-v", "./app/controllers"); !strings.Contains(out, "--- PASS: TestSharedSource (") {
		t.Fatal(out)
	}

	app.tram("generate", "migration", "add", "citations", "page:integer")
	app.tram("db:migrate")
	app.tram("generate", "--check")
	app.run("test", "-count=1", "./app/controllers")
}
