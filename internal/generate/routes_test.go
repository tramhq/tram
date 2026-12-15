package generate

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/route"
)

func TestReadRoutes(t *testing.T) {
	const prefix = `package config
 import "github.com/tramhq/tram/route"
 var Routes=route.Map`
	got, err := readRoutes([]byte(prefix + `{{Name:"notes", Only:(route.Index|route.Create),Permit:[]string{"message"}}}`))
	if err != nil || len(got) != 1 || got[0].Only != route.Index|route.Create || len(got[0].Permit) != 1 || got[0].Permit[0] != "message" {
		t.Fatalf("got %+v: %v", got, err)
	}
	for _, bad := range []string{
		`{}`,
		`{{Name:"bad_s", Only:route.Show}}`,
		`{{Name:"posts", Only:route.Show, NotFound:dynamic()}}`,
		`{{Name:"posts", Only:route.Show, NotFound:"errors.Missing"}}`,
		`{{Name:"posts", Only:route.Show, NotFound:"missing"}}`,
		`{{Name:"../notes", Only:route.Show}}`,
		`{{Name:"notes", Only:route.Show|route.Unknown}}`,
		`{{Name:"notes", Only:route.Index, Root:true},{Name:"posts",Only:route.Index,Root:true}}`,
		`{{Name:"notes", Only:route.Index},{Name:"notes",Only:route.Create}}`,
		`{{Name:"notes", Only:route.Show,Root:true}}`,
		`{{Name:"notes", Only:route.Show,Under:"missing"}}`,
		`{{Name:"notes", Only:route.Create,Permit:[]string{"message","message"}}}`,
		`{{Name:"notes", Only:route.Create,Permit:[]string{dynamic()}}}`,
		`{{Name:"notes", Only:route.Show,Permit:[]string{"message"}}}`,
		`{{Name:"notes", Only:route.Show}};func init(){}`,
		`{{Name:"sessions", Form:dynamic(), Only:route.Create}}`,
		`{{Name:"sessions", Form:true, Only:route.Create, Permit:[]string{"author_id","author_i_d"}}}`,
		`{{Name:"sessions", Form:true, Only:route.Index}}`,
		`{{Name:"sessions", Form:true, Only:route.Show|route.Create}}`,
		`{{Name:"sessions", Form:true, Only:route.Create, Permit:[]string{"_csrf"}}}`,
		`{{Name:"sessions", Form:true, Only:route.Create|route.Show, Under:"posts"},{Name:"posts", Only:route.Index}}`,
		`{{Name:"sessions", Form:true, Only:route.Create},{Name:"posts", Only:route.Index, Under:"sessions"}}`,
	} {
		if _, err := readRoutes([]byte(prefix + bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestRejectInvalidSegments(t *testing.T) {
	const prefix = `package config
import "github.com/tramhq/tram/route"
var Routes=route.Map{{Name:"posts", Only:route.Show, Segment:`
	for _, bad := range []string{
		`dynamic()`, `""`, `"/stories"`, `"a/b"`, `"a b"`, `"%2f"`, `"-a"`, `"_tram"`,
		`"{id}"`, `"a.md"`, `"a?"`, `"a#"`, `"a",Segment:"b"`,
		`"a",Path:"/a/{id}"`, `"a",HTMLAliases:true`,
	} {
		if _, err := readRoutes([]byte(prefix + bad + "}}")); err == nil || !strings.Contains(err.Error(), "Segment") {
			t.Errorf("Segment: %s, got %v", bad, err)
		}
	}
}

func TestSegmentPathsWithoutParentShow(t *testing.T) {
	out := files{}
	routes := route.Map{
		{Name: "comments", Under: "posts", Segment: "replies", Only: route.Index},
		{Name: "posts", Segment: "stories", Only: route.Index},
	}
	if err := paths(input{Routes: routes}, out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`PostsPattern = "/stories"`,
		`commentsSuffix = "/replies"`,
		`PostCommentsPattern = PostsPattern + "/{post_id}" + commentsSuffix`,
		`func PostCommentsPath(postID int64) string { return PostsPattern + "/" + strconv.FormatInt(postID, 10) + commentsSuffix }`,
	} {
		if !strings.Contains(out["routes/paths_gen.go"], want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestRejectInvalidShowPaths(t *testing.T) {
	const prefix = `package config
import "github.com/tramhq/tram/route"
var Routes=route.Map{`
	for _, declaration := range []string{
		`{Name:"notes",Only:route.Show,Path:dynamic()}`,
		// Both would silently use PostIDLogsController.
		`{Name:"post_id_logs",Only:route.Show,Path:"/old/{key}"},{Name:"post_i_d_logs",Only:route.Index}`,
		`{Name:"post_i_d_logs",Only:route.Index},{Name:"post_id_logs",Only:route.Show,Path:"/old/{key}"}`,
		`{Name:"notes",Only:route.Show,HTMLAliases:true}`,
		`{Name:"notes",Only:route.Show,Path:"/n/{key}",HTMLAliases:dynamic()}`,
		`{Name:"notes",Only:route.Show,Path:"/n/{key}/more",HTMLAliases:true}`,
		`{Name:"notes",Only:route.Show,Path:"/n/{key}",Permit:[]string{}}`,
		`{Name:"notes",Only:route.Show|route.Index,Path:"/n/{key}"}`,
		`{Name:"notes",Only:route.Create,Path:"/n/{key}",Form:true}`,
		`{Name:"notes",Only:route.Show,Path:"/n/{key}",Under:"posts"},{Name:"posts",Only:route.Index}`,
		`{Name:"notes",Only:route.Show,Path:"/n/{key}"},{Name:"posts",Only:route.Index,Under:"notes"}`,
		`{Name:"notes",Only:route.Show,Path:"/posts/{slug}"},{Name:"posts",Only:route.Show}`,
		`{Name:"posts",Only:route.Index},{Name:"notes",Only:route.Index,Under:"posts"},{Name:"books",Only:route.Show,Path:"/posts/{slug}/{kind}"}`,
		`{Name:"notes",Only:route.Show,Path:"/n/{key}/x"},{Name:"posts",Only:route.Show,Path:"/n/y/{post}"}`,
		`{Name:"notes",Only:route.Show,Path:"/n/{key}"},{Name:"posts",Only:route.Show,Path:"/n/{post}"}`,
	} {
		if _, err := readRoutes([]byte(prefix + declaration + "}")); err == nil {
			t.Errorf("accepted %s", declaration)
		}
	}
	for _, path := range []string{"", "/", "n/{x}", "/n", "/n//{x}", "/n/{x}/", "/{x}", "/n/{x}/{x}", "/n/{x...}", "/n/{x}.html", "/n/../{x}", "/n/%2f/{x}", "/n/{x}?q", "/n/{for}", "/n/{url}", "/n/{route}", "/n/{string}", "/_tram/{asset}"} {
		if _, err := readRoutes([]byte(prefix + `{Name:"notes",Only:route.Show,Path:"` + path + `"}}`)); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
}

func TestShowHelperNameConflict(t *testing.T) {
	// Both resources would generate PostNotePath.
	custom := route.Resource{Name: "post_notes", Only: route.Show, Path: "/old/{slug}"}
	nested := route.Resource{Name: "notes", Only: route.Show, Under: "posts"}
	posts := route.Resource{Name: "posts", Only: route.Index}
	for _, routes := range []route.Map{{posts, custom, nested}, {posts, nested, custom}} {
		if err := paths(input{Routes: routes}, files{}); err == nil {
			t.Fatal("accepted conflicting path helper names")
		}
	}
}

// A nested scaffold owns PostCommentsPath. The named read only emits
// PostCommentPath, so both can be added to the same app in either order.
func TestShowAlongsideNestedCollection(t *testing.T) {
	posts := route.Resource{Name: "posts", Only: route.Index | route.Show}
	nested := route.Resource{Name: "comments", Under: "posts", Only: route.Index | route.Create}
	custom := route.Resource{Name: "post_comments", Only: route.Show, Path: "/old/{book}/{chapter}"}
	for _, routes := range []route.Map{{posts, custom, nested}, {posts, nested, custom}} {
		out := files{}
		if err := paths(input{Routes: routes}, out); err != nil {
			t.Errorf("second resource %s: %v", routes[1].Name, err)
			continue
		}
		for _, want := range []string{"func PostCommentPath(book, chapter string)", "func PostCommentsPath(postID int64)"} {
			if !strings.Contains(out["routes/paths_gen.go"], want) {
				t.Errorf("second resource %s: missing %s", routes[1].Name, want)
			}
		}
	}

	// Enabling the nested Show adds a second PostCommentPath.
	nested.Only |= route.Show
	for _, routes := range []route.Map{{posts, custom, nested}, {posts, nested, custom}} {
		if err := paths(input{Routes: routes}, files{}); err == nil {
			t.Errorf("second resource %s: accepted duplicate PostCommentPath", routes[1].Name)
		}
	}
}

func TestExportPath(t *testing.T) {
	const prefix = `package config
import "github.com/tramhq/tram/route"
var Routes=route.Map{{Name:"post_exports",Only:route.Show,Path:`
	for _, path := range []string{"/{year}/{month}/posts/{id}.md", "/{year}/posts", "/posts/{id}.csv"} {
		if _, err := readRoutes([]byte(prefix + `"` + path + `"}}`)); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	for _, decl := range []string{
		`"/{id}.md"`, `"/n/{id}.md",HTMLAliases:true`,
		`"/n/{id}.md/{key}"`, `"/n/{id}.tar.gz"`, `"/n/{id}."`,
		`"/n/{id}.%2f"`, `"/n/{id}.{ext}"`, `"/n/{id}.md?q"`,
		`"/n/{id}.md#"`, `"/n/{id}.md/"`, `"/n/file.md/{id}"`,
		`"/n/{id}.md"},{Name:"notes",Only:route.Show,Path:"/n/{other}.txt"`,
		`"/{year}/posts/{id}.md"},{Name:"notes",Only:route.Show,Path:"/2026/{kind}/new"`,
		`"/posts/{id}.md"},{Name:"posts",Only:route.Show`,
		`"/n/{id}",HTMLAliases:true},{Name:"notes",Only:route.Show,Path:"/{kind}/{other}.md"`,
	} {
		if _, err := readRoutes([]byte(prefix + decl + "}}")); err == nil {
			t.Errorf("accepted %s", decl)
		}
	}
}

func TestExportConflictPreservesGeneratedFiles(t *testing.T) {
	dir := copyBlog(t)
	const config = `package config
import "github.com/tramhq/tram/route"
var Routes = route.Map{
	{Name:"post_exports", Only:route.Show, Path:"/{year}/{month}/posts/{id}.md"},
	{Name:"reports", Only:route.Show, Path:"/{year}/{month}/posts/{id}.txt"},
}`
	if err := os.WriteFile(filepath.Join(dir, "config/routes.go"), []byte(config), 0644); err != nil {
		t.Fatal(err)
	}
	before := seedSnapshot(t, dir)
	if err := Run(t.Context(), dir); err == nil || !strings.Contains(err.Error(), "overlapping GET patterns") ||
		!strings.Contains(err.Error(), "{id}.md") || !strings.Contains(err.Error(), "{id}.txt") {
		t.Fatalf("expected both conflicting declarations, got %v", err)
	}
	if !maps.Equal(before, seedSnapshot(t, dir)) {
		t.Fatal("changed files despite conflicting paths")
	}
}
