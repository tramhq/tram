package project

import (
	"os"
	"strings"
	"testing"
)

// Run with go test ./internal/project -run '^TestOpenForm$' -count=1.
// Change the last argument of FormInt64 in testdata/cues/timed_cues.go to
// true. The app still builds, but the missing shift now confirms zero.
func TestOpenForm(t *testing.T) {
	app := newWorkflow(t, "chime")
	app.tram("generate", "scaffold", "Shift", "label:string", "beats:integer")
	app.tram("generate", "scaffold", "Cue", "label:string")
	app.tram("db:migrate")
	app.tram("generate", "migration", "add", "cues", "beats:integer")
	app.tram("generate", "migration", "add", "cues", "confirmed:boolean")

	app.write("config/routes.go", `package config

import "github.com/tramhq/tram/route"

var Routes = route.Map{
	{Name: "pages", Only: route.Index},
	{Name: "shifts", Only: route.Index | route.Show | route.Create, Permit: []string{"label", "beats"}},
	{Name: "cues", Only: route.Index | route.Show | route.Create, Permit: []string{"label", "beats"}},
	{Name: "timed_cues", Only: route.Create, Form: true},
}
`)
	const index = "app/views/cues/index.html"
	app.write(index, app.read(index)+`
<h2>New cue with confirmed timing</h2>
<form autocomplete="off" method="post" action="{{ routes.TimedCuesPath() }}">
  <label>Label<input name="label" required></label>
  <label>Shift in beats<input name="beats" pattern="[+\-]?[0-9]+" data-tram-integer required></label>
  <button>Confirm timing</button>
</form>
`)
	const show = "app/views/cues/show.html"
	app.write(show, app.read(show)+`
{{ if record.Confirmed }}
  <p>Confirmed shift of {{ record.Beats }} beats</p>
{{ else }}
  <p>Timing unconfirmed</p>
{{ end }}
`)
	for _, file := range []string{"timed_cues.go", "timed_cues_test.go"} {
		data, err := os.ReadFile("testdata/cues/" + file)
		if err != nil {
			t.Fatal(err)
		}
		app.write("app/controllers/"+file, string(data))
	}
	app.tram("db:migrate")
	out := app.tram("test")
	for _, name := range []string{"TestRequiredShift", "TestPendingCues"} {
		if !strings.Contains(out, "--- PASS: "+name+" (") {
			t.Errorf("%s did not pass in the generated app", name)
		}
	}
}
