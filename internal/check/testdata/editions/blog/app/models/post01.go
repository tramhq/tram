package models

import "example.com/blog/app/models/internal/editorial"

func (p Post01Params) Validate() error {
	return editorial.ValidateStory(p.Title, p.Body)
}

func (r Post01) Published() string {
	return r.CreatedAt.UTC().Format("2 Jan 2006, 15:04 UTC")
}
