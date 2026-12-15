package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

// Follow one post from the original writer through a change of schema
// and a rollback to the last Go writer that didn't know about reasons.
func TestTitleReasonAfterHandoff(t *testing.T) {
	database := apptest.NewDatabase(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(editorFixture)
	installTitleNotices(database.IsPostgres(), exec)
	dawn := correction{ID: 1, ActorID: 2, LockVersion: 9, Title: "Dawn"}
	if got, err := dawn.save(ctx, database, nil); err != nil || got != "saved" {
		t.Fatalf("original writer got %q, %v", got, err)
	}

	// Replay a known correction. Guard the old title, owner and revision
	// together. The older writer omits the reason column altogether.
	correct := func(revision int, before, after, insert string, reason *string) error {
		tx, err := database.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		result, err := tx.ExecContext(ctx, `
			UPDATE posts SET title = $1, lock_version = lock_version + 1, updated_at = $2
			WHERE id = 1 AND author_id = 2 AND lock_version = $3 AND title = $4`,
			after, time.Now().UTC().Format("2006-01-02 15:04:05.000000"), revision-1, before)
		if err != nil {
			return err
		}
		if count, err := result.RowsAffected(); err != nil || count != 1 {
			t.Fatalf("guarded update affected %d rows, %v", count, err)
		}
		if reason == nil {
			_, err = tx.ExecContext(ctx, `
				INSERT INTO title_changes (post_id, revision, author_id, old_title, new_title)
				VALUES (1, $1, 2, $2, $3)`, revision, before, after)
		} else {
			_, err = tx.ExecContext(ctx, `
				INSERT INTO title_changes (post_id, revision, author_id, old_title, new_title, reason)
				VALUES (1, $1, 2, $2, $3, $4)`, revision, before, after, *reason)
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, insert, 1, revision); err != nil {
			return err
		}
		return tx.Commit()
	}

	// The trigger already inserted the same pair. PostgreSQL requires
	// SELECT on both pending columns to name this conflict target.
	const pending = "INSERT INTO pending_titles (post_id, revision) VALUES ($1, $2)"
	const overlap = pending + " ON CONFLICT (post_id, revision) DO NOTHING"
	if err := correct(11, "Dawn", "Night", overlap, nil); err != nil {
		t.Fatal(err)
	}

	// Drain the original writer first. The overlap writer is still running.
	removeTitleTrigger(database.IsPostgres(), exec)
	var read int
	const acknowledge = "DELETE FROM pending_titles WHERE post_id = 1 AND revision = 10 RETURNING revision"
	if err := database.QueryRowContext(ctx, acknowledge).Scan(&read); err != nil {
		t.Fatalf("acknowledge Dawn: %v", err)
	}
	// Simulate a restored index that allows only one unread edit per post.
	exec("CREATE UNIQUE INDEX only_one_unread ON pending_titles (post_id)")
	if err := correct(12, "Night", "Fog", overlap, nil); err == nil {
		t.Fatal("handoff saved Fog without its notice")
	}
	exec("DROP INDEX only_one_unread")

	// Once the trigger is gone, even an exact duplicate needs investigation.
	// Retry with a plain insert. This is the writer we can still roll back to.
	if err := correct(12, "Night", "Fog", pending, nil); err != nil {
		t.Fatal(err)
	}
	exec("ALTER TABLE title_changes ADD COLUMN reason TEXT NOT NULL DEFAULT ''")
	reason := "Correct the ferry's departure"
	exec("INSERT INTO pending_titles (post_id, revision) VALUES (1, 13)")
	if err := correct(13, "Fog", "Noon", pending, &reason); err == nil {
		t.Fatal("saved Noon against a notice with no history")
	}

	// Free only the unexplained key we planted. Retry requires both the
	// guarded title update and the history insert to have rolled back.
	exec("DELETE FROM pending_titles WHERE post_id = 1 AND revision = 13")
	if err := correct(13, "Fog", "Noon", pending, &reason); err != nil {
		t.Fatal(err)
	}

	// Roll back while Noon is unread. The previous Go writer must
	// still reject an unexplained key and preserve the new reason.
	exec("INSERT INTO pending_titles (post_id, revision) VALUES (1, 14)")
	if err := correct(14, "Noon", "Rain", pending, nil); err == nil {
		t.Fatal("rollback saved Rain against a notice with no history")
	}
	exec("DELETE FROM pending_titles WHERE post_id = 1 AND revision = 14")
	if err := correct(14, "Noon", "Rain", pending, nil); err != nil {
		t.Fatal(err)
	}

	// History can agree with the writer even if it saved the wrong title.
	// Count all pending keys, including any without a matching history row.
	var title string
	var author, revision, unread int
	if err := database.QueryRowContext(ctx, `
		SELECT title, author_id, lock_version, (SELECT count(*) FROM pending_titles)
		FROM posts WHERE id = 1`).Scan(&title, &author, &revision, &unread); err != nil {
		t.Fatal(err)
	}
	if title != "Rain" || author != 2 || revision != 14 || unread != 4 {
		t.Fatalf("post 1 after rollback: %q by %d at revision %d, %d unread, want Rain by 2 at revision 14, 4 unread",
			title, author, revision, unread)
	}

	type change struct {
		revision, author      int
		before, after, reason string
		pending               bool
	}
	rows, err := database.QueryContext(ctx, `
		SELECT h.revision, h.author_id, h.old_title, h.new_title, h.reason, p.post_id IS NOT NULL
		FROM title_changes h LEFT JOIN pending_titles p USING (post_id, revision)
		WHERE h.post_id = 1 ORDER BY h.revision`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := db.Collect(rows, func(row db.Scanner) (change, error) {
		var c change
		err := row.Scan(&c.revision, &c.author, &c.before, &c.after, &c.reason, &c.pending)
		return c, err
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []change{
		{10, 2, "Dusk", "Dawn", "", false},
		{11, 2, "Dawn", "Night", "", true},
		{12, 2, "Night", "Fog", "", true},
		{13, 2, "Fog", "Noon", reason, true},
		{14, 2, "Noon", "Rain", "", true},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("after rollback got %+v, want %+v", got, want)
	}
}
