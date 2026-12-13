package archive

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"example.com/blog/app/models/monthly"
	"example.com/blog/app/views/archives"
	"example.com/blog/routes"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/view"
)

type archiveContext struct {
	context.Context
	database *db.Database
}

func (c archiveContext) DB() db.Executor { return c.database.DB }

func Run(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: blog archive YYYY-MM")
	}
	date, ok := ParseMonth(args[0])
	if !ok {
		return errors.New("archive: expected YYYY-MM with year 0001–9999 and month 01–12")
	}
	database, err := db.OpenReader(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("archive: DATABASE_URL: %w", err)
	}
	defer database.Close()

	return Export(archiveContext{ctx, database}, date, stdout)
}

func Export(ctx db.Context, date time.Time, stdout io.Writer) error {
	entries, err := monthly.Posts(ctx, date)
	if err == nil && len(entries) == 0 {
		return fmt.Errorf("archive: no posts for %s", date.Format("2006-01"))
	}
	if errors.Is(err, monthly.ErrArchiveTime) {
		return errors.New("archive: invalid created_at, expected a timestamp or UTC text in YYYY-MM-DD HH:MM:SS format with optional six-digit microseconds")
	}
	if err != nil {
		return errors.New("archive: cannot read posts, check access to id, title and created_at")
	}
	return writeArchive(ctx, stdout, Render(date, monthly.Page{Posts: entries}))
}

func writeArchive(ctx context.Context, stdout io.Writer, page view.HTML) error {
	content, err := page.Content()
	if err != nil {
		return errors.New("archive: cannot render page, check the archive view and layout")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := io.WriteString(stdout, content); err != nil {
		return errors.New("archive: cannot write HTML to stdout")
	}
	return nil
}

func ParseMonth(month string) (time.Time, bool) {
	date, err := time.Parse("2006-01", month)
	return date, err == nil && date.Year() != 0
}

func Render(date time.Time, page monthly.Page) view.HTML {
	var older string
	if page.NextBefore != nil {
		older = routes.ArchivePath(date.Format("2006"), date.Format("01")) + "?before=" + strconv.FormatInt(*page.NextBefore, 10)
	}
	return archives.Show(date.Format("January 2006"), page.Posts, older)
}
