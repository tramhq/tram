package pressure

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/blog/app/mailers"
	"example.com/blog/app/models"
	"example.com/blog/routes"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/apptest/authtest"
	"github.com/tramhq/tram/db"
)

// An operator approves both posts and keeps this ordered list from the
// import. Never rebuild it from a range of IDs or the current discussion.
type replyMove struct {
	From, To int64
	Imported []models.Comment
}

const moveBatchSize = 500

var errStaleImport = errors.New("import no longer matches the approved replies")
var errAlreadyMoved = errors.New("this correction already committed")

// The count is the number checked before commit or rollback. Only a nil
// error confirms a new commit. After an uncertain commit retry the same plan.
func (m replyMove) apply(ctx context.Context, d *db.Database) (int, error) {
	if m.From == m.To || len(m.Imported) == 0 {
		return 0, errStaleImport
	}
	data, err := json.Marshal(m)
	if err != nil {
		return 0, err
	}
	moveID := fmt.Sprintf("%x", sha256.Sum256(data))
	work, err := app.BeginTx(ctx, d, nil)
	if err != nil {
		return 0, err
	}
	defer work.Rollback()
	tx := work.Tx()
	for _, id := range []int64{min(m.From, m.To), max(m.From, m.To)} {
		if _, err := models.Posts().FindForReply(tx, id); err != nil {
			return 0, err
		}
	}
	result, err := tx.DB().ExecContext(tx, "INSERT INTO reply_moves (digest) VALUES ($1) ON CONFLICT (digest) DO NOTHING", moveID)
	if err != nil {
		return 0, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, errAlreadyMoved
	}

	checked := 0
	for batch := range slices.Chunk(m.Imported, moveBatchSize) {
		args := []any{m.To, m.From}
		var ids []string
		want := make(map[int64]models.Comment)
		for _, c := range batch {
			if c.PostID != m.From {
				return checked, errStaleImport
			}
			args = append(args, c.ID)
			ids = append(ids, "$"+strconv.Itoa(len(args)))
			c.PostID = m.To
			want[c.ID] = c
		}
		rows, err := tx.DB().QueryContext(tx, `UPDATE comments SET post_id=$1
			WHERE post_id=$2 AND id IN (`+strings.Join(ids, ",")+`)
			RETURNING id, post_id, body, created_at, updated_at`, args...)
		if err != nil {
			return checked, err
		}
		got, err := db.Collect(rows, movedComment)
		if err != nil {
			return checked, err
		}
		if len(got) != len(batch) {
			return checked, errStaleImport
		}
		// RETURNING has no guaranteed order. Here changing post_id
		// leaves both timestamps and the body untouched.
		for _, c := range got {
			if !sameComment(c, want[c.ID]) {
				return checked, errStaleImport
			}
		}
		checked += len(got)
	}
	return checked, work.Commit()
}

func movedComment(row db.Scanner) (c models.Comment, err error) {
	err = row.Scan(&c.ID, &c.PostID, &c.Body, &c.CreatedAt, &c.UpdatedAt)
	return
}

func sameComment(a, b models.Comment) bool {
	return a.ID == b.ID && a.PostID == b.PostID && a.Body == b.Body && a.CreatedAt.Equal(b.CreatedAt) && a.UpdatedAt.Equal(b.UpdatedAt)
}

// Run with go -C blog test -count=1 -v ./testdata/pressure -run '^TestMoveImportedReplies$'
func TestMoveImportedReplies(t *testing.T) {
	for _, size := range []int{26, 10000} {
		t.Run(strconv.Itoa(size), func(t *testing.T) { moveImportedReplies(t, size) })
	}
}

