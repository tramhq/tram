package models

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/storage"
)

func (p PostParams) Validate() error {
	if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Body) == "" {
		return db.Invalid("A title and body are required.")
	}
	if p.ReadingMinutes < 0 {
		return db.Invalid("Reading minutes cannot be negative.")
	}
	return nil
}

func (p Post) summary() PostSummary {
	return PostSummary{ID: p.ID, Title: p.Title, CreatedAt: p.CreatedAt}
}

func (p Post) Published() string                  { return p.summary().Published() }
func (p Post) PublishedDate() string              { return p.summary().PublishedDate() }
func (p Post) ArchiveMonth() (year, month string) { return p.summary().ArchiveMonth() }

func (p Post) ExportSegments() (year, month, id string) {
	year, month = p.ArchiveMonth()
	return year, month, strconv.FormatInt(p.ID, 10)
}

func (p PostSummary) Published() string {
	return p.CreatedAt.UTC().Format("2 Jan 2006")
}

func (p PostSummary) PublishedDate() string {
	return p.CreatedAt.UTC().Format(time.DateOnly)
}

func (p Post) RepliesID() string {
	return "post-" + strconv.FormatInt(p.ID, 10) + "-replies"
}

func (p Post) AttachmentID() string {
	return "post-" + strconv.FormatInt(p.ID, 10) + "-attachment"
}

func (p Post) OwnedBy(accountID string) bool {
	return accountID != "" && p.AuthorID == accountID
}

func (p Post) Attachment() storage.Attachment {
	return storage.Attachment{
		Record: "posts", ID: p.ID, Field: "attachment",
		MaxBytes: 5 << 20,
		Types:    []string{"text/plain", "application/pdf", "image/jpeg", "image/png"},
	}
}

func (p PostSummary) ArchiveMonth() (year, month string) {
	date := p.CreatedAt.UTC()
	return date.Format("2006"), date.Format("01")
}

// CorrectTitle returns false if the author or revision changed before the write.
func (p Post) CorrectTitle(ctx db.Context, title string, revision int64) (bool, error) {
	if strings.TrimSpace(title) == "" {
		return false, db.Invalid("A title is required.")
	}
	if err := db.ValidateText(title); err != nil {
		return false, err
	}
	if revision == math.MaxInt64 {
		if revision != p.TitleRevision {
			return false, nil
		}
		return false, db.Invalid("This title has reached its revision limit.")
	}
	result, err := ctx.DB().ExecContext(ctx, `
		UPDATE posts SET title = $1, title_revision = title_revision + 1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2 AND author_id = $3 AND title_revision = $4`, title, p.ID, p.AuthorID, revision)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
