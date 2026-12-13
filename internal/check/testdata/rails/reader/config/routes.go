package config

import "github.com/tramhq/tram/route"

var Routes = route.Map{
	{Name: "books", Only: route.Show, Path: "/books/{book}"},
	{Name: "chapters", Only: route.Show, Path: "/books/{book}/chapters/{chapter}", HTMLAliases: true},
}
