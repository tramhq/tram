package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"example.com/reader/app/models"
	"github.com/tramhq/tram/app"
)

type LeafExportsController struct{}

func (*LeafExportsController) Show(ctx *app.Context, book, bookSlug, leaf, leafSlug string) error {
	// Older slugs are accepted, but the publisher reserves dots for formats
	// and allows decimal digits only in the two ID positions.
	if strings.Contains(bookSlug, ".") || strings.Contains(leafSlug, ".") ||
		strings.HasPrefix(book, "+") || strings.HasPrefix(leaf, "+") {
		return ctx.TextStatus(http.StatusNotFound, "Not found")
	}
	bookID, bookErr := strconv.ParseInt(book, 10, 64)
	id, leafErr := strconv.ParseInt(leaf, 10, 64)
	if bookErr != nil || leafErr != nil || bookID <= 0 || id <= 0 {
		return ctx.TextStatus(http.StatusNotFound, "Not found")
	}
	page, err := models.PublicLeaf(ctx, bookID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ctx.TextStatus(http.StatusNotFound, "Not found")
	}
	if err != nil {
		return err
	}
	// Only the publisher knows how to transliterate the current title.
	for _, r := range page.Title {
		if r > unicode.MaxASCII {
			return ctx.TextStatus(http.StatusNotImplemented, "Use publisher")
		}
	}
	title := strings.ReplaceAll(html.EscapeString(page.Title), "&#34;", "&quot;")
	canonical := fmt.Sprintf("http://book.test/%d/%s/%d/%s", bookID, url.PathEscape(page.BookSlug), id, slug(page.Title))
	return ctx.Markdown(fmt.Sprintf("---\ntitle: \"%s\"\nurl: \"%s\"\n---\n\n%s\n", title, canonical, page.Body))
}

var separators = regexp.MustCompile(`[^a-zA-Z0-9_]+`)

func slug(title string) string {
	s := strings.Trim(separators.ReplaceAllString(title, "-"), "-")
	if s == "" {
		return "-"
	}
	return strings.ToLower(s)
}
