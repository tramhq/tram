package models_test

import (
	"errors"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/internal/testdb"
	"github.com/tramhq/tram/db"
)

func TestReadingMinutesBeforeCreate(t *testing.T) {
	t.Parallel()
	s := testdb.New(t)
	_, err := models.Posts().Create(s, models.PostParams{
		Title: "A draft", Body: "Text", ReadingMinutes: -1,
	})
	if !errors.Is(err, db.Invalid("Reading minutes cannot be negative.")) {
		t.Errorf("negative reading time returned %v", err)
	}
	if posts, err := models.Posts().All(s); err != nil || len(posts) != 0 {
		t.Fatalf("expected no posts, got %+v, %v", posts, err)
	}
}
