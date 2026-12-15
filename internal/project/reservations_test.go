package project

import (
	"os"
	"strings"
	"testing"
)

func TestReservationWorkflow(t *testing.T) {
	app := newWorkflow(t, "rsvp")
	app.tram("generate", "scaffold", "Reservation", "seats:integer")
	app.tram("db:migrate")
	for _, path := range []string{
		"app/models/reservation.go",
		"app/views/reservations/index.html",
		"app/views/reservations/show.html",
		"app/controllers/reservations_test.go",
		"app/controllers/choices_test.go",
	} {
		data, err := os.ReadFile("testdata/rsvp/" + path)
		if err != nil {
			t.Fatal(err)
		}
		app.write(path, string(data))
	}
	app.run("mod", "edit", "-require=github.com/PuerkitoBio/goquery@v1.14.0")
	app.run("mod", "tidy")
	app.tram("generate")
	out := app.run("test", "-count=1", "-v", "./app/controllers")
	for _, name := range []string{"TestSeatTotals", "TestTableLimit", "TestGuestChoices"} {
		if !strings.Contains(out, "--- PASS: "+name+" (") {
			t.Errorf("%s did not pass in the generated app", name)
		}
	}
}
