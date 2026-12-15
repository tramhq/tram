package editorial

import (
	"example.com/blog/app/models/press"
	"github.com/tramhq/tram/db"
)

func ValidateStory(title, body string) error {
	if problem := press.Problem(title, body); problem != "" {
		return db.Invalid(problem)
	}
	return nil
}
