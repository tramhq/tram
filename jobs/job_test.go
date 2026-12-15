package jobs

import (
	"math"
	"testing"

	"github.com/tramhq/tram/app"
)

func TestRegisteredWorker(t *testing.T) {
	type printID int64
	type invoiceID uint64
	caller := func(*app.Tx) error {
		t.Fatal("ran caller's handler")
		return nil
	}
	plain := Define("digest", caller)
	signed := DefineWithID("label", func(tx *app.Tx, _ int64) error { return caller(tx) })
	unsigned := DefineWithID("refresh", func(tx *app.Tx, _ uint64) error { return caller(tx) })
	var calls int
	schedules := []Schedule{
		DefineWithID("label", func(_ *app.Tx, id printID) error {
			if id != math.MinInt64 {
				t.Fatalf("print ID = %d", id)
			}
			calls++
			return nil
		}).Drain(),
		Cron("@daily", Define("digest", func(*app.Tx) error {
			calls++
			return nil
		})),
		DefineWithID("refresh", func(_ *app.Tx, id invoiceID) error {
			if id != math.MaxUint64 {
				t.Fatalf("invoice ID = %d", id)
			}
			calls++
			return nil
		}).OnDemand(),
	}
	for _, tc := range []struct {
		run        Job
		acceptsNew bool
	}{
		{plain, true},
		{signed.For(math.MinInt64), false},
		{unsigned.For(math.MaxUint64), true},
	} {
		calls = 0
		worker, accepts, err := tc.run.RegisteredWorker(schedules...)
		if err != nil {
			t.Fatal(err)
		}
		if worker.Name() != tc.run.Name() || worker.RecordID() != tc.run.RecordID() || accepts != tc.acceptsNew || calls != 0 {
			t.Fatalf("%s: selected %s for %q, acceptsNew=%v, calls=%d", tc.run.Name(), worker.Name(), worker.RecordID(), accepts, calls)
		}
		if err := worker.Perform(nil); err != nil || calls != 1 {
			t.Fatalf("%s: calls=%d, error=%v", worker.Name(), calls, err)
		}
	}
}

func TestRegisteredWorkerRequiresValidMatch(t *testing.T) {
	plain := Define("digest", func(*app.Tx) error { return nil })
	signed := DefineWithID("digest", func(*app.Tx, int64) error { return nil })
	unsigned := DefineWithID("digest", func(*app.Tx, uint64) error { return nil })
	valid := OnDemand(plain)
	for _, tc := range []struct {
		name      string
		run       Job
		schedules []Schedule
	}{
		{"zero", Job{}, []Schedule{valid}},
		{"nil handler", Define("digest", nil), []Schedule{valid}},
		{"missing", plain, nil},
		{"plain for ID", signed.For(0), []Schedule{valid}},
		{"ID for plain", plain, []Schedule{signed.Drain()}},
		{"different ID signature", signed.For(1), []Schedule{unsigned.OnDemand()}},
		{"duplicate", plain, []Schedule{valid, Drain(plain)}},
		{"conflicting signatures", plain, []Schedule{valid, signed.OnDemand()}},
		{"bound registration", signed.For(0), []Schedule{OnDemand(signed.For(0))}},
		{"invalid after match", plain, []Schedule{valid, Cron("bad", Define("other", plain.Perform))}},
	} {
		worker, accepts, err := tc.run.RegisteredWorker(tc.schedules...)
		if err == nil || accepts || worker.Validate() == nil {
			t.Errorf("%s: returned %q, acceptsNew=%v, err=%v", tc.name, worker.Name(), accepts, err)
		}
	}
}
