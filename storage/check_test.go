package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tramhq/tram/db"
)

func TestCheckAttachments(t *testing.T) {
	r, a, store := setup(t)
	database := r.database.(*db.Database)
	database.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(r, 10*time.Second)
	defer cancel()
	def := a
	def.ID = 0
	check := func(want AttachmentReport, wantErr error) {
		t.Helper()
		got, err := CheckAttachments(ctx, database, store, def)
		if wantErr == nil {
			if len(got.Digest) != 64 {
				t.Fatal("missing attachment digest")
			}
			want.Digest = got.Digest
		}
		if got != want || !errors.Is(err, wantErr) {
			t.Fatalf("want %+v, %v; got %+v, %v", want, wantErr, got, err)
		}
	}
	check(AttachmentReport{}, nil)
	_, err := database.ExecContext(ctx, "INSERT INTO posts (id) VALUES (2), (3), (4), (5)")
	must(t, err)
	paths := make(map[int64]string)
	for _, id := range []int64{4, 2, 3, 1} {
		a.ID = id
		must(t, a.Attach(r, file(t, "note.txt", "hello")))
		o, err := a.lookup(r)
		must(t, err)
		paths[a.ID] = filepath.Join(store.Root, o.key)
	}
	check(AttachmentReport{Verified: 4}, nil)
	must(t, os.Remove(paths[3]))
	must(t, os.WriteFile(paths[2], []byte("other"), 0600))
	check(AttachmentReport{Verified: 2, Failed: 2, FirstFailedID: 2}, ErrInvalidAttachments)
	must(t, os.WriteFile(paths[2], []byte("hello"), 0600))
	check(AttachmentReport{Verified: 3, Failed: 1, FirstFailedID: 3}, ErrInvalidAttachments)
}

type checkStore struct {
	Store
	get func()
}

func (s checkStore) Get(ctx context.Context, key string, limit int64) ([]byte, error) {
	s.get()
	return s.Store.Get(ctx, key, limit)
}

func TestCheckAttachmentsMetadata(t *testing.T) {
	r, a, store := setup(t)
	database := r.database.(*db.Database)
	must(t, a.Attach(r, file(t, "note.txt", "hello")))
	o, err := a.lookup(r)
	must(t, err)
	rejectGet := checkStore{store, func() { t.Fatal("fetched an invalid association") }}
	if _, err := CheckAttachments(r, database, rejectGet, a); err == nil {
		t.Fatal("accepted a record ID for a whole table check")
	}
	a.ID = 0
	checkFailure := func() {
		t.Helper()
		got, err := CheckAttachments(r, database, rejectGet, a)
		if !errors.Is(err, ErrInvalidAttachments) || got != (AttachmentReport{Failed: 1, FirstFailedID: 1}) {
			t.Fatalf("want post 1 to fail, got %+v, %v", got, err)
		}
	}
	a.Field = "renamed"
	checkFailure()
	a.Field = "attachment"
	a.MaxBytes = 4
	checkFailure()
	a.MaxBytes = 16
	for _, change := range []string{"filename = '../bad.txt'", "object_key = '../private'", "size_bytes = 0"} {
		_, err = database.ExecContext(r, "UPDATE _tram_attachments_posts SET "+change)
		must(t, err)
		checkFailure()
		_, err = database.ExecContext(r, "UPDATE _tram_attachments_posts SET filename=$1, object_key=$2, size_bytes=$3", o.Name, o.key, o.Size)
		must(t, err)
	}
	if !database.IsPostgres() {
		// A SQLite BLOB can scan into the same Go string but it does not
		// match the text parameter used by Attachment.Read.
		_, err = database.ExecContext(r, "UPDATE _tram_attachments_posts SET field=CAST(field AS BLOB)")
		must(t, err)
		checkFailure()
		_, err = database.ExecContext(r, "UPDATE _tram_attachments_posts SET field='attachment'")
		must(t, err)
	}
	// Simulate restoring the associations without their owner.
	_, err = database.ExecContext(r, "ALTER TABLE posts RENAME TO old_posts")
	must(t, err)
	_, err = database.ExecContext(r, "CREATE TABLE posts (id INTEGER PRIMARY KEY)")
	must(t, err)
	checkFailure()
}

