package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishingWorkflow(t *testing.T) {
	app := newWorkflow(t, "blog")
	app.tram("generate", "scaffold", "Post", "title:string", "body:text")
	const group = "app/controllers/publishing"
	if err := os.Mkdir(filepath.Join(app.dir, group), 0755); err != nil {
		t.Fatal(err)
	}
	const parent = "app/controllers/posts.go"
	app.write(group+"/posts.go", strings.Replace(app.read(parent), "package controllers", "package publishing", 1))
	if err := os.Remove(filepath.Join(app.dir, parent)); err != nil {
		t.Fatal(err)
	}
	const routes = "config/routes.go"
	app.write(routes, strings.Replace(app.read(routes), `Name: "posts",`, `Name: "posts", ControllerPackage: "publishing",`, 1))

	const pages = "app/controllers/pages.go"
	original := app.read(pages)
	app.write(pages, original+"\nfunc unfinished(")
	app.tram("generate", "scaffold", "Citation", "post:references", "caption:string", "url:string")
	app.tram("db:migrate")
	app.tram("generate", "--check")
	example, err := os.ReadFile("testdata/publishing/citation_test.go")
	if err != nil {
		t.Fatal(err)
	}
	app.write(group+"/citation_test.go", string(example))
	if out := app.run("test", "-count=1", "-v", "./"+group); !strings.Contains(out, "--- PASS: TestCitation (") {
		t.Fatal(out)
	}

	app.write(pages, original)
	if out := app.run("test", "-count=1", "-v", "./app/controllers"); !strings.Contains(out, "--- PASS: TestCreateCitation (") {
		t.Fatal(out)
	}
}
