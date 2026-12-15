package readingorder

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"example.com/blog/app/models"
	_ "example.com/blog/db/migrate"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

// Only this test executable registers the extra migration.
const version = "2026121501_reading_slot"

func init() {
	db.Migration(version, func(m *db.Migrator) error { return m.AddInteger("bookmarks", "reading_slot") })
}

func begin(t *testing.T, d *db.Database) *app.Transaction {
	t.Helper()
	tr, err := app.BeginTx(t.Context(), d, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tr.Rollback() })
	return tr
}

// Interleave two readers' saves to put gaps between bookmark IDs.
// Use only the blog's original model and columns, even before upgrading.
func seed(t *testing.T, d *db.Database, n int) []Save {
	t.Helper()
	tr := begin(t, d)
	tx := tr.Tx()
	var saves []Save
	for i := range n {
		p, err := models.Posts().Create(tx, models.PostParams{Title: fmt.Sprintf("Story %d", i), Body: "Body"})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range []string{"other", "reader"} {
			if err := p.SetSaved(tx, r, true); err != nil {
				t.Fatal(err)
			}
		}
		b, err := p.Bookmarks().Last(tx)
		if err != nil || b.ReaderID != "reader" {
			t.Fatal("read new save", err)
		}
		saves = append(saves, Save{b.ID, p.ID})
	}
	if err := tr.Commit(); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(saves)
	return saves
}

func check(t *testing.T, s db.Context, reader string, want []Save) {
	t.Helper()
	if got, err := List(s, reader); err != nil || !slices.Equal(got, want) {
		t.Fatalf("wrong order for %s (%d saves): %v", reader, len(got), err)
	}
}

func TestMoveBefore(t *testing.T) {
	for _, size := range []int{30, 200} {
		for _, distance := range []int{1, size - 1} {
			t.Run(fmt.Sprintf("%d/move_%d", size, distance), func(t *testing.T) {
				d, count := apptest.NewDatabaseWithSQLCounts(t)
				s := &testdb.Read{Context: t.Context(), Executor: d}
				saves := seed(t, d, size)
				check(t, s, "reader", saves)
				other, err := List(s, "other")
				if err != nil || len(other) != size {
					t.Fatal("other reader", err)
				}
				last := saves[size-1]
				target := size - 1 - distance
				want := slices.Insert(slices.Clone(saves[:size-1]), target, last)
				for _, changed := range []int64{int64(distance + 1), 0} {
					tr := begin(t, d)
					var rows int64
					calls := count(func() {
						rows, err = MoveBefore(tr.Tx(), "reader", last.BookmarkID, saves[target].BookmarkID)
					})
					if err != nil || rows != changed || calls != 3 {
						t.Fatalf("got %d calls, %d changed, %v; want 3 calls and %d changed", calls, rows, err, changed)
					}
					if err := tr.Commit(); err != nil {
						t.Fatal(err)
					}
					t.Logf("%d calls, %d changed", calls, rows)
					check(t, s, "reader", want)
					check(t, s, "other", other)
				}
			})
		}
	}
}

func TestUpgrade(t *testing.T) {
	d := apptest.NewDatabaseBefore(t, version)
	s := &testdb.Read{Context: t.Context(), Executor: d}
	rows, err := d.QueryContext(s, "SELECT * FROM bookmarks LIMIT 0")
	if err != nil {
		t.Fatal(err)
	}
	columns, err := rows.Columns()
	rows.Close()
	if err != nil || slices.Contains(columns, "reading_slot") {
		t.Fatal("expected old schema")
	}
	saves := seed(t, d, 21)
	page, err := models.Posts().SavedPage(s, "reader", models.PostFilter{})
	if err != nil || page.NextBefore != saves[19].BookmarkID {
		t.Fatal("missing cursor", err)
	}
	older := models.PostFilter{Before: page.NextBefore}
	old, err := models.Posts().SavedPage(s, "reader", older)
	if err != nil || len(old.Posts) != 1 || old.Posts[0].ID != saves[20].PostID {
		t.Fatal("older stories", err)
	}

	if err := d.Migrate(s); err != nil {
		t.Fatal(err)
	}
	check(t, s, "reader", saves)
	other, err := List(s, "other")
	if err != nil || len(other) != len(saves) {
		t.Fatal("other reader", err)
	}

	moving, target := saves[20], saves[19]
	tr := begin(t, d)
	if n, err := MoveBefore(tr.Tx(), "reader", saves[0].BookmarkID, saves[3].BookmarkID); err != nil || n != 3 {
		t.Fatalf("downward move changed %d, %v", n, err)
	}
	check(t, tr.Tx(), "reader", append([]Save{saves[1], saves[2], saves[0]}, saves[3:]...))
	if err := tr.Rollback(); err != nil {
		t.Fatal(err)
	}
	check(t, s, "reader", saves)

	// Move the oldest save before the one marking the old page boundary.
	tr = begin(t, d)
	if n, err := MoveBefore(tr.Tx(), "reader", moving.BookmarkID, target.BookmarkID); err != nil || n != 2 {
		t.Fatalf("move across cursor changed %d, %v", n, err)
	}
	if err := tr.Commit(); err != nil {
		t.Fatal(err)
	}
	check(t, s, "reader", append(slices.Clone(saves[:19]), moving, target))
	// The previous app removes and re-saves the target while the tab stays open.
	p := models.Post{ID: target.PostID}
	for _, saved := range []bool{false, true} {
		if err := p.SetSaved(s, "reader", saved); err != nil {
			t.Fatal(err)
		}
	}
	b, err := p.Bookmarks().Last(s)
	if err != nil || b.ID <= saves[0].BookmarkID {
		t.Fatal("expected a fresh bookmark", err)
	}
	want := append([]Save{{b.ID, p.ID}}, saves[:19]...)
	want = append(want, moving)
	check(t, s, "reader", want)
	for _, foreign := range []Save{target, other[0]} {
		for _, pair := range [][2]int64{{moving.BookmarkID, foreign.BookmarkID}, {foreign.BookmarkID, moving.BookmarkID}} {
			tr := begin(t, d)
			n, err := MoveBefore(tr.Tx(), "reader", pair[0], pair[1])
			if n != 0 || !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("stale or foreign move changed %d, %v", n, err)
			}
			check(t, tr.Tx(), "reader", want)
			check(t, tr.Tx(), "other", other)
			if err := tr.Rollback(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if got, err := models.Posts().SavedPage(s, "reader", older); err != nil || !reflect.DeepEqual(got, old) {
		t.Fatal("older cursor changed", err)
	}
}
