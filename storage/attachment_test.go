package storage

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/testdb"
)

type request struct {
	context.Context
	database db.Executor
	store    Store
}

func (r request) DB() db.Executor { return r.database }
func (r request) Storage() Store  { return r.store }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) (request, Attachment, Local) {
	t.Helper()
	ctx := t.Context()
	database, err := db.Open(ctx, testdb.URL(t))
	must(t, err)
	t.Cleanup(func() { must(t, database.Close()) })
	must(t, db.Apply(ctx, database))
	_, err = database.ExecContext(ctx, "CREATE TABLE posts (id INTEGER PRIMARY KEY)")
	must(t, err)
	_, err = database.ExecContext(ctx, "INSERT INTO posts (id) VALUES (1)")
	must(t, err)
	_, err = Schema("posts")(ctx, database)
	must(t, err)
	store := Local{Root: filepath.Join(t.TempDir(), "objects")}
	a := Attachment{Record: "posts", ID: 1, Field: "attachment", MaxBytes: 16, Types: []string{"text/plain"}}
	return request{ctx, database, store}, a, store
}

// CreateFormFile declares application/octet-stream regardless of the body.
func file(t *testing.T, name, body string) *multipart.FileHeader {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	p, err := w.CreateFormFile("attachment", name)
	must(t, err)
	_, err = p.Write([]byte(body))
	must(t, err)
	must(t, w.Close())
	form, err := multipart.NewReader(&b, w.Boundary()).ReadForm(1024)
	must(t, err)
	t.Cleanup(func() { must(t, form.RemoveAll()) })
	return form.File["attachment"][0]
}

func TestAttach(t *testing.T) {
	r, a, store := setup(t)
	if info, err := a.Info(r); err != nil || info != (Info{}) {
		t.Fatalf("empty field: %+v, %v", info, err)
	}
	if _, _, err := a.Read(r); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("empty download: %v", err)
	}
	must(t, a.Attach(r, file(t, "café.txt", "0123456789abcdef")))
	r.store = Local{Root: store.Root}
	info, b, err := a.Read(r)
	must(t, err)
	if info.Name != "café.txt" || info.Type != "text/plain" || info.Size != 16 || string(b) != "0123456789abcdef" {
		t.Fatalf("got %+v, %q", info, b)
	}
	database := r.database.(*db.Database)
	_, err = database.ExecContext(r, "CREATE TABLE comments (id INTEGER PRIMARY KEY)")
	must(t, err)
	_, err = Schema("comments")(r, database)
	must(t, err)
	for _, other := range []Attachment{{Record: "posts", ID: 2, Field: a.Field}, {Record: "comments", ID: 1, Field: a.Field}, {Record: "posts", ID: 1, Field: "cover"}} {
		if info, err := other.Info(r); err != nil || info.Name != "" {
			t.Fatalf("metadata leaked to %+v: %+v %v", other, info, err)
		}
	}
}

func TestInvalidUploadWritesNothing(t *testing.T) {
	r, a, store := setup(t)
	tooLarge := file(t, "a.txt", strings.Repeat("x", 17))
	tooLarge.Size = 1
	for _, f := range []*multipart.FileHeader{
		nil, file(t, "empty.txt", ""), tooLarge,
		file(t, "../outside.txt", "text"), file(t, `C:\file.txt`, "text"),
		file(t, "file.exe", "text"), file(t, "file.pdf", "text"),
		file(t, "file.txt", "%PDF-1.7"), file(t, "file.txt", "<html>"),
		file(t, "file.txt", "\xff"), file(t, "file.txt", "bad\x00"),
		file(t, "file.pdf", "%PDF-1.7"), file(t, "fake\u202e.txt", "text"),
	} {
		var invalid db.Invalid
		if err := a.Attach(r, f); !errors.As(err, &invalid) {
			t.Fatalf("expected validation error for %+v, got %v", f, err)
		}
	}
	if _, err := os.Stat(store.Root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected objects: %v", err)
	}
}

func TestConcurrentAttach(t *testing.T) {
	r, a, store := setup(t)
	first, second := file(t, "a.txt", "a"), file(t, "b.txt", "b")
	results := make(chan error, 2)
	for _, f := range []*multipart.FileHeader{first, second} {
		go func() { results <- a.Attach(r, f) }()
	}
	winner, loser := <-results, <-results
	if winner != nil {
		winner, loser = loser, winner
	}
	must(t, winner)
	if !errors.Is(loser, ErrConflict) {
		t.Fatalf("second insert: %v", loser)
	}
	info, b, err := a.Read(r)
	must(t, err)
	if (string(b) != "a" && string(b) != "b") || info.Name != string(b)+".txt" {
		t.Fatalf("winner %+v: %q", info, b)
	}
	objects, err := os.ReadDir(store.Root)
	must(t, err)
	if len(objects) != 1 || strings.Contains(objects[0].Name(), ".txt") {
		t.Fatalf("expected one opaque key, got %v", objects)
	}
}

