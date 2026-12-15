package mysqltest

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Exercise the SQL behind a small blog before choosing a migration protocol
// or generating MySQL queries. The failure cases are part of the evidence.
func TestNative(t *testing.T) {
	db, _ := startMySQL(t)
	t.Run("migration", func(t *testing.T) { migration(t, db) })
	t.Run("reply", func(t *testing.T) { reply(t, db) })
}

type executor interface {
	Exec(string, ...any) (sql.Result, error)
}

func execSQL(t *testing.T, d executor, query string, args ...any) sql.Result {
	t.Helper()
	r, err := d.Exec(query, args...)
	check(t, err)
	return r
}

func wantError(t *testing.T, err error, number uint16) {
	t.Helper()
	var e *mysql.MySQLError
	if !errors.As(err, &e) || e.Number != number {
		t.Fatalf("want MySQL error %d, got %v", number, err)
	}
}

// Disconnect immediately before CREATE (empty statement) or after it succeeds.
// Closing a sql.Conn alone can leave the server session idle in the pool.
func interruptCreate(t *testing.T, db *sql.DB, create string) {
	t.Helper()
	db.SetMaxIdleConns(0)
	defer db.SetMaxIdleConns(2)
	conn, err := db.Conn(t.Context())
	check(t, err)
	defer conn.Close()
	var id uint64
	check(t, conn.QueryRowContext(t.Context(), `SELECT CONNECTION_ID()
        FROM performance_schema.threads WHERE PROCESSLIST_ID=CONNECTION_ID()`).Scan(&id))
	_, err = conn.ExecContext(t.Context(), "START TRANSACTION")
	check(t, err)
	if create != "" {
		_, err = conn.ExecContext(t.Context(), create)
		check(t, err)
	}
	check(t, conn.Close())

	// Wait for MySQL to remove the original session before the editor continues.
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	observer, err := db.Conn(ctx)
	check(t, err)
	defer observer.Close()
	for {
		var current uint64
		var present bool
		check(t, observer.QueryRowContext(ctx, `SELECT CONNECTION_ID(),
            EXISTS(SELECT 1 FROM performance_schema.threads WHERE PROCESSLIST_ID=?)`, id).Scan(&current, &present))
		if current == id {
			t.Fatalf("reused migration session %d after Close", id)
		}
		if !present {
			t.Logf("session %d confirmed migration session %d ended", current, id)
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("migration session %d still visible after Close", id)
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func migration(t *testing.T, db *sql.DB) {
	const create = "CREATE TABLE notes (id BIGINT PRIMARY KEY, body TEXT NOT NULL)"
	const claim = "INSERT INTO tram_migrations (version) VALUES (?)"
	execSQL(t, db, "CREATE TABLE tram_migrations (version VARBINARY(255) PRIMARY KEY)")

	interruptCreate(t, db, create)
	snapshot := func() string {
		var name, ddl string
		check(t, db.QueryRow("SHOW CREATE TABLE notes").Scan(&name, &ddl))
		var rows, versions int
		check(t, db.QueryRow("SELECT (SELECT COUNT(*) FROM notes), (SELECT COUNT(*) FROM tram_migrations)").Scan(&rows, &versions))
		if rows != 0 || versions != 0 {
			t.Fatalf("found %d rows and %d versions, want both empty", rows, versions)
		}
		return ddl
	}
	interrupted := snapshot()
	_, err := db.Exec(create)
	wantError(t, err, 1050)
	execSQL(t, db, "DROP TABLE notes")
	// A table made by another application presents the same evidence.
	execSQL(t, db, create)
	defer execSQL(t, db, "DROP TABLE notes")
	if snapshot() != interrupted {
		t.Fatal("expected indistinguishable schemas")
	}
	execSQL(t, db, "INSERT INTO notes VALUES (1, 'unrelated')")

	// System installers currently record ownership before creating a table.
	// Even a failed CREATE commits the preceding marker.
	tx, err := db.Begin()
	check(t, err)
	defer tx.Rollback()
	execSQL(t, tx, claim, "system")
	_, err = tx.Exec(create)
	wantError(t, err, 1050)
	check(t, tx.Rollback())
	var version, body string
	check(t, db.QueryRow("SELECT version, body FROM tram_migrations CROSS JOIN notes").Scan(&version, &body))
	if version != "system" || body != "unrelated" {
		t.Fatalf("after collision got %q and %q", version, body)
	}
	t.Log("failed CREATE left an ownership marker beside another application's row")

	// Contrast rolling back ordinary writes with rolling back after ALTER.
	for _, alter := range []bool{false, true} {
		tx, err := db.Begin()
		check(t, err)
		defer tx.Rollback()
		execSQL(t, tx, "INSERT INTO notes VALUES (2, 'before alter')")
		if alter {
			execSQL(t, tx, "ALTER TABLE notes ADD COLUMN score BIGINT NOT NULL DEFAULT 23")
		}
		check(t, tx.Rollback())
		var exists bool
		check(t, db.QueryRow("SELECT EXISTS (SELECT 1 FROM notes WHERE id=2)").Scan(&exists))
		if exists != alter {
			t.Fatalf("after rollback with ALTER=%v, found row=%v", alter, exists)
		}
	}
	execSQL(t, db, "INSERT INTO notes (id,body) VALUES (3, 'later')")
	var count int
	check(t, db.QueryRow("SELECT COUNT(*), (SELECT version FROM tram_migrations) FROM notes").Scan(&count, &version))
	if count != 3 || version != "system" {
		t.Fatalf("after ALTER got %d notes and version %q", count, version)
	}
	for i, want := range []string{"unrelated", "before alter", "later"} {
		var score int
		check(t, db.QueryRow("SELECT body,score FROM notes WHERE id=?", i+1).Scan(&body, &score))
		if body != want || score != 23 {
			t.Fatalf("note %d got %q and %d, want %q and 23", i+1, body, score, want)
		}
	}
}

func reply(t *testing.T, db *sql.DB) {
	// A foreign key to the wrong table could still reject an ID absent everywhere.
	execSQL(t, db, "CREATE TABLE notes (id BIGINT PRIMARY KEY)")
	execSQL(t, db, "INSERT INTO notes VALUES (1), (2)")
	execSQL(t, db, `CREATE TABLE posts (
        id BIGINT PRIMARY KEY AUTO_INCREMENT, title TEXT NOT NULL,
        created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6))`)
	// The scaffold's inline REFERENCES syntax parses but permits an orphan.
	execSQL(t, db, "CREATE TABLE comments (post_id BIGINT NOT NULL REFERENCES posts(id), body TEXT NOT NULL)")
	const insert = "INSERT INTO comments (body, post_id) VALUES (?, ?)"
	execSQL(t, db, insert, "orphan", 900)
	var orphan string
	check(t, db.QueryRow("SELECT body FROM comments WHERE post_id=900").Scan(&orphan))
	if orphan != "orphan" {
		t.Fatalf("unexpected orphan %q", orphan)
	}
	execSQL(t, db, "DROP TABLE comments")
	execSQL(t, db, `CREATE TABLE comments (
        id BIGINT PRIMARY KEY AUTO_INCREMENT, post_id BIGINT NOT NULL, body TEXT NOT NULL,
        created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
        FOREIGN KEY (post_id) REFERENCES posts(id))`)
	_, err := db.Exec(insert, "orphan", 900)
	wantError(t, err, 1452)
	t.Log("inline REFERENCES accepted an orphan, table foreign key rejected it")

	type post struct {
		ID        int64
		Title     string
		CreatedAt time.Time
	}
	type comment struct {
		ID, PostID int64
		Body       string
		CreatedAt  time.Time
	}
	reader, err := db.Conn(t.Context())
	check(t, err)
	defer reader.Close()
	visible := func(want int) {
		t.Helper()
		var posts, comments int
		check(t, reader.QueryRowContext(t.Context(), "SELECT (SELECT COUNT(*) FROM posts),(SELECT COUNT(*) FROM comments)").Scan(&posts, &comments))
		if posts != want || comments != want {
			t.Fatalf("other connection saw %d posts and %d comments, want %d each", posts, comments, want)
		}
	}
	tx, err := db.Begin()
	check(t, err)
	defer tx.Rollback()
	// Supply one exact instant and let MySQL fill the other.
	want := post{Title: "Café 🚋 $1 ?", CreatedAt: time.Date(2025, 8, 3, 14, 22, 51, 123456000, time.UTC)}
	postID, err := execSQL(t, tx, "INSERT INTO posts (title, created_at) VALUES (?, ?)", want.Title, want.CreatedAt).LastInsertId()
	check(t, err)
	want.ID = postID
	var p post
	check(t, tx.QueryRow("SELECT id,title,created_at FROM posts WHERE id=?", postID).Scan(&p.ID, &p.Title, &p.CreatedAt))
	if p != want || p.ID <= 0 {
		t.Fatalf("post %+v, want %+v", p, want)
	}
	const body = "雪 ' reply"
	id, err := execSQL(t, tx, insert, body, p.ID).LastInsertId()
	check(t, err)
	var c comment
	check(t, tx.QueryRow("SELECT id,post_id,body,created_at FROM comments WHERE id=?", id).Scan(&c.ID, &c.PostID, &c.Body, &c.CreatedAt))
	if c.ID != id || id <= 0 || c.PostID != p.ID || c.Body != body || c.CreatedAt.IsZero() || c.CreatedAt.Location() != time.UTC {
		t.Fatalf("reply %+v to post %d", c, p.ID)
	}
	visible(0)
	check(t, tx.Commit())
	_, err = db.Exec(insert, "wrong parent", 2)
	wantError(t, err, 1452)
	_, err = db.Exec("DELETE FROM posts WHERE id=?", p.ID)
	wantError(t, err, 1451)

	// A failed rescan must still allow the caller to roll back the insert.
	retry, err := db.Begin()
	check(t, err)
	defer retry.Rollback()
	extra, err := execSQL(t, retry, insert, "discard", p.ID).LastInsertId()
	check(t, err)
	var missing int64
	if err := retry.QueryRow("SELECT id FROM comments WHERE id=? AND post_id=?", extra, 2).Scan(&missing); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("wrong parent rescan returned %d, %v", missing, err)
	}
	check(t, retry.Rollback())
	visible(1)
	var saved post
	var child comment
	check(t, reader.QueryRowContext(t.Context(), `
        SELECT p.id, p.title, p.created_at, c.id, c.post_id, c.body, c.created_at
        FROM posts p JOIN comments c ON c.post_id=p.id WHERE c.id=?`, id).Scan(
		&saved.ID, &saved.Title, &saved.CreatedAt,
		&child.ID, &child.PostID, &child.Body, &child.CreatedAt))
	if saved != p || child != c {
		t.Fatalf("other connection read %+v and %+v", saved, child)
	}
}
