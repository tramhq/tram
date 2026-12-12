package models

import (
	"github.com/tramhq/tram/db"
)

type Leaf struct {
	BookSlug, Title, Body string
}

// PublicLeaf reads the current version in one snapshot. The slugs on a
// bookmark may be stale. Only the two IDs establish ownership.
func PublicLeaf(ctx db.Context, bookID, id int64) (Leaf, error) {
	var leaf Leaf
	err := ctx.DB().QueryRowContext(ctx, `
 SELECT b.slug, l.title, COALESCE(m.content, s.body, '')
 FROM books b JOIN leaves l ON l.book_id = b.id
 LEFT JOIN pages p ON l.leafable_type = 'Page' AND p.id = l.leafable_id
 LEFT JOIN action_text_markdowns m
   ON m.record_type = 'Page' AND m.record_id = p.id AND m.name = 'body'
 LEFT JOIN sections s ON l.leafable_type = 'Section' AND s.id = l.leafable_id
 WHERE b.id = $1 AND b.published = TRUE AND l.id = $2 AND l.status = 'active'
   AND (p.id IS NOT NULL OR s.id IS NOT NULL)`, bookID, id).
		Scan(&leaf.BookSlug, &leaf.Title, &leaf.Body)
	return leaf, err
}
