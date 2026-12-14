package pressure

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"time"

	"example.com/blog/app/models"
	"example.com/blog/db/setup"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/cache"
)

// Run with go -C blog test -count=1 -v ./testdata/pressure -run '^TestReplyOrder$'
// Model a Rails import with SQL and the blog's default PostgreSQL sequence.
// The guest commits last. Expect it on the earlier page unless both writers
// lock the post first. This skips Rails callbacks, reply receipts and mail.
func TestReplyOrder(t *testing.T) {
	t.Run("insert_first", func(t *testing.T) { overlapImport(t, false) })
	t.Run("lock_post_first", func(t *testing.T) { overlapImport(t, true) })
}

func overlapImport(t *testing.T, lockPost bool) {
	d := apptest.NewDatabase(t, cache.Schema(setup.Discussion))
	if !d.IsPostgres() {
		t.Skip("requires concurrent PostgreSQL writers")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	reader := importReader{ctx, d}
	post := importPost(t, reader, "Ferry")
	legacy, err := d.BeginTx(ctx, nil)
	checkDB(t, "begin import", err)
	defer legacy.Rollback()
	if lockPost {
		// Like post.with_lock around the entire import.
		_, err := legacy.ExecContext(ctx, "SELECT id FROM posts WHERE id = $1 FOR UPDATE", post.ID)
		checkDB(t, "lock post before importing", err)
	}
	_, err = legacy.ExecContext(ctx, insertReplies, 1, 1, post.ID)
	checkDB(t, "import first reply", err)

	// Identify the only other connection before starting the transaction.
	// FindForReply must be the first operation in that transaction.
	d.SetMaxOpenConns(2)
	var pid int
	checkDB(t, "identify guest", d.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&pid))
	guest, err := app.BeginTx(ctx, d, nil)
	checkDB(t, "begin reply", err)
	defer guest.Rollback()
	done := make(chan struct{})
	var replyErr error
	go func() {
		defer close(done)
		current, err := models.Posts().FindForReply(guest.Tx(), post.ID)
		if err == nil {
			_, err = current.Comments().Create(guest.Tx(), models.CommentParams{Body: "Guest"})
		}
		replyErr = err
	}()
	defer func() {
		cancel()
		<-done
	}()

	for {
		var blocked bool
		err := legacy.QueryRowContext(ctx, "SELECT pg_backend_pid() = ANY(pg_blocking_pids($1))", pid).Scan(&blocked)
		checkDB(t, "check guest wait", err)
		if blocked {
			break
		}
		select {
		case <-done:
			checkDB(t, "insert guest reply", replyErr)
			t.Fatal("guest finished without waiting for the importer")
		case <-time.After(time.Millisecond):
		}
	}

	// The revision trigger can block an insert after it spends an ID.
	// The post lock stops the guest before the insert starts.
	// Probe the row lock needed by a Rails touch without forming a deadlock.
	var spent, canTouch bool
	err = legacy.QueryRowContext(ctx, `
		SELECT pg_sequence_last_value(pg_get_serial_sequence('comments', 'id')::regclass) > MAX(id),
		       EXISTS (SELECT 1 FROM posts WHERE id = $1 FOR NO KEY UPDATE SKIP LOCKED)
		FROM comments`, post.ID).Scan(&spent, &canTouch)
	checkDB(t, "check comment sequence and post lock", err)
	if canTouch != lockPost {
		t.Errorf("importer can lock post for touch = %t, want %t", canTouch, lockPost)
	}
	if spent == lockPost {
		t.Errorf("guest already spent an ID while waiting = %t, want %t", spent, !lockPost)
	}
	_, err = legacy.ExecContext(ctx, insertReplies, 2, 26, post.ID)
	checkDB(t, "import 25 more replies", err)
	checkDB(t, "commit import", legacy.Commit())
	<-done
	checkDB(t, "insert guest reply", replyErr)
	checkDB(t, "commit guest reply", guest.Commit())

	page, err := post.PublicReplies(reader)
	checkDB(t, "read public replies", err)
	before, err := strconv.ParseInt(page.NextBefore, 10, 64)
	check(t, err)
	earlier, err := post.EarlierReplies(reader, before)
	checkDB(t, "read earlier replies", err)
	if page.Revision != "27" || len(page.Items) != 25 || len(earlier.Items) != 2 || earlier.NextBefore != "" {
		t.Fatalf("revision %q, %d visible, %d earlier, before %q", page.Revision, len(page.Items), len(earlier.Items), earlier.NextBefore)
	}
	var want []string
	for i := 1; i <= 26; i++ {
		want = append(want, strconv.Itoa(i))
	}
	position := 1 // After the first imported reply, on the earlier page.
	if lockPost {
		position = len(want)
	}
	want = slices.Insert(want, position, "Guest")
	for i, reply := range append(earlier.Items, page.Items...) {
		if reply.Body != want[i] {
			t.Fatalf("reply %d = %q, want %q", i+1, reply.Body, want[i])
		}
	}
	t.Logf("guest spent ID while waiting=%t, importer can lock post for touch=%t", spent, canTouch)
	t.Logf("revision=%s, last earlier reply=%q, last visible reply=%q", page.Revision, earlier.Items[1].Body, page.Items[24].Body)
}
