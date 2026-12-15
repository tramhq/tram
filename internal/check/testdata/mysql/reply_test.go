package mysqltest

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

// A guest loses the redirect after commit and retries in the other application.
// Each form has its own ID. Each pending notification names one saved comment.
func TestReply(t *testing.T) {
	db, socket := startMySQL(t)
	execSQL(t, db, "CREATE USER editor@localhost")
	execSQL(t, db, "GRANT ALL ON tram_test.* TO editor@localhost")
	execSQL(t, db, "CREATE TABLE receipts(id INT PRIMARY KEY, post_id INT NOT NULL, body TEXT NOT NULL)")
	execSQL(t, db, `CREATE TABLE comments(
		id INT AUTO_INCREMENT PRIMARY KEY, receipt_id INT NOT NULL, post_id INT NOT NULL, body TEXT NOT NULL,
		FOREIGN KEY(receipt_id) REFERENCES receipts(id))`)
	execSQL(t, db, `CREATE TABLE notifications(
		comment_id INT PRIMARY KEY, FOREIGN KEY(comment_id) REFERENCES comments(id))`)

	writer := connect(t, socket, "editor")
	reader := connect(t, socket, "editor") // connect discards idle connections.
	cfg := mysql.NewConfig()
	cfg.User, cfg.Net, cfg.Addr, cfg.DBName = "editor", "unix", socket, "tram_test"
	cfg.ClientFoundRows = true
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = time.Second, 5*time.Second, 5*time.Second
	connector, err := mysql.NewConnector(cfg)
	check(t, err)
	found := sql.OpenDB(connector)
	defer found.Close()

	ruby := func(mode string, form, post int, body string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "ruby", "reply.rb", socket, mode, strconv.Itoa(form), strconv.Itoa(post), body)
		for _, setting := range os.Environ() {
			if !strings.HasPrefix(setting, "MYSQL_") && !strings.HasPrefix(setting, "DATABASE_URL=") {
				cmd.Env = append(cmd.Env, setting)
			}
		}
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("Ruby %s form %d did not finish successfully: %v. Check reply.rb and the Rails and mysql2 prerequisites in README.md", mode, form, err)
		}
		return strings.TrimSpace(string(out))
	}
	var savedForms, commentIDs []int
	expect := func(got, want string, addedForms ...int) {
		t.Helper()
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
		savedForms = append(savedForms, addedForms...)
		commentIDs = checkReplies(t, reader, savedForms, commentIDs)
	}

	// Guessing "inserted" from one affected row duplicates the reply only
	// in one direction by default. Matching the adapter repeats the mistake.
	expect(saveReply(t, writer, "upsert", 1, 7, "Tea"), "1", 1)
	expect(ruby("upsert", 1, 7, "Tea"), "Active Record 1", 1)
	expect(ruby("upsert", 2, 7, "Cocoa"), "Active Record 1", 2)
	expect(saveReply(t, writer, "upsert", 2, 7, "Cocoa"), "0")
	expect(saveReply(t, found, "upsert", 2, 7, "Cocoa"), "1", 2)
	t.Log("duplicate upsert: Active Record and Go with ClientFoundRows returned 1 and doubled both writes, default Go returned 0")

	// Both retries take a snapshot before the original commits. Keep both
	// duplicate inserts' shared locks until each retry has read the winner.
	retry := func() *sql.Tx {
		tx, err := writer.Begin()
		check(t, err)
		t.Cleanup(func() { tx.Rollback() })
		execSQL(t, tx, "SET SESSION innodb_lock_wait_timeout=1")
		var id int
		if err := tx.QueryRow("SELECT id FROM receipts WHERE id=3").Scan(&id); err != sql.ErrNoRows {
			t.Fatalf("before commit: got %v, want no receipt", err)
		}
		return tx
	}
	same, changed := retry(), retry()
	expect(saveReply(t, writer, "insert", 3, 7, "Café"), "created", 3)
	_, err = same.Exec(insertReceipt, 3, 7, "Café")
	wantError(t, err, 1062)
	_, err = changed.Exec(insertReceipt, 3, 7, "Cafe")
	wantError(t, err, 1062)
	expect(compareReceipt(t, same, 3, 7, "Café"), "reuse")
	expect(compareReceipt(t, changed, 3, 7, "Cafe"), "conflict")
	check(t, same.Rollback())
	check(t, changed.Rollback())

	// Check the exact original request, including a spelling change SQL might miss.
	expect(ruby("insert", 3, 7, "Café"), "Active Record reuse")
	expect(ruby("insert", 3, 7, "Cafe"), "Active Record conflict")
	expect(ruby("insert", 3, 8, "Café"), "Active Record conflict")
	expect(ruby("insert", 4, 7, "Café"), "Active Record created", 4)
	expect(saveReply(t, writer, "insert", 4, 7, "Café"), "reuse")
	expect(saveReply(t, writer, "insert", 4, 7, "Cafe"), "conflict")
	expect(saveReply(t, writer, "insert", 4, 8, "Café"), "conflict")
}

