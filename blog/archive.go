package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"

	"example.com/blog/app/controllers"
	"example.com/blog/app/models"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/view"
)

type archiveContext struct {
	context.Context
	database *db.Database
}

func (c archiveContext) DB() db.Executor { return c.database.DB }

func archive(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: blog archive YYYY-MM")
	}
	date, ok := controllers.ParseArchiveMonth(args[0])
	if !ok {
		return errors.New("archive: expected YYYY-MM with year 0001–9999 and month 01–12")
	}
	database, err := db.OpenReader(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("archive: DATABASE_URL: %w", err)
	}
	defer database.Close()

	page, err := controllers.ArchivePage(archiveContext{ctx, database}, date)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("archive: no posts for %s", args[0])
	}
	if errors.Is(err, models.ErrArchiveTime) {
		return errors.New("archive: invalid created_at, expected a timestamp or UTC text in YYYY-MM-DD HH:MM:SS format with optional six-digit microseconds")
	}
	if err != nil {
		return errors.New("archive: cannot read posts, check access to id, title and created_at")
	}
	return writeArchive(ctx, stdout, page)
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
