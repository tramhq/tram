package migrate

import (
	"os"
	"testing"

	"example.com/notice/db/fixture"
	"github.com/tramhq/tram/db"
)

// Install the fixture once on the workflow's disposable development database.
func TestInstall(t *testing.T) {
	target := os.Getenv("TRAM_ARCHIVE_FIXTURE")
	if target == "" || target != os.Getenv("DATABASE_URL") {
		t.Skip("requires the workflow fixture")
	}
	ctx := t.Context()
	d, err := db.Open(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := fixture.Load(ctx, d); err != nil {
		t.Fatal(err)
	}
	if err := d.Adopt(ctx, First, Check); err != nil {
		t.Fatal(err)
	}
}
