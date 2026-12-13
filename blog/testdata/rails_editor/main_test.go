package main

import (
	"context"
	"testing"
	"time"

	"github.com/tramhq/tram/apptest"
)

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
			_, err := database.ExecContext(ctx, `
				CREATE TABLE posts (
					id INTEGER PRIMARY KEY, author_id INTEGER, title TEXT, lock_version INTEGER, updated_at TEXT);
				CREATE TABLE title_changes (
					post_id INTEGER, author_id INTEGER, revision INTEGER, old_title TEXT, new_title TEXT,
					PRIMARY KEY (post_id, revision));
				INSERT INTO posts VALUES (1, 2, 'Dusk', 9, '');`)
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
