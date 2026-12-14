package mysqltest

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// A Rails user leaves. Both posts stay public. Can a Go reader reuse a
// discussion if its revision still matches after the delete commits?
func TestPublicReplies(t *testing.T) {
	admin, socket := startMySQL(t)
	execSQL(t, admin, "CREATE USER editor@localhost, reader@localhost")
	execSQL(t, admin, "GRANT ALL ON tram_test.* TO editor@localhost")
	owner := connect(t, socket, "editor")

	type page struct {
		revision, count, latest int
		bodies                  string
	}
	original := page{2, 2, 12, "Tea,Cake"}
	for _, tc := range []struct {
		mode, rule string
		want       page
	}{
		{"cascade", "CASCADE", page{2, 1, 12, "Cake"}},
		{"nullify", "SET NULL", page{2, 2, 12, "[removed],Cake"}},
		{"delete", "RESTRICT", page{3, 1, 12, "Cake"}},
		{"update", "RESTRICT", page{3, 2, 12, "[removed],Cake"}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			rails := func(action string) {
				t.Helper()
				ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, "ruby", "public_replies.rb", socket, tc.mode, action)
				for _, setting := range os.Environ() {
					if !strings.HasPrefix(setting, "MYSQL_") && !strings.HasPrefix(setting, "DATABASE_URL=") {
						cmd.Env = append(cmd.Env, setting)
					}
				}
				if err := cmd.Run(); err != nil {
					t.Fatalf("Active Record %s: %v. Check public_replies.rb and the Ruby prerequisites in README.md", action, err)
				}
			}
			rails("setup")
			// Installation uses the disposable administrator. These triggers
			// cover only this exercise, where replies never move between posts.
			for _, event := range []string{"INSERT", "UPDATE", "DELETE"} {
				row := "NEW"
				if event == "DELETE" {
					row = "OLD"
				}
				execSQL(t, admin, fmt.Sprintf(`CREATE DEFINER=editor@localhost TRIGGER bump_%s
					AFTER %s ON comments FOR EACH ROW
					UPDATE posts SET revision=revision+1 WHERE id=%s.post_id`, event, event, row))
			}
			execSQL(t, owner, `INSERT INTO comments(id,post_id,user_id,body)
				VALUES (11,7,1,'Tea'),(12,7,2,'Cake'),(13,8,2,'Book')`)
			execSQL(t, admin, "GRANT SELECT ON tram_test.public_replies TO reader@localhost")
			execSQL(t, admin, "GRANT SELECT ON tram_test.posts TO reader@localhost")
			reader := connect(t, socket, "reader")

			// The reader cannot infer that the schema is safe from its catalog.
			const rule = `SELECT DELETE_RULE FROM information_schema.REFERENTIAL_CONSTRAINTS
				WHERE CONSTRAINT_SCHEMA=DATABASE() AND TABLE_NAME='comments' AND REFERENCED_TABLE_NAME='users'`
			var got string
			check(t, owner.QueryRow(rule).Scan(&got))
			if got != tc.rule {
				t.Fatalf("delete rule %s, want %s", got, tc.rule)
			}
			if err := reader.QueryRow(rule).Scan(&got); err != sql.ErrNoRows {
				t.Fatalf("expected hidden delete rule, got %v", err)
			}
			wantError(t, reader.QueryRow("SELECT body FROM comments WHERE id=11").Scan(&got), 1142)

			// Collect the exact ordered bodies of these tiny fixtures in one read.
			read := func(db *sql.DB, post int, want page) page {
				t.Helper()
				var p page
				check(t, db.QueryRow(`SELECT p.revision, COUNT(*), MAX(c.id), GROUP_CONCAT(c.body ORDER BY c.id)
					FROM posts p JOIN public_replies c ON c.post_id=p.id
					WHERE p.id=? GROUP BY p.id,p.revision`, post).Scan(&p.revision, &p.count, &p.latest, &p.bodies))
				if p != want {
					t.Fatalf("post %d got %+v, want %+v", post, p, want)
				}
				return p
			}
			warm := read(reader, 7, original)
			other := read(reader, 8, page{1, 1, 13, "Book"})
			rails("rollback")
			read(reader, 7, warm)
			read(reader, 8, other)
			rails("commit")
			// The warm reader checks just the revision. A fresh reader
			// always goes to the public view for the current text.
			var revision int
			check(t, reader.QueryRow("SELECT revision FROM posts WHERE id=7").Scan(&revision))
			fresh := connect(t, socket, "reader")
			after := read(fresh, 7, tc.want)
			read(fresh, 8, other)
			if revision != after.revision {
				t.Fatalf("readers disagree on revision: %d and %d", revision, after.revision)
			}
			t.Logf("%s: reuse %q = %t, current %q at revision %d, count %d, latest %d",
				tc.rule, warm.bodies, revision == warm.revision, after.bodies, after.revision, after.count, after.latest)
		})
	}
}
