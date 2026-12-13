package models

import (
	"database/sql"
	"errors"
	"strings"

	"example.com/reader/routes"
	"github.com/tramhq/tram/db"
)

type Chapter struct {
	Title, Body         string
	BookTitle, BookSlug string
	NextTitle, NextPath string
}

func (c Chapter) BookPath() string { return routes.BookPath(c.BookSlug) }

func chapterPath(book, slug string) string {
	if strings.Contains(book, ".") || strings.Contains(slug, ".") {
		return ""
	}
	return routes.ChapterPath(book, slug)
}

const guest = ` AND c.published = TRUE AND c.members_only = FALSE`

func PublishedChapter(ctx db.Context, book, chapter string) (Chapter, error) {
	if chapterPath(book, chapter) == "" {
		return Chapter{}, sql.ErrNoRows
	}
	const query = `SELECT c.title, c.body, b.title, b.slug, b.id
		FROM books b JOIN chapters c ON c.book_id = b.id
		WHERE b.slug = $1 AND c.slug = $2` + guest
	var c Chapter
	var bookID int64
	err := ctx.DB().QueryRowContext(ctx, query, book, chapter).Scan(&c.Title, &c.Body, &c.BookTitle, &c.BookSlug, &bookID)
	if err == nil {
		err = c.findNext(ctx, bookID, chapter)
	}
	return c, err
}

func (c *Chapter) findNext(ctx db.Context, bookID int64, after string) error {
	const query = `SELECT c.slug, c.title FROM chapters c
		WHERE c.book_id = $1 AND c.slug > $2` + guest + `
		AND c.title IS NOT NULL AND c.body IS NOT NULL
		ORDER BY c.slug LIMIT 1`
	// An old slug may pass the publication rule but have no usable guest URL.
	for {
		var slug, title string
		err := ctx.DB().QueryRowContext(ctx, query, bookID, after).Scan(&slug, &title)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		if slug == after {
			return errors.New("next chapter query repeated the current slug")
		}
		if path := chapterPath(c.BookSlug, slug); path != "" {
			c.NextPath, c.NextTitle = path, title
			return nil
		}
		after = slug
	}
}
