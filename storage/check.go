package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"

	"github.com/tramhq/tram/db"
)

// AttachmentReport counts every association in a completed check.
// FirstFailedID is the lowest record ID that failed, when Failed > 0.
type AttachmentReport struct {
	Verified, Failed int64
	FirstFailedID    int64
	// Digest identifies the verified associations, including an empty set.
	// It is empty on any error. Compare only with a trusted result from
	// the same binary. The encoding may change between builds.
	Digest string
}

// ErrInvalidAttachments indicates a completed check with at least one failure.
var ErrInvalidAttachments = errors.New("storage: one or more recorded attachments failed verification")

// CheckAttachments checks a table with a single attachment field. Pass the
// definition with ID zero, e.g. models.Post{}.Attachment(). Stop writers first.
// The check holds one database connection and reads one object at a time
// using the same name, size and digest checks as Attachment.Read. A missing
// owner, unexpected field or unreadable object also counts as a failure.
// Detecting lost associations requires comparing Digest with an earlier
// result. The check does not look for unlinked objects.
//
// A complete report comes with nil or ErrInvalidAttachments. Any other error
// means the check could not finish and the returned report is empty.
func CheckAttachments(ctx context.Context, database *db.Database, store Store, a Attachment) (AttachmentReport, error) {
	table, err := attachmentTable(a.Record)
	if err != nil {
		return AttachmentReport{}, err
	}
	if a.ID != 0 || a.Field == "" || a.MaxBytes <= 0 {
		return AttachmentReport{}, errors.New("storage: expected one attachment field definition with ID zero and a positive size limit")
	}
	if database == nil || store == nil {
		return AttachmentReport{}, errors.New("storage: expected a database and store")
	}

	// Match the field in SQL just as Attachment.Read does. Keep unmatched
	// rows in the scan so a missing owner or unexpected field fails the check.
	rows, err := database.QueryContext(ctx, `SELECT a.record_id, p.id IS NOT NULL,
		a.object_key, a.filename, a.media_type, a.size_bytes, a.digest
		FROM "`+table+`" a LEFT JOIN "`+a.Record+`" p ON p.id = a.record_id AND a.field = $1
		ORDER BY a.record_id, a.field`, a.Field)
	if err != nil {
		return AttachmentReport{}, err
	}
	defer rows.Close()
	// Frame each value by its byte length. Record and field are shared by
	// every verified row and also identify the scope of an empty check.
	h := sha256.New()
	h.Write([]byte("tram:attachments\x00"))
	add := func(value string) { fmt.Fprintf(h, "%d:%s", len(value), value) }
	add(a.Record)
	add(a.Field)

	var report AttachmentReport
	for rows.Next() {
		var id int64
		var linked bool
		var o object
		if err := rows.Scan(&id, &linked, &o.key, &o.Name, &o.Type, &o.Size, &o.digest); err != nil {
			return AttachmentReport{}, err
		}
		valid := linked && id > 0
		if valid {
			_, _, err := o.read(ctx, store, a.MaxBytes)
			valid = err == nil
		}
		if !valid {
			if report.Failed == 0 {
				report.FirstFailedID = id
			}
			report.Failed++
			continue
		}
		add(strconv.FormatInt(id, 10))
		add(o.key)
		add(o.Name)
		add(o.Type)
		add(strconv.FormatInt(o.Size, 10))
		add(o.digest)
		report.Verified++
	}
	if err := ctx.Err(); err != nil {
		return AttachmentReport{}, err
	}
	if err := rows.Err(); err != nil {
		return AttachmentReport{}, err
	}
	if report.Failed != 0 {
		return report, ErrInvalidAttachments
	}
	report.Digest = hex.EncodeToString(h.Sum(nil))
	return report, nil
}
