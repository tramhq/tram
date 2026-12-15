package project

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tramhq/tram/internal/testdb"
)

// Use names outside the benchmark. The first field named order exercises
// SQL quoting and Item must not collide with the local items variable.
func TestScaffoldWorkflow(t *testing.T) {
	parent := t.TempDir()
	if err := New(t.Context(), parent, "shop"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "shop")
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	write := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	database := testdb.URL(t)
	run := func(args ...string) ([]byte, error) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "DATABASE_URL="+database)
		return cmd.CombinedOutput()
	}
	build := func(args ...string) {
		t.Helper()
		if out, err := run(args...); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
	build("tool", "tram", "generate", "scaffold", "Customer", "order:string", "details:text")
	const customer = "apptest/customer_fixtures.go"
	const item = "apptest/item_fixtures.go"
	write(customer, bytes.Replace(read(customer), []byte("First Order"), []byte("Custom order"), 1))
	const page = "app/views/customers/show.html"
	const ctrl = "app/controllers/customers.go"
	const custom = "<footer>A user edit</footer>\n"
	write(page, append(read(page), custom...))
	write(ctrl, append([]byte("// Our customer controller.\n"), read(ctrl)...))
	// Don't migrate first. Neither the new models nor a working app exist.
	write("app/controllers/unfinished.go", []byte("package controllers\nfunc unfinished("))
	build("tool", "tram", "generate", "scaffold", "Item", "customer:references", "label:string")
	// The parent also uses routes for links and models for its typed arguments.
	build("tool", "tram", "generate", "scaffold", "Route", "customer:references", "label:string")
	build("tool", "tram", "generate", "scaffold", "Model", "customer:references", "label:string")
	if !bytes.Contains(read(page), []byte(custom)) || !bytes.HasPrefix(read(ctrl), []byte("// Our customer controller.")) {
		t.Fatal("lost hand-written edits")
	}
	// Both model names fit, but the conventional index name exceeds 63 bytes.
	build("tool", "tram", "generate", "scaffold", "InternationalShippingCustomer", "name:string")
	build("tool", "tram", "generate", "scaffold", "WarehouseDeliveryConfirmation", "international_shipping_customer:references", "description:string")
	files := map[string][]byte{}
	migrations, err := os.ReadDir(filepath.Join(dir, "db/migrate"))
	if err != nil {
		t.Fatal(err)
	}
	for _, migration := range migrations {
		name := filepath.Join("db/migrate", migration.Name())
		files[name] = read(name)
	}
	for _, name := range []string{
		customer, item, page, ctrl, "config/routes.go", "app/models/customer.go", "app/controllers/items_test.go",
		"app/views/customers/item_list.go", "app/views/items/input.go", "app/views/items/list.html",
	} {
		files[name] = read(name)
	}
	// Even a syntax error in the fixture definitions must not block migration.
	write(item, append(read(item), "func unfinished("...))
	build("tool", "tram", "db:migrate")
	if !bytes.HasSuffix(read(item), []byte("func unfinished(")) {
		t.Fatal("migration replaced a broken fixture")
	}
	write(item, files[item])
	if err := os.Remove(filepath.Join(dir, "app/controllers/unfinished.go")); err != nil {
		t.Fatal(err)
	}
	write("apptest/fixtures_test.go", []byte(`package apptest
import (
	"testing"

	"github.com/tramhq/tram/apptest"
)

func TestNestedIndexes(t *testing.T) {
	database := apptest.NewDatabase(t)
	query := "SELECT group_concat(c.name, ',' ORDER BY c.seqno) FROM pragma_index_list($1) i JOIN pragma_index_info(i.name) c WHERE i.name = $2"
	if database.IsPostgres() {
		query = "SELECT string_agg(a.attname, ',' ORDER BY k.ord) FROM pg_index i " +
			"CROSS JOIN unnest(i.indkey) WITH ORDINALITY k(num, ord) " +
			"JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.num " +
			"WHERE i.indrelid = $1::regclass AND i.indexrelid = $2::regclass"
	}
	for _, tc := range []struct{ table, index, columns string }{
		{"items", "index_items_on_customer_id_and_id", "customer_id,id"},
		{"warehouse_delivery_confirmations", "index_warehouse_delivery_confirmations_902cf218d982d146", "international_shipping_customer_id,id"},
	} {
		var got string
		if err := database.QueryRowContext(t.Context(), query, tc.table, tc.index).Scan(&got); err != nil || got != tc.columns {
			t.Errorf("index %s: want %s, got %q: %v", tc.index, tc.columns, got, err)
		}
	}
}

func TestItem(t *testing.T) {
	s := New(t)
	item := s.Fixtures().Item("first")
	parent := s.Fixtures().Customer("first")
	if item.CustomerID != parent.ID || parent.Order != "Custom order" || item.Published() == "" {
		t.Fatalf("bad fixtures: %+v, %+v", parent, item)
	}
}
`))
	build("tool", "tram", "test")
	build("build", "-o", filepath.Join(parent, "shop.exe"), ".")
	for name, original := range files {
		if !bytes.Equal(read(name), original) {
			t.Errorf("regeneration modified %s", name)
		}
	}

	// Change only the public URLs after migration. Keep the original
	// controllers, path helper names, model associations and scaffold tests.
	const routes = "config/routes.go"
	customRoutes := bytes.Replace(files[routes], []byte(`Name: "customers"`), []byte(`Name: "customers", Segment: "clients"`), 1)
	write(routes, bytes.Replace(customRoutes, []byte(`Name: "items"`), []byte(`Name: "items", Segment: "orders"`), 1))
	build("tool", "tram", "generate")
	write("app/controllers/segments_test.go", []byte(`package controllers_test

import (
	"strconv"
	"testing"

	"example.com/shop/app/models"
	"example.com/shop/apptest"
	"example.com/shop/routes"
)

func TestPublicURLs(t *testing.T) {
	s := apptest.New(t)
	s.Get("/").AssertRedirect("/clients")
	s.Get(routes.CustomersPath()).AssertContains("action=\"/clients\"")
	res := s.Post("/clients", apptest.Form{"order": "First", "details": "Delivery"})
	customer := apptest.Last(s, models.Customers())
	id := strconv.FormatInt(customer.ID, 10)
	member := "/clients/" + id
	res.AssertRedirect(member)
	s.Get(routes.CustomerPath(customer.ID)).AssertContains("action=\"" + member + "/orders\"")
	s.Post(member+"/orders", apptest.Form{"label": "Parcel"}).AssertRedirect(member)
	s.Get(routes.CustomerItemsPath(customer.ID)).AssertContains("Parcel")
	s.Get("/customers").AssertStatus(404)
	s.Get("/customers/" + id).AssertStatus(404)
	s.Get("/customers/" + id + "/items").AssertStatus(404)
	s.Get(member + "/items").AssertStatus(404)
	s.Post("/customers", nil).AssertStatus(404)
	s.Post(member + "/items", nil).AssertStatus(404)

	// Maintenance clears both tables. A saved link must stay gone.
	item := apptest.Last(s, customer.Items())
	for _, statement := range []string{"DELETE FROM items", "DELETE FROM customers"} {
		if _, err := s.DB().ExecContext(s, statement); err != nil {
			t.Fatal(err)
		}
	}
	s.Get(member).AssertStatus(404)
	res = s.Post("/clients", apptest.Form{"order": "Second", "details": "Pickup"})
	next := apptest.Last(s, models.Customers())
	path := routes.CustomerPath(next.ID)
	res.AssertRedirect(path)
	s.Get(path).AssertContains("Second")
	s.Post(member+"/orders", apptest.Form{"label": "Old tab"}).AssertStatus(404)
	if orders, err := next.Items().All(s); err != nil || len(orders) != 0 {
		t.Fatalf("orders after submitting the old form: %v, %v", orders, err)
	}
	s.Get(member).AssertStatus(404)
	s.Post(path+"/orders", apptest.Form{"label": "Envelope"}).AssertRedirect(path)
	if got := apptest.Last(s, next.Items()).ID; got <= item.ID {
		t.Fatalf("new item got ID %d after clearing through %d", got, item.ID)
	}
}
`))
	build("test", "-count=1", "./app/controllers")

	// Failure messages must identify the fixture and point to the test,
	// including when Create rejects an app author's sample values.
	write(item, bytes.Replace(read(item), []byte("First Label"), nil, 1))
	write("apptest/fixtures_test.go", []byte(`package apptest
import "testing"

func TestUnknown(t *testing.T) {
	New(t).Fixtures().Item("missing")
}

func TestInvalid(t *testing.T) {
	New(t).Fixtures().Item("first")
}
`))
	out, err := run("test", "-count=1", "./apptest")
	if err == nil || !bytes.Contains(out, []byte(`fixtures_test.go:5: unknown models.Item fixture "missing"`)) ||
		!bytes.Contains(out, []byte(`fixtures_test.go:9: create models.Item fixture "first": Label is required.`)) {
		t.Fatalf("wrong fixture failures: %v\n%s", err, out)
	}

	// An ordinary test must stop at a pending migration that would fail
	// at deployment, even when no request uses the new table yet.
	write("db/migrate/create_drafts.go", []byte(`package migrate
import "github.com/tramhq/tram/db"

func init() {
	db.Migration("create_drafts", func(m *db.Migrator) error {
		return m.CreateTable("drafts", func(t *db.Table) { t.String("title") })
	})
}
`))
	out, err = run("test", "-count=1", "./app/controllers", "-run", "^TestCreateCustomer$")
	if err == nil || !bytes.Contains(out, []byte("migration create_drafts: drafts.title: nullable columns")) {
		t.Fatalf("expected pending migration failure, got %v\n%s", err, out)
	}
}
