package controllers_test

import (
	"strconv"
	"testing"

	"example.com/rsvp/app/models"
	"example.com/rsvp/apptest"
	"example.com/rsvp/routes"
)

// An open form or an older client still sends the total number of seats.
func TestSeatTotals(t *testing.T) {
	s := apptest.New(t)
	for _, seats := range []int64{1, 2, 3, 4} {
		value := strconv.FormatInt(seats, 10)
		res := s.Post("/reservations", apptest.Form{"seats": value})
		row := apptest.Last(s, models.Reservations())
		path := routes.ReservationPath(row.ID)
		res.AssertRedirect(path)
		if row.Seats != seats {
			t.Fatalf("seats=%s saved as %d", value, row.Seats)
		}
		page := s.Get(path)
		page.AssertContains("<p>Total seats reserved</p>")
		page.AssertContains("<h1>" + value + "</h1>")
	}
}

func TestTableLimit(t *testing.T) {
	s := apptest.New(t)
	for _, value := range []string{"0", "5"} {
		s.Post("/reservations", apptest.Form{"seats": value}).AssertStatus(422)
		rows, err := models.Reservations().All(s)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 0 {
			t.Fatalf("seats=%s rejected but %d reservations saved", value, len(rows))
		}
	}
}