const insertReceipt = "INSERT INTO receipts(id,post_id,body) VALUES (?,?,?)"

func compareReceipt(t *testing.T, tx *sql.Tx, form, post int, body string) string {
	t.Helper()
	var originalPost int
	var originalBody string
	check(t, tx.QueryRow("SELECT post_id,body FROM receipts WHERE id=? FOR SHARE", form).Scan(&originalPost, &originalBody))
	if originalPost != post || originalBody != body {
		return "conflict"
	}
	return "reuse"
}

func saveReply(t *testing.T, db *sql.DB, mode string, form, post int, body string) string {
	t.Helper()
	tx, err := db.Begin()
	check(t, err)
	defer tx.Rollback()
	result := "created"
	switch mode {
	case "upsert":
		n, err := execSQL(t, tx, insertReceipt+" ON DUPLICATE KEY UPDATE id=id", form, post, body).RowsAffected()
		check(t, err)
		result = strconv.FormatInt(n, 10)
		if n != 1 {
			return result
		}
	case "insert":
		if _, err := tx.Exec(insertReceipt, form, post, body); err != nil {
			wantError(t, err, 1062)
			return compareReceipt(t, tx, form, post, body)
		}
	default:
		t.Fatal(mode)
	}
	id, err := execSQL(t, tx, "INSERT INTO comments(receipt_id,post_id,body) VALUES (?,?,?)", form, post, body).LastInsertId()
	check(t, err)
	execSQL(t, tx, "INSERT INTO notifications(comment_id) VALUES (?)", id)
	check(t, tx.Commit())
	return result
}

func checkReplies(t *testing.T, reader *sql.DB, want, previousIDs []int) []int {
	t.Helper()
	// Missing children fail the scan. Foreign keys and the notification
	// primary key rule out orphaned rows and extra work for one comment.
	rows, err := reader.Query(`SELECT r.id,r.post_id,r.body,c.post_id,c.body,n.comment_id
		FROM receipts r LEFT JOIN comments c ON c.receipt_id=r.id
		LEFT JOIN notifications n ON n.comment_id=c.id ORDER BY c.id`)
	check(t, err)
	defer rows.Close()
	wantBody := map[int]string{1: "Tea", 2: "Cocoa", 3: "Café", 4: "Café"}
	var forms, ids []int
	for rows.Next() {
		var form, post, savedPost, comment int
		var body, savedBody string
		check(t, rows.Scan(&form, &post, &body, &savedPost, &savedBody, &comment))
		if post != 7 || savedPost != 7 || body != wantBody[form] || savedBody != wantBody[form] {
			t.Fatalf("form %d receipt (%d,%q), comment %d (%d,%q)", form, post, body, comment, savedPost, savedBody)
		}
		forms = append(forms, form)
		ids = append(ids, comment)
	}
	check(t, rows.Err())
	if !slices.Equal(forms, want) {
		t.Fatalf("forms with replies and pending notifications: got %v, want %v", forms, want)
	}
	// A retry must not replace an existing comment and its pending work.
	if !slices.Equal(ids[:len(previousIDs)], previousIDs) {
		t.Fatalf("comment IDs with pending notifications changed from %v to %v", previousIDs, ids)
	}
	return ids
}
