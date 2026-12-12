package schema

import "testing"

func TestBooleanFields(t *testing.T) {
	for _, c := range []Column{
		{Name: "published", Type: "boolean", Nullable: true},
		{Name: "published", Type: "boolean", PrimaryKey: true},
		{Name: "post_id", Type: "boolean", References: "posts"},
		{Name: "i_d", Type: "boolean"},
		{Name: "author_id", Type: "boolean"},
		{Name: "validate", Type: "boolean"},
		{Name: "published", Type: "boolean", Default: "true"},
		{Name: "published", Type: "boolean", Default: "0"},
		{Name: "published", Type: "boolean", Default: "'false'"},
	} {
		if c.Writable() || CheckFields("posts", []Column{c}) == nil {
			t.Errorf("accepted invalid boolean column %+v", c)
		}
	}
}
