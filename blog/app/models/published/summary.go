package published

import "time"

type Summary struct {
	ID        int64
	Title     string
	CreatedAt time.Time
}

const SelectSummaries = "SELECT id, title, created_at FROM posts"

func (p Summary) Published() string {
	return p.CreatedAt.UTC().Format("2 Jan 2006")
}

func (p Summary) PublishedDate() string {
	return p.CreatedAt.UTC().Format(time.DateOnly)
}

func (p Summary) ArchiveMonth() (year, month string) {
	date := p.CreatedAt.UTC()
	return date.Format("2006"), date.Format("01")
}
