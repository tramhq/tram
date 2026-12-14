package mysqltest

import (
	"database/sql"
	"errors"
	"math"
	"slices"
	"strconv"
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
				amount_cents BIGINT NOT NULL, status VARCHAR(255)`+tc.clause+` NOT NULL,
				FOREIGN KEY (account_id) REFERENCES accounts(id))`)
			defer execSQL(t, db, "DROP TABLE invoices")
			var server, column string
			check(t, db.QueryRow(`SELECT @@collation_server, COLLATION_NAME
				FROM information_schema.columns WHERE TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = 'invoices' AND COLUMN_NAME = 'status'`).Scan(&server, &column))
			if server != "utf8mb4_0900_ai_ci" || column != tc.collation {
				t.Fatalf("server %s, status %s, want default server and status %s", server, column, tc.collation)
			}

			add := func(account int, status string, cents int64) {
				t.Helper()
				execSQL(t, db, "INSERT INTO invoices (account_id, amount_cents, status) VALUES (?, ?, ?)", account, cents, status)
			}
			add(2, "paid", 1250)
			var want [4]invoiceSummary
			wantOpenInvoices(t, db, want)
			const large = 1<<53 + 1
			add(3, "open", large)
			add(1, "open", 1250)
			add(1, "paid", 1250)
			add(1, "open", 1250)
			want[0] = invoiceSummary{count: 2, cents: 2500}
			want[2] = invoiceSummary{count: 1, cents: large}
			wantOpenInvoices(t, db, want)
			for i, status := range []string{"OPEN", "open ", "ópen", "o\u0301pen"} {
				add(1, status, 1250)
				t.Logf("added %q to account 1, expect %d open", status, tc.counts[i])
				want[0] = invoiceSummary{count: tc.counts[i], cents: int64(tc.counts[i]) * 1250}
				wantOpenInvoices(t, db, want)
			}
			wantStoredInvoices(t, db)

			add(4, "open", math.MaxInt64)
			want[3] = invoiceSummary{count: 1, cents: math.MaxInt64}
			wantOpenInvoices(t, db, want)
			add(4, "open", 1)
			want[3] = invoiceSummary{count: 2, overflow: "9223372036854775808"}
			wantOpenInvoices(t, db, want)
		})
	}
}

type invoiceSummary struct {
	count    int
	cents    int64
	overflow string // Exact decimal when the sum exceeds int64.
}

func wantOpenInvoices(t *testing.T, db *sql.DB, want [4]invoiceSummary) {
	t.Helper()
	rows, err := db.Query(`
  SELECT a.id, a.created_at, a.name, a.updated_at, COUNT(i.id),
         COALESCE(SUM(i.amount_cents), 0)
  FROM accounts a
  LEFT JOIN invoices i ON i.account_id = a.id AND i.status = 'open'
  GROUP BY a.id, a.created_at, a.name, a.updated_at
  ORDER BY a.id DESC`)
	check(t, err)
	defer rows.Close()
	next := len(want)
	for rows.Next() {
		var id, count int
		var name, total string
		var created, updated time.Time
		check(t, rows.Scan(&id, &created, &name, &updated, &count, &total))
		if next == 0 || id != next || name != "Acme" {
			t.Fatalf("got account %d %q, expected IDs 4 to 1 named Acme, %d remaining", id, name, next)
		}
		w := want[id-1]
		if count != w.count {
			t.Fatalf("account %d has %d open invoices, want %d", id, count, w.count)
		}
		cents, err := strconv.ParseInt(total, 10, 64)
		if w.overflow != "" {
			if total != w.overflow || !errors.Is(err, strconv.ErrRange) {
				t.Fatalf("account %d total %q, %v, want %s out of range", id, total, err, w.overflow)
			}
		} else if err != nil || cents != w.cents {
			t.Fatalf("account %d total %q parsed as %d, %v, want %d cents", id, total, cents, err, w.cents)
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
