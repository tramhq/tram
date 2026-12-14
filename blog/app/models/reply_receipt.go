package models

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
)

var ErrReplyConflict = errors.New("reply form already used for a different submission")

var replyID = regexp.MustCompile(`^[A-Z2-7]{26}$`)

func NewReplyID() string { return rand.Text()[:26] }

func ValidReplyID(id string) bool { return replyID.MatchString(id) }

func (r ReplyReceiptParams) Validate() error {
	if !ValidReplyID(r.RequestKey) || r.StoryNumber <= 0 || len(r.BodyHash) != 2*sha256.Size {
		return db.Invalid("Invalid reply receipt.")
	}
	return nil
}

// ReserveReply records the form in the same transaction as the comment and
// notification. A true result means this exact submission already succeeded.
func (p Post) ReserveReply(tx *app.Tx, id, body string) (replay bool, err error) {
	if id == "" {
		// Older forms can still post, but a retry may post twice.
		return false, nil
	}
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	result, err := tx.DB().ExecContext(tx, `
		INSERT INTO reply_receipts (request_key, story_number, body_hash)
		VALUES ($1, $2, $3) ON CONFLICT (request_key) DO NOTHING`, id, p.ID, hash)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 1 {
		return false, err
	}

	var story int64
	var savedHash string
	err = tx.DB().QueryRowContext(tx, `
		SELECT story_number, body_hash FROM reply_receipts WHERE request_key = $1`, id).Scan(&story, &savedHash)
	if err != nil {
		return false, err
	}
	if story != p.ID || savedHash != hash {
		return false, ErrReplyConflict
	}
	return true, nil
}
