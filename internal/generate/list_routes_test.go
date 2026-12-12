package generate

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func routeDir(t *testing.T, resources string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "config"), 0755); err != nil {
		t.Fatal(err)
	}
	src := `package config
import "github.com/tramhq/tram/route"
var Routes = route.Map{` + resources + "}"
	if err := os.WriteFile(filepath.Join(dir, "config", "routes.go"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestListRoutes(t *testing.T) {
	// No module, schema, controller or generated file is needed.
	dir := routeDir(t, `
	{Name:"posts", Root:true, Only:route.Index|route.Show|route.Create, Permit:[]string{"title","body"}},
	{Name:"comments", Under:"posts", Only:route.Index|route.Show|route.Create, Permit:[]string{"body"}},
	{Name:"post_exports", Only:route.Show, Path:"/{year}/{month}/posts/{id}.md"},
	{Name:"chapters", Only:route.Show, Path:"/old/{slug}", HTMLAliases:true},
	{Name:"sign_outs", Only:route.Create, Form:true},
	{Name:"corrections", Under:"posts", Only:route.Create, Form:true, Permit:[]string{"title"}},
	`)
	var out strings.Builder
	if err := ListRoutes(t.Context(), dir, &out); err != nil {
		t.Fatal(err)
	}
	header, table, ok := strings.Cut(out.String(), "METHOD")
	if !ok || !strings.Contains(header, "config/routes.go") {
		t.Fatalf("missing declaration header in %s", out.String())
	}
	for _, part := range []string{"PERMIT", "dash", "no generated binding", "controller", "uploads"} {
		if !strings.Contains(header, part) {
			t.Errorf("missing %q in route header %q", part, header)
		}
	}
	const want = `URL ACTION HELPER PERMIT
GET / Redirect to /posts PostsPath() -
GET /posts PostsController.Index PostsPath() -
GET /posts/{id} PostsController.Show PostPath(id) -
POST /posts PostsController.Create PostsPath() title, body
GET /posts/{post_id}/comments CommentsController.Index PostCommentsPath(postID) -
GET /posts/{post_id}/comments/{id} CommentsController.Show PostCommentPath(postID, id) -
POST /posts/{post_id}/comments CommentsController.Create PostCommentsPath(postID) body
GET /{year}/{month}/posts/{id}.md PostExportsController.Show PostExportPath(year, month, id) -
GET /old/{slug} ChaptersController.Show ChapterPath(slug) -
GET /old/{slug}.html ChaptersController.Show - -
GET /old/{slug}/ ChaptersController.Show - -
GET /old/{slug}.html/ ChaptersController.Show - -
POST /sign_outs SignOutsController.Create SignOutsPath() -
POST /posts/{post_id}/corrections CorrectionsController.Create PostCorrectionsPath(postID) title`
	lines := strings.Split(strings.TrimSpace(table), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	if got := strings.Join(lines, "\n"); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	if err := ListRoutes(t.Context(), dir, writer); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("expected write error, got %v", err)
	}
}

func TestListRoutesRejectsInvalidDeclarations(t *testing.T) {
	for _, bad := range []string{
		`{Name:`,
		`{Name:"notes", Only:dynamic()}`,
		`{Name:"notes", Only:route.Show, Path:"/posts/{slug}"}`,
		`{Name:"notes", Only:route.Show, Under:"posts"}, {Name:"post_notes", Only:route.Show, Path:"/n/{id}"}`,
	} {
		dir := routeDir(t, `{Name:"posts", Only:route.Show},`+bad)
		var out strings.Builder
		err := ListRoutes(t.Context(), dir, &out)
		if err == nil || !strings.Contains(err.Error(), "config/routes.go") || out.Len() != 0 {
			t.Errorf("%s: got %q, %v", bad, out.String(), err)
		}
	}
}

func TestListResourceSegments(t *testing.T) {
	dir := routeDir(t, `
	{Name:"comments", Under:"posts", Segment:"replies", Only:route.Show|route.Create, Permit:[]string{"body"}},
	{Name:"posts", Segment:"stories", Root:true, Only:route.Index|route.Show},
	{Name:"saves", Under:"posts", Segment:"2-Read_Later", Only:route.Create, Form:true},
	`)
	var out strings.Builder
	if err := ListRoutes(t.Context(), dir, &out); err != nil {
		t.Fatal(err)
	}
	_, rows, _ := strings.Cut(out.String(), "PERMIT\n")
	const want = `
GET / Redirect to /stories PostsPath() -
GET /stories/{post_id}/replies/{id} CommentsController.Show PostCommentPath(postID, id) -
POST /stories/{post_id}/replies CommentsController.Create PostCommentsPath(postID) body
GET /stories PostsController.Index PostsPath() -
GET /stories/{id} PostsController.Show PostPath(id) -
POST /stories/{post_id}/2-Read_Later SavesController.Create PostSavesPath(postID) -`
	if strings.Join(strings.Fields(rows), " ") != strings.Join(strings.Fields(want), " ") {
		t.Fatalf("got:\n%s\nwant:%s", rows, want)
	}
}
