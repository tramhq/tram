package apptest

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"testing"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/storage"
)

func TestUpload(t *testing.T) {
	t.Parallel()
	a := storage.Attachment{Record: "posts", ID: 1, Field: "attachment", MaxBytes: 1024, Types: []string{"text/plain"}}
	const path = "/posts/1/attachments"
	router := func(database *db.Database) http.Handler {
		r := app.NewRouter(database)
		r.Handle("POST "+path, func(c *app.Context) error {
			values, err := c.Form()
			if err != nil {
				return err
			}
			if values.Get("_csrf") != "current" {
				return app.Forbidden
			}
			if values.Get("title") != "One & two" {
				return app.Invalid("missing title")
			}
			return a.Attach(c, c.File("attachment"))
		})
		return r
	}
	posts := func(ctx context.Context, database *db.Database) ([]string, error) {
		_, err := database.ExecContext(ctx, "CREATE TABLE posts (id INTEGER PRIMARY KEY)")
		return nil, err
	}
	first, second := New(t, router, posts, storage.Schema("posts")), New(t, router, posts, storage.Schema("posts"))
	for _, s := range []*Session{first, second} {
		if _, err := s.DB().ExecContext(s, "INSERT INTO posts (id) VALUES (1)"); err != nil {
			t.Fatal(err)
		}
		s.UseFormToken(func(*app.Context) (string, error) { return "current", nil })
	}
	form := Form{"title": "One & two", "attachment": File("testdata/notes.txt"), "_csrf": ""}
	first.Post(path, form).AssertStatus(http.StatusForbidden)
	delete(form, "_csrf")
	first.Post(path, form).AssertStatus(http.StatusOK)
	if _, ok := form["_csrf"]; ok {
		t.Fatal("session changed the caller's form")
	}
	first.AssertStored(a)
	first.NewBrowser().AssertStored(a)
	info, b, err := a.Read(first)
	if err != nil || info.Name != "notes.txt" || string(b) != "On the trail.\n" {
		t.Fatalf("unexpected attachment %v, %v", info, err)
	}
	second.FailStorageWrites()
	second.Post(path, form).AssertStatus(http.StatusInternalServerError)
	if _, _, err := a.Read(second); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("failed upload left metadata: %v", err)
	}
	first.AssertStored(a)

	// A same-length mutation leaves the metadata intact. AssertStored must read the bytes.
	first.t = captureFailure{t}
	for _, data := range first.store.objects {
		data[0] ^= 1
	}
	wantFailure(t, "attachment posts[1].attachment: storage: object differs from upload", func() { first.AssertStored(a) })
}

func TestStorageFake(t *testing.T) {
	t.Parallel()
	router := func(*db.Database) http.Handler { return http.NewServeMux() }
	a, b := New(t, router), New(t, router)
	// Installing a test store alone must leave the database schema untouched.
	if _, err := a.DB().ExecContext(a, "CREATE TABLE _tram_attachments_posts (id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	const key = "00000000000000000000000000000000"
	body := []byte("abc")
	store := a.Storage()
	if err := store.Put(a, key, body); err != nil {
		t.Fatal(err)
	}
	body[0] = 'x'
	if err := store.Put(a, key, body); err == nil {
		t.Fatal("overwrote an object")
	}
	if _, err := b.Storage().Get(b, key, 3); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("sessions shared an object")
	}
	if _, err := store.Get(a, key, 2); err == nil {
		t.Fatal("read beyond the limit")
	}
	a.FailStorageWrites()
	for range 2 {
		data, err := store.Get(a, key, 3)
		if err != nil || string(data) != "abc" {
			t.Fatal("could not read immutable object")
		}
		data[0] = 'x'
	}
	if err := store.Delete(a, key); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(a, key, 3); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("deleted object is still available")
	}
}
