package jobs

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

func TestSQLitePreviewCommits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview.sqlite3")
	t.Setenv("DATABASE_URL", path)
	must(t, db.Migrate(t.Context(), "", Schema))
	q := queue{open(t, path), previewQueue}
	observer := open(t, path)

	// In rollback journal mode SQLite increments the file change counter
	// once per writing transaction. PRAGMA data_version can miss intervening commits.
	counter := func() uint32 {
		data, err := os.ReadFile(path)
		must(t, err)
		return binary.BigEndian.Uint32(data[24:28])
	}
	for _, subjects := range [][]string{{"isolated"}, {"first reply", "second reply", "third reply"}} {
		for _, subject := range subjects {
			enqueue(t, q, subject)
		}
		before := counter()
		inbox := mail.NewPreview()
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			go q.run(ctx, inbox)
			synctest.Wait() // Worker has drained the queue and is waiting to poll again.
		})

		if left := integer(t, observer, "SELECT count(*) FROM _tram_mail"); left != 0 {
			t.Fatalf("%d messages still queued", left)
		}
		for _, subject := range subjects {
			if previewCopies(inbox, subject) != 1 {
				t.Fatalf("expected %q once in the inbox", subject)
			}
		}
		if got := counter() - before; got != uint32(len(subjects)) {
			t.Errorf("SQLite commits = %d, want %d (one per preview)", got, len(subjects))
		}
	}
}
