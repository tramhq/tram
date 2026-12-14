package watch

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/tramhq/tram/db"
)

type delayedSource []int

func (b *delayedSource) Check(ctx context.Context, _ *db.Database, ids []int64) (map[int64]string, error) {
	*b = append(*b, len(ids))
	if ids[0] == 1 {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return map[int64]string{ids[0]: "1"}, nil
}

func TestCheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var source delayedSource
		var r Read
		for id := int64(1); id <= 128; id++ {
			r.Record(&source, id, "0")
		}
		first := r.Snapshot()
		r.Record(&source, 1, "1")
		if !first.Ordered() || r.Snapshot().Ordered() {
			t.Fatal("conflicting observations mutated an earlier snapshot or passed as ordered")
		}
		var last Read
		last.Record(&source, 129, "0")
		samples := slices.Repeat([]Snapshot{first, last.Snapshot()}, 96)
		now, ok := Check(t.Context(), nil, samples)
		if ok || first.Changed(now, false) || !samples[1].Changed(now, false) || !slices.Equal(source, []int{128, 1}) {
			t.Fatalf("stalled batch affected another group or changed batch sizes: %v", source)
		}
	})
}
