package pressure

import (
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"example.com/blog/db/setup"
	"github.com/tramhq/tram/db"
)

// Only internal/check supplies this fixture. Never accept an existing SQLite
// file or write outside a fresh schema made by internal/testdb.
func restoredBlog(t *testing.T, seed func(*db.Database, string)) string {
	ctx := t.Context()
	input, err := io.ReadAll(os.Stdin)
	check(t, err)
	dsn := string(input)
	sqlite, err := filepath.Abs("test.sqlite3")
	check(t, err)
	if dsn == sqlite {
		f, err := os.OpenFile(sqlite, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		checkDB(t, "create synthetic source", err)
		check(t, f.Close())
	} else {
		if !strings.HasPrefix(dsn, "postgres://") && !strings.HasPrefix(dsn, "postgresql://") {
			t.Fatal("missing disposable fixture")
		}
		reader, err := db.OpenReader(ctx, dsn)
		checkDB(t, "open private schema", err)
		var empty bool
		err = reader.QueryRowContext(ctx, `SELECT current_schema() ~ '^tram_[a-z2-7]{26}$'
			AND current_setting('search_path')=current_schema()
			AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_class WHERE relnamespace=current_schema()::regnamespace)`).Scan(&empty)
		checkDB(t, "close schema reader", reader.Close())
		checkDB(t, "check private schema", err)
		if !empty {
			t.Fatal("expected a new isolated test schema")
		}
	}
	t.Setenv("DATABASE_URL", dsn)
	checkDB(t, "prepare source", db.Migrate(ctx, "", setup.Systems...))
	d, err := db.Open(ctx, dsn)
	checkDB(t, "open source", err)
	defer d.Close()
	_, err = d.ExecContext(ctx, "INSERT INTO posts (title,body) VALUES ('Busy','Earlier story'),('Quiet','Another story')")
	checkDB(t, "seed stories", err)
	seed(d, dsn)
	if !d.IsPostgres() {
		dsn = filepath.Join(t.TempDir(), "copy.sqlite3")
		_, err = d.ExecContext(ctx, "VACUUM INTO $1", dsn)
		checkDB(t, "copy SQLite source", err)
	}
	// PostgreSQL starts with equivalent synthetic rows in its own schema.
	t.Setenv("DATABASE_URL", dsn)
	return dsn
}

func recordedMigrations(t *testing.T, required ...string) int {
	t.Helper()
	versions, err := db.MigrationStatus(t.Context())
	checkDB(t, "read recorded versions", err)
	for _, v := range versions {
		if !v.Applied {
			t.Fatalf("missing app migration %s", v.Version)
		}
	}
	for _, name := range required {
		if !slices.Contains(versions, db.MigrationVersion{Version: name, Applied: true}) {
			t.Fatalf("missing app migration %s", name)
		}
	}
	return len(versions)
}

func TestRestoredReply(t *testing.T) {
	if !*enabled {
		t.Skip("run go run ./internal/check restoreguest from the repository root")
	}
	ctx := t.Context()
	// Keep the guest's original form across shutdown and restoration.
	var earlier url.Values
	dsn := restoredBlog(t, func(d *db.Database, dsn string) {
		for _, q := range []string{
			"INSERT INTO _tram_jobs (queue,name,available_at,attempts) VALUES ('smtp','editor_digest',1,2)",
			"INSERT INTO _tram_schedules (queue,name,expression,next_at) VALUES ('smtp','editor_digest','0 8 * * *',1)",
		} {
			_, err := d.ExecContext(ctx, q)
			checkDB(t, "seed earlier work", err)
		}
		if !t.Run("source", func(t *testing.T) {
			base, _ := start(t, dsn, "")
			earlier = emptyForm(t, base, held)
			submit(t, base, paths["Busy"], earlier)
			follow(t, base, "Busy", earlier)
		}) {
			t.FailNow()
		}
		_, err := d.ExecContext(ctx, "UPDATE _tram_mail SET available_at=1, attempts=3")
		checkDB(t, "mark earlier mail for retry", err)
	})
	d, err := db.Open(ctx, dsn)
	checkDB(t, "reopen fixture", err)
	_, err = d.ExecContext(ctx, "DROP INDEX index_reply_receipts_on_request_key")
	checkDB(t, "close before checking history", d.Close())
	checkDB(t, "remove retry index", err)
	versions := recordedMigrations(t, "2026121401_reply_receipts")
	d, err = db.Open(ctx, dsn)
	checkDB(t, "open copy", err)
	defer d.Close()

	// No schedules or SMTP. The actual deployment queue still accepts mail.
	base, _ := start(t, dsn, "")
	const body = "After restoration"
	form := emptyForm(t, base, "Quiet\n\n"+body)
	digest := func(form url.Values) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(form.Get("body")))) }
	verify := func(visible ...string) {
		t.Helper()
		// /inspect reads all comments and queued mail including message headers.
		s := inspect(t, base)
		want := map[string]int{held: 1}
		for _, text := range visible {
			want["Quiet\n\n"+text]++
		}
		if !maps.Equal(s.Replies, want) || !maps.Equal(s.Pending, want) || len(s.OtherClaims) != 0 {
			t.Fatal("unexpected saved comments or pending notifications")
		}
		if s.claim != (claim{ID: 1, Attempt: 3, Due: 1, Body: held}) || !slices.Equal(s.Comments["Busy"], []comment{{1, "interrupted"}}) {
			t.Fatal("earlier comment or pending mail changed")
		}
		// Use the same queue and deadline comparison as the worker. A SQLite
		// BLOB can scan as a string but still miss this comparison.
		var ready int
		err := d.QueryRowContext(ctx, `SELECT count(*) FROM _tram_mail
			WHERE queue='smtp' AND available_at <= $1`, s.Now).Scan(&ready)
		checkDB(t, "count mail due at inspection time", err)
		if ready != 1+len(visible) {
			t.Fatalf("worker could find %d due notifications, want %d", ready, 1+len(visible))
		}
		var jobs, receipts bool
		err = d.QueryRowContext(ctx, `SELECT
			(SELECT count(*) FROM _tram_jobs)=1 AND EXISTS
				(SELECT 1 FROM _tram_jobs WHERE id=1 AND queue='smtp' AND name='editor_digest'
				 AND available_at=1 AND attempts=2 AND NOT scheduled)
			AND (SELECT count(*) FROM _tram_schedules)=1 AND EXISTS
				(SELECT 1 FROM _tram_schedules WHERE queue='smtp' AND name='editor_digest'
				 AND expression='0 8 * * *' AND next_at=1),
			count(*)=1+$1 AND count(*) FILTER (WHERE request_key=$2 AND story_number=1 AND body_hash=$3)=1
			AND count(*) FILTER (WHERE request_key=$4 AND story_number=2 AND body_hash=$5)=$1
			FROM reply_receipts`, min(1, len(visible)), earlier.Get("reply_id"), digest(earlier),
			form.Get("reply_id"), digest(form)).Scan(&jobs, &receipts)
		checkDB(t, "verify receipt and earlier work", err)
		if !jobs {
			t.Fatal("prior job or schedule changed")
		}
		if !receipts {
			t.Fatal("unexpected saved receipt, story number or digest")
		}
		page := get(t, base+paths["Quiet"])
		if !slices.Equal(displayed(t, page, "Quiet"), visible) {
			t.Fatal("guest saw different replies")
		}
	}

	var refused int
	redirects := map[string]int{}
	post := func(title string, values url.Values, status int) {
		t.Helper()
		path := paths[title]
		res, err := guest.PostForm(base+path+"/comments", values)
		check(t, err)
		res.Body.Close()
		if res.StatusCode != status {
			t.Fatalf("guest POST returned HTTP %d, want %d", res.StatusCode, status)
		}
		if status == http.StatusSeeOther {
			if res.Header.Get("Location") != path {
				t.Fatal("wrong post after redirect")
			}
			redirects[title]++
		} else {
			refused++
		}
	}
	post("Busy", earlier, http.StatusInternalServerError)
	verify()
	post("Quiet", form, http.StatusInternalServerError)
	verify()
	t.Logf("all %d app migrations recorded, missing index caused %d HTTP 500 responses without saving", versions, refused)

	// Replay the pre-restore request. Then retry the rejected form twice.
	_, err = d.ExecContext(ctx, "CREATE UNIQUE INDEX index_reply_receipts_on_request_key ON reply_receipts(request_key)")
	checkDB(t, "restore retry index", err)
	post("Busy", earlier, http.StatusSeeOther)
	follow(t, base, "Busy", earlier)
	verify()
	for range 2 {
		post("Quiet", form, http.StatusSeeOther)
		verify(body)
	}
	t.Logf("after repair: earlier form redirects=%d, new form redirects=%d, one reply, receipt and pending notification each", redirects["Busy"], redirects["Quiet"])

	// Restore everything except one saved receipt. The index still works,
	// but the same form can now create another reply and notification.
	_, err = d.ExecContext(ctx, "DELETE FROM reply_receipts WHERE request_key=$1", form.Get("reply_id"))
	checkDB(t, "omit one receipt", err)
	post("Quiet", form, http.StatusSeeOther)
	verify(body, body)
	t.Log("missing receipt caused two replies and notifications for one form, earlier mail, job and schedule unchanged")
}
