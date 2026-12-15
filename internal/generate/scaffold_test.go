package generate

import (
	"bytes"
	"context"
	"go/format"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/route"
)

// These synthetic app fixtures have no buildable migration package.
func noRegistrations(context.Context) ([]string, error) { return nil, nil }

func unexpectedInspection(t *testing.T) func(context.Context) ([]string, error) {
	return func(context.Context) ([]string, error) {
		t.Fatal("invalid scaffold ran migration initialization")
		return nil, nil
	}
}

func TestSameSecondMigrations(t *testing.T) {
	now := time.Date(2026, 12, 31, 23, 59, 59, 500, time.UTC)
	versions := []string{"20261231235959_create_posts", "20270101000000_create_tags"}
	got, err := createTableVersion("comments", versions, now)
	if err != nil || got != "20270101000001_create_comments" {
		t.Fatalf("got %s, %v", got, err)
	}
	if _, err := createTableVersion("posts", versions, now); err == nil {
		t.Fatal("accepted duplicate migration")
	}
}

func TestScaffoldAmbiguousIndex(t *testing.T) {
	for _, tc := range []struct{ table, parent, want string }{
		// Either table could already own index_orders_on_users_on_account_id_and_id.
		{"orders", "users_on_account", "index_orders_81fe583209dbde47"},
		{"orders_on_users", "account", "index_orders_on_users_e558252a86749a94"},
		{"orders", "users_on", "index_orders_30385a80ee368d5a"},
		{"orders", "on_account", "index_orders_daa8c1e054f460da"},
		{"on_orders", "account", ""},
	} {
		s := scaffold{Table: tc.table, ParentKey: tc.parent}
		if got := s.ExplicitIndexName(); got != tc.want {
			t.Errorf("%s with parent %s: got %q, want %q", tc.table, tc.parent, got, tc.want)
		}
	}
}

func TestInvalidScaffold(t *testing.T) {
	routes := route.Map{{Name: "posts", Only: route.Index | route.Show | route.Create, Permit: []string{"title"}}}
	for _, tc := range []struct{ name, fields string }{
		{"../Note", "body:text"}, {"Post", "body:text"}, {"Note", ""}, {"Note", "!bad:text"},
		{"Note", "id:string"}, {"Note", "created_at:text"}, {"Note", "published:text"}, {"Note", "validate:text"},
		{"Note", "name:string name:text"}, {"Note", "post:references post_id:text"},
		{"Note", "post:references post:references body:text"}, {"Note", "other:references body:text"},
		{"Note", "body:unknown"}, {"Note", "post:references"}, {"Layout", "name:string"},
	} {
		if _, err := describeScaffold(tc.name, strings.Fields(tc.fields), routes); err == nil {
			t.Errorf("accepted %s %s", tc.name, tc.fields)
		}
	}
}

func seedApp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{
		"go.mod":            "module example.com/forum\n",
		"config/routes.go":  "package config\nimport \"github.com/tramhq/tram/route\"\nvar Routes = route.Map{{Name:\"pages\", Only:route.Index}} // keep } this\n",
		"db/migrate/doc.go": "package migrate\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Scaffold(t.Context(), dir, "BlogPost", []string{"title:string", "body:text"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	return dir
}

func seedSnapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	src := os.DirFS(dir)
	if err := fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(src, name)
		files[name] = string(b)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return files
}

func TestScaffoldProtectsEdits(t *testing.T) {
	for _, target := range []string{
		"apptest/review_fixtures.go", "app/models/review.go", "app/controllers/blog_posts.go",
		"app/views/partials/review_input.go", "app/views/partials/reviews.html",
		"app/views/reviews/input.go", "app/views/reviews/list.html",
		"app/views/blog_posts/review_list.go", "app/views/blog_posts/show.html",
		"config/routes.go", "internal/router/internal/controllers/aliases_gen.go", "cancel", "duplicate",
	} {
		t.Run(target, func(t *testing.T) {
			dir := seedApp(t)
			ctx := t.Context()
			name := "Review"
			switch target {
			case "cancel":
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			case "duplicate":
				name = "BlogPost"
			default:
				if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, target)), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, target), []byte("custom content"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			before := seedSnapshot(t, dir)
			if _, err := Scaffold(ctx, dir, name, []string{"blog_post:references", "body:text"}, unexpectedInspection(t)); err == nil {
				t.Fatalf("accepted conflict in %s", target)
			}
			if !maps.Equal(before, seedSnapshot(t, dir)) {
				t.Fatal("scaffold changed files despite failure")
			}
		})
	}
}

