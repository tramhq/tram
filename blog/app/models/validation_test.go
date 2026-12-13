package models_test

import (
	"errors"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/apptest/authtest"
	"github.com/tramhq/tram/db"
)

// Direct callers and associations must enforce the same rules as a form.
func TestValidateBeforeCreate(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	for _, params := range []models.PostParams{
		{Title: " \t", Body: "Text"},
		{Title: "Title", Body: "\n "},
		{Title: " ", Body: "\x00"}, // App rules take precedence.
	} {
		_, err := models.Posts().Create(s, params)
		var invalid db.Invalid
		if !errors.As(err, &invalid) || invalid != "A title and body are required." {
			t.Errorf("invalid post returned %v", err)
		}
	}
	if posts, err := models.Posts().All(s); err != nil || len(posts) != 0 {
		t.Errorf("invalid posts persisted: %+v, %v", posts, err)
	}

	post, err := models.Posts().Create(s, models.PostParams{Title: "Title", Body: "Text"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = post.Comments().Create(s, models.CommentParams{Body: "\t "})
	var invalid db.Invalid
	if !errors.As(err, &invalid) || invalid != "A comment cannot be empty." {
		t.Errorf("invalid comment returned %v", err)
	}
	if replies, err := post.Comments().All(s); err != nil || len(replies) != 0 {
		t.Fatalf("invalid comments persisted: %+v, %v", replies, err)
	}
}

func TestCreateText(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	const want = db.Invalid("Text must be valid UTF-8 without null characters.")
	for _, params := range []models.PostParams{
		{Title: "a\x00b", Body: "Text"},
		{Title: "Title", Body: "a\xffb"},
		{Title: "Title", Body: "Text", Byline: "a\x00b"},
	} {
		if _, err := models.Posts().Create(s, params); !errors.Is(err, want) {
			t.Errorf("invalid post returned %v", err)
		}
	}
	if posts, err := models.Posts().All(s); err != nil || len(posts) != 0 {
		t.Fatalf("invalid posts persisted: %+v, %v", posts, err)
	}

	const text = "東京 🚋\r\n\tMontréal\x01"
	post, err := models.Posts().Create(s, models.PostParams{Title: text, Body: text, Byline: text})
	if err != nil || post.Title != text || post.Body != text || post.Byline != text {
		t.Fatalf("post text did not round-trip: %+v, %v", post, err)
	}
	for _, body := range []string{"a\x00b", "a\xffb"} {
		if _, err := post.Comments().Create(s, models.CommentParams{Body: body}); !errors.Is(err, want) {
			t.Errorf("invalid comment returned %v", err)
		}
	}
	if replies, err := post.Comments().All(s); err != nil || len(replies) != 0 {
		t.Fatalf("invalid comments persisted: %+v, %v", replies, err)
	}
	comment, err := post.Comments().Create(s, models.CommentParams{Body: text})
	if err != nil || comment.Body != text {
		t.Fatalf("comment text did not round-trip: %+v, %v", comment, err)
	}
}

func TestDraftRevisionZeroMeansUnsaved(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	params := models.DraftParams{AuthorID: authtest.Account(s, "author@example.test").ID, Body: "Opening line"}
	_, err := models.Drafts().Create(s, params)
	var invalid db.Invalid
	if !errors.As(err, &invalid) {
		t.Fatalf("direct creation at revision zero returned %v", err)
	}
	if saved, err := models.Drafts().Save(s, params); err != nil || !saved {
		t.Fatalf("first save returned %t, %v", saved, err)
	}
}
