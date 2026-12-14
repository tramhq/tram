package watch

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/tramhq/tram/db"
)

// Check reads each distinct input once per tick. A failed batch contributes
// no markers. Independent batches can still make progress.
func Check(ctx context.Context, d *db.Database, samples []Snapshot) (Snapshot, bool) {
	batches := make(map[Source]map[int64]bool)
	for _, sample := range samples {
		for k := range sample {
			if batches[k.source] == nil {
				batches[k.source] = make(map[int64]bool)
			}
			batches[k.source][k.id] = true
		}
	}

	current := make(Snapshot)
	// Use one connection at a time. On a single-connection pool a
	// stalled batch must not spend the next batch's entire deadline.
	complete := true
	for src, batch := range batches {
		for ids := range slices.Chunk(slices.Sorted(maps.Keys(batch)), 128) {
			if ctx.Err() != nil {
				return nil, false
			}
			deadline, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
			values, err := src.Check(deadline, d, ids)
			expired := deadline.Err() != nil
			cancel()
			if err != nil || expired {
				complete = false
				continue
			}
			for id, marker := range values {
				current[key{src, id}] = marker
			}
		}
	}
	return current, complete
}

// A partial check cannot establish whether this whole projection is current.
func (s Snapshot) Changed(current Snapshot, retry bool) bool {
	for k, previous := range s {
		if current[k] == "" {
			return false
		}
		if current[k] != previous {
			retry = true
		}
	}
	return retry
}

func (s Snapshot) Ordered() bool {
	for _, v := range s {
		if v == "" {
			return false
		}
	}
	return true
}
