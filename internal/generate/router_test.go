package generate

import (
	"os"
	"strings"
	"testing"

	"github.com/tramhq/tram/route"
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

func TestControllerPackages(t *testing.T) {
	dir := routeDir(t, `
 {Name:"posts",ControllerPackage:"stories",Only:route.Index|route.Show,Root:true},
 {Name:"comments",ControllerPackage:"discussion",Only:route.Index|route.Create,Under:"posts",Form:true,Permit:[]string{"body"}},
 {Name:"archives",ControllerPackage:"stories",Only:route.Show,Path:"/old/{year}/{month}",HTMLAliases:true},`)
	in := input{Module: "example.org/site"}
	var err error
	if in.Routes, err = loadRoutes(os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	var listing strings.Builder
	if err := ListRoutes(t.Context(), dir, &listing); err != nil || !strings.Contains(listing.String(), "app/controllers/stories.ArchivesController.Show") {
		t.Fatalf("%v\n%s", err, &listing)
	}
	out := files{}
	if err := router(in, out); err != nil {
		t.Fatal(err)
	}
	root := out["internal/router/router_gen.go"]
	if strings.TrimSpace(out[controllerAliases]) != "package controllers" || strings.Contains(root, "/controllers") || !strings.Contains(root, "groupStories.DrawPosts,\ngroupDiscussion.DrawPostComments,\ngroupStories.DrawArchive,") {
		t.Fatalf("unexpected full router:\n%s", root)
	}
	for pkg, parts := range map[string][]string{
		"stories":    {`handle("GET /{$}"`, "posts.Index", "posts.Show(ctx, id)", "archives.Show(ctx, arg1, arg2)", `ctx.Segment("month", true)`},
		"discussion": {"comments.Index(ctx, postID)", "comments.Create(ctx, postID, controllers.CommentParams{"},
	} {
		src := out[groupFile(pkg)]
		if aliases := out[groupAliases(pkg)]; !strings.Contains(aliases, "example.org/site/app/controllers/"+pkg) {
			t.Errorf("wrong controller aliases for %s: %s", pkg, aliases)
		}
		for _, want := range append(parts, "example.org/site/internal/router/"+pkg+"/internal/controllers") {
			if !strings.Contains(src, want) {
				t.Errorf("%s missing %q in %s", pkg, want, src)
			}
		}
	}
}

func TestMixedRegistrationOrder(t *testing.T) {
	in := input{Module: "example.org/site", Routes: route.Map{
		{Name: "pages", Only: route.Index},
		{Name: "posts", ControllerPackage: "stories", Only: route.Index | route.Show, Root: true},
		{Name: "comments", Under: "posts", Only: route.Index | route.Create, Form: true},
		{Name: "reviews", Under: "posts", ControllerPackage: "stories", Only: route.Index | route.Create, Form: true},
	}}
	out := files{}
	if err := router(in, out); err != nil {
		t.Fatal(err)
	}
	// Redirect first, then one function per resource, including those
	// with multiple actions and non-adjacent uses of the same package.
	root := out["internal/router/router_gen.go"]
	const order = `for _, register := range [...]registration{
drawPages,
groupStories.DrawPosts,
drawPostComments,
groupStories.DrawPostReviews,
`
	_, after, ok := strings.Cut(root, `handle("GET /{$}"`)
	if !ok || !strings.Contains(after, order) || strings.Count(root, "register(handle)") != 1 {
		t.Fatalf("unexpected mixed router:\n%s", root)
	}
}

func TestInvalidControllerPackage(t *testing.T) {
	for _, bad := range []string{`""`, "dynamic()", `"../history"`, `"a/b"`, `"a\\b"`, `"a-b"`, `"type"`, `"aux"`, `"lpt1"`, `"node_modules"`, `"vendor"`, `"main"`, `"internal"`, `"testdata"`, `"_hidden"`} {
		dir := routeDir(t, `{Name:"posts",Only:route.Index,ControllerPackage:`+bad+`},`)
		if _, err := loadRoutes(os.DirFS(dir)); err == nil || !strings.Contains(err.Error(), "ControllerPackage") {
			t.Errorf("ControllerPackage: %s, got %v", bad, err)
		}
	}
}

func TestControllerFieldIdentity(t *testing.T) {
	for _, tc := range []struct{ pkg, resource, field string }{
		{"history", "archives", "HistoryArchives"},
		{"book", "marks", "BookMarks"}, {"boo", "kmarks", "BooKmarks"},
		{"id", "id_cards", "IdId_cards"}, {"i_d", "i_d_cards", "I_dI_d_cards"},
	} {
		if got := controllerField(route.Resource{ControllerPackage: tc.pkg, Name: tc.resource}); got != tc.field {
			t.Errorf("got %s, want %s", got, tc.field)
		}
	}
}
