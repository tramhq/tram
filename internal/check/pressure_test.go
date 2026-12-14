package main

import (
	"slices"
	"testing"
)

func TestPressureTrials(t *testing.T) {
	if got := pressureTests("backfill"); !slices.Equal(got, []string{"TestBackfillBaseline", "TestBackfillUnpaced", "TestBackfillPaced"}) {
		t.Fatalf("incomplete comparison: %v", got)
	}
}

func TestBackfillNeedsFinishedTrial(t *testing.T) {
	const name = "TestBackfillPaced"
	const pass = "\n--- PASS: TestBackfillPaced (31.00s)\n"
	const count = "verified 900 guest requests and 150 deliveries, maintenance=true pause=20ms"
	for _, log := range []string{"", pass, count, "verified 900 guest requests and 150 deliveries, maintenance=false pause=0s" + pass, count + "\n--- PASS: TestBackfillBaseline (31.00s)\n"} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete trial %q", log)
		}
	}
	if !pressureFinished(name, count+pass) {
		t.Fatal("rejected completed trial")
	}
}