type uncertain struct{ db.Executor }

func (u uncertain) ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error) {
	if _, err := u.Executor.ExecContext(ctx, q, args...); err != nil {
		return nil, err
	}
	return nil, errors.New("connection lost after commit")
}

func TestFailedWrites(t *testing.T) {
	r, a, store := setup(t)
	r.store = Local{Root: ""}
	if err := a.Attach(r, file(t, "a.txt", "a")); err == nil {
		t.Fatal("put succeeded")
	}
	if info, err := a.Info(r); err != nil || info.Name != "" {
		t.Fatalf("failed put published %+v: %v", info, err)
	}
	r.store = store
	r.database = uncertain{r.database}
	if err := a.Attach(r, file(t, "b.txt", "b")); err == nil {
		t.Fatal("lost SQL error")
	}
	_, b, err := a.Read(r)
	must(t, err)
	if string(b) != "b" {
		t.Fatalf("deleted committed data %q", b)
	}
}

func TestChangedObject(t *testing.T) {
	r, a, store := setup(t)
	must(t, a.Attach(r, file(t, "file.txt", "abc")))
	objects, err := os.ReadDir(store.Root)
	must(t, err)
	path := filepath.Join(store.Root, objects[0].Name())
	for _, body := range []string{"ab", "bad", "abcd"} {
		must(t, os.WriteFile(path, []byte(body), 0600))
		if _, b, err := a.Read(r); err == nil || b != nil {
			t.Fatalf("served changed file: %q", b)
		}
	}
	must(t, os.Remove(path))
	if _, _, err := a.Read(r); err == nil || errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing object: %v", err)
	}
}

func TestPolicyTypes(t *testing.T) {
	for name, body := range map[string]string{
		"file.PDF":  "%PDF-1.7",
		"file.png":  "\x89PNG\r\n\x1a\n",
		"file.jpg":  "\xff\xd8\xff",
		"file.jpeg": "\xff\xd8\xff",
	} {
		a := Attachment{MaxBytes: 64, Types: []string{"application/pdf", "image/png", "image/jpeg"}}
		info, b, err := a.upload(file(t, name, body))
		must(t, err)
		if info.Name != name || string(b) != body {
			t.Fatalf("%+v: %q", info, b)
		}
	}
}

func TestSchema(t *testing.T) {
	ctx := t.Context()
	url := testdb.URL(t)
	if url == ":memory:" {
		url = filepath.Join(t.TempDir(), "app.sqlite3")
	}
	t.Setenv("DATABASE_URL", url)
	database, err := db.Open(ctx, url)
	must(t, err)
	defer database.Close()
	exec := func(q string) {
		t.Helper()
		_, err := database.ExecContext(ctx, q)
		must(t, err)
	}
	install := Schema("posts")
	if db.Migrate(ctx, "", install) == nil {
		t.Fatal("accepted missing posts table")
	}
	exec("INSERT INTO tram_migrations VALUES ('tram:test:v1')")
	exec("CREATE TABLE posts (id INTEGER PRIMARY KEY)")
	exec("CREATE TABLE _tram_attachments (id INTEGER PRIMARY KEY)")
	exec("INSERT INTO tram_migrations (version) VALUES ('tram:storage:v1')")
	if err := db.Migrate(ctx, "", install); err == nil || !strings.Contains(err.Error(), "incompatible shared") {
		t.Fatalf("expected refusal of the old shared migration, got %v", err)
	}
	exec("DELETE FROM tram_migrations WHERE version = 'tram:storage:v1'")
	exec("CREATE TABLE _tram_attachments_posts (id INTEGER PRIMARY KEY)")
	if err := db.Migrate(ctx, "", install); err == nil || !strings.Contains(err.Error(), "storage: install for posts") {
		t.Fatalf("expected storage installation to fail on the existing table, got %v", err)
	}
	exec("ALTER TABLE _tram_attachments_posts RENAME TO attachments")
	dump := filepath.Join(t.TempDir(), "schema.json")
	for range 2 {
		must(t, db.Migrate(ctx, dump, install))
	}
	data, err := os.ReadFile(dump)
	must(t, err)
	if !bytes.Contains(data, []byte(`"attachments"`)) || !bytes.Contains(data, []byte(`"_tram_attachments"`)) || bytes.Contains(data, []byte("_tram_attachments_posts")) {
		t.Fatalf("wrong schema: %s", data)
	}
	exec("CREATE TABLE copy AS SELECT * FROM _tram_attachments_posts")
	exec("DROP TABLE _tram_attachments_posts")
	if db.Migrate(ctx, dump, install) == nil {
		t.Fatal("accepted missing system table")
	}
	exec("ALTER TABLE copy RENAME TO _tram_attachments_posts")
	if db.Migrate(ctx, dump, install) == nil {
		t.Fatal("accepted matching columns without a foreign key")
	}
}

