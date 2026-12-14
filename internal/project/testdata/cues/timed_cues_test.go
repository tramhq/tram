package controllers_test

import (
	"strings"
	"testing"

	"example.com/chime/app/models"
	"example.com/chime/apptest"
	"example.com/chime/routes"
)

func TestRequiredShift(t *testing.T) {
	s := apptest.New(t)
	page := s.Get(routes.CuesPath()).Body()
	_, rest, found := strings.Cut(page, `method="post" action="/timed_cues">`)
	form, _, closed := strings.Cut(rest, "</form>")
	if !found || !closed || !strings.Contains(form, `<input name="label"`) || !strings.Contains(form, `<input name="beats"`) {
		t.Fatal("expected a form posting label and beats to /timed_cues")
	}

	for _, path := range []string{routes.ShiftsPath(), routes.TimedCuesPath()} {
		for _, form := range []apptest.Form{
			{"label": "missing"},
			{"label": "blank", "beats": ""},
			{"label": "repeated", "beats": []string{"0", "9"}},
			{"label": "fractional", "beats": "1.5"},
		} {
			t.Logf("POST %s with %s beats", path, form["label"])
			s.Post(path, form).AssertStatus(400)
		}
	}
	if rows, err := models.Shifts().All(s); err != nil || len(rows) != 0 {
		t.Fatalf("shifts after rejection = %d, err = %v", len(rows), err)
	}
	if rows, err := models.Cues().All(s); err != nil || len(rows) != 0 {
		t.Fatalf("cues after rejection = %d, err = %v", len(rows), err)
	}
	for _, shift := range []struct {
		label, input string
		want         int64
	}{{"Bell", "0", 0}, {"Gong", "-3", -3}} {
		form := apptest.Form{"label": shift.label, "beats": shift.input}
		s.Post(routes.ShiftsPath(), form).AssertStatus(303)
		if saved := apptest.Last(s, models.Shifts()); saved.Label != shift.label || saved.Beats != shift.want {
			t.Fatalf("wrong saved shift for %s", shift.label)
		}
		form["confirmed"] = "false"
		res := s.Post(routes.TimedCuesPath(), form)
		cue := apptest.Last(s, models.Cues())
		res.AssertRedirect(routes.CuePath(cue.ID))
		s.Get(routes.CuePath(cue.ID)).AssertContains("Confirmed shift of " + shift.input + " beats")
		if cue.Label != shift.label || !cue.Confirmed || cue.Beats != shift.want {
			t.Fatalf("wrong saved timing for %s", shift.label)
		}
	}
}

func TestPendingCues(t *testing.T) {
	s := apptest.New(t)
	// Simulate an existing cue and a writer that still inserts only the label.
	old := s.Fixtures().Cue("first")
	if _, err := s.DB().ExecContext(s, "INSERT INTO cues (label) VALUES ($1)", "Chime"); err != nil {
		t.Fatal(err)
	}
	// The original endpoint accepts estimates. It cannot confirm a shift.
	for _, form := range []apptest.Form{
		{"label": "Drum"},
		{"label": "Horn", "beats": ""},
		{"label": "Flute", "beats": "0", "confirmed": "true"},
		{"label": "Harp", "beats": "+7"},
	} {
		s.Post(routes.CuesPath(), form).AssertStatus(303)
	}
	s.Post(routes.TimedCuesPath(), apptest.Form{"label": "Bell", "beats": "0"}).AssertStatus(303)

	want := []struct {
		label     string
		beats     int64
		confirmed bool
	}{
		{"Bell", 0, true},
		{"Harp", 7, false},
		{"Flute", 0, false},
		{"Horn", 0, false},
		{"Drum", 0, false},
		{"Chime", 0, false},
		{old.Label, 0, false},
	}
	cues, err := models.Cues().All(s)
	if err != nil || len(cues) != len(want) {
		t.Fatalf("saved %d cues, want %d, err = %v", len(cues), len(want), err)
	}
	for i, cue := range cues {
		w := want[i]
		if cue.Label != w.label || cue.Beats != w.beats || cue.Confirmed != w.confirmed {
			t.Errorf("wrong saved timing for %s", w.label)
		}
	}
	s.Get(routes.CuePath(old.ID)).AssertContains("Timing unconfirmed")
}
