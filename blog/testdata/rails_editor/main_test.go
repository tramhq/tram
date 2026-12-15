package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/tramhq/tram/apptest"
)

const editorFixture = `
	CREATE TABLE posts (
		id INTEGER PRIMARY KEY, author_id INTEGER, title TEXT, lock_version INTEGER, updated_at TEXT);
	CREATE TABLE title_changes (
		post_id INTEGER, author_id INTEGER, revision INTEGER, old_title TEXT, new_title TEXT,
		PRIMARY KEY (post_id, revision));
	INSERT INTO posts VALUES (1, 2, 'Dusk', 9, '');`

func TestInterruptedCorrection(t *testing.T) {
	for _, tc := range []struct {
		name      string
		submitted int64
	}{
		{"current revision", 9},
		{"next revision", 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			database := apptest.NewDatabase(t)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			_, err := database.ExecContext(ctx, editorFixture)
			if err != nil {
				t.Fatal(err)
			}

			// Revision 10 only exists after the competing editor saves.
			winner := correction{ID: 1, ActorID: 2, LockVersion: 9, Title: "Dawn"}
			late := correction{ID: 1, ActorID: 2, LockVersion: tc.submitted, Title: "Noon"}
			var savedAt string
			result, err := late.save(ctx, database, func(version int64) error {
				if version != 9 {
					t.Fatalf("read revision %d, want 9", version)
				}
				if got, err := winner.save(ctx, database, nil); err != nil || got != "saved" {
					t.Fatalf("competing edit got %q, %v", got, err)
				}
				return database.QueryRowContext(ctx, "SELECT updated_at FROM posts WHERE id = 1").Scan(&savedAt)
			})
			if err != nil || result != "stale" {
				t.Errorf("interrupted edit got %q, %v, want stale", result, err)
			}
			// Submitting the current title with the old revision is still stale.
			if got, err := winner.save(ctx, database, nil); err != nil || got != "stale" {
				t.Errorf("repeated edit got %q, %v, want stale", got, err)
			}

			var title, stamp, before, after string
			var revision, changes int
			err = database.QueryRowContext(ctx, `
				SELECT p.title, p.lock_version, p.updated_at, h.old_title, h.new_title,
					(SELECT count(*) FROM title_changes)
				FROM posts p JOIN title_changes h
					ON h.post_id = p.id AND h.author_id = p.author_id AND h.revision = p.lock_version
				WHERE p.id = 1 AND p.author_id = 2`).Scan(&title, &revision, &stamp, &before, &after, &changes)
			if err != nil {
				t.Fatal(err)
			}
			if title != "Dawn" || revision != 10 || savedAt == "" || stamp != savedAt {
				t.Errorf("post %q at revision %d updated %q, want Dawn at 10 updated %q", title, revision, stamp, savedAt)
			}
			if changes != 1 || before != "Dusk" || after != "Dawn" {
				t.Errorf("%d changes ending in %q to %q, want one change from Dusk to Dawn", changes, before, after)
			}
		})
	}
}

