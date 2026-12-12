package apptest

import "example.com/blog/app/models"

func (f *Fixtures) Post(name string) models.Post {
	f.t.Helper()
	return f.posts.Get(name, models.Posts(), map[string]models.PostParams{
		"first": {Title: "On the road", Body: "First day"},
		"other": {Title: "Back home", Body: "Last day"},
	})
}
