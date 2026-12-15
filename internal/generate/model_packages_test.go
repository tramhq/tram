package generate

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelPackages(t *testing.T) {
	const file = "config/routes.go"
	const model = "app/models/calendar/event_gen.go"
	const tables = `{"events":[{"name":"id","type":"integer","primary_key":true},{"name":"title","type":"text"}],"reservations":[{"name":"id","type":"integer","primary_key":true},{"name":"event_id","type":"integer","references":"events"},{"name":"seats","type":"integer"}]}`
	dir := authApp(t)
	ctx := t.Context()
	routes := seedSnapshot(t, dir)[file]
	write := func(name, data string) { authWrite(t, dir, name, data) }
	write("db/schema.json", tables)
	config := func(entries string) { write(file, routes+"\nvar ModelPackages = map[string]string{"+entries+"}\n") }
	reject := func(want string) {
		t.Helper()
		before := seedSnapshot(t, dir)
		for _, check := range []bool{true, false} {
			if err := new(pass).run(ctx, dir, check); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("want %q, got %v", want, err)
			}
			if !maps.Equal(before, seedSnapshot(t, dir)) {
				t.Fatal("changed files on rejected ownership")
			}
		}
	}
	for _, entries := range []string{
		`"events":"../desk"`,
		`"events":"models"`,
		`"events":"calendar","events":"desk"`,
		`"missing":"calendar"`,
		`"events":"calendar"`,
		`"reservations":"calendar"`,
		`"events":"calendar","reservations":"desk"`,
	} {
		config(entries)
		reject("ModelPackages")
	}
	const both = `"events":"calendar","reservations":"calendar"`
	config(both)
	const mod = "app/models/calendar/go.mod"
	write(mod, "module example.com/legacy\n")
	reject(mod)
	if err := os.Remove(filepath.Join(dir, mod)); err != nil {
		t.Fatal(err)
	}
	write(model, "package calendar\n")
	reject("refusing to replace user file")
	if err := os.Remove(filepath.Join(dir, model)); err != nil {
		t.Fatal(err)
	}
	// Neither table needs a public route.
	if err := Run(ctx, dir); err != nil {
		t.Fatal(err)
	}
	files := seedSnapshot(t, dir)
	if !strings.Contains(files[model], "routes.ModelPackages{}.CalendarEvents") || !strings.Contains(files["routes/paths_gen.go"], "CalendarReservations") {
		t.Fatal("missing package guard")
	}
	write(file, routes)
	reject("app/models/calendar/")
	// Returning one renamed, CRLF file from an old release must still fail.
	if err := os.RemoveAll(filepath.Join(dir, "app/models/calendar")); err != nil {
		t.Fatal(err)
	}
	const old = "app/models/calendar/retired_gen.go"
	write(old, strings.ReplaceAll(files[model], "\n", "\r\n"))
	reject(old)
}

func TestModelPackageViews(t *testing.T) {
	dir := authApp(t)
	ctx := t.Context()
	const path = "app/views/pages/"
	authWrite(t, dir, path+"test.html", "{{ view Test(items []calendar.Event) }}\n{{ len(items) }}")
	authWrite(t, dir, path+"style.html", "{{ view Style() }}\n{{ calendar.Style() }}")
	var session Session
	run := func() {
		t.Helper()
		if err := session.Run(ctx, dir); err != nil {
			t.Fatal(err)
		}
		if err := Check(ctx, dir); err != nil {
			t.Fatal(err)
		}
	}
	run()
	routes := seedSnapshot(t, dir)["config/routes.go"]
	authWrite(t, dir, "config/routes.go", routes+"\nvar ModelPackages = map[string]string{\"events\":\"calendar\"}\n")
	authWrite(t, dir, "db/schema.json", `{"events":[{"name":"id","type":"integer","primary_key":true},{"name":"title","type":"text"}]}`)
	run()
	files := seedSnapshot(t, dir)
	if !strings.Contains(files[path+"test_gen.go"], "/app/models/calendar") || strings.Contains(files[path+"style_gen.go"], "/app/models/calendar") {
		t.Fatal("only import calendar for parameter types")
	}
	// Return to the flat app without touching the view. The warm watcher
	// must drop the calendar import just as a fresh Check would.
	authWrite(t, dir, "config/routes.go", routes)
	if err := os.Remove(filepath.Join(dir, "app/models/calendar/event_gen.go")); err != nil {
		t.Fatal(err)
	}
	run()
}

func TestModelPackageForm(t *testing.T) {
	dir := authApp(t)
	// A join is a projection, with neither parent methods nor fixture storage.
	// Its form binds the controller's params, independent of model ownership.
	authWrite(t, dir, "db/schema.json", `{
 "events":[{"name":"id","type":"integer","primary_key":true},{"name":"title","type":"text"}],
 "venues":[{"name":"id","type":"integer","primary_key":true},{"name":"name","type":"text"}],
 "bookings":[{"name":"id","type":"integer","primary_key":true},{"name":"event_id","type":"integer","references":"events"},{"name":"venue_id","type":"integer","references":"venues"}]}`)
	authWrite(t, dir, "config/routes.go", `package config
import "github.com/tramhq/tram/route"
var ModelPackages = map[string]string{"events":"calendar", "bookings":"desk"}
var Routes = route.Map{{Name:"bookings", Only:route.Create, Form:true, Permit:[]string{"code"}}}
`)
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	files := seedSnapshot(t, dir)
	if !strings.Contains(files["app/models/desk/booking_gen.go"], "type Booking struct") || strings.Contains(files["apptest/app_gen.go"], "/models/desk") || !strings.Contains(files["internal/router/router_gen.go"], "controllers.BookingParams") {
		t.Fatal("join acquired model-backed parameters")
	}
}
