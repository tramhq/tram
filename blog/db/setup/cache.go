package setup

import "github.com/tramhq/tram/cache"

var Discussion = cache.Group{Table: "comments", By: "post_id"}
