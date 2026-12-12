package main

import (
	"context"
	"log"

	_ "example.com/blog/db/migrate"
	"example.com/blog/db/setup"
	"github.com/tramhq/tram/db"
)

func main() {
	if err := db.Migrate(context.Background(), "db/schema.json", setup.Systems...); err != nil {
		log.Fatal(err)
	}
}