func moveImportedReplies(t *testing.T, size int) {
	author, d := dualCacheBlog(t)
	_, err := d.ExecContext(author, "CREATE TABLE reply_moves (digest TEXT PRIMARY KEY)")
	checkDB(t, "create test-only receipts", err)
	owner := authtest.Account(author, "editor@example.test")
	authtest.SignIn(author, owner, routes.SessionsPath()).AssertRedirect("/")
	create := func(title string) models.Post {
		p, err := models.Posts().Create(author, models.PostParams{Title: title, Body: "Journal", AuthorID: owner.ID})
		checkDB(t, "publish", err)
		return p
	}
	from, to := create("Busy"), create("Quiet")
	resident, err := to.Comments().Create(author, models.CommentParams{Body: "Resident"})
	checkDB(t, "destination reply", err)

	guest := author.NewBrowser()
	path := routes.PostPath(from.ID)
	submit := func(id string) {
		guest.Post(routes.PostCommentsPath(from.ID), apptest.Form{"reply_id": id, "body": "1"}).AssertRedirect(path)
	}
	plan := replyMove{From: from.ID, To: to.ID}
	var key string
	var live models.Comment
	for first := 1; first <= size; {
		if first == size/2+1 {
			key = replyID(t, guest.Get(path).Body(), from.Title, "")
			submit(key)
			live, err = from.Comments().Last(guest)
			checkDB(t, "interleaved guest", err)
		}
		last := min(first+999, size)
		if first <= size/2 {
			last = min(last, size/2)
		}
		rows, err := d.QueryContext(author, insertReplies+" RETURNING id, post_id, body, created_at, updated_at", first, last, from.ID)
		checkDB(t, "import", err)
		batch, err := db.Collect(rows, movedComment)
		checkDB(t, "read import", err)
		plan.Imported = append(plan.Imported, batch...)
		first = last + 1
	}
	byID := func(a, b models.Comment) int { return cmp.Compare(a.ID, b.ID) }
	slices.SortFunc(plan.Imported, byID)
	if len(plan.Imported) != size || plan.Imported[0].Body != live.Body || plan.Imported[0].ID >= live.ID || plan.Imported[size-1].ID <= live.ID {
		t.Fatal("need a matching guest inside the imported ID range")
	}

	// Compare each post independently, including dates, public pages and
	// the excerpt and count on the author's list.
	inspect := func(p models.Post, want []models.Comment) {
		t.Helper()
		got, err := p.Comments().All(guest)
		checkDB(t, "read discussion", err)
		if !slices.EqualFunc(got, want, sameComment) {
			t.Fatalf("%s has the wrong replies", p.Title)
		}
		var bodies []string
		for _, c := range want[max(0, len(want)-25):] {
			bodies = append(bodies, c.Body)
		}
		for _, prefix := range []string{"", "/sql"} {
			page := guest.Get(prefix + routes.PostPath(p.ID)).Body()
			if !slices.Equal(displayed(t, page, p.Title), bodies) {
				t.Fatalf("stale page for %s", p.Title)
			}
		}
		count := fmt.Sprintf("%d replies", len(want))
		if len(want) == 1 {
			count = "1 reply"
		}
		page := author.Get(routes.MyPostsPath() + "?q=" + p.Title)
		if len(want) > 1000 {
			count = "Over 1,000 replies"
			settings := routes.PostReplySettingsPath(p.ID)
			page.AssertContains(`href="` + settings + `"`)
			author.Get(settings).AssertContains(fmt.Sprintf("<p>Total replies: %d</p>", len(want)))
		}
		page.AssertContains("<p>" + count + " · Last reply “" + want[len(want)-1].Body + "”</p>")
	}
	before := append(slices.Clone(plan.Imported), live)
	slices.SortFunc(before, byID)
	notice := mailers.CommentNotification(from, live)
	guest.AssertEmailEnqueued(notice)
	inspect(from, before)
	inspect(to, []models.Comment{resident})
	if size > moveBatchSize {
		// Edit the last row after approval. The earlier batches must
		// actually run, then roll back along with the move receipt.
		last := &plan.Imported[size-1]
		_, err := d.ExecContext(author, "UPDATE comments SET body='Corrected' WHERE id=$1", last.ID)
		checkDB(t, "edit", err)
		n, err := plan.apply(author, d)
		prior := (size - 1) / moveBatchSize * moveBatchSize
		if err != errStaleImport || n != prior {
			t.Fatalf("expected stale final batch after %d checks, got %d (%T)", prior, n, err)
		}
		var receipts int
		checkDB(t, "failed move receipt", d.QueryRowContext(author, "SELECT COUNT(*) FROM reply_moves").Scan(&receipts))
		if receipts != 0 {
			t.Fatal("failed correction left a receipt")
		}
		before[len(before)-1].Body = "Corrected"
		inspect(from, before)
		inspect(to, []models.Comment{resident})
		last.Body = "Corrected" // The editor approves this change.
	}
	saved, err := json.Marshal(plan)
	check(t, err)
	start := time.Now()
	n, err := plan.apply(author, d)
	checkDB(t, "move", err)
	if n != size {
		t.Fatal("incomplete move")
	}
	t.Logf("one commit for %d replies in %s", n, time.Since(start))
	after := []models.Comment{resident}
	for _, c := range plan.Imported {
		c.PostID = to.ID
		after = append(after, c)
	}
	inspect(from, []models.Comment{live})
	inspect(to, after)
	// Reload the approved plan as a restarted command would.
	var retry replyMove
	check(t, json.Unmarshal(saved, &retry))
	if _, err := retry.apply(author, d); err != errAlreadyMoved {
		t.Fatalf("missing move receipt (%T)", err)
	}
	submit(key) // The original guest missed the redirect.
	inspect(from, []models.Comment{live})
	inspect(to, after)
	guest.AssertEmailEnqueued(notice)
	next := replyID(t, guest.Get(path).Body(), from.Title, key)
	submit(next)
	fresh, err := from.Comments().Last(guest)
	checkDB(t, "new guest", err)
	if fresh.ID <= live.ID || fresh.Body != live.Body {
		t.Fatal("expected a new matching reply")
	}
	inspect(from, []models.Comment{live, fresh})
	receipts, err := models.ReplyReceipts().All(guest)
	checkDB(t, "receipts", err)
	if len(receipts) != 2 || receipts[1].RequestKey != key || receipts[0].RequestKey != next {
		t.Fatal("wrong guest receipts")
	}
	for _, r := range receipts {
		if r.StoryNumber != from.ID || r.BodyHash != fmt.Sprintf("%x", sha256.Sum256([]byte(live.Body))) {
			t.Fatal("receipt changed")
		}
	}
	if mail := guest.Emails(); len(mail) != 2 || mail[0] != notice || mail[1] != notice {
		t.Fatal("wrong notifications")
	}
}
