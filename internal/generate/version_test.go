package generate

import (
	"maps"
	"strings"
	"testing"
)

func TestSchemaReaders(t *testing.T) {
	const posts = `"posts":[{"name":"id","type":"integer","primary_key":true},{"name":"title","type":"text"}]`
	for _, prefix := range []string{"", `"$tram":2,`} {
		d := authApp(t)
		authWrite(t, d, "db/schema.json", "{"+prefix+posts+`,"passwords":[]}`)
		if _, err := Auth(t.Context(), d, false); err == nil || !strings.Contains(err.Error(), "passwords already has a table") {
			t.Fatalf("%s: %v", prefix, err)
		}
		authWrite(t, d, "db/schema.json", "{"+prefix+posts+"}")
		if _, err := AddColumn(t.Context(), d, "posts", "count:integer", noRegistrations); err != nil {
			t.Fatalf("%s: %v", prefix, err)
		}
	}
	for _, version := range []string{"3", "null", `"2"`, `["private"]`} {
		dir := authApp(t)
		authWrite(t, dir, "db/schema.json", `{"$tram":`+version+","+posts+"}")
		before := seedSnapshot(t, dir)
		_, authErr := Auth(t.Context(), dir, false)
		_, addErr := AddColumn(t.Context(), dir, "posts", "count:integer", noRegistrations)
		for name, err := range map[string]error{"auth": authErr, "add": addErr, "generate": Run(t.Context(), dir)} {
			if err == nil || !strings.Contains(err.Error(), "db/schema.json: unsupported schema version") || strings.Contains(err.Error(), "private") {
				t.Errorf("%s with %s: got %v", name, version, err)
			}
		}
		if !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatalf("files changed with %s", version)
		}
	}
}
