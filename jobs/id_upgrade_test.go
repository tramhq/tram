package jobs

import (
	"database/sql"
	"errors"
	"slices"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

func TestPendingPrintLabel(t *testing.T) {
	ctx := t.Context()
	url := databaseURL(t)
	must(t, db.Migrate(ctx, "", Schema))
	database := open(t, url)
	q := queue{database, mailQueue}
	exec(t, database, "CREATE TABLE prints (id BIGINT PRIMARY KEY, title TEXT NOT NULL)")
	exec(t, database, "CREATE TABLE folios (id BIGINT PRIMARY KEY, title TEXT NOT NULL)")
	exec(t, database, "CREATE TABLE labels (caption TEXT NOT NULL)")
	exec(t, database, "INSERT INTO prints VALUES (7, 'Moon')")
	exec(t, database, "INSERT INTO folios VALUES (7, 'Tides')")

	type PrintID int64
	original := DefineWithID("make_label", func(tx *app.Tx, id PrintID) error {
		_, err := tx.DB().ExecContext(tx, "INSERT INTO labels SELECT title FROM prints WHERE id = $1", id)
		return err
	})
	old := start(t, q, original.OnDemand())
	tx := jobTransaction(t, old)
	must(t, original.PerformLater(tx.Tx(), PrintID(7)))
	must(t, tx.Commit())

	// A Go rename keeps the same meaning. A folio needs its own job name.
	type ImpressionID int64
	type FolioID int64
	printLabel := DefineWithID("make_label", func(tx *app.Tx, id ImpressionID) error {
		_, err := tx.DB().ExecContext(tx, "INSERT INTO labels SELECT title FROM prints WHERE id = $1", id)
		return err
	})
	folioLabel := DefineWithID("make_folio_label", func(tx *app.Tx, id FolioID) error {
		_, err := tx.DB().ExecContext(tx, "INSERT INTO labels SELECT title FROM folios WHERE id = $1", id)
		return err
	})

	// Stop print producers and finish their transactions before switching.
	next := start(t, q, printLabel.Drain(), folioLabel.OnDemand())
	must(t, next.perform(ctx))
	if left, err := printLabel.Remaining(ctx, database); err != nil || left != 0 {
		t.Fatalf("remaining print labels = %d, %v", left, err)
	}
	checkLabels(t, database, "Moon")

	tx = jobTransaction(t, next)
	must(t, folioLabel.PerformLater(tx.Tx(), FolioID(7)))
	must(t, tx.Commit())

	// Stop folio producers and let their transactions finish. What if
	// we switch back too soon? The previous worker leaves the folio pending.
	previous := start(t, q, original.OnDemand())
	if err := previous.perform(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no work for the print worker, got %v", err)
	}

	// Keep the folio handler until its last accepted run commits.
	drain := start(t, q, folioLabel.Drain())
	if left, err := folioLabel.Remaining(ctx, database); err != nil || left != 1 {
		t.Fatalf("expected one pending folio label, got %d, %v", left, err)
	}
	must(t, drain.perform(ctx))
	if left, err := folioLabel.Remaining(ctx, database); err != nil || left != 0 {
		t.Fatalf("remaining folio labels = %d, %v", left, err)
	}
	checkLabels(t, database, "Moon", "Tides")
}

func checkLabels(t *testing.T, database *db.Database, want ...string) {
	t.Helper()
	rows, err := database.QueryContext(t.Context(), "SELECT caption FROM labels ORDER BY caption")
	must(t, err)
	got, err := db.Collect(rows, func(row db.Scanner) (string, error) {
		var caption string
		err := row.Scan(&caption)
		return caption, err
	})
	must(t, err)
	if !slices.Equal(got, want) {
		t.Fatalf("printed labels = %q, want %q", got, want)
	}
}
