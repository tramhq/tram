package generate

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSegmentRoutes(t *testing.T, dir, resources string) {
	t.Helper()
	const prefix = `package config
import "github.com/tramhq/tram/route"
var Routes = route.Map{`
	if err := os.WriteFile(filepath.Join(dir, "config/routes.go"), []byte(prefix+resources+"}"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestSegmentConflicts(t *testing.T) {
	dir := copyBlog(t)
	for _, tc := range []struct {
		name, resources, method, pattern string
	}{
		{"default collection", `
			{Name:"posts", Segment:"stories", Root:true, Only:route.Index},
			{Name:"stories", Only:route.Index},`, "GET", "/stories"},
		{"escaped literal", `
			{Name:"stories", Only:route.Show},
			{Name:"posts", Segment:"\x73tories", Only:route.Show},`, "GET", "/stories/{id}"},
		{"form and model", `
			{Name:"posts", Segment:"stories", Only:route.Index|route.Create},
			{Name:"submissions", Segment:"stories", Only:route.Create, Form:true},`, "POST", "/stories"},
		{"different parent keys", `
			{Name:"comments", Under:"posts", Segment:"replies", Only:route.Create},
			{Name:"posts", Segment:"stories", Only:route.Index},
			{Name:"stories", Only:route.Show},
			{Name:"replies", Under:"stories", Only:route.Create, Form:true},`, "POST", "/stories/{post_id}/replies"},
		{"custom read with aliases", `
			{Name:"chapters", Only:route.Show, Path:"/stories/{book}/replies/{key}", HTMLAliases:true},
			{Name:"posts", Segment:"stories", Only:route.Index},
			{Name:"comments", Under:"posts", Segment:"replies", Only:route.Show},`, "GET", "/stories/{book}/replies/{key}"},
		{"extension on a wildcard", `
			{Name:"posts", Segment:"stories", Only:route.Show},
			{Name:"exports", Only:route.Show, Path:"/{kind}/{key}.md"},`, "GET", "/{kind}/{key}.md"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeSegmentRoutes(t, dir, tc.resources)
			before := seedSnapshot(t, dir)
			check := func(err error) {
				t.Helper()
				if err == nil || !strings.Contains(err.Error(), "config/routes.go") ||
					!strings.Contains(err.Error(), tc.method) || !strings.Contains(err.Error(), tc.pattern) {
					t.Errorf("expected conflict for %s %s, got %v", tc.method, tc.pattern, err)
				}
			}
			var out strings.Builder
			check(ListRoutes(t.Context(), dir, &out))
			if out.Len() != 0 {
				t.Errorf("listed conflicting routes: %s", out.String())
			}
			check(Run(t.Context(), dir))
			if !maps.Equal(before, seedSnapshot(t, dir)) {
				t.Fatal("changed files despite conflicting routes")
			}
		})
	}
}

func TestSegmentSharedByDisjointActions(t *testing.T) {
	// The two parents share a prefix but register distinct actions. The
	// nested routes differ only by method. The old URL is free for a read.
	dir := copyBlog(t)
	writeSegmentRoutes(t, dir, `
		{Name:"comments", Under:"posts", Segment:"replies", Only:route.Create, Permit:[]string{"body"}},
		{Name:"posts", Segment:"stories", Root:true, Only:route.Index},
		{Name:"drafts", Segment:"stories", Only:route.Show|route.Create},
		{Name:"replies", Under:"drafts", Only:route.Index},
		{Name:"archives", Only:route.Show, Path:"/posts/{slug}", HTMLAliases:true},
		{Name:"edits", Segment:"Stories", Only:route.Index},
	`)
	if err := Run(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := ListRoutes(t.Context(), dir, &out); err != nil {
		t.Fatal(err)
	}
	_, table, _ := strings.Cut(out.String(), "METHOD")
	const want = `URL ACTION HELPER PERMIT
GET / Redirect to /stories PostsPath() -
POST /stories/{post_id}/replies CommentsController.Create PostCommentsPath(postID) body
GET /stories PostsController.Index PostsPath() -
GET /stories/{id} DraftsController.Show DraftPath(id) -
POST /stories DraftsController.Create DraftsPath() -
GET /stories/{draft_id}/replies RepliesController.Index DraftRepliesPath(draftID) -
GET /posts/{slug} ArchivesController.Show ArchivePath(slug) -
GET /posts/{slug}.html ArchivesController.Show - -
GET /posts/{slug}/ ArchivesController.Show - -
GET /posts/{slug}.html/ ArchivesController.Show - -
GET /Stories EditsController.Index EditsPath() -`
	lines := strings.Split(strings.TrimSpace(table), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	if got := strings.Join(lines, "\n"); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}