func TestLocal(t *testing.T) {
	ctx := t.Context()
	store := Local{Root: filepath.Join(t.TempDir(), "objects")}
	key := strings.Repeat("a", 32)
	must(t, store.Put(ctx, key, []byte("abc")))
	if store.Put(ctx, key, []byte("xyz")) == nil {
		t.Fatal("overwrote existing key")
	}
	if _, err := store.Get(ctx, key, 2); err == nil {
		t.Fatal("unbounded read")
	}
	b, err := store.Get(ctx, key, 3)
	must(t, err)
	if string(b) != "abc" {
		t.Fatalf("read %q", b)
	}
	for _, bad := range []string{"", "../x", "/x", `..\x`, "nul", "name.txt"} {
		if store.Put(ctx, bad, []byte("x")) == nil {
			t.Fatalf("unsafe put %q", bad)
		}
		if _, err := store.Get(ctx, bad, 3); err == nil {
			t.Fatalf("unsafe read %q", bad)
		}
		if store.Delete(ctx, bad) == nil {
			t.Fatalf("unsafe delete %q", bad)
		}
	}
	must(t, store.Delete(ctx, key))
	if _, err := store.Get(ctx, key, 3); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("after deletion: %v", err)
	}
}

func TestRollback(t *testing.T) {
	r, a, store := setup(t)
	tx, err := r.database.(*db.Database).BeginTx(r, nil)
	must(t, err)
	defer tx.Rollback()
	inTx := r
	inTx.database = tx
	must(t, a.Attach(inTx, file(t, "note.txt", "text")))
	must(t, tx.Rollback())
	if _, _, err := a.Read(r); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("rollback exposed file: %v", err)
	}
	objects, err := os.ReadDir(store.Root)
	must(t, err)
	if len(objects) != 1 {
		t.Fatalf("expected one orphan, got %v", objects)
	}
}

func TestRecordIdentity(t *testing.T) {
	r, a, _ := setup(t)
	must(t, a.Attach(r, file(t, "a.txt", "a")))
	if _, err := r.DB().ExecContext(r, "DELETE FROM posts WHERE id = 1"); err == nil {
		t.Error("allowed deletion of attached record")
	}
	a.ID = 2
	if err := a.Attach(r, file(t, "b.txt", "b")); err == nil {
		t.Fatal("accepted attachment for nonexistent record")
	}
	_, err := r.DB().ExecContext(r, "INSERT INTO posts (id) VALUES (2)")
	must(t, err)
	if _, _, err := a.Read(r); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("new post inherited a failed upload: %v", err)
	}
}

func TestRecordName(t *testing.T) {
	r, a, store := setup(t)
	database := r.database.(*db.Database)
	maxName := strings.Repeat("a", 45)
	for _, name := range []string{"", "Posts", "1posts", "_posts", "post.s", "posts ", "poſts", "posts\n", "posts\x00", `posts" --`, maxName + "b"} {
		a.Record = name
		if _, err := Schema(name)(r, database); err == nil {
			t.Errorf("installed invalid table %q", name)
		}
		if err := a.Attach(r, file(t, "a.txt", "a")); err == nil {
			t.Errorf("uploaded to invalid table %q", name)
		}
		if _, err := a.Info(r); err == nil {
			t.Errorf("queried invalid table %q", name)
		}
	}
	if _, err := os.Stat(store.Root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected objects: %v", err)
	}
	for _, name := range []string{"select", "app_posts2", maxName} {
		_, err := database.ExecContext(r, `CREATE TABLE "`+name+`" (id INTEGER PRIMARY KEY)`)
		must(t, err)
		_, err = Schema(name)(r, database)
		must(t, err)
		_, err = database.ExecContext(r, `INSERT INTO "`+name+`" (id) VALUES (1)`)
		must(t, err)
		a.Record = name
		a.Field = "author's notes"
		must(t, a.Attach(r, file(t, "notes.txt", "abc")))
		if _, body, err := a.Read(r); err != nil || string(body) != "abc" {
			t.Fatalf("read from %s: %q, %v", name, body, err)
		}
	}
}
