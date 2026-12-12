package config

import "github.com/tramhq/tram/route"

var Routes = route.Map{
	{Name: "leaf_exports", Only: route.Show, Path: "/{book_id}/{book_slug}/{id}/{slug}.md"},
}
