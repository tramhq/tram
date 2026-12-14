package mysqltest

import (
	"database/sql"
	"math"
	"slices"
	"strconv"
	"testing"
)

func TestInvoiceWrite(t *testing.T) {
	admin, socket := startMySQL(t)
	execSQL(t, admin, "CREATE USER editor@localhost, writer@localhost")
	execSQL(t, admin, "GRANT ALL ON tram_test.* TO editor@localhost")
	execSQL(t, admin, "GRANT SELECT, INSERT ON tram_test.* TO writer@localhost")
	db := connect(t, socket, "writer")
	db.SetMaxIdleConns(1)
	db.SetMaxOpenConns(2)

	const first = 1 << 63
	buyer, other := startingInvoices(), []uint64{100}
	verify := func(action string, pending ...uint64) {
		t.Helper()
		links := railsInvoiceLinks(t, socket, action, buyer, other)
		followInvoices(t, db, 1, buyer, links[:len(buyer)])
		followInvoices(t, db, 2, other, links[len(buyer):])
		var want []string
		for _, id := range pending {
			want = append(want, strconv.FormatUint(id, 10))
		}
		rows, err := db.Query("SELECT invoice_id FROM notifications ORDER BY invoice_id")
		check(t, err)
		defer rows.Close()
		var got []string
		for rows.Next() {
			var id string
			check(t, rows.Scan(&id))
			got = append(got, id)
		}
		check(t, rows.Err())
		if !slices.Equal(got, want) {
			t.Fatalf("pending invoices %q, want %v", got, want)
		}
	}
	verify("auto")

	const insert = "INSERT INTO invoices(account_id,amount_cents,status) VALUES (?,?,?)"
	commitForBuyer2 := func(want uint64, cents int) {
		t.Helper()
		tx, err := db.Begin()
		check(t, err)
		defer tx.Rollback()
		execSQL(t, tx, insert, 2, cents, "open")
		queueInvoice(t, tx, want, 2, cents, "open")
		check(t, tx.Commit())
	}

	// Leave the first insert open while the other buyer commits.
	a, err := db.Begin()
	check(t, err)
	defer a.Rollback()
	signed, err := execSQL(t, a, insert, 1, 1041, "refunded").LastInsertId()
	check(t, err)
	commitForBuyer2(first+1, 56)

	// Only the other buyer's connection is available to the pool.
	var pooled uint64
	check(t, db.QueryRow("SELECT LAST_INSERT_ID()").Scan(&pooled))
	if signed != math.MinInt64 || pooled != first+1 {
		t.Fatalf("expected signed overflow and the other buyer's ID, got %d and %d", signed, pooled)
	}
	id := queueInvoice(t, a, first, 1, 1041, "refunded")

	// Only the second invoice and its notification should be visible.
	other = append([]uint64{first + 1}, other...)
	verify("read", first+1)
	check(t, a.Commit())
	t.Logf("LastInsertId returned %d, the pool returned %d, committed /invoices/%d", signed, pooled, id)
	buyer = append([]uint64{id}, buyer...)
	verify("read", first, first+1)

	// The newest invoice can belong to the same buyer and still be wrong.
	failed, err := db.Begin()
	check(t, err)
	defer failed.Rollback()
	execSQL(t, failed, insert, 2, 9700, "open")
	commitForBuyer2(first+3, 57)
	var latest uint64
	check(t, failed.QueryRow("SELECT id FROM invoices WHERE account_id=2 ORDER BY id DESC LIMIT 1").Scan(&latest))
	if latest != first+3 {
		t.Fatalf("buyer 2's newest invoice is %d, want %d", latest, uint64(first+3))
	}
	lost := queueInvoice(t, failed, first+2, 2, 9700, "open")
	t.Logf("buyer 2's newest invoice was %d (57 cents), this transaction inserted %d (9700 cents)", latest, lost)

	// A duplicate notification must roll back only this invoice and its notice.
	_, err = failed.Exec(insertNotification, strconv.FormatUint(lost, 10))
	wantError(t, err, 1062)
	check(t, failed.Rollback())
	other = append([]uint64{latest}, other...)
	verify("read", first, first+1, first+3)

	// Rails gets the next number after the gap.
	buyer = append([]uint64{first + 4}, buyer...)
	verify("create", first, first+1, first+3, first+4)
	t.Logf("rolled back invoice %d and its notice, Rails saved %d with its notice", lost, buyer[0])
}

const insertNotification = "INSERT INTO notifications(invoice_id) VALUES (?)"

// Read the successful single-row insert on its own connection before any other write.
func queueInvoice(t *testing.T, tx *sql.Tx, want uint64, buyer, cents int, status string) uint64 {
	t.Helper()
	var id uint64
	var owner, amount int
	var state string
	const query = "SELECT id,account_id,amount_cents,status FROM invoices WHERE id=LAST_INSERT_ID() AND account_id=?"
	check(t, tx.QueryRow(query, buyer).Scan(&id, &owner, &amount, &state))
	if id != want || owner != buyer || amount != cents || state != status {
		t.Fatalf("want invoice %d for buyer %d, %d cents %q, got invoice %d for buyer %d, %d cents %q", want, buyer, cents, status, id, owner, amount, state)
	}
	execSQL(t, tx, insertNotification, strconv.FormatUint(id, 10))
	return id
}
