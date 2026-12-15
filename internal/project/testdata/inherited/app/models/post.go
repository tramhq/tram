package models

import "github.com/tramhq/tram/db"

func (p PostParams) Validate() error {
	if p.Title == "" {
		return db.Invalid("Title is required.")
	}
	return nil
}
