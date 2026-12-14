package mysqltest

import (
	"database/sql"
	"testing"
)

// Can an editor publish while two workers hold different runs of a digest?
func TestJobs(t *testing.T) {
	db, _ := startMySQL(t)
	var isolation string
	check(t, db.QueryRow("SELECT @@transaction_isolation").Scan(&isolation))
	if isolation != "REPEATABLE-READ" {
		t.Fatalf("expected InnoDB's default REPEATABLE-READ, got %s", isolation)
	}
	execSQL(t, db, "CREATE TABLE drafts (author INT PRIMARY KEY, title TEXT NOT NULL, revision INT NOT NULL)")
	execSQL(t, db, "CREATE TABLE posts (author INT PRIMARY KEY, title TEXT NOT NULL)")
	// Keep both indexes from jobs/schema.go. The optimizer can choose either.
	execSQL(t, db, `CREATE TABLE _tram_jobs (
        id BIGINT PRIMARY KEY AUTO_INCREMENT,
        queue VARBINARY(32) NOT NULL, name VARBINARY(160) NOT NULL,
        available_at BIGINT NOT NULL, attempts BIGINT NOT NULL DEFAULT 0,
        KEY _tram_jobs_due (queue, available_at, id),
        KEY _tram_jobs_by_name (queue, name, available_at, id))`)

	t.Run("by_name", func(t *testing.T) { publishWhileClaimed(t, db, false) })
	t.Run("by_id", func(t *testing.T) { publishWhileClaimed(t, db, true) })
}

