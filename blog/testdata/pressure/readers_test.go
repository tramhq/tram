package pressure

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/routes"
	"github.com/tramhq/tram/apptest"
)

var readerPaths = []string{"/a", "/b"}

type audience struct{ guests, stories int }

// Run with go -C blog test -count=1 -v ./testdata/pressure -run '^TestLiveReaders$'
func TestLiveReaders(t *testing.T) {
	t.Log("258 loopback guests, 129 stories, one process and one shared pool. Serial reads and poll phase affect timings. No capacity claim.")
	for _, trial := range []struct {
		name    string
		readers []audience
		assign  func(story, guest int) int
	}{
		{"one_129", []audience{{258, 129}}, func(int, int) int { return 0 }},
		{"overlap_129_129", []audience{{129, 129}, {129, 129}}, func(_, guest int) int { return guest }},
		{"split_65_64", []audience{{130, 65}, {128, 64}}, func(story, _ int) int { return story % 2 }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			s := liveBlog(t, trial.readers)
			var stories [129]discussion
			for i := range stories {
				post, err := models.Posts().Create(s, models.PostParams{Title: story(i + 1), Body: "Journal"})
				checkDB(t, "create story", err)
				stories[i].post = post
			}
			burst := func() {
				for i := range stories {
					stories[i].save(s)
				}
			}
			alone := s.CountSQLCalls(burst)

			// OpenPublicStream closes each socket and joins its handler before this cleanup.
			t.Cleanup(func() {
				calls := s.CountSQLCalls(func() { time.Sleep(1250 * time.Millisecond) })
				t.Logf("SQL after departure in 1.25s=%d", calls)
				if calls != 0 {
					t.Error("SQL continued after readers left")
				}
			})
			open := s.CountSQLCalls(func() {
				for i := range stories {
					d := &stories[i]
					for guest := range d.next {
						prefix := readerPaths[trial.assign(i, guest)]
						d.next[guest] = s.OpenPublicStream(prefix + routes.PostCommentsPath(d.post.ID))
					}
					d.catchUp(t)
				}
			})
			idle := s.CountSQLCalls(func() { time.Sleep(2250 * time.Millisecond) })
			t.Logf("SQL during opening=%d idle in 2.25s=%d", open, idle)

			if alone < int64(len(stories)) || open < 2*int64(len(stories)) || idle == 0 {
				t.Fatalf("missing SQL calls, writer alone=%d opening=%d idle=%d", alone, open, idle)
			}

			busy, quiet := &stories[0], &stories[128]
			busy.save(s)
			readWhileBusy(t, s, busy, quiet)
			busy.save(s)
			busy.catchUp(t)

			var lastSave time.Time
			start := time.Now()
			total := s.CountSQLCalls(func() {
				burst()
				lastSave = time.Now()
				for i := range stories {
					stories[i].catchUp(t)
				}
			})
			end := time.Now()
			t.Logf("129 saves through last guest=%s after last redirect=%s", end.Sub(start), end.Sub(lastSave))
			// This trial expects four calls per shared refresh before polling.
			// A drop may mean a real improvement or two readers sharing one
			// router by mistake. Investigate either before changing the range.
			var groups int64
			for _, reader := range trial.readers {
				groups += int64(reader.stories)
			}
			extra := total - alone
			t.Logf("burst SQL total=%d writer alone=%d estimated reader SQL=%d expected range=%d to %d", total, alone, extra, 3*groups, 5*groups)
			if extra < 3*groups || extra > 5*groups {
				t.Errorf("estimated reader SQL=%d for %d watched stories, want 3 to 5 per story per router on average", extra, groups)
			}
		})
	}
}

// The test goroutine owns the HTTP session and the two quiet socket reads.
// Keep changing story 1 through its model until both quiet guests catch up.
func readWhileBusy(t *testing.T, s *apptest.Session, busy, quiet *discussion) {
	stop := make(chan struct{})
	status := make(chan error)
	before := len(busy.want)
	go func() {
		// Leave room for the two following POSTs on the first page of 25.
		for i := range 20 {
			body := fmt.Sprintf("Busy %d", len(busy.want))
			if _, err := busy.post.Comments().Create(s, models.CommentParams{Body: body}); err != nil {
				status <- err
				return
			}
			busy.want = append(busy.want, body)
			if i == 0 {
				status <- nil // First insert committed before the quiet POST.
			}
			select {
			case <-stop:
				status <- nil
				return
			case <-time.After(250 * time.Millisecond):
			}
		}
		status <- nil
	}()
	checkDB(t, "first busy insert", <-status)
	defer func() {
		close(stop)
		checkDB(t, "remaining busy inserts", <-status)
		n := len(busy.want) - before
		t.Logf("busy model inserts=%d", n)
		if n == 20 && !t.Failed() {
			t.Error("busy writes exhausted before quiet delivery")
		}
	}()

	quiet.save(s)
	start := time.Now()
	t.Logf("waiting for story %d while story %d changes", quiet.post.ID, busy.post.ID)
	quiet.catchUp(t)
	t.Logf("story %d redirect to both guests=%s", quiet.post.ID, time.Since(start))
}

type discussion struct {
	post models.Post
	next [2]func() string
	want []string
	seen int
}

func (d *discussion) save(s *apptest.Session) {
	body := fmt.Sprintf("Story %d reply %d", d.post.ID, len(d.want)+1)
	s.Post(routes.PostCommentsPath(d.post.ID), apptest.Form{"body": body, "reply_id": models.NewReplyID()}).AssertRedirect(routes.PostPath(d.post.ID))
	d.want = append(d.want, body)
}

// Updates may coalesce. Every insert advances the revision once, and all
// replies in this trial fit on the first page. Check each observed prefix.
func (d *discussion) catchUp(t *testing.T) {
	for guest, next := range d.next {
		for seen := d.seen; seen < len(d.want); {
			frame := next()
			items := replyItem.FindAllStringSubmatch(frame, -1)
			n := len(items)
			if n <= seen || n > len(d.want) || strings.Count(frame, "data-tram-item") != n ||
				!strings.Contains(frame, fmt.Sprintf(`data-tram-revision="%d"`, n)) ||
				!strings.Contains(frame, `action="update" target="`+d.post.RepliesID()+`"`) ||
				strings.Count(frame, "<turbo-stream") != 1 || strings.Contains(frame, "<form") {
				t.Fatalf("story %d guest %d got invalid snapshot with %d replies after %d, want through %d", d.post.ID, guest, n, seen, len(d.want))
			}
			for i, item := range items {
				if item[1] != d.want[i] {
					t.Fatalf("story %d guest %d wrong reply %d", d.post.ID, guest, i+1)
				}
			}
			seen = n
		}
	}
	d.seen = len(d.want)
}
