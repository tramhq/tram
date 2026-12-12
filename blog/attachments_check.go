package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"

	"example.com/blog/app/models"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/storage"
)

var attachmentDigest = regexp.MustCompile("^[0-9a-f]{64}$")

func checkAttachments(ctx context.Context, stdout io.Writer, args ...string) error {
	printDigest := len(args) == 1 && args[0] == "--digest"
	compare := len(args) == 2 && args[0] == "--expect" && attachmentDigest.MatchString(args[1])
	if len(args) != 0 && !printDigest && !compare {
		return errors.New("usage: blog attachments:check [--digest | --expect DIGEST]")
	}
	database, err := db.OpenReader(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		if ctx.Err() != nil {
			return errors.New("attachments:check: canceled")
		}
		return errors.New("attachments:check: set DATABASE_URL to a readable blog database")
	}
	defer database.Close()
	store, err := attachmentStore(os.LookupEnv, "")
	if err != nil {
		return errors.New("attachments:check: set BLOG_STORAGE_ROOT or configure BLOG_S3_*")
	}
	report, err := storage.CheckAttachments(ctx, database, store, models.Post{}.Attachment())
	if ctx.Err() != nil {
		return errors.New("attachments:check: canceled")
	}
	if errors.Is(err, storage.ErrInvalidAttachments) {
		return fmt.Errorf("attachments:check: %d verified, %d failed, first failure at post %d", report.Verified, report.Failed, report.FirstFailedID)
	}
	if err != nil || report.Digest == "" {
		return errors.New("attachments:check: cannot read post attachments")
	}
	if compare && args[1] != report.Digest {
		return errors.New("attachments:check: recorded attachments differ")
	}
	summary := fmt.Sprintf("attachments:check: recorded attachments: %d verified, 0 failed\n", report.Verified)
	if printDigest {
		summary = report.Digest + "\n"
	} else if report.Verified == 0 {
		summary = "attachments:check: no attachments recorded, no files checked\n"
	}
	if n, err := io.WriteString(stdout, summary); err != nil || n != len(summary) {
		return errors.New("attachments:check: cannot write result to stdout")
	}
	return nil
}