// The old writer knows only posts and title_changes. A temporary Rails
// migration records the keys of corrections committed during the handoff.
func TestPendingTitleNotices(t *testing.T) {
	database := apptest.NewDatabase(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(editorFixture + `
		INSERT INTO title_changes VALUES (1, 2, 9, 'Night', 'Dusk');
		INSERT INTO posts VALUES (2, 3, 'Rain', 9, '');`)

	type notice struct {
		post, revision, author int
		before, after          string
	}
	check := func(want ...notice) {
		t.Helper()
		rows, err := database.QueryContext(ctx, `
			SELECT p.post_id, p.revision, h.author_id, h.old_title, h.new_title
			FROM pending_titles p LEFT JOIN title_changes h
				ON h.post_id = p.post_id AND h.revision = p.revision
			ORDER BY p.post_id, p.revision`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var got []notice
		for rows.Next() {
			var n notice
			if err := rows.Scan(&n.post, &n.revision, &n.author, &n.before, &n.after); err != nil {
				t.Fatal(err)
			}
			got = append(got, n)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("pending notices %v, want %v", got, want)
		}
	}
	save := func(c correction, want string) {
		t.Helper()
		if got, err := c.save(ctx, database, nil); err != nil || got != want {
			t.Fatalf("save %+v got %q, %v, want %q", c, got, err, want)
		}
	}

	dawn := notice{1, 10, 2, "Dusk", "Dawn"}
	undo := notice{1, 11, 2, "Dawn", "Dusk"}
	late := notice{2, 10, 3, "Rain", "Storm"}
	other := correction{ID: 2, ActorID: 3, LockVersion: 9, Title: "Storm"}
	got, err := other.save(ctx, database, func(int64) error {
		// Install after the old writer reads post 2. Leave earlier history alone.
		installTitleNotices(database.IsPostgres(), exec)
		check()
		save(correction{ID: 1, ActorID: 2, LockVersion: 9, Title: "Dawn"}, "saved")
		check(dawn)
		save(correction{ID: 1, ActorID: 2, LockVersion: 10, Title: "Dusk"}, "saved")
		check(dawn, undo)
		return nil
	})
	if err != nil || got != "saved" {
		t.Fatalf("late correction got %q, %v", got, err)
	}
	check(dawn, undo, late)

	// The first reader saw only Dawn. A repeated acknowledgment must leave
	// both the undo and the other post's revision 10 pending.
	for range 2 {
		exec("DELETE FROM pending_titles WHERE post_id = $1 AND revision = $2", dawn.post, dawn.revision)
		check(undo, late)
	}
	save(other, "stale")
	save(correction{ID: 1, ActorID: 2, LockVersion: 11, Title: "Dusk"}, "saved")
	// Transferring the post can write the same title back. Keep the original author on the notice.
	exec("UPDATE posts SET author_id = 4, title = title, lock_version = lock_version + 1 WHERE id = 1")
	check(undo, late)

	// Occupy the next history key. The attempted update and its pending
	// notice must roll back together. Free the key and retry the same edit.
	exec("INSERT INTO title_changes VALUES (1, 4, 13, 'Dusk', 'Blocked')")
	next := correction{ID: 1, ActorID: 4, LockVersion: 12, Title: "Night"}
	if _, err := next.save(ctx, database, nil); err == nil {
		t.Fatal("expected history conflict")
	}
	check(undo, late)
	exec("DELETE FROM title_changes WHERE post_id = 1 AND revision = 13")
	save(next, "saved")

	removeTitleTrigger(database.IsPostgres(), exec)
	check(undo, notice{1, 13, 4, "Dusk", "Night"}, late)
}

func installTitleNotices(postgres bool, exec func(string, ...any)) {
	exec(`CREATE TABLE pending_titles (
		post_id BIGINT NOT NULL, revision INTEGER NOT NULL,
		PRIMARY KEY (post_id, revision))`)
	const trigger = `CREATE TRIGGER follow_titles AFTER UPDATE OF title ON posts
		FOR EACH ROW WHEN (OLD.title <> NEW.title) `
	const insert = `INSERT INTO pending_titles (post_id, revision) VALUES (NEW.id, NEW.lock_version);`
	if postgres {
		exec(`CREATE FUNCTION queue_title() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN ` + insert + ` RETURN NEW; END; $$`)
		exec(trigger + "EXECUTE FUNCTION queue_title()")
	} else {
		exec(trigger + "BEGIN " + insert + " END")
	}
}

func removeTitleTrigger(postgres bool, exec func(string, ...any)) {
	if postgres {
		exec("DROP TRIGGER follow_titles ON posts")
		exec("DROP FUNCTION queue_title()")
	} else {
		exec("DROP TRIGGER follow_titles")
	}
}
