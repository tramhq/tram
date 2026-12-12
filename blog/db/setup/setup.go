package setup

import (
	"github.com/tramhq/tram/auth"
	"github.com/tramhq/tram/cache"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/jobs"
	"github.com/tramhq/tram/storage"
)

var Systems = []db.SystemSchema{jobs.Schema, auth.Schema, storage.Schema("posts"), cache.Schema(Discussion)}
