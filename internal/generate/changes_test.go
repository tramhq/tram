package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/schema"
	"github.com/tramhq/tram/route"
)

// Change the schema without changing the declaration. A new typed parameter
// is available to application code, but the HTTP binder cannot set it.
func TestNewColumnIsPrivate(t *testing.T) {
	dir := copyBlog(t)
	in, err := readInput(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	in.Tables["posts"] = append(in.Tables["posts"], schema.Column{Name: "private_note", Type: "text"})
	out := files{}
	if err := models(in, out); err != nil {
		t.Fatal(err)
	}
	if err := router(in, out); err != nil {
		t.Fatal(err)
	}
	model := out["app/models/post_gen.go"]
	// The new column is the last INSERT argument, after any existing fields.
	var last int
	for _, column := range in.Tables["posts"] {
		if column.Type == "text" || column.Type == "boolean" || column.Type == "integer" && !column.PrimaryKey {
			last++
		}
	}
	for _, want := range []string{
		"PrivateNote string", "&p.PrivateNote",
		`"private_note") VALUES (`, fmt.Sprintf("$%d) RETURNING", last),
	} {
		if !strings.Contains(model, want) {
			t.Fatalf("missing %s in %s", want, model)
		}
	}
	// ValidateText also ends with params.PrivateNote. Check the INSERT itself.
	_, insert, _ := strings.Cut(model, `INSERT INTO "posts"`)
	if !strings.Contains(insert, "params.PrivateNote)") {
		t.Fatalf("missing final INSERT argument in %s", model)
	}
	if strings.Contains(out["internal/router/router_gen.go"], "private_note") {
		t.Fatal("new column automatically bound")
	}
	for _, bad := range []string{"id", "post_id", "created_at", "updated_at", "unknown"} {
		if _, err := permittedFields(in, route.Resource{Name: "comments", Permit: []string{bad}}); err == nil {
			t.Errorf("allowed %q", bad)
		}
	}
}

func TestDifferentResources(t *testing.T) {
	in := input{
		Module: "example.org/forum",
		Routes: route.Map{
			{Name: "articles", Only: route.Index | route.Create},
			{Name: "notes", Under: "articles", Only: route.Index | route.Create, Permit: []string{"message"}},
		},
		Tables: map[string][]schema.Column{
			"articles": {{Name: "id", PrimaryKey: true, Type: "integer"}, {Name: "heading", Type: "text"}},
			"notes":    {{Name: "id", PrimaryKey: true, Type: "integer"}, {Name: "article_id", References: "articles", Type: "integer"}, {Name: "message", Type: "text"}},
		},
	}
	if _, err := permittedFields(in, route.Resource{Name: "sessions", Only: route.Create}); err == nil {
		t.Error("allowed model Create without a table")
	}
	// Only simple suffix-s plurals are supported.
	out := files{}
	for _, generate := range []generator{models, paths, router, adapter} {
		if err := generate(in, out); err != nil {
			t.Fatal(err)
		}
	}
	for file, want := range map[string]string{
		"app/models/article_gen.go":     "func Articles() ArticleQuery",
		"app/models/note_gen.go":        "func (p Article) Notes()",
		"routes/paths_gen.go":           "func ArticleNotesPath(articleID int64)",
		"internal/router/router_gen.go": "notes.Index(ctx, articleID)",
		"apptest/app_gen.go":            "example.org/forum/internal/router",
	} {
		if !strings.Contains(out[file], want) {
			t.Errorf("%s missing %s", file, want)
		}
	}
	if !strings.Contains(out["internal/router/router_gen.go"], "articles.Create(ctx, models.ArticleParams{") {
		t.Error("model Create without Permit must still receive typed params")
	}
	if strings.Contains(out["routes/paths_gen.go"], "func ArticlePath(") {
		t.Fatal("undeclared Show helper")
	}
}

func TestIncompleteModelAdvice(t *testing.T) {
	id := schema.Column{Name: "id", Type: "integer", PrimaryKey: true}
	_, err := describeModel("posts", []schema.Column{id})
	if !errors.Is(err, ErrNoWritableField) || !strings.Contains(err.Error(), "new migration") {
		t.Fatalf("expected a new migration for an ID-only table, got %v", err)
	}
	_, err = describeModel("posts", nil)
	if err == nil || !strings.Contains(err.Error(), "primary key id") || errors.Is(err, ErrNoWritableField) {
		t.Fatalf("expected a missing key error, got %v", err)
	}
}

func TestRejectUnsupportedSchema(t *testing.T) {
	for _, bad := range []string{
		`{}`,
		`null`,
		`{"../posts":[{"name":"body","type":"text"}]}`,
		`{"posts":[{"name":"id","type":"integer","primary_key":true},{"name":"body","type":"text","nullable":true}]}`,
		`{"posts":[{"name":"title","type":"text"},{"name":"title","type":"text"}]}`,
		`{"posts":[{"name":"post_id","references":"unknown"}]}`,
		`{"posts":[{"name":"id","type":"integer","primary_key":true},{"name":"title","type":"text"},{"name":"price","type":"float"}]}`,
	} {
		dir := copyBlog(t)
		if err := os.WriteFile(filepath.Join(dir, "db/schema.json"), []byte(bad), 0644); err != nil {
			t.Fatal(err)
		}
		if err := Run(t.Context(), dir); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestIntegerBindings(t *testing.T) {
	id := schema.Column{Name: "id", Type: "integer", PrimaryKey: true}
	in := input{
		Module: "example.org/shop",
		Routes: route.Map{
			{Name: "accounts", Only: route.Create, Permit: []string{"balance"}},
			{Name: "orders", Under: "accounts", Only: route.Create, Permit: []string{"orders", "title", "amount_cents"}},
		},
		Tables: map[string][]schema.Column{
			"accounts": {id, {Name: "balance", Type: "integer"}},
			"orders": {id,
				{Name: "account_id", Type: "integer", References: "accounts"},
				{Name: "title", Type: "text"},
				{Name: "amount_cents", Type: "integer"},
				{Name: "note", Type: "text", Default: "''"},
				{Name: "orders", Type: "integer", Default: "0"},
				{Name: "internal_count", Type: "integer"},
			},
		},
	}
	out := files{}
	for _, generate := range []generator{models, router} {
		if err := generate(in, out); err != nil {
			t.Fatal(err)
		}
	}
	account := out["app/models/account_gen.go"]
	if strings.Count(account, "Balance int64") != 2 || !strings.Contains(account, "params.Validate()") ||
		strings.Contains(account, "ValidateText") || !strings.Contains(account, "params.Balance)") {
		t.Errorf("integer-only model: %s", account)
	}
	order := out["app/models/order_gen.go"]
	for _, want := range []string{
		"AmountCents int64",
		"db.ValidateText(params.Title, params.Note)",
		"&o.AccountID, &o.Title, &o.AmountCents, &o.Note, &o.Orders, &o.InternalCount",
		"q.accountID, params.Title, params.AmountCents, params.Note, params.Orders, params.InternalCount",
	} {
		if !strings.Contains(order, want) {
			t.Errorf("missing %q in %s", want, order)
		}
	}
	binding := out["internal/router/router_gen.go"]
	for _, want := range []string{
		`formBalance, err := ctx.FormInt64(form, "balance", false)`,
		"Balance: formBalance,",
		`formOrders, err := ctx.FormInt64(form, "orders", true)`,
		`formAmountCents, err := ctx.FormInt64(form, "amount_cents", false)`,
		"orders.Create(ctx, accountID, models.OrderParams{",
		`Title: form.Get("title")`, "Orders: formOrders,", "AmountCents: formAmountCents,",
	} {
		if !strings.Contains(binding, want) {
			t.Errorf("missing %q in %s", want, binding)
		}
	}
	if strings.Contains(binding, "internal_count") || strings.Contains(binding, "InternalCount") || strings.Contains(binding, "Note:") {
		t.Errorf("bound a private field: %s", binding)
	}
}

func TestRejectIntegerColumns(t *testing.T) {
	for _, bad := range []schema.Column{
		{Name: "id", Type: "integer"},
		{Name: "i_d", Type: "integer"},
		{Name: "owner_id", Type: "integer"},
		{Name: "owner_i_d", Type: "integer"},
		{Name: "validate", Type: "integer"},
		{Name: "count_1", Type: "integer"},
		{Name: strings.Repeat("x", 64), Type: "integer"},
		{Name: "owner_id", Type: "integer", Default: "0"},
		{Name: "count", Type: "integer", Nullable: true},
		{Name: "count", Type: "integer", Default: "42"},
		{Name: "count", Type: "integer", Default: "'0'"},
		{Name: "count", Type: "integer", PrimaryKey: true},
	} {
		columns := []schema.Column{{Name: "id", Type: "integer", PrimaryKey: true}, {Name: "title", Type: "text"}, bad}
		if _, err := describeModel("orders", columns); err == nil {
			t.Errorf("allowed %+v", bad)
		}
		in := input{
			Tables: map[string][]schema.Column{"orders": {bad}},
			Routes: route.Map{{Name: "orders", Only: route.Create, Permit: []string{bad.Name}}},
		}
		if err := router(in, files{}); err == nil {
			t.Errorf("bound %+v", bad)
		}
	}
}

func TestSelectorConflicts(t *testing.T) {
	id := schema.Column{Name: "id", Type: "integer", PrimaryKey: true}
	tables := map[string][]schema.Column{
		"editors": {id, {Name: "posts", Type: "integer"}},
		"posts": {id, {Name: "editor_id", Type: "integer", References: "editors"},
			{Name: "id_count", Type: "text"}, {Name: "i_d_count", Type: "integer"}},
	}
	for range 10 {
		if err := validateTables(tables, nil); err == nil || !strings.Contains(err.Error(), "Posts") {
			t.Fatalf("expected association conflict first, got %v", err)
		}
	}
	tables["editors"][1].Name = "post_count"
	if err := validateTables(tables, nil); err == nil || !strings.Contains(err.Error(), "IDCount") {
		t.Fatalf("expected field conflict, got %v", err)
	}
	tables["posts"][3].Name = "word_count"
	if err := validateTables(tables, nil); err != nil {
		t.Fatal(err)
	}
}

func TestModelNameConflicts(t *testing.T) {
	id := schema.Column{Name: "id", Type: "integer", PrimaryKey: true}
	for _, tc := range []struct{ first, second, name string }{
		{"posts", "post_querys", "PostQuery"},
		{"posts", "postss", "Posts"},
		{"id_cards", "i_d_cards", "IDCard"},
	} {
		tables := map[string][]schema.Column{tc.first: {id}, tc.second: {id}}
		if err := validateTables(tables, nil); err == nil || !strings.Contains(err.Error(), "models."+tc.name) {
			t.Errorf("expected collision on %s, got %v", tc.name, err)
		}
	}
	// A child collection is a method, so models.PostParams is free for posts.
	tables := map[string][]schema.Column{
		"posts":       {id},
		"post_params": {id, {Name: "post_id", Type: "integer", References: "posts"}},
	}
	if err := validateTables(tables, nil); err != nil {
		t.Fatal(err)
	}
}

func TestConflictingModelDump(t *testing.T) {
	dir := copyBlog(t)
	in, err := readInput(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	in.Tables["post_params"] = in.Tables["posts"]
	data, err := json.Marshal(in.Tables)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "db/schema.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	for _, generate := range []func(context.Context, string) error{Check, Run} {
		err := generate(t.Context(), dir)
		if err == nil || !strings.Contains(err.Error(), "post_params and posts conflict on models.PostParams") {
			t.Errorf("expected conflicting declarations, got %v", err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "app/models/post_param_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("unexpected generated model: %v", err)
	}
}

func TestBooleanBindings(t *testing.T) {
	id := schema.Column{Name: "id", Type: "integer", PrimaryKey: true}
	in := input{
		Module: "example.org/forum",
		Routes: route.Map{
			{Name: "posts", Only: route.Create, Permit: []string{"title", "replies_closed"}},
			{Name: "votes", Under: "posts", Only: route.Create, Permit: []string{"approved"}},
			{Name: "settings", Form: true, Only: route.Create, Permit: []string{"approved"}},
		},
		Tables: map[string][]schema.Column{
			"posts": {id,
				{Name: "title", Type: "text"},
				{Name: "replies_closed", Type: "boolean", Default: "false"},
				{Name: "featured", Type: "boolean"},
			},
			"votes": {id,
				{Name: "post_id", Type: "integer", References: "posts"},
				{Name: "approved", Type: "boolean"},
			},
		},
	}
	out := files{}
	for _, generate := range []generator{models, router, adapter} {
		if err := generate(in, out); err != nil {
			t.Fatal(err)
		}
	}
	post := out["app/models/post_gen.go"]
	if strings.Count(post, "RepliesClosed bool") != 2 || !strings.Contains(post, "db.ValidateText(params.Title)") ||
		!strings.Contains(post, "&p.Title, &p.RepliesClosed, &p.Featured") ||
		!strings.Contains(post, "params.Title, params.RepliesClosed, params.Featured") {
		t.Errorf("mixed model: %s", post)
	}
	vote := out["app/models/vote_gen.go"]
	if strings.Count(vote, "Approved bool") != 2 || strings.Contains(vote, "ValidateText") ||
		!strings.Contains(vote, "q.postID, params.Approved") {
		t.Errorf("boolean-only model: %s", vote)
	}
	if !strings.Contains(out["apptest/app_gen.go"], "apptest.NewFixtureSet[models.Vote, models.VoteParams]") {
		t.Error("missing typed vote fixtures")
	}
	binding := out["internal/router/router_gen.go"]
	for _, want := range []string{
		`formRepliesClosed, err := ctx.FormBool(form, "replies_closed", true)`,
		"RepliesClosed: formRepliesClosed,",
		`formApproved, err := ctx.FormBool(form, "approved", false)`,
		"votes.Create(ctx, postID, models.VoteParams{",
		"Approved: formApproved,",
		`Approved: form.Get("approved")`,
	} {
		if !strings.Contains(binding, want) {
			t.Errorf("missing %q in %s", want, binding)
		}
	}
	if strings.Contains(binding, "featured") || strings.Contains(binding, "Featured") {
		t.Errorf("bound a private field: %s", binding)
	}
}

func TestMultipleReferences(t *testing.T) {
	id := schema.Column{Name: "id", Type: "integer", PrimaryKey: true}
	ref := func(name string) schema.Column {
		return schema.Column{Name: name + "_id", Type: "integer", References: name + "s"}
	}
	post, source := ref("post"), ref("source")
	for _, keys := range [][]schema.Column{{post, source}, {source, post}, {source, ref("editor"), post}} {
		cols := append([]schema.Column{id}, keys...)
		in := input{Tables: map[string][]schema.Column{"citations": cols}}
		out := files{}
		if err := models(in, out); err != nil {
			t.Fatal(err)
		}
		record := out["app/models/citation_gen.go"]
		if !strings.Contains(record, "readCitationProjection") || strings.Contains(record, "Query") || strings.Contains(record, "Params") {
			t.Fatalf("expected only a record and projection: %s", record)
		}
		for _, key := range keys {
			if !strings.Contains(record, exported(key.Name)+" int64") {
				t.Fatal("missing key", key.Name)
			}
		}
		if err := adapter(in, out); err != nil || strings.Contains(out["apptest/app_gen.go"], "models.Citation") {
			t.Fatal("unexpected fixture storage", err)
		}
		for _, permit := range [][]string{nil, {"post_id"}, {"source_id"}, {"caption"}} {
			r := route.Resource{Name: "citations", Only: route.Create, Permit: permit}
			if _, err := permittedFields(in, r); err == nil || !strings.Contains(err.Error(), "config/routes.go: citations.Create") || !strings.Contains(err.Error(), "Form: true") {
				t.Fatalf("expected form guidance for %v, got %v", permit, err)
			}
		}
	}
	for _, keys := range [][]schema.Column{{post, ref("citation")}, {ref("citation"), post}, {post, post}} {
		if _, err := describeModel("citations", append([]schema.Column{id}, keys...)); err == nil {
			t.Fatal("accepted invalid references", keys)
		}
	}
}

func TestMultipleReferenceNames(t *testing.T) {
	id := schema.Column{Name: "id", Type: "integer", PrimaryKey: true}
	tables := map[string][]schema.Column{
		"posts":     {id, {Name: "citations", Type: "text"}},
		"sources":   {id, {Name: "citations", Type: "text"}},
		"citations": {id, {Name: "post_id", Type: "integer", References: "posts"}, {Name: "source_id", Type: "integer", References: "sources"}},
		// No CitationQuery, CitationParams or Citations collection to collide with.
		"citation_querys": {id}, "citation_params": {id}, "citationss": {id},
	}
	if err := validateTables(tables, nil); err != nil {
		t.Fatal(err)
	}
	link := tables["citations"]
	tables["citations"] = append(link, schema.Column{Name: "source_i_d", Type: "text"})
	if err := validateTables(tables, nil); err == nil || !strings.Contains(err.Error(), "SourceID") {
		t.Fatalf("expected SourceID conflict, got %v", err)
	}
	delete(tables, "citations")
	tables["post_querys"] = link
	if err := validateTables(tables, nil); err == nil || !strings.Contains(err.Error(), "models.PostQuery") {
		t.Fatalf("expected PostQuery conflict, got %v", err)
	}
}
