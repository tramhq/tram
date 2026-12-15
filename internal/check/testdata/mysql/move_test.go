package mysqltest

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// The guest and both imports have identical text. Only the import knows
// which two IDs the editor approved for the move from story 1 to story 2.
func TestMoveReplies(t *testing.T) {
	db, _ := startMySQL(t)
	execSQL(t, db, "CREATE TABLE posts(id BIGINT PRIMARY KEY)")
	execSQL(t, db, "INSERT INTO posts VALUES (1),(2)")
	execSQL(t, db, "CREATE TABLE receipts(id INT PRIMARY KEY, post_id INT NOT NULL, body TEXT NOT NULL)")
	execSQL(t, db, `CREATE TABLE comments(
		id BIGINT AUTO_INCREMENT PRIMARY KEY, post_id BIGINT NOT NULL,
		receipt_id INT, body TEXT COLLATE utf8mb4_0900_ai_ci NOT NULL,
		created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
		updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
		FOREIGN KEY(post_id) REFERENCES posts(id),
		FOREIGN KEY(receipt_id) REFERENCES receipts(id)) ENGINE=InnoDB`)
	execSQL(t, db, "CREATE TABLE notifications(comment_id BIGINT PRIMARY KEY, FOREIGN KEY(comment_id) REFERENCES comments(id))")
	execSQL(t, db, "CREATE TABLE moves(id INT PRIMARY KEY)")

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	editor, err := db.Conn(ctx)
	check(t, err)
	defer editor.Close()
	type reply struct {
		id, post         int64
		body             string
		created, updated time.Time
	}
	const fields = "SELECT id, post_id, body, created_at, updated_at FROM comments"
	const byID = fields + " WHERE id=?"
	read := func(row *sql.Row) reply {
		t.Helper()
		var r reply
		check(t, row.Scan(&r.id, &r.post, &r.body, &r.created, &r.updated))
		return r
	}
	// Capture each insert's own ID. A guest can take an ID between imports.
	add := func(post int, body string) reply {
		t.Helper()
		tx, err := db.BeginTx(ctx, nil)
		check(t, err)
		defer tx.Rollback()
		id, err := execSQL(t, tx, "INSERT INTO comments(post_id,body) VALUES (?,?)", post, body).LastInsertId()
		check(t, err)
		r := read(tx.QueryRow(byID, id))
		check(t, tx.Commit())
		return r
	}
	resident := add(2, "Already here")
	first := add(1, "Cafe")
	if got := saveReply(t, db, "insert", 9, 1, "Cafe"); got != "created" {
		t.Fatalf("guest submission = %s", got)
	}
	guest := read(editor.QueryRowContext(ctx, fields+" WHERE receipt_id=9"))
	last := add(1, "Cafe")
	if first.id >= guest.id || guest.id >= last.id || guest.post != 1 || guest.body != first.body || guest.body != last.body {
		t.Fatal("expected a matching guest between the two imported IDs")
	}
	edited := last
	edited.body = "CAFÉ"
	verify := func(a, b reply, moves int) {
		t.Helper()
		var rows, receipts int
		check(t, editor.QueryRowContext(ctx, "SELECT COUNT(*), (SELECT COUNT(*) FROM moves) FROM comments").Scan(&rows, &receipts))
		if rows != 4 || receipts != moves {
			t.Fatalf("got %d comments and %d move receipts, want 4 and %d", rows, receipts, moves)
		}
		for _, want := range []reply{resident, a, guest, b} {
			if got := read(editor.QueryRowContext(ctx, byID, want.id)); got != want {
				t.Fatalf("reply %d changed, got %+v, want %+v", want.id, got, want)
			}
		}
	}

	// One correction, with a stable receipt ID for retries after commit.
	move := func(approved [2]reply, edit bool) string {
		t.Helper()
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
		check(t, err)
		defer tx.Rollback()
		for _, id := range []int{1, 2} {
			var locked int
			check(t, tx.QueryRow("SELECT id FROM posts WHERE id=? FOR UPDATE", id).Scan(&locked))
		}
		if _, err := tx.Exec("INSERT INTO moves VALUES (17)"); err != nil {
			wantError(t, err, 1062)
			return "replay"
		}
		// Establish the snapshot before the editor changes the last reply.
		if read(tx.QueryRow(byID, last.id)) != approved[1] {
			t.Fatal("unexpected starting reply")
		}
		for i, want := range approved {
			if i == 1 && edit {
				// The parent locks do not prevent a body-only edit.
				_, err := editor.ExecContext(ctx, "UPDATE comments SET body=? WHERE id=?", edited.body, last.id)
				check(t, err)
				verify(first, edited, 0)
				if read(tx.QueryRow(byID, last.id)) != last {
					t.Fatal("expected a stale repeatable read")
				}
			}
			// Even comparing every original value accepts the edit under
			// this collation. Both timestamps are unchanged.
			result := execSQL(t, tx, `UPDATE comments SET post_id=2
				WHERE id=? AND post_id=? AND receipt_id IS NULL
				AND body=? AND created_at=? AND updated_at=?`,
				want.id, want.post, want.body, want.created, want.updated)
			n, err := result.RowsAffected()
			check(t, err)
			if n != 1 {
				t.Fatalf("expected the SQL guard to accept reply %d, affected %d rows", want.id, n)
			}
			// We can read our own write. This table changes no other
			// columns on a move, so compare the complete result in Go.
			want.post = 2
			got := read(tx.QueryRow(byID, want.id))
			if got != want {
				changed := edited
				changed.post = 2
				if i != 1 || !edit || got != changed {
					t.Fatalf("unexpected mismatch on reply %d", want.id)
				}
				return "stale"
			}
		}
		check(t, tx.Commit())
		return "moved"
	}
	plan := [2]reply{first, last}
	if got := move(plan, true); got != "stale" {
		t.Fatalf("unapproved edit was %s", got)
	}
	verify(first, edited, 0)
	t.Log("snapshot and SQL comparison accepted the edit, readback caught it and both moves rolled back")
	plan[1] = edited
	if got := move(plan, false); got != "moved" {
		t.Fatalf("reapproved move = %s", got)
	}
	if got := move(plan, false); got != "replay" {
		t.Fatalf("move retry = %s", got)
	}
	if got := saveReply(t, db, "insert", 9, 1, "Cafe"); got != "reuse" {
		t.Fatalf("guest retry = %s", got)
	}
	plan[0].post, plan[1].post = 2, 2
	verify(plan[0], plan[1], 1)
	var count int
	var notified int64
	check(t, editor.QueryRowContext(ctx, "SELECT COUNT(*), MIN(comment_id) FROM notifications").Scan(&count, &notified))
	if count != 1 || notified != guest.id {
		t.Fatal("expected one notification for the original guest")
	}
}
