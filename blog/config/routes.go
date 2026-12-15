package config

import "github.com/tramhq/tram/route"

// Routes lists the public actions. Root redirects / to the collection.
var Routes = route.Map{
	{Name: "posts", NotFound: "MissingPost", Root: true, Only: route.Index | route.Show | route.Create, Permit: []string{"title", "body", "byline", "reading_minutes"}},
	{Name: "my_posts", Only: route.Index},
	{Name: "bookmarks", Only: route.Index},
	{Name: "drafts", Only: route.Index | route.Create, Permit: []string{"title", "body", "revision"}},
	{Name: "publications", Only: route.Index | route.Create, Form: true, Permit: []string{"draft_id", "revision"}},
	{Name: "archives", ControllerPackage: "history", Only: route.Show, Path: "/archive/{year}/{month}"},
	{Name: "post_exports", Only: route.Show, Path: "/{year}/{month}/posts/{id}.md"},
	{Name: "comments", Under: "posts", Only: route.Index | route.Create, Permit: []string{"body"}},
	{Name: "attachments", Under: "posts", Only: route.Index | route.Create, Form: true},
	{Name: "corrections", Under: "posts", Only: route.Index | route.Create, Form: true, Permit: []string{"title", "revision"}},
	{Name: "reply_settings", Under: "posts", Only: route.Index | route.Create, Form: true},
	{Name: "saves", NotFound: "MissingPost", Under: "posts", Only: route.Index | route.Create, Form: true},
	{Name: "sessions", Only: route.Index | route.Create, Form: true, Permit: []string{"email", "password"}},
	{Name: "passwords", Only: route.Index | route.Create, Form: true, Permit: []string{"email"}},
	{Name: "password_resets", Only: route.Index | route.Create, Form: true, Permit: []string{"code", "password", "confirmation"}},
	{Name: "sign_outs", Only: route.Create, Form: true},
}
