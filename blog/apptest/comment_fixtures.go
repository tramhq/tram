package apptest

import "example.com/blog/app/models"

func (f *Fixtures) Comment(name string) models.Comment {
	f.t.Helper()
	return f.comments.Get(name, f.Post("first").Comments(), map[string]models.CommentParams{
		"first": {Body: "Safe travels!"},
	})
}
