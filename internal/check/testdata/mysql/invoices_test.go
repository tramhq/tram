package mysqltest

import (
	"database/sql"
	"slices"
	"testing"
	"time"
)

func TestOpenInvoices(t *testing.T) {
	db, _ := startMySQL(t)
	execSQL(t, db, `CREATE TABLE accounts (
		id BIGINT PRIMARY KEY, name VARCHAR(255) NOT NULL,
		created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
		updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6))`)
	execSQL(t, db, `INSERT INTO accounts (id, name) VALUES
		(1, 'Acme'), (2, 'Acme'), (3, 'Acme'), (4, 'Acme')`)

	for _, tc := range []struct {
		clause, collation string
		// Account 1 after adding OPEN, open with a space, then each accented spelling.
		counts [4]int
	}{
		{"", "utf8mb4_0900_ai_ci", [4]int{3, 3, 4, 5}},
		{" COLLATE utf8mb4_bin", "utf8mb4_bin", [4]int{2, 3, 3, 3}},
		{" COLLATE utf8mb4_0900_bin", "utf8mb4_0900_bin", [4]int{2, 2, 2, 2}},
	} {
		t.Run(tc.collation, func(t *testing.T) {
			execSQL(t, db, `CREATE TABLE invoices (
				id BIGINT PRIMARY KEY AUTO_INCREMENT, account_id BIGINT NOT NULL,
				amount_cents INT NOT NULL, status VARCHAR(255)`+tc.clause+` NOT NULL,
				FOREIGN KEY (account_id) REFERENCES accounts(id))`)
			defer execSQL(t, db, "DROP TABLE invoices")
			var server, column string
			check(t, db.QueryRow(`SELECT @@collation_server, COLLATION_NAME
				FROM information_schema.columns WHERE TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = 'invoices' AND COLUMN_NAME = 'status'`).Scan(&server, &column))
			if server != "utf8mb4_0900_ai_ci" || column != tc.collation {
				t.Fatalf("server %s, status %s, want default server and status %s", server, column, tc.collation)
			}

			add := func(account int, status string) {
				t.Helper()
				execSQL(t, db, "INSERT INTO invoices (account_id, amount_cents, status) VALUES (?, 1250, ?)", account, status)
			}
			add(2, "paid")
			wantOpenInvoices(t, db, [4]int{})
			add(3, "open")
			add(1, "open")
			add(1, "paid")
			add(1, "open")
			wantOpenInvoices(t, db, [4]int{2, 0, 1, 0})
			for i, status := range []string{"OPEN", "open ", "ópen", "o\u0301pen"} {
				add(1, status)
				t.Logf("added %q to account 1, expect %d open", status, tc.counts[i])
				wantOpenInvoices(t, db, [4]int{tc.counts[i], 0, 1, 0})
			}
			wantStoredInvoices(t, db)
		})
	}
}

func wantOpenInvoices(t *testing.T, db *sql.DB, want [4]int) {
	t.Helper()
	rows, err := db.Query(`
  SELECT a.id, a.created_at, a.name, a.updated_at, COUNT(i.id)
  FROM accounts a
  LEFT JOIN invoices i ON i.account_id = a.id AND i.status = 'open'
  GROUP BY a.id, a.created_at, a.name, a.updated_at
  ORDER BY a.id DESC`)
	check(t, err)
	defer rows.Close()
	next := len(want)
	for rows.Next() {
		var id, count int
		var name string
		var created, updated time.Time
		check(t, rows.Scan(&id, &created, &name, &updated, &count))
		if next == 0 || id != next || name != "Acme" {
			t.Fatalf("got account %d %q, expected IDs 4 to 1 named Acme, %d remaining", id, name, next)
		}
		if count != want[id-1] {
			t.Fatalf("account %d has %d open invoices, want %d", id, count, want[id-1])
		}
		next--
	}
	check(t, rows.Err())
	if next != 0 {
		t.Fatalf("missing %d accounts", next)
	}
}

func wantStoredInvoices(t *testing.T, db *sql.DB) {
	t.Helper()
	type invoice struct {
		id, account int
		status      string
	}
	want := []invoice{
		{1, 2, "paid"}, {2, 3, "open"},
		{3, 1, "open"}, {4, 1, "paid"}, {5, 1, "open"},
		{6, 1, "OPEN"}, {7, 1, "open "}, {8, 1, "ópen"}, {9, 1, "o\u0301pen"},
	}
	rows, err := db.Query("SELECT id, account_id, CAST(status AS BINARY) FROM invoices ORDER BY id")
	check(t, err)
	defer rows.Close()
	var got []invoice
	for rows.Next() {
		var i invoice
		check(t, rows.Scan(&i.id, &i.account, &i.status))
		got = append(got, i)
	}
	check(t, rows.Err())
	if !slices.Equal(got, want) {
		t.Fatalf("stored invoices %#v, want %#v", got, want)
	}
}
