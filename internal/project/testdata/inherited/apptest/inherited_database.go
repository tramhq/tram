package apptest

import (
	"example.com/notice/db/fixture"
	"example.com/notice/db/migrate"
)

func inheritedDatabase() InheritedDatabase {
	return InheritedDatabase{
		Load:           fixture.Load,
		FirstMigration: migrate.First,
		Check:          migrate.Check,
	}
}