func publishWhileClaimed(t *testing.T, db *sql.DB, byID bool) {
	for _, table := range []string{"drafts", "posts", "_tram_jobs"} {
		execSQL(t, db, "TRUNCATE TABLE "+table)
	}
	execSQL(t, db, "INSERT INTO drafts VALUES (1, 'Birch', 7), (2, 'Cedar', 7)")
	execSQL(t, db, `INSERT INTO _tram_jobs (queue, name, available_at) VALUES
        ('smtp', 'editor_digest', UNIX_TIMESTAMP()), ('smtp', 'editor_digest', UNIX_TIMESTAMP())`)

	// FORCE INDEX reproduces one legal plan even with just two rows. At
	// REPEATABLE READ this scan also locks the gap before the first digest.
	claim := func(want int) *sql.Tx {
		t.Helper()
		tx, err := db.Begin()
		check(t, err)
		t.Cleanup(func() { tx.Rollback() })
		var row *sql.Row
		if byID {
			// Isolate the lock on a known existing row. Choosing candidate
			// IDs and handling missing candidates remain open.
			row = tx.QueryRow(`SELECT id FROM _tram_jobs WHERE id=? AND queue='smtp'
                AND name='editor_digest' AND available_at<=UNIX_TIMESTAMP() FOR UPDATE SKIP LOCKED`, want)
		} else {
			row = tx.QueryRow(`SELECT id FROM _tram_jobs FORCE INDEX (_tram_jobs_by_name)
                WHERE queue='smtp' AND name='editor_digest' AND available_at<=UNIX_TIMESTAMP()
                ORDER BY available_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`)
		}
		var id int
		check(t, row.Scan(&id))
		if id != want {
			t.Fatalf("claimed %d, want %d", id, want)
		}
		execSQL(t, tx, "UPDATE _tram_jobs SET attempts=attempts+1 WHERE id=?", id)
		var attempts int
		check(t, tx.QueryRow("SELECT attempts FROM _tram_jobs WHERE id=?", id).Scan(&attempts))
		if attempts != 1 {
			t.Fatalf("job %d has %d attempts inside claim, want one", id, attempts)
		}
		return tx
	}

	claimsOpen := true
	publish := func(author int, notice string, blocked bool) {
		t.Helper()
		tx, err := db.Begin()
		check(t, err)
		defer tx.Rollback()
		execSQL(t, tx, "SET SESSION innodb_lock_wait_timeout=1")
		if claimsOpen {
			// A locking read alone cannot distinguish skipped rows from missing ones.
			var count, free int
			check(t, tx.QueryRow("SELECT COUNT(*) FROM _tram_jobs WHERE id IN (1,2) AND name='editor_digest'").Scan(&count))
			if count != 2 {
				t.Fatalf("found %d digest jobs, want both", count)
			}
			err := tx.QueryRow("SELECT id FROM _tram_jobs WHERE id IN (1,2) FOR UPDATE SKIP LOCKED").Scan(&free)
			if err != sql.ErrNoRows {
				t.Fatalf("expected both jobs locked, got id %d, err %v", free, err)
			}
		}
		execSQL(t, tx, "INSERT INTO posts SELECT author, title FROM drafts WHERE author=? AND revision=7", author)
		n, err := execSQL(t, tx, "UPDATE drafts SET title='', revision=8 WHERE author=? AND revision=7", author).RowsAffected()
		check(t, err)
		if n != 1 {
			t.Fatalf("cleared %d drafts, want one", n)
		}
		_, err = tx.Exec("INSERT INTO _tram_jobs (queue, name, available_at) VALUES ('smtp', ?, UNIX_TIMESTAMP())", notice)
		if blocked {
			wantError(t, err, 1205)
			// The failed statement can leave the rest of the transaction live.
			var title string
			check(t, tx.QueryRow("SELECT title FROM posts WHERE author=?", author).Scan(&title))
			if title != "Birch" {
				t.Fatalf("before rollback got %q", title)
			}
			check(t, tx.Rollback())
			t.Log("author_notice timed out while both digest jobs were held")
			return
		}
		check(t, err)
		check(t, tx.Commit())
		t.Log("published with", notice)
	}

	// Read the whole tiny fixture from outside all three transactions.
	saved := func(drafts, posts, jobs string) {
		t.Helper()
		var d, p, j string
		var delayed int
		check(t, db.QueryRow(`SELECT
            (SELECT GROUP_CONCAT(author, ':', title, ':', revision ORDER BY author) FROM drafts),
            (SELECT GROUP_CONCAT(author, ':', title ORDER BY author) FROM posts),
            (SELECT GROUP_CONCAT(queue, ':', name, ':', attempts ORDER BY id) FROM _tram_jobs),
            (SELECT COUNT(*) FROM _tram_jobs WHERE available_at > UNIX_TIMESTAMP())`).Scan(&d, &p, &j, &delayed))
		if delayed != 0 {
			t.Fatalf("%d jobs delayed, want all ready", delayed)
		}
		if d != drafts || p != posts || j != jobs {
			t.Fatalf("drafts %q, posts %q, jobs %q, want %q, %q, %q", d, p, j, drafts, posts, jobs)
		}
	}

	slow := claim(1)
	fast := claim(2)
	// reader_notice sorts after both digests. author_notice sorts before them.
	publish(2, "reader_notice", false)
	const held = "smtp:editor_digest:0,smtp:editor_digest:0,smtp:reader_notice:0"
	saved("1:Birch:7,2::8", "2:Cedar", held)
	publish(1, "author_notice", !byID)
	if byID {
		saved("1::8,2::8", "1:Birch,2:Cedar", held+",smtp:author_notice:0")
	} else {
		saved("1:Birch:7,2::8", "2:Cedar", held)
	}

	execSQL(t, fast, "DELETE FROM _tram_jobs WHERE id=2")
	check(t, fast.Commit())
	check(t, slow.Rollback())
	claimsOpen = false
	var remaining int
	check(t, db.QueryRow("SELECT id FROM _tram_jobs WHERE name='editor_digest'").Scan(&remaining))
	if remaining != 1 {
		t.Fatalf("digest %d survived, want the rolled back claim on 1", remaining)
	}
	if !byID {
		publish(1, "author_notice", false)
	}
	saved("1::8,2::8", "1:Birch,2:Cedar", "smtp:editor_digest:0,smtp:reader_notice:0,smtp:author_notice:0")
}
