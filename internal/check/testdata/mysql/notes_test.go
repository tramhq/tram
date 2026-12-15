package mysqltest

import (
	"database/sql"
	"slices"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestNotesUpgrade(t *testing.T) {
	server, socket := startMySQL(t)
	// Keep each history on its own copy. The test is the only observer that
	// knows which client ran CREATE and whether anyone replaced the table.
	run := func(scenario string) string {
		t.Log(scenario)
		cfg := mysql.NewConfig()
		cfg.User, cfg.Net, cfg.Addr, cfg.DBName = "root", "unix", socket, scenario
		execSQL(t, server, "CREATE DATABASE "+scenario)
		connector, err := mysql.NewConnector(cfg)
		check(t, err)
		db := sql.OpenDB(connector)
		defer db.Close()
		return interruptNotes(t, db, scenario)
	}
	run("before_create")
	ours := run("after_create")
	for _, scenario := range []string{"other_owner", "unsafe_retry"} {
		if run(scenario) != ours {
			t.Fatal("expected the same SHOW CREATE TABLE notes")
		}
	}
	run("separate_index")
}

func interruptNotes(t *testing.T, db *sql.DB, scenario string) string {
	execSQL(t, db, "CREATE TABLE tram_migrations (version VARBINARY(255) PRIMARY KEY)")
	execSQL(t, db, "CREATE TABLE posts (id BIGINT PRIMARY KEY, title TEXT NOT NULL)")
	execSQL(t, db, "CREATE TABLE notices (id BIGINT PRIMARY KEY, post_id BIGINT NOT NULL, title TEXT NOT NULL)")
	execSQL(t, db, "INSERT INTO tram_migrations VALUES ('1_posts'), ('2_notices')")
	execSQL(t, db, "INSERT INTO posts VALUES (17,'Tide tables'), (43,'Dry dawn')")
	execSQL(t, db, "INSERT INTO notices VALUES (61,17,'Tide tables')")

	const create = `CREATE TABLE notes (
		id BIGINT PRIMARY KEY, post_id BIGINT NOT NULL, body TEXT NOT NULL,
		request_key VARBINARY(32) NOT NULL UNIQUE,
		FOREIGN KEY (post_id) REFERENCES posts(id)) ENGINE=InnoDB`
	const record = "INSERT INTO tram_migrations VALUES ('3_notes')"

	switch scenario {
	case "after_create":
		interruptCreate(t, db, create)
	case "separate_index":
		interruptCreate(t, db, strings.Replace(create, " UNIQUE", "", 1))
	default:
		interruptCreate(t, db, "")
	}

	expect := func(query string, want ...string) {
		t.Helper()
		rows, err := db.Query(query)
		check(t, err)
		defer rows.Close()
		var got []string
		for rows.Next() {
			var row string
			check(t, rows.Scan(&row))
			got = append(got, row)
		}
		check(t, rows.Err())
		if !slices.Equal(got, want) {
			t.Fatalf("%s gave %q, want %q", query, got, want)
		}
	}
	const versions = "SELECT version FROM tram_migrations ORDER BY version"
	const posts = "SELECT CONCAT(id,':',title) FROM posts ORDER BY id"
	const notices = "SELECT CONCAT(id,':',post_id,':',title) FROM notices ORDER BY id"
	const notes = "SELECT CONCAT(id,':',post_id,':',body,':',request_key) FROM notes ORDER BY id"
	pending := []string{"61:17:Tide tables", "88:43:Rain at dawn"}
	titles := []string{"17:Tide tables", "43:Rain at dawn"}
	const first = "704:43:Check forecast:proof-7"
	expect(posts, "17:Tide tables", "43:Dry dawn")
	expect(notices, "61:17:Tide tables")

	tx, err := db.Begin()
	check(t, err)
	defer tx.Rollback()
	execSQL(t, tx, "UPDATE posts SET title='Rain at dawn' WHERE id=43")
	execSQL(t, tx, "INSERT INTO notices VALUES (88,43,'Rain at dawn')")
	check(t, tx.Commit())

	expect(versions, "1_posts", "2_notices")
	expect(posts, titles...)
	expect(notices, pending...)

	// Before CREATE the operator retries. In the other owner's copy
	// a different application installs the same definition instead.
	switch scenario {
	case "before_create", "other_owner", "unsafe_retry":
		execSQL(t, db, create)
	}
	execSQL(t, db, "INSERT INTO notes VALUES (704,43,'Check forecast','proof-7')")
	var name, ddl string
	check(t, db.QueryRow("SHOW CREATE TABLE notes").Scan(&name, &ddl))
	expect(notes, first)
	const second = "INSERT INTO notes VALUES (705,17,'Check tides',?)"
	if scenario == "separate_index" {
		// Two submissions reuse a key before the second DDL statement.
		execSQL(t, db, second, "proof-7")
		_, err = db.Exec("CREATE UNIQUE INDEX request_once ON notes (request_key)")
		wantError(t, err, 1062)
		expect(notes, first, "705:17:Check tides:proof-7")
		expect(posts, titles...)
		expect(notices, pending...)
		expect(versions, "1_posts", "2_notices")
		return ddl
	}
	if scenario == "after_create" || scenario == "other_owner" {
		// An ordinary retry stops on the same collision in both copies.
		_, err = db.Exec(create)
		wantError(t, err, 1050)
		expect(versions, "1_posts", "2_notices")
		expect(notes, first)
		expect(posts, titles...)
		expect(notices, pending...)
		if scenario == "other_owner" {
			// Without independent evidence the operator stops here.
			return ddl
		}
	}
	if scenario == "unsafe_retry" {
		// On a separate copy see whose note changes after a forgiving retry.
		execSQL(t, db, strings.Replace(create, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS", 1))
		execSQL(t, db, record)
		expect(versions, "1_posts", "2_notices", "3_notes")
		execSQL(t, db, "UPDATE notes SET body='Revised' WHERE id=704 AND post_id=43")
		expect(notes, "704:43:Revised:proof-7")
		expect(posts, titles...)
		expect(notices, pending...)
		t.Log("IF NOT EXISTS let the editor overwrite the other owner's note")
		return ddl
	}

	// We witnessed the entire change on this copy and controlled every
	// subsequent statement. A matching table and row alone cannot tell us this.
	execSQL(t, db, record)
	_, err = db.Exec(second, "proof-7")
	wantError(t, err, 1062)
	_, err = db.Exec("INSERT INTO notes VALUES (706,61,'Missing post','proof-9')")
	wantError(t, err, 1452)
	execSQL(t, db, second, "proof-8")

	expect(notices, pending...)
	execSQL(t, db, "DELETE FROM notices WHERE id=88")
	expect(notices, "61:17:Tide tables")
	execSQL(t, db, "DELETE FROM notices WHERE id=61")
	expect(notices)
	expect(versions, "1_posts", "2_notices", "3_notes")
	expect(posts, titles...)
	expect(notes, first, "705:17:Check tides:proof-8")
	return ddl
}
