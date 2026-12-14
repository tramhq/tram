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

// Can a reader reuse a saved title if her list revision hasn't changed?
func TestSavedTitle(t *testing.T) {
	db, socket := startMySQL(t)
	execSQL(t, db, "CREATE USER editor@localhost, reader@localhost")
	execSQL(t, db, "GRANT SELECT, UPDATE ON tram_test.* TO editor@localhost")
	execSQL(t, db, "GRANT SELECT ON tram_test.* TO reader@localhost")
	reader := connect(t, socket, "reader")
	execSQL(t, db, "CREATE TABLE posts(id BIGINT PRIMARY KEY, title VARCHAR(255) NOT NULL)")
	execSQL(t, db, `CREATE TABLE bookmarks(reader_id VARCHAR(32) NOT NULL, post_id BIGINT NOT NULL,
		PRIMARY KEY(reader_id,post_id), FOREIGN KEY(post_id) REFERENCES posts(id))`)
	execSQL(t, db, "CREATE TABLE reader_versions(reader_id VARCHAR(32) PRIMARY KEY, revision BIGINT NOT NULL)")
	execSQL(t, db, "INSERT INTO posts VALUES(7,'Draft'),(8,'Other')")
	for _, tc := range []struct {
		mode, trace string
		revision    int
	}{
		{"cold", "begin,key,columns,lock", 1},
		{"warm", "columns,key,begin,lock", 2},
		{"locked", "begin,key,columns,lock", 2},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			execSQL(t, db, "UPDATE posts SET title='Draft' WHERE id=7")
			execSQL(t, db, "DELETE FROM bookmarks")
			execSQL(t, db, "DELETE FROM reader_versions")
			execSQL(t, db, "INSERT INTO bookmarks VALUES('Bea',7),('Cal',8)")
			execSQL(t, db, "INSERT INTO reader_versions VALUES('Ada',0),('Bea',1),('Cal',1)")

			save, err := db.BeginTx(t.Context(), nil)
			check(t, err)
			defer save.Rollback()
			var saver int
			check(t, save.QueryRow("SELECT CONNECTION_ID()").Scan(&saver))
			execSQL(t, save, "INSERT INTO bookmarks VALUES('Ada',7)")
			execSQL(t, save, "UPDATE reader_versions SET revision=revision+1 WHERE reader_id='Ada'")

			// Read all of each small list and its revision in a fresh statement.
			read := func(name string, revision int, titles string) {
				t.Helper()
				var rev int
				var got string
				check(t, reader.QueryRow(`SELECT v.revision,
					COALESCE(GROUP_CONCAT(CONCAT(p.id,'=',p.title) ORDER BY p.id),'')
					FROM reader_versions v LEFT JOIN bookmarks b USING(reader_id)
					LEFT JOIN posts p ON p.id=b.post_id
					WHERE v.reader_id=? GROUP BY v.revision`, name).Scan(&rev, &got))
				if rev != revision || got != titles {
					t.Fatalf("%s saw %q at revision %d, want %q at %d", name, got, rev, titles, revision)
				}
			}

			// Let the edit start but keep Ada's save open until the post lock conflicts.
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "ruby", "saved_title.rb", socket, tc.mode)
			for _, setting := range os.Environ() {
				if !strings.HasPrefix(setting, "MYSQL_") && !strings.HasPrefix(setting, "DATABASE_URL=") {
					cmd.Env = append(cmd.Env, setting)
				}
			}
			in, err := cmd.StdinPipe()
			check(t, err)
			out, err := cmd.StdoutPipe()
			check(t, err)
			check(t, cmd.Start())
			defer func() {
				if cmd.ProcessState == nil {
					cancel()
					cmd.Wait()
				}
			}()
			var editor int
			if _, err = fmt.Fscanln(out, &editor); err != nil {
				t.Fatalf("start saved_title.rb: %v. Check the Ruby prerequisites in README.md", err)
			}
			waitForPostLock(t, db, editor, saver)
			read("Ada", 0, "")
			check(t, save.Commit())
			var trace string
			if _, err = fmt.Fscanln(out, &trace); err != nil {
				t.Fatalf("waiting for the editor to finish selecting readers: %v", err)
			}
			check(t, out.Close())
			if trace != tc.trace {
				t.Fatalf("Active Record executed %q, want %q", trace, tc.trace)
			}

			read("Ada", 1, "7=Draft")
			read("Bea", 1, "7=Draft")
			read("Cal", 1, "8=Other")
			_, err = fmt.Fprintln(in, "commit")
			check(t, err)
			check(t, cmd.Wait())
			read("Ada", tc.revision, "7=Revised")
			read("Bea", 2, "7=Revised")
			read("Cal", 1, "8=Other")
			t.Logf("Ada saw Draft at revision 1 and Revised at revision %d", tc.revision)
		})
	}
}

// The bookmark's foreign key holds a shared record lock. Observe the editor
// waiting for that very row. An earlier UPDATE could request the same lock.
func waitForPostLock(t *testing.T, db *sql.DB, editor, saver int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	for {
		var statement string
		err := db.QueryRowContext(ctx, `SELECT a.processlist_info
			FROM performance_schema.data_lock_waits w
			JOIN performance_schema.data_locks req ON req.engine_lock_id=w.requesting_engine_lock_id
			JOIN performance_schema.data_locks held ON held.engine_lock_id=w.blocking_engine_lock_id
			JOIN performance_schema.threads a ON a.thread_id=w.requesting_thread_id
			JOIN performance_schema.threads b ON b.thread_id=w.blocking_thread_id
			JOIN performance_schema.events_transactions_current tx ON tx.thread_id=a.thread_id
			JOIN performance_schema.events_transactions_current sv ON sv.thread_id=b.thread_id
			WHERE a.processlist_id=? AND b.processlist_id=? AND tx.isolation_level='REPEATABLE READ'
			AND sv.isolation_level='REPEATABLE READ'
			AND req.object_schema=DATABASE() AND req.object_name='posts' AND req.index_name='PRIMARY'
			AND req.lock_data='7' AND req.lock_mode='X,REC_NOT_GAP' AND held.lock_mode='S,REC_NOT_GAP'`, editor, saver).Scan(&statement)
		if err != sql.ErrNoRows {
			check(t, err)
			if !strings.HasPrefix(statement, "SELECT ") || !strings.HasSuffix(statement, " FOR UPDATE") {
				t.Fatal("a different statement waited on post 7, expected Post.lock.find(7) SELECT FOR UPDATE")
			}
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal("expected the editor at REPEATABLE READ to wait for the save on post 7")
		case <-time.After(10 * time.Millisecond):
		}
	}
}
