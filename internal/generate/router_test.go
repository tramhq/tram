package generate

import (
	"os"
	"strings"
	"testing"
)

func TestDrawResourceFunctions(t *testing.T) {
	// A nested collection and a custom Show can share the same plural name.
	// Both card resources use IDCardsController with different actions.
	// Declare the root last to distinguish redirect order from resource order.
	dir := routeDir(t, `
		{Name: "comments", Under: "posts", Only: route.Index | route.Create, Form: true},
		{Name: "post_comments", Only: route.Show, Path: "/old/{slug}"},
		{Name: "id_cards", Under: "posts", Only: route.Index},
		{Name: "i_d_cards", Only: route.Create, Form: true},
		{Name: "posts", Root: true, Only: route.Index | route.Show},
	`)
	routes, err := loadRoutes(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	in := input{Module: "example.org/site", Routes: routes}
	out := files{}
	if err := paths(in, out); err != nil {
		t.Fatal(err)
	}
	if err := router(in, out); err != nil {
		t.Fatal(err)
	}
	src := out["internal/router/router_gen.go"]
	if !strings.Contains(src, `"example.org/site/internal/router/internal/controllers"`) || strings.Contains(src, `"example.org/site/app/controllers"`) {
		t.Fatalf("router must use the generated aliases: %s", src)
	}
	aliases := out["internal/router/internal/controllers/aliases_gen.go"]
	if strings.Count(aliases, "type IDCardsController = appcontrollers.IDCardsController") != 1 || strings.Contains(aliases, "Params") {
		t.Fatalf("expected one shared controller and no form parameters: %s", aliases)
	}
	rest := src
	for _, want := range []string{
		"func draw(", `handle("GET /{$}"`, "routes.PostsPath()",
		"drawPostComments(handle)", "drawPostComment(handle)",
		"drawPostIDCards(handle)", "drawIDCards(handle)", "drawPosts(handle)",
		"func drawPostComments(", "comments := new(controllers.CommentsController)",
		`handle("GET "+routes.PostCommentsPattern,`, `postID, err := ctx.ID("post_id")`, "comments.Index(ctx, postID)",
		`handle("POST "+routes.PostCommentsPattern,`, `postID, err := ctx.ID("post_id")`,
		"ctx.Form()", "comments.Create(ctx, postID)",
		"func drawPostComment(", "post_comments := new(controllers.PostCommentsController)",
		"showPostComment := func(", `arg1, err := ctx.Segment("slug", false)`, "post_comments.Show(ctx, arg1)",
		`handle("GET "+routes.PostCommentPattern, showPostComment)`,
		"func drawPostIDCards(", "id_cards := new(controllers.IDCardsController)",
		`handle("GET "+routes.PostIDCardsPattern,`, `postID, err := ctx.ID("post_id")`, "id_cards.Index(ctx, postID)",
		"func drawIDCards(", "i_d_cards := new(controllers.IDCardsController)",
		`handle("POST "+routes.IDCardsPattern,`, "ctx.Form()", "i_d_cards.Create(ctx)",
		"func drawPosts(", "posts := new(controllers.PostsController)",
		`handle("GET "+routes.PostsPattern, posts.Index)`,
		`handle("GET "+routes.PostPattern,`, `id, err := ctx.ID("id")`, "posts.Show(ctx, id)",
	} {
		_, after, found := strings.Cut(rest, want)
		if !found {
			t.Fatalf("missing or out of order %q in %s", want, src)
		}
		rest = after
	}
	if strings.Count(src, "new(controllers.") != len(in.Routes) {
		t.Fatalf("expected one controller per resource in %s", src)
	}
}