func TestCheckAttachmentsIncomplete(t *testing.T) {
	r, a, store := setup(t)
	database := r.database.(*db.Database)
	must(t, a.Attach(r, file(t, "note.txt", "hello")))
	a.ID = 0
	ctx, cancel := context.WithCancel(r)
	defer cancel()
	got, err := CheckAttachments(ctx, database, checkStore{store, cancel}, a)
	if !errors.Is(err, context.Canceled) || got != (AttachmentReport{}) {
		t.Fatalf("expected cancellation without a report, got %+v, %v", got, err)
	}
	// An unreadable row after a verified one must invalidate the whole result.
	_, err = database.ExecContext(r, "INSERT INTO posts (id) VALUES (2)")
	must(t, err)
	_, err = database.ExecContext(r, "ALTER TABLE _tram_attachments_posts RENAME TO saved")
	must(t, err)
	_, err = database.ExecContext(r, `CREATE TABLE _tram_attachments_posts AS
		SELECT record_id, field, object_key, filename, media_type, CAST(size_bytes AS TEXT) AS size_bytes, digest FROM saved
		UNION ALL SELECT 2, field, object_key, filename, media_type, 'invalid', digest FROM saved`)
	must(t, err)
	reads := 0
	got, err = CheckAttachments(r, database, checkStore{store, func() { reads++ }}, a)
	if reads != 1 || err == nil || errors.Is(err, ErrInvalidAttachments) || got != (AttachmentReport{}) {
		t.Fatalf("expected scan failure after one read, got %d reads, %+v, %v", reads, got, err)
	}
	a.Record = "unknown"
	got, err = CheckAttachments(r, database, store, a)
	if err == nil || errors.Is(err, ErrInvalidAttachments) || got != (AttachmentReport{}) {
		t.Fatalf("expected incomplete check for missing table, got %+v, %v", got, err)
	}
}

func TestAttachmentDigest(t *testing.T) {
	r, a, store := setup(t)
	database := r.database.(*db.Database)
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := database.ExecContext(r, query, args...)
		must(t, err)
	}
	check := func() string {
		t.Helper()
		def := a
		def.ID = 0
		report, err := CheckAttachments(r, database, store, def)
		must(t, err)
		if report.Digest == "" {
			t.Fatal("missing digest")
		}
		return report.Digest
	}

	empty := check()
	a.Field = "other"
	if check() == empty {
		t.Fatal("empty digest ignores field")
	}
	a.Field = "attachment"
	exec("INSERT INTO posts (id) VALUES (2), (3)")
	must(t, a.Attach(r, file(t, "note.txt", "hello")))
	first, err := a.lookup(r)
	must(t, err)
	a.ID = 2
	must(t, a.Attach(r, file(t, "note.txt", "world")))
	original := check()
	move := func(from, to int) {
		exec("UPDATE _tram_attachments_posts SET record_id=$1 WHERE record_id=$2", to, from)
	}
	// Keep the same row order. Checking only the sequence of files would
	// miss the change of owner.
	move(2, 3)
	if check() == original {
		t.Fatal("accepted a moved attachment")
	}
	move(3, 2)
	swap := func() { move(1, 3); move(2, 1); move(3, 2) }
	swap()
	if check() == original {
		t.Fatal("accepted exchanged attachments")
	}
	swap()
	if check() != original {
		t.Fatal("restoring the original associations changed the digest")
	}
	exec("UPDATE _tram_attachments_posts SET filename='other.txt' WHERE record_id=1")
	if check() == original {
		t.Fatal("accepted renamed attachment")
	}
	// These filename and media type pairs have the same comma-joined bytes.
	exec("UPDATE _tram_attachments_posts SET filename='note.txt,x' WHERE record_id=1")
	before := check()
	exec("UPDATE _tram_attachments_posts SET filename='note.txt', media_type='x,text/plain' WHERE record_id=1")
	if after := check(); after == before || after == original {
		t.Fatal("ambiguous filename and media type")
	}
	exec("UPDATE _tram_attachments_posts SET media_type='text/plain', digest=$1 WHERE record_id=1", digest([]byte("other")))
	path := filepath.Join(store.Root, first.key)
	must(t, os.WriteFile(path, []byte("other"), 0600))
	replaced := check()
	if replaced == original {
		t.Fatal("accepted new bytes with matching recorded digest")
	}
	other := filepath.Join(store.Root, "00000000000000000000000000000000")
	must(t, os.Rename(path, other))
	exec("UPDATE _tram_attachments_posts SET object_key=$1 WHERE record_id=1", filepath.Base(other))
	rekeyed := check()
	if rekeyed == replaced {
		t.Fatal("accepted a different object key")
	}
	exec("DELETE FROM _tram_attachments_posts WHERE record_id=1")
	must(t, os.Remove(other))
	if check() == rekeyed {
		t.Fatal("accepted a lost association and file")
	}
}
