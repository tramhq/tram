package models

import (
	"strings"

	"github.com/tramhq/tram/db"
)

func (c CommentParams) Validate() error {
	if strings.TrimSpace(c.Body) == "" {
		return db.Invalid("A comment cannot be empty.")
	}
	return nil
}

func (c Comment) Published() string {
	return c.CreatedAt.UTC().Format("2 Jan 2006, 15:04 UTC")
}
