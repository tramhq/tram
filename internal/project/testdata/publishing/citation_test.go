package publishing_test

import (
	"testing"

	"example.com/blog/app/models"
	_ "example.com/blog/db/migrate"
	"example.com/blog/internal/router/publishing"
	"example.com/blog/routes"
	"github.com/tramhq/tram/apptest"
)

func TestCitation(t *testing.T) {
	s := apptest.New(t, publishing.New)
	f := apptest.NewFixtureSet[models.Post, models.PostParams](s)
	defs := map[string]models.PostParams{
		"other": {Title: "Morning", Body: "Morning walk"},
		"lead":  {Title: "Evening", Body: "Evening news"},
	}
	other := f.Get("other", models.Posts(), defs)
	lead := f.Get("lead", models.Posts(), defs)

	path := routes.PostCitationsPath(lead.ID)
	const url = "https://example.org/archives/2024"
	const caption = "An independent account"
	form := apptest.Form{"caption": "   ", "url": url}
	rejected := s.Post(path, form).AssertStatus(422)
	rejected.AssertContains("Caption is required.")
	rejected.AssertContains(`value="` + url + `"`)
	if records, err := lead.Citations().All(s); err != nil || len(records) != 0 {
		t.Fatalf("invalid citation saved: %+v, %v", records, err)
	}
	form["caption"] = caption
	s.Post(path, form).AssertRedirect(routes.PostPath(lead.ID))
	records, err := lead.Citations().All(s)
	if err != nil || len(records) != 1 || records[0].PostID != lead.ID || records[0].Caption != caption || records[0].Url != url {
		t.Fatalf("citation: %+v, %v", records, err)
	}
	shown := s.Get(routes.PostPath(lead.ID)).AssertStatus(200)
	shown.AssertContains(caption)
	shown.AssertContains(url)
	unseen := s.Get(routes.PostPath(other.ID)).AssertStatus(200)
	unseen.AssertNotContains(caption)
	unseen.AssertNotContains(url)
}
