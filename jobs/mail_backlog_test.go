package jobs

import (
	"context"
	"flag"
	"fmt"
	"testing"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

var mailBacklog = flag.Bool("mail-backlog", false, "time a quiet editor's notification behind a busy editor's mail")

func TestMailBacklog(t *testing.T) {
	if !*mailBacklog {
		t.Skip("run with -mail-backlog")
	}
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	a, b := queue{open(t, url), mailQueue}, queue{open(t, url), mailQueue}

	for _, n := range []int{0, 4, 20, 80} {
		t.Run(fmt.Sprintf("busy=%d", n), func(t *testing.T) {
			tx, err := a.database.BeginTx(ctx, nil)
			must(t, err)
			defer tx.Rollback()
			pending := make(map[mail.Message]bool)
			add := func(subject, editor string) mail.Message {
				m := message(subject)
				m.To = editor
				must(t, a.EnqueueMail(ctx, tx, m))
				pending[m] = true
				return m
			}
			held := add("Held", "busy@example.test")
			for i := range n {
				add(fmt.Sprintf("Busy %d", i), "busy@example.test")
			}
			quiet := add("Quiet", "quiet@example.test")
			must(t, tx.Commit())

			var start time.Time
			var delay time.Duration
			sender := sendFunc(func(_ context.Context, m mail.Message) error {
				if !pending[m] {
					t.Fatalf("unexpected or repeated mail %q to %q", m.Subject, m.To)
				}
				delete(pending, m)
				if m == quiet {
					delay = time.Since(start)
				} else {
					time.Sleep(25 * time.Millisecond)
				}
				return nil
			})

			// A has committed its claim. Keep it waiting in Send while B works.
			must(t, a.deliver(ctx, sendFunc(func(ctx context.Context, m mail.Message) error {
				if m != held {
					t.Fatal("expected the oldest Busy notification")
				}
				delete(pending, m)
				start = time.Now()
				for range n + 1 {
					must(t, b.deliver(ctx, sender))
				}
				empty(t, b)
				return nil
			})))
			drain := time.Since(start)
			if len(pending) != 0 || integer(t, a.database, "SELECT count(*) FROM _tram_mail") != 0 {
				t.Fatal("missing delivery or mail left in the queue")
			}
			t.Logf("Quiet reached sender in %v, queue drained in %v", delay, drain)
		})
	}
}
