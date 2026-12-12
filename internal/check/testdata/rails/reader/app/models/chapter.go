package models

import (
	"database/sql"
	"strings"

	"github.com/tramhq/tram/db"
)

type Chapter struct {
	Title, Body         string
	BookTitle, BookSlug string
}

func (c Chapter) BookPath() string { return "/books/" + c.BookSlug }

func PublishedChapter(ctx db.Context, book, chapter string) (Chapter, error) {
	if chapter == "" || strings.ContainsAny(chapter, "./") || strings.ContainsAny(book, "./") {
		return Chapter{}, sql.ErrNoRows
	}
	const query = `SELECT c.title, c.body, b.title, b.slug
		FROM books b JOIN chapters c ON c.book_id = b.id
		WHERE b.slug = $1 AND c.slug = $2 AND c.published = TRUE AND c.members_only = FALSE`
	var c Chapter
	err := ctx.DB().QueryRowContext(ctx, query, book, chapter).Scan(&c.Title, &c.Body, &c.BookTitle, &c.BookSlug)
	return c, err
}