func TestSeveralChildren(t *testing.T) {
	dir := seedApp(t)
	for _, name := range []string{"Review", "Note"} {
		if _, err := Scaffold(t.Context(), dir, name, []string{"blog_post:references", "rating:string", "text:text"}, noRegistrations); err != nil {
			t.Fatal(err)
		}
	}
	files := seedSnapshot(t, dir)
	for name, fragment := range map[string]string{
		"config/routes.go":                    "// keep } this",
		"app/controllers/blog_posts.go":       "blog_posts.Show(record, reviews, notes)",
		"app/views/blog_posts/show.html":      "reviews []models.Review, notes []models.Note",
		"app/views/reviews/list.html":         "routes.BlogPostReviewsPath(parent.ID)",
		"app/views/blog_posts/review_list.go": `return reviews.List(parent, items, reviews.Input{}, "")`,
		"app/views/reviews/input.go":          "type Input struct",
		"app/views/reviews/index.html":        "{{ render List(parent, items, input, message) }}",
		"app/controllers/reviews.go":          "input := reviews.Input{",
		"app/controllers/blog_posts_test.go":  `if record.Body != "Sample Body"`,
		"app/controllers/reviews_test.go":     `if record.Rating != "Sample Rating"`,
		"app/controllers/notes_test.go":       `if record.Text != "Sample Text"`,
	} {
		if !strings.Contains(files[name], fragment) {
			t.Errorf("%s: missing %q in %s", name, fragment, files[name])
		}
	}
	// A third child must preserve the first child's page and the second's slice.
	const show = "app/views/blog_posts/show.html"
	const controller = "app/controllers/blog_posts.go"
	addLink := func() error {
		_, err := Scaffold(t.Context(), dir, "Link", []string{"blog_post:references", "body:text"}, noRegistrations)
		return err
	}
	write := func(path, src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, path), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	const params = "record models.BlogPost, reviews models.ReviewPage, notes []models.Note"
	page := strings.Replace(files[show], "reviews []models.Review", "reviews models.ReviewPage", 1)
	page = strings.ReplaceAll(page+"<aside>Keep me</aside>\n", "\n", "\r\n")
	for _, changed := range []string{
		"record models.Other, reviews models.ReviewPage, notes []models.Note",
		"record models.BlogPost, notes []models.Note, reviews models.ReviewPage",
		"record models.BlogPost, reviews models.ReviewPage",
		params + ", more bool",
		strings.Replace(params, "reviews ", "items ", 1),
		strings.Replace(params, "ReviewPage", "ReviewPage)", 1),
		strings.Replace(params, "ReviewPage", "private", 1),
		strings.Replace(params, "[]models.Note", "...models.Note", 1),
		strings.Replace(params, "[]models.Note", "[]models.Review", 1),
	} {
		write(show, strings.Replace(page, params, changed, 1))
		before := seedSnapshot(t, dir)
		if err := addLink(); err == nil || !strings.Contains(err.Error(), "exported type from models") || !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatalf("expected untouched app for %q, got %v", changed, err)
		}
	}
	write(show, page)
	write(controller, strings.Replace(files[controller], "Show(record, reviews, notes)", "Show(record, notes, reviews)", 1))
	before := seedSnapshot(t, dir)
	if err := addLink(); err == nil || !strings.Contains(err.Error(), controller) || !maps.Equal(before, seedSnapshot(t, dir)) {
		t.Fatalf("expected untouched custom action, got %v", err)
	}
	write(controller, files[controller])
	if err := addLink(); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(page, params, params+", links []models.Link", 1)
	if !strings.HasPrefix(seedSnapshot(t, dir)[show], want) {
		t.Fatal("adding a third child changed the existing view")
	}
}

