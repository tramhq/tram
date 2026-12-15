package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCalendarWorkflow(t *testing.T) {
	app := newWorkflow(t, "journal")
	const paths = "routes/paths_gen.go"
	originalPaths := app.read(paths)
	app.tram("generate", "scaffold", "Post", "title:string")
	// A package name can coincide with a local, parameter or builtin.
	for _, name := range []string{"id.Venue", "res.Host", "submitted.Schedule", "input.Style", "message.Letter", "int.Number"} {
		app.tram("generate", "scaffold", name, "title:string")
	}
	// The package and the collection may share a name.
	app.tram("generate", "scaffold", "events.Event", "title:string", "starts_on:string")
	app.tram("generate", "scaffold", "Reservation", "event:references", "seats:integer")
	// Move only the controllers. A pending child follows each package independently.
	const routes = "config/routes.go"
	if err := os.Rename(filepath.Join(app.dir, "app/controllers/events"), filepath.Join(app.dir, "app/controllers/desk")); err != nil {
		t.Fatal(err)
	}
	config := strings.ReplaceAll(app.read(routes), `ControllerPackage: "events"`, `ControllerPackage: "desk"`)
	app.write(routes, config)
	const post = "app/models/post.go"
	original := app.read(post)
	app.write(post, original+"\nfunc unfinished(")
	app.tram("generate", "scaffold", "Speaker", "event:references", "name:string")
	app.tram("db:migrate")
	app.tram("generate", "--check")
	app.write("app/controllers/desk/speaker_test.go", `package events_test

import (
	"testing"

	"example.com/journal/app/models/events"
	_ "example.com/journal/db/migrate"
	"example.com/journal/internal/router/desk"
	"example.com/journal/routes"
	"github.com/tramhq/tram/apptest"
)

func TestBookSpeaker(t *testing.T) {
	s := apptest.New(t, desk.New)
	for _, title := range []string{"Morning", "Evening"} {
		s.Post(routes.EventsPath(), apptest.Form{"title": title, "starts_on": "2028-02-29"}).AssertStatus(303)
	}
	all, err := events.Events().All(s)
	if err != nil || len(all) != 2 {
		t.Fatalf("events %v, %v", all, err)
	}
	evening, morning := all[0], all[1]
	s.Post(routes.EventSpeakersPath(evening.ID), apptest.Form{"name": "Ada"}).AssertRedirect(routes.EventPath(evening.ID))
	s.Get(routes.EventPath(evening.ID)).AssertStatus(200).AssertContains("Ada")
	s.Get(routes.EventPath(morning.ID)).AssertStatus(200).AssertNotContains("Ada")
}
`)
	if out := app.run("test", "-count=1", "-v", "-run", "^TestBookSpeaker$", "./app/controllers/desk"); !strings.Contains(out, "\n--- PASS: TestBookSpeaker (") {
		t.Fatal(out)
	}
	app.write(post, original)
	if !strings.Contains(app.read("app/models/events/speaker.go"), "package events") || !strings.Contains(app.read("app/controllers/desk/speakers.go"), "events.SpeakerParams") {
		t.Fatal("child moved its model with the controller")
	}
	if out := app.run("test", "-count=1", "-v", "./app/controllers"); !strings.Contains(out, "--- PASS: TestCreateSpeaker (") {
		t.Fatal(out)
	}

	// A restored flat app must not compile a leftover named writer.
	app.write(paths, originalPaths)
	cmd := exec.CommandContext(t.Context(), "go", "test", "./app/models/events")
	cmd.Dir = app.dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "undefined: routes.ModelPackages") {
		t.Fatalf("stale models: %v\n%s", err, out)
	}
}
