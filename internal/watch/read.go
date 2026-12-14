// Package watch compares the inputs of public renders with database state.
// Source implementations live alongside the queries that read those inputs.
package watch

import (
	"context"
	"maps"
	"strconv"
	"strings"
	"sync"

	"github.com/tramhq/tram/db"
)

// A Source is a comparable schema identifier. A successful check returns
// a nonempty marker for every ID, including missing rows.
type Source interface {
	Check(context.Context, *db.Database, []int64) (map[int64]string, error)
}

type key struct {
	source Source
	id     int64
}

type Snapshot map[key]string

// Read collects observations for a single render. Never pass this wrapper
// to a cache loader. Its reads are covered by the group's revision.
type Read struct {
	db.Context
	mu   sync.Mutex
	seen Snapshot
}

func (r *Read) Record(src Source, id int64, marker string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen == nil {
		r.seen = make(Snapshot)
	}
	k := key{src, id}
	if earlier, ok := r.seen[k]; ok && earlier != marker {
		// A commit between two reads invalidates the whole sample.
		marker = ""
	}
	r.seen[k] = marker
}

func (r *Read) Snapshot() Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return maps.Clone(r.seen)
}

// IDs appends one parameter per ID after the source's fixed parameters.
func IDs(ids []int64, args ...any) (string, []any) {
	p := make([]string, len(ids))
	for i, id := range ids {
		args = append(args, id)
		p[i] = "$" + strconv.Itoa(len(args))
	}
	return strings.Join(p, ","), args
}