func TestParentFormCachePolicy(t *testing.T) {
	const controller = "app/controllers/blog_posts.go"
	const policy = "\tctx.NoStore()\n"
	for _, older := range []bool{false, true} {
		dir := seedApp(t)
		path := filepath.Join(dir, controller)
		original := seedSnapshot(t, dir)[controller]
		if strings.Count(original, policy) != 1 || !strings.Contains(original, policy+"\treturn ctx.HTMLStatus(") {
			t.Fatal("only the index form should set no-store before adding a child")
		}
		for _, name := range []string{"Review", "Note"} {
			before := seedSnapshot(t, dir)[controller]
			if older {
				// Simulate an older scaffold, including a parent that already has a child.
				before = strings.ReplaceAll(before, policy, "")
				if err := os.WriteFile(path, []byte(before), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Scaffold(t.Context(), dir, name, []string{"blog_post:references", "body:text"}, noRegistrations); err != nil {
				t.Fatal(err)
			}
			after := seedSnapshot(t, dir)[controller]
			prefix, show, ok := strings.Cut(after, "func (c *BlogPostsController) Show(")
			if !ok || !strings.HasPrefix(before, prefix) || strings.Count(show, policy) != 1 {
				t.Errorf("adding %s (older=%v): expected one no-store in Show and unchanged index:\n%s", name, older, after)
			}
		}
	}
}

// A failed final edit must restore every earlier write while preserving the
// user's simultaneous change to the route declaration.
func TestSeedRollback(t *testing.T) {
	dir := seedApp(t)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	plan := newSeedPlan(root)
	for _, name := range []string{"app/controllers/blog_posts.go", "config/routes.go"} {
		src, err := plan.read(name)
		if err != nil {
			t.Fatal(err)
		}
		plan.next[name] = src + "// edit\n"
	}
	plan.next["app/controllers/extra.go"] = "package controllers\n"
	if err := root.WriteFile("config/routes.go", []byte("concurrent edit"), 0644); err != nil {
		t.Fatal(err)
	}
	before := seedSnapshot(t, dir)
	if _, err := plan.apply(t.Context(), "example.com/forum"); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !maps.Equal(before, seedSnapshot(t, dir)) {
		t.Fatal("partial update")
	}
}

func TestParentCallInsideLiteral(t *testing.T) {
	dir := seedApp(t)
	path := filepath.Join(dir, "app/controllers/blog_posts.go")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src = bytes.Replace(src, []byte("\treturn ctx.HTML(blog_posts.Show(record))"), []byte("\treturn ctx.Redirect(\"/\")"), 1)
	src = append(src, "\nconst example = `\n\treturn ctx.HTML(blog_posts.Show(record))\n`\n"...)
	if err := os.WriteFile(path, src, 0644); err != nil {
		t.Fatal(err)
	}
	before := seedSnapshot(t, dir)
	if _, err := Scaffold(t.Context(), dir, "Review", []string{"blog_post:references", "body:text"}, unexpectedInspection(t)); err == nil {
		t.Fatal("treated a string literal as the original Show action")
	}
	if !maps.Equal(before, seedSnapshot(t, dir)) {
		t.Fatal("modified a user file")
	}
}

func TestScaffoldInvoice(t *testing.T) {
	dir := seedApp(t)
	if _, err := Scaffold(t.Context(), dir, "Account", []string{"name:string"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	if _, err := Scaffold(t.Context(), dir, "Invoice", []string{"account:references", "amount_cents:integer", "status:string"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	files := seedSnapshot(t, dir)
	for path, fragment := range map[string]string{
		"app/models/invoice.go":            "strings.TrimSpace(p.Status)",
		"app/views/invoices/list.html":     "<p>{{ item.AmountCents }}</p>",
		"config/routes.go":                 `Permit: []string{"amount_cents", "status"}`,
		"apptest/invoice_fixtures.go":      `AmountCents: 1, Status: "First Status"`,
		"app/controllers/accounts_test.go": `if record.Name != "Sample Name"`,
		"app/controllers/invoices_test.go": "record.AmountCents != 4900",
	} {
		if !strings.Contains(files[path], fragment) {
			t.Errorf("%s: missing %q in %s", path, fragment, files[path])
		}
	}
	if strings.Contains(files["app/views/accounts/index.html"], "data-tram-submitting") {
		t.Error("top-level account form opted into frame submission")
	}
	list := files["app/views/invoices/list.html"]
	_, body, opened := strings.Cut(list, "<form ")
	form, _, closed := strings.Cut(body, "</form>")
	if !opened || !closed || !strings.Contains(form, `<p data-tram-submitting role="status" tabindex="-1" hidden>`) ||
		!strings.Contains(form, `<a data-turbo="false" href="{{ routes.AccountInvoicesPath(parent.ID) }}" target="_blank" rel="noopener">Check invoices in a new tab</a>`) {
		t.Errorf("missing submission status and link in invoice form: %s", list)
	}
}

func TestScaffoldParentFieldConflict(t *testing.T) {
	for _, tc := range []struct{ field, child, selector string }{
		{"invoices:integer", "Invoice", "Account.Invoices"},
		{"id_cards:text", "IDCard", "Account.IDCards"}, // i_d_cards and id_cards both export IDCards.
	} {
		t.Run(tc.child, func(t *testing.T) {
			dir := seedApp(t)
			if _, err := Scaffold(t.Context(), dir, "Account", []string{"name:string", tc.field}, noRegistrations); err != nil {
				t.Fatal(err)
			}
			before := seedSnapshot(t, dir)
			_, err := Scaffold(t.Context(), dir, tc.child, []string{"account:references", "amount_cents:integer", "status:string"}, noRegistrations)
			if err == nil || !strings.Contains(err.Error(), tc.selector) {
				t.Errorf("expected conflict with %s, got %v", tc.selector, err)
			}
			if !maps.Equal(before, seedSnapshot(t, dir)) {
				t.Error("scaffold changed files despite parent field conflict")
			}
		})
	}
}

func TestScaffoldIntegerNames(t *testing.T) {
	dir := seedApp(t)
	before := seedSnapshot(t, dir)
	for _, key := range []string{"other_id", "other_i_d", "validate", "published"} {
		if _, err := Scaffold(t.Context(), dir, "Review", []string{"blog_post:references", "rating:integer", key + ":integer"}, unexpectedInspection(t)); err == nil {
			t.Errorf("accepted %s", key)
		}
		if !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatalf("scaffold changed files for invalid field %s", key)
		}
	}
}

func TestScaffoldIntegerTitle(t *testing.T) {
	dir := seedApp(t)
	if _, err := Scaffold(t.Context(), dir, "Score", []string{"points:integer"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	files := seedSnapshot(t, dir)
	if model := files["app/models/score.go"]; strings.Contains(model, "import") || !strings.Contains(model, "Validate() error {\n\treturn nil") {
		t.Errorf("expected no validation for points, got %s", model)
	}
	if show := files["app/views/scores/show.html"]; !strings.Contains(show, "{{ layout layouts.Page(view.Text(record.Points)) }}") {
		t.Errorf("expected decimal title, got %s", show)
	}
}

func TestScaffoldIntegerInputs(t *testing.T) {
	dir := seedApp(t)
	for _, resource := range []struct{ name, fields string }{
		{"Score", "label:string points:integer"},
		{"Review", "blog_post:references rating:integer note:text"},
	} {
		if _, err := Scaffold(t.Context(), dir, resource.name, strings.Fields(resource.fields), noRegistrations); err != nil {
			t.Fatal(err)
		}
	}
	files := seedSnapshot(t, dir)
	const signed = ` pattern="[+\-]?[0-9]+" title="Enter a whole number such as -12, 0 or 42." data-tram-integer required>`
	for path, controls := range map[string][]string{
		"app/views/scores/index.html": {`<input name="label" value="{{ input.Label }}" required>`, `<input name="points" value="{{ input.Points }}"` + signed},
		"app/views/reviews/list.html": {`<input name="rating" value="{{ input.Rating }}"` + signed, `<textarea name="note" rows="4" required>
{{ input.Note }}</textarea>`},
		"app/views/blog_posts/index.html": {`<input name="title" value="{{ input.Title }}" required>`, `<textarea name="body" rows="4" required>
{{ input.Body }}</textarea>`},
	} {
		for _, control := range controls {
			if !strings.Contains(files[path], control) {
				t.Errorf("%s: missing %s", path, control)
			}
		}
	}
}

func TestScaffoldOmitsCredentialValues(t *testing.T) {
	dir := seedApp(t)
	_, err := Scaffold(t.Context(), dir, "User", []string{"confirmation:string", "password:string", "password_confirmation:string", "token:text", "secret:integer"}, noRegistrations)
	if err != nil {
		t.Fatal(err)
	}
	files := seedSnapshot(t, dir)
	if !strings.Contains(files["app/views/users/index.html"], "input.Confirmation") {
		t.Fatal("missing ordinary confirmation field")
	}
	for _, name := range []string{"Password", "PasswordConfirmation", "Token", "Secret"} {
		if strings.Contains(files["app/views/users/index.html"], "input."+name) ||
			strings.Contains(files["app/views/users/input.go"], name) {
			t.Errorf("refilled %s", name)
		}
	}
	if strings.Contains(files["app/controllers/users.go"], "ctx.Form()") {
		t.Error("reread a credential from the form")
	}
}

func TestScaffoldGoFilenames(t *testing.T) {
	dir := seedApp(t)
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	const test = "package models_test\n"
	const generated = header + "package models\n"
	write("app/models/practice_test.go", test)
	write("app/models/practice_gen.go", generated)
	for _, name := range []string{"PracticeTest", "PracticeGen", "RobotArm", "HostLinux", "Window", "BookingWindow"} {
		if _, err := Scaffold(t.Context(), dir, name, []string{"title:string"}, noRegistrations); err != nil {
			t.Fatal(err)
		}
	}
	const parent = "app/controllers/booking-windows.go"
	write(parent, seedSnapshot(t, dir)[parent]+"// keep this edit\n")
	if _, err := Scaffold(t.Context(), dir, "Reservation", []string{"booking_window:references", "body:text"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	files := seedSnapshot(t, dir)
	for name, fragment := range map[string]string{
		"app/models/practice-test.go":             "PracticeTestParams",
		"app/models/practice-gen.go":              "PracticeGenParams",
		"app/models/robot-arm.go":                 "RobotArmParams",
		"app/models/host-linux.go":                "HostLinuxParams",
		"app/models/booking_window.go":            "BookingWindowParams",
		"app/controllers/windows.go":              "WindowsController",
		parent:                                    "booking_windows.Show(record, reservations)",
		"app/controllers/booking-windows_test.go": "TestCreateBookingWindow",
	} {
		if !strings.Contains(files[name], fragment) {
			t.Errorf("missing %q in %s", fragment, name)
		}
	}
	if !strings.HasSuffix(files[parent], "// keep this edit\n") || files["app/models/practice_test.go"] != test || files["app/models/practice_gen.go"] != generated {
		t.Fatal("lost existing app content")
	}
	for _, suffix := range []string{"_create-windows", "_create_booking-windows", "_create_robot_arms"} {
		paths, err := fs.Glob(os.DirFS(dir), "db/migrate/*"+suffix+".go")
		if err != nil || len(paths) != 1 {
			t.Fatalf("expected one migration for %s, got %v (%v)", suffix, paths, err)
		}
		version := strings.ReplaceAll(strings.TrimSuffix(filepath.Base(paths[0]), ".go"), "-", "_")
		if !strings.Contains(files[paths[0]], `db.Migration("`+version+`",`) {
			t.Errorf("expected registration %s", version)
		}
	}
}

func TestScaffoldPathConflicts(t *testing.T) {
	for _, tc := range []struct{ model, path string }{
		{"BookingWindow", "db/migrate/20261231235959_create_booking_windows.go"},
		{"BookingWindow", "db/migrate/20261231235959_create_booking-windows.go"},
		{"Window", "db/migrate/20261231235959_create-windows.go"},
		{"Review", "db/migrate/20991231235959_manual_create_reviews.go"},
		{"Review", "db/migrate/20991231235959_add_title_to_other_create_reviews.go"},
		{"BookingWindow", "db/migrate/20991231235959_manual_create_booking-windows.go"},
		{"BookingWindow", "app/controllers/booking_windows_test.go"},
		{"BookingWindow", "app/controllers/booking-windows.go"},
		{"RobotArm", "app/models/robot_arm.go"},
		{"RobotArm", "app/models/robot-arm.go"},
		{"Practice", "app/models/practice_gen.go"},
		{"PracticeGen", "app/models/practice_gen.go"},
		{"Reservation", "app/controllers/booking_windows.go"},
	} {
		t.Run(tc.model+"/"+tc.path, func(t *testing.T) {
			dir := seedApp(t)
			fields := []string{"title:string"}
			if tc.model == "Reservation" {
				if _, err := Scaffold(t.Context(), dir, "BookingWindow", fields, noRegistrations); err != nil {
					t.Fatal(err)
				}
				fields = append(fields, "booking_window:references")
			}
			if err := os.WriteFile(filepath.Join(dir, tc.path), []byte("edited"), 0644); err != nil {
				t.Fatal(err)
			}
			before := seedSnapshot(t, dir)
			if _, err := Scaffold(t.Context(), dir, tc.model, fields, unexpectedInspection(t)); err == nil {
				t.Fatal("expected conflict")
			}
			if !maps.Equal(before, seedSnapshot(t, dir)) {
				t.Fatal("scaffold changed files despite conflict")
			}
		})
	}
}

func TestScaffoldRegistrationRefusals(t *testing.T) {
	dir := seedApp(t)
	before := seedSnapshot(t, dir)
	for _, tc := range []struct{ version, want string }{
		{"20991231235959_create_reviews", "create reviews already registered"},
		{"20991231235959_manual_create_reviews", "create reviews already registered"},
		{"20991231235959_add_custom_create_reviews", "create reviews already registered"},
		{"zz_create_posts", "write a later migration by hand"},
		{"99991231235959_last", "write a later migration by hand"},
	} {
		registered := func(context.Context) ([]string, error) { return []string{tc.version}, nil }
		_, err := Scaffold(t.Context(), dir, "Review", []string{"blog_post:references", "body:text"}, registered)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("version %q: got %v, want %q", tc.version, err, tc.want)
		}
		if !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatal("changed app despite registration refusal")
		}
	}
}

func TestScaffoldCreateInName(t *testing.T) {
	dir := seedApp(t)
	if _, err := Scaffold(t.Context(), dir, "HowToCreatePost", []string{"title:string"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	registered := func(context.Context) ([]string, error) {
		return []string{"20991231235959_create_how_to_create_posts"}, nil
	}
	if _, err := Scaffold(t.Context(), dir, "Post", []string{"title:string"}, registered); err != nil {
		t.Fatal(err)
	}
}

func TestChildViewConflicts(t *testing.T) {
	for _, tc := range []struct{ file, source, name string }{
		{"blog_posts/custom.go", "package blog_posts\nfunc reviewList() {}", "reviewList"},
		{"blog_posts/reader_windows.go", "package blog_posts\nfunc reviews() int { return 0 }", "reviews"},
		{"blog_posts/optional.go", "//go:build optional\n\npackage blog_posts\nfunc reviews() int { return 0 }", "reviews"},
		{"blog_posts/functions.go", "package blog_posts\nfunc reviews() int { return 0 }", "reviews"},
		{"blog_posts/content_gen.go", "package blog_posts\nvar reviewList int", "reviewList"},
		{"blog_posts/other.go", "package blog_posts\nimport reviewList \"example.com/forum/review\"", "reviewList"},
		{"reviews/list.go", "package reviews\nvar templateList int", "templateList"},
		{"reviews/page.go", "package reviews\nfunc templateIndex() {}", "templateIndex"},
		{"reviews/custom.go", "package reviews\ntype Input struct{}", "Input"},
		{"reviews/other.go", "package reviews\nfunc List() {}", "List"},
		{"reviews/listing.html", "{{ view List() }}", "List"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			dir := seedApp(t)
			path := "app/views/" + tc.file
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, path), []byte(tc.source), 0644); err != nil {
				t.Fatal(err)
			}
			before := seedSnapshot(t, dir)
			_, err := Scaffold(t.Context(), dir, "Review", []string{"blog_post:references", "body:text"}, unexpectedInspection(t))
			if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), tc.name) {
				t.Fatalf("want conflict in %s with %s, got %v", path, tc.name, err)
			}
			if !maps.Equal(before, seedSnapshot(t, dir)) {
				t.Fatal("edited app despite name conflict")
			}
		})
	}
}

func TestChildHelperConflictsWithParentTemplate(t *testing.T) {
	dir := seedApp(t)
	const source = "app/views/blog_posts/list.html"
	const html = "  {{ view List() }}  \r\n<p>Pinned posts</p>\n"
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(source, []byte(html))
	fields := []string{"blog_post:references", "name:string"}
	check := func(t *testing.T) {
		before := seedSnapshot(t, dir)
		_, err := Scaffold(t.Context(), dir, "Template", fields, unexpectedInspection(t))
		if err == nil || !strings.Contains(err.Error(), source) || !strings.Contains(err.Error(), "templateList") {
			t.Fatalf("want templateList conflict in %s, got %v", source, err)
		}
		if !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatal("edited app despite name conflict")
		}
	}
	t.Run("before generation", check)
	code, err := compileView("example.com/forum", source, html)
	if err != nil {
		t.Fatal(err)
	}
	output, err := format.Source([]byte(header + code))
	if err != nil {
		t.Fatal(err)
	}
	write("app/views/blog_posts/list_gen.go", output)
	t.Run("after generation", check)
	// The old templateList remains on disk until the next generation.
	write(source, []byte(strings.Replace(html, "List()", "Pinned()", 1)))
	if _, err := Scaffold(t.Context(), dir, "Template", fields, noRegistrations); err != nil {
		t.Fatalf("stale output blocked a scaffold: %v", err)
	}
}

func TestChildHelperImport(t *testing.T) {
	dir := seedApp(t)
	const path = "app/views/blog_posts/helpers.go"
	write := func(src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, path), []byte("package blog_posts\n"+src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	// Item's helper imports the items package as pageViews.
	fields := []string{"blog_post:references", "label:string"}
	write("var pageViews int")
	_, err := Scaffold(t.Context(), dir, "Item", fields, unexpectedInspection(t))
	if err == nil || !strings.Contains(err.Error(), "pageViews") || !strings.Contains(err.Error(), path) {
		t.Fatalf("want pageViews conflict in %s, got %v", path, err)
	}
	// Imports belong to the file, so the same alias in another file is fine.
	write(`import pageViews "example.com/forum/app/views/pages"
var _ = pageViews.Index`)
	if _, err := Scaffold(t.Context(), dir, "Item", fields, noRegistrations); err != nil {
		t.Fatal(err)
	}
}

func TestChildHelperIgnoresHiddenGoFiles(t *testing.T) {
	for _, name := range []string{".unused.go", "_unused.go"} {
		t.Run(name, func(t *testing.T) {
			dir := seedApp(t)
			path := filepath.Join(dir, "app/views/blog_posts", name)
			if err := os.WriteFile(path, []byte("package blog_posts\nfunc citations() int { return 0 }"), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := Scaffold(t.Context(), dir, "Citation", []string{"blog_post:references", "name:string"}, noRegistrations); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestChildOfMovedParent(t *testing.T) {
	dir := seedApp(t)
	files := seedSnapshot(t, dir)
	moved := "app/controllers/stories/blog_posts.go"
	authWrite(t, dir, "config/routes.go", strings.Replace(files["config/routes.go"], `Name: "blog_posts"`, `Name: "blog_posts", ControllerPackage: "stories"`, 1))
	authWrite(t, dir, moved, strings.Replace(files["app/controllers/blog_posts.go"], "package controllers", "package stories", 1))
	for _, target := range []string{
		groupFile("stories"), groupAliases("stories"),
		"app/controllers/stories/reviews.go", "app/controllers/reviews_test.go",
	} {
		authWrite(t, dir, target, "package stories\n")
		before := seedSnapshot(t, dir)
		if _, err := Scaffold(t.Context(), dir, "Review", []string{"blog_post:references", "text:text"}, noRegistrations); err == nil || !strings.Contains(err.Error(), target) || !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatalf("unowned scaffold target: %v", err)
		}
		if err := os.Remove(filepath.Join(dir, target)); err != nil {
			t.Fatal(err)
		}
	}
	// Even a leftover file at the old address must not receive the edit.
	if _, err := Scaffold(t.Context(), dir, "Review", []string{"blog_post:references", "text:text"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	after := seedSnapshot(t, dir)
	if !strings.Contains(after[moved], "blog_posts.Show(record, reviews)") || after["app/controllers/blog_posts.go"] != files["app/controllers/blog_posts.go"] {
		t.Fatalf("unexpected edit:\n%s", after[moved])
	}
	if !strings.HasPrefix(after["app/controllers/stories/reviews.go"], "package stories\n") ||
		!strings.HasPrefix(after["app/controllers/reviews_test.go"], "package controllers_test\n") ||
		after["app/controllers/reviews.go"] != "" || after["app/controllers/stories/reviews_test.go"] != "" {
		t.Fatal("expected a controller beside its parent and a full-app creation test")
	}
	test := after["app/controllers/reviews_test.go"]
	for _, want := range []string{"Keep this test here", "app/controllers/stories", "github.com/tramhq/tram/apptest", "example.com/forum/internal/router/stories"} {
		if !strings.Contains(test, want) {
			t.Errorf("creation test missing %q", want)
		}
	}
	routes, err := readRoutes([]byte(after["config/routes.go"]))
	if err != nil {
		t.Fatal(err)
	}
	child := routes[len(routes)-1]
	if child.Name != "reviews" || child.Under != "blog_posts" || child.ControllerPackage != "stories" {
		t.Fatalf("unexpected child route: %+v", child)
	}
}

func TestScaffoldNestedModule(t *testing.T) {
	for _, mod := range []string{
		"app/models/calendar/go.mod", "app/controllers/calendar/go.mod",
		"app/models/go.mod", "app/go.mod", "internal/router/calendar/go.mod", "db/migrate/go.mod",
	} {
		t.Run(mod, func(t *testing.T) {
			dir := seedApp(t)
			authWrite(t, dir, mod, "module example.com/legacy\n")
			before := seedSnapshot(t, dir)
			_, err := Scaffold(t.Context(), dir, "calendar.Event", []string{"title:string"}, unexpectedInspection(t))
			if err == nil || !strings.Contains(err.Error(), mod) || !maps.Equal(before, seedSnapshot(t, dir)) {
				t.Fatalf("expected %s to stop the scaffold before writes, got %v", mod, err)
			}
		})
	}

	dir := seedApp(t)
	authWrite(t, dir, "app/models/legacy/go.mod", "module example.com/legacy\n")
	if _, err := Scaffold(t.Context(), dir, "calendar.Event", []string{"title:string"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	const mod = "app/controllers/calendar/go.mod"
	before := seedSnapshot(t, dir)
	inspect := func(context.Context) ([]string, error) {
		before[mod] = "module example.com/other\n"
		authWrite(t, dir, mod, before[mod])
		return nil, nil
	}
	_, err := Scaffold(t.Context(), dir, "Guest", []string{"event:references", "name:string"}, inspect)
	if err == nil || !strings.Contains(err.Error(), mod) || !maps.Equal(before, seedSnapshot(t, dir)) {
		t.Fatalf("child scaffold crossed %s after inspection: %v", mod, err)
	}
}

func TestNamedScaffoldPackages(t *testing.T) {
	const controllers = "app/controllers/calendar/"
	const models = "app/models/calendar/"
	dir := seedApp(t)
	write := func(file, data string) { authWrite(t, dir, file, data) }
	write(controllers+"events.go", "package desk\nfunc unfinished(")
	write(controllers+"events_test.go", "package desk_test\n")
	write(controllers+"optional.go", "//go:build ignore\n\npackage main\n")
	write(controllers+"_draft.go", "package old\n")
	write(models+"event.go", "package calendar\n")
	write(models+"event_test.go", "package calendar_test\n")
	write("app/controllers/broken/broken.go", "package ")
	if _, err := Scaffold(t.Context(), dir, "calendar.Venue", []string{"title:string"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	code := seedSnapshot(t, dir)[controllers+"venues.go"]
	if !strings.HasPrefix(code, "package desk\n") || !strings.Contains(code, "calendar.Venues()") {
		t.Fatal(code)
	}
	for _, tc := range []struct{ file, want string }{
		{controllers + "other.go", "package desk"},
		{models + "other.go", "package calendar"},
	} {
		write(tc.file, "package other\n")
		before := seedSnapshot(t, dir)
		_, err := Scaffold(t.Context(), dir, "calendar.Room", []string{"title:string"}, unexpectedInspection(t))
		if err == nil || !strings.Contains(err.Error(), tc.file) || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("expected conflict with %s, got %v", tc.file, err)
		}
		if !maps.Equal(before, seedSnapshot(t, dir)) {
			t.Fatal("changed files despite conflicting packages")
		}
		if err := os.Remove(filepath.Join(dir, tc.file)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestChildUsesParentPackageClause(t *testing.T) {
	dir := seedApp(t)
	files := seedSnapshot(t, dir)
	authWrite(t, dir, "config/routes.go", strings.Replace(files["config/routes.go"], `Name: "blog_posts"`, `Name: "blog_posts", ControllerPackage: "controllers"`, 1))
	const parent = "app/controllers/controllers/blog_posts.go"
	authWrite(t, dir, parent, strings.Replace(files["app/controllers/blog_posts.go"], "package controllers", "package desk", 1))
	if _, err := Scaffold(t.Context(), dir, "BookingWindow", []string{"blog_post:references", "title:string"}, noRegistrations); err != nil {
		t.Fatal(err)
	}
	after := seedSnapshot(t, dir)
	if !strings.HasPrefix(after["app/controllers/controllers/booking-windows.go"], "package desk\n") ||
		!strings.HasPrefix(after["app/controllers/booking-windows_test.go"], "package controllers_test\n") {
		t.Fatal("lost the parent package or the Go-safe file names")
	}
}

func TestScaffoldMultipleReferences(t *testing.T) {
	dir := seedApp(t)
	before := seedSnapshot(t, dir)
	for _, tc := range []struct{ field, want string }{
		{"blog_post:references", "duplicate"},
		{strings.Repeat("x", 61) + ":references", "invalid reference column"},
		{"source:references", "t.References, run go tool tram db:migrate and write your queries in app/models"},
	} {
		_, err := Scaffold(t.Context(), dir, "Citation", []string{"blog_post:references", tc.field, "caption:string"}, unexpectedInspection(t))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("expected %s, got %v", tc.want, err)
		}
	}
	if !maps.Equal(before, seedSnapshot(t, dir)) {
		t.Fatal("changed the app before refusing a scaffold")
	}
}
