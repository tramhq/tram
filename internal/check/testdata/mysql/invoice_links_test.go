package mysqltest

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func startingInvoices() []uint64 {
	ids := []uint64{math.MaxInt64}
	for id := uint64(40); id > 0; id-- {
		ids = append(ids, id)
	}
	return ids
}

func TestInvoiceLinks(t *testing.T) {
	admin, socket := startMySQL(t)
	execSQL(t, admin, "CREATE USER editor@localhost, reader@localhost")
	execSQL(t, admin, "GRANT ALL ON tram_test.* TO editor@localhost")
	execSQL(t, admin, "GRANT SELECT ON tram_test.* TO reader@localhost")
	reader := connect(t, socket, "reader")

	// The same 41 invoice IDs fit int64 in both schemas.
	const max = math.MaxInt64
	low := startingInvoices()
	high := []uint64{math.MaxUint64}
	for n := uint64(20); n > 0; n-- {
		high = append(high, max+n)
	}
	other := []uint64{100}
	for _, schema := range []string{"signed", "unsigned"} {
		links := railsInvoiceLinks(t, socket, schema, low, other)
		rows, err := reader.Query("SELECT id FROM invoices LIMIT 0")
		check(t, err)
		cols, err := rows.ColumnTypes()
		check(t, err)
		check(t, rows.Close())
		want := "BIGINT"
		if schema == "unsigned" {
			want = "UNSIGNED BIGINT"
		}
		if got := cols[0].DatabaseTypeName(); got != want {
			t.Fatalf("Rails %s invoice ID: got %s, want %s", schema, got, want)
		}
		t.Logf("%s while every ID fits int64", want)
		wantSignedInvoices(t, reader, "", low)
		followInvoices(t, reader, 1, low, links[:len(low)])
	}

	all := slices.Concat(high, low)
	other = []uint64{math.MaxUint64 - 1, 100}
	links := railsInvoiceLinks(t, socket, "extend", all, other)
	_, err := reader.Exec("UPDATE invoices SET status=status WHERE FALSE")
	wantError(t, err, 1142)

	// An initial upper bound makes the old signed reader look healthy.
	wantSignedInvoices(t, reader, " AND id <= ?", low, int64(max))
	var signed int64
	err = reader.QueryRow("SELECT id FROM invoices WHERE account_id=1 ORDER BY id DESC LIMIT 21").Scan(&signed)
	if err == nil || !strings.Contains(err.Error(), "18446744073709551615") || !strings.Contains(err.Error(), strconv.ErrRange.Error()) {
		t.Fatalf("expected MaxUint64 to overflow int64, got %d, %v", signed, err)
	}
	t.Log("the signed cap hid 21 invoices, removing it exposed the overflow")

	followInvoices(t, reader, 1, all, links[:len(all)])
	followInvoices(t, reader, 2, other, links[len(all):])
	railsInvoiceLinks(t, socket, "read", all, other)
}

func wantSignedInvoices(t *testing.T, db *sql.DB, bound string, want []uint64, args ...any) {
	t.Helper()
	rows, err := db.Query("SELECT id FROM invoices WHERE account_id=1"+bound+" ORDER BY id DESC", args...)
	check(t, err)
	defer rows.Close()
	var got []uint64
	for rows.Next() {
		var id int64
		check(t, rows.Scan(&id))
		got = append(got, uint64(id))
	}
	check(t, rows.Err())
	if !slices.Equal(got, want) {
		t.Fatalf("signed scan: got %v, want %v", got, want)
	}
}

func invoiceLink(account int, id uint64, cents int) [2]string {
	status := "paid"
	if account == 2 {
		status = "open"
	} else if id == 1<<63 {
		status = "refunded"
	}
	return [2]string{fmt.Sprintf("/invoices/%d", id), fmt.Sprintf("%d/%d/%d/%s", account, id, cents, status)}
}

func railsInvoiceLinks(t *testing.T, socket, action string, buyer, other []uint64) [][2]string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ruby", "invoice_links.rb", socket, action)
	for _, s := range os.Environ() {
		if !strings.HasPrefix(s, "MYSQL_") && !strings.HasPrefix(s, "DATABASE_URL=") {
			cmd.Env = append(cmd.Env, s)
		}
	}
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	check(t, err)
	var got, want [][2]string
	check(t, json.Unmarshal(out, &got))
	for i, id := range buyer {
		want = append(want, invoiceLink(1, id, 999+len(buyer)-i))
	}
	for i, id := range other {
		want = append(want, invoiceLink(2, id, 54+len(other)-i))
	}
	if len(got) != len(want) {
		t.Fatalf("Rails %s: got %d links, want %d", action, len(got), len(want))
	}
	for i, link := range got {
		if link != want[i] {
			t.Fatalf("Rails %s link %d: got %v, want %v", action, i, link, want[i])
		}
	}
	return got
}

// The test harness supplies the current account separately from the link.
func invoiceReader(t *testing.T, db *sql.DB, current int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /invoices/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		check(t, err)
		var owner, cents int
		var found uint64
		var status string
		const query = "SELECT account_id,id,amount_cents,status FROM invoices WHERE account_id=? AND id=?"
		err = db.QueryRowContext(r.Context(), query, current, id).
			Scan(&owner, &found, &cents, &status)
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		check(t, err)
		fmt.Fprintf(w, "%d/%d/%d/%s", owner, found, cents, status)
	})
	return mux
}

func followInvoices(t *testing.T, db *sql.DB, account int, want []uint64, links [][2]string) {
	t.Helper()
	owner, other := invoiceReader(t, db, account), invoiceReader(t, db, 3-account)
	var before uint64
	for {
		query, args := "SELECT id FROM invoices WHERE account_id=?", []any{account}
		if before != 0 {
			query += " AND id < ?"
			args = append(args, before)
		}
		rows, err := db.Query(query+" ORDER BY id DESC LIMIT 21", args...)
		check(t, err)
		var page []uint64
		for rows.Next() {
			var id uint64
			check(t, rows.Scan(&id))
			page = append(page, id)
		}
		check(t, rows.Err())
		if !slices.Equal(page, want[:min(21, len(want))]) {
			t.Fatalf("account %d before %d: got %v, remaining %v", account, before, page, want)
		}
		for _, link := range links[:min(20, len(page))] {
			w := httptest.NewRecorder()
			owner.ServeHTTP(w, httptest.NewRequest(http.MethodGet, link[0], nil))
			if w.Code != 200 || w.Body.String() != link[1] {
				t.Fatalf("GET %s: %d %q, want 200 %q", link[0], w.Code, w.Body, link[1])
			}
			w = httptest.NewRecorder()
			other.ServeHTTP(w, httptest.NewRequest(http.MethodGet, link[0], nil))
			if w.Code != 404 {
				t.Fatalf("other account GET %s: %d, want 404", link[0], w.Code)
			}
		}
		if len(page) <= 20 {
			break
		}
		before = page[19]
		t.Logf("account %d before %d, next invoice %d", account, before, page[20])
		want = want[20:]
		links = links[20:]
	}
}
