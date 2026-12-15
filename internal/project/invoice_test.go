package project

import (
	"go/doc/comment"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tramhq/tram/internal/generate"
	"github.com/tramhq/tram/internal/testdb"
)

type workflow struct {
	dir       string
	run, tram func(...string) string
	read      func(string) string
	write     func(string, string)
}

func newWorkflow(t *testing.T, name string) workflow {
	t.Helper()
	return newWorkflowOn(t, name, testdb.URL(t))
}

func newWorkflowOn(t *testing.T, name, database string) workflow {
	t.Helper()
	parent := t.TempDir()
	if err := New(t.Context(), parent, name); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, name)
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "DATABASE_URL="+database)
		if args[len(args)-1] == "test" {
			cmd.Env = append(cmd.Env, "GOFLAGS="+os.Getenv("GOFLAGS")+" -v")
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, strings.ReplaceAll(string(out), database, "[database]"))
		}
		return string(out)
	}
	tram := func(args ...string) string {
		t.Helper()
		return run(append([]string{"tool", "tram"}, args...)...)
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}

	return workflow{dir, run, tram, read, write}
}

func TestInvoiceWorkflow(t *testing.T) {
	app := newWorkflow(t, "billing_app")
	run, tram, read, write := app.run, app.tram, app.read, app.write
	tram("generate", "scaffold", "Account", "name:string")
	tram("generate", "scaffold", "Invoice", "account:references", "amount_cents:integer", "status:string")
	const accountFixture = "apptest/account_fixtures.go"
	editedAccount := strings.Replace(read(accountFixture), "First Name", "Acme", 1)
	write(accountFixture, editedAccount)
	const fixture = "apptest/invoice_fixtures.go"
	edited := strings.Replace(read(fixture), `"first":`, `"credit": {AmountCents: -9007199254740993, Status: "credit"},
		"first":`, 1)
	write(fixture, edited)
	const controller = "app/controllers/invoices.go"
	original := read(controller)
	write(controller, original+"\nfunc unfinished(")
	tram("generate", "scaffold", "Score", "points:integer")
	tram("generate", "scaffold", "Memo", "title:string", "body:text", "rank:integer", "label:string")
	// Give the account its first page before adding a second collection.
	// The page query below and the invoice controller are still unfinished.
	const show = "app/views/accounts/show.html"
	const accounts = "app/controllers/accounts.go"
	write("app/models/page.go", "package models\n\ntype InvoicePage struct { Items []Invoice }\n")
	write(accounts, strings.Replace(read(accounts), "invoices, err := record.Invoices().All(ctx)",
		"items, _, err := record.Invoices().Page(ctx, 0)\n\tinvoices := models.InvoicePage{Items: items}", 1))
	page := strings.Replace(read(show), "invoices []models.Invoice", "invoices models.InvoicePage", 1)
	write(show, strings.Replace(page, "invoiceList(record, invoices)", "invoiceList(record, invoices.Items)", 1))
	tram("generate", "scaffold", "Payment", "account:references", "amount_cents:integer")
	if !strings.HasPrefix(read(show), "{{ view Show(record models.Account, invoices models.InvoicePage, payments []models.Payment) }}") {
		t.Fatal("expected payments alongside the invoice page")
	}
	// Extend the scaffold while the controller is still broken.
	write("db/migrate/add_recurring.go", `package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration("add_recurring", func(m *db.Migrator) error {
		return m.AddBoolean("invoices", "recurring")
	})
}
`)
	const routes = "config/routes.go"
	write(routes, strings.Replace(read(routes), `"amount_cents", "status"`, `"amount_cents", "recurring", "status"`, 1))
	tram("db:migrate")
	if read(controller) != original+"\nfunc unfinished(" {
		t.Fatal("migration lost an unfinished controller edit")
	}
	const collect = "github.com/tramhq/tram/db.Collect"
	if !strings.Contains(read("README.md"), "`go doc "+collect+"`") {
		t.Fatal("missing invoice paging instructions in the starter README.md")
	}
	write("app/models/invoice_page.go", collectExample(t, run("doc", "-src", collect)))
	write(controller, original)
	write("app/controllers/billing_test.go", billingTests)
	out := tram("test")
	for _, name := range []string{"TestCreateInvoice", "TestCreatePayment", "TestCreateScore", "TestAmounts", "TestInvoicePage", "TestRecurringInvoice", "TestRequiredAmount", "TestCorrectAccount", "TestCorrectInvoice", "TestCorrectMemo", "TestMalformedText"} {
		if !strings.Contains(out, "--- PASS: "+name+" (") {
			t.Errorf("%s did not pass in the generated app", name)
		}
	}
	if read(fixture) != edited {
		t.Error("regeneration replaced the credit fixture")
	}

	tram("generate", "auth")
	run("get", "./cmd/migrate")
	tram("db:migrate")
	if read(accountFixture) != editedAccount || read(fixture) != edited {
		t.Fatal("adding sign-in replaced a billing fixture")
	}
	write("app/controllers/login_invoice_test.go", loginInvoiceTest)
	if !strings.Contains(tram("test"), "--- PASS: TestSignedInInvoices (") {
		t.Fatal("TestSignedInInvoices did not pass in the generated app")
	}
}

// Read the Go source of the pinned example without relying on terminal formatting.
func collectExample(t *testing.T, source string) string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "collect.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range file.Comments {
		for _, block := range new(comment.Parser).Parse(group.Text()).Content {
			if code, ok := block.(*comment.Code); ok && strings.HasPrefix(code.Text, "package models\n") {
				return code.Text
			}
		}
	}
	t.Fatal("missing invoice page example in db.Collect")
	return ""
}

func TestAccountAfterAuth(t *testing.T) {
	parent := t.TempDir()
	if err := New(t.Context(), parent, "billing_app"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "billing_app")
	if _, err := generate.Auth(t.Context(), dir, false); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "tool", "tram", "generate", "scaffold", "Account", "name:string")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("scaffold after auth: %v\n%s", err, out)
	}
}

const loginInvoiceTest = `package controllers_test

import (
	"testing"

	"example.com/billing_app/app/models"
	"example.com/billing_app/apptest"
	"example.com/billing_app/routes"
	"github.com/tramhq/tram/auth"
)

func TestSignedInInvoices(t *testing.T) {
	s := apptest.New(t)
	var account models.Account = s.Fixtures().Account("first")
	credit := s.Fixtures().Invoice("credit")
	if account.Name != "Acme" || credit.AccountID != account.ID {
		t.Fatal("expected Acme's credit")
	}

	var login auth.Account = s.LoginAccount("first")
	s.As(login).Get(routes.SessionsPath()).AssertContains(login.Email)
	s.Get(routes.AccountInvoicesPath(account.ID)).AssertContains("-9007199254740993")
}
`

const billingTests = `package controllers_test

import (
	"context"
	"database/sql"
	"math"
	"strconv"
	"strings"
	"testing"

	"example.com/billing_app/app/models"
	"example.com/billing_app/apptest"
	"example.com/billing_app/routes"
	"github.com/tramhq/tram/db"
)

func TestCorrectAccount(t *testing.T) {
	s := apptest.New(t)
	res := s.Post(routes.AccountsPath(), apptest.Form{"name":"   "}).AssertStatus(422)
	res.AssertHeader("Cache-Control", "no-store")
	res.AssertContains("Name is required.")
	res.AssertContains("name=\"name\" value=\"   \"")
	res.AssertContains("autocomplete=\"off\"")
	saved := s.Post(routes.AccountsPath(), apptest.Form{"name":"Acme"})
	account := apptest.Last(s, models.Accounts())
	saved.AssertRedirect(routes.AccountPath(account.ID))
	saved.AssertStatus(303).AssertNotContains("bad-amount")
}

func TestCorrectInvoice(t *testing.T) {
	s := apptest.New(t)
	account := s.Fixtures().Account("first")
	path := routes.AccountInvoicesPath(account.ID)
	res := s.Post(path+"?amount_cents=12", apptest.Form{
		"amount_cents":"+0009007199254740993", "status":"   ", "account_id":"987654321", "password":"not-a-field",
	}).AssertStatus(422)
	res.AssertHeader("Cache-Control", "no-store")
	res.AssertContains("Status is required.")
	res.AssertContains("name=\"amount_cents\" value=\"&#43;0009007199254740993\"")
	res.AssertContains("name=\"status\" value=\"   \"")
	res.AssertNotContains("987654321")
	res.AssertNotContains("not-a-field")
	for _, page := range []string{path, routes.AccountPath(account.ID)} {
		fresh := s.Get(page).AssertStatus(200)
		fresh.AssertHeader("Cache-Control", "no-store")
		fresh.AssertContains("autocomplete=\"off\"")
		fresh.AssertNotContains("9007199254740993")
	}
}

func TestCorrectMemo(t *testing.T) {
	s := apptest.New(t)
	res := s.Post("/memos", apptest.Form{
		"title":"\"><script>", "body":"\n</textarea><script>", "rank":"-0000", "label":" ",
	}).AssertStatus(422)
	res.AssertContains("Label is required.")
	res.AssertContains("value=\"&#34;&gt;&lt;script&gt;\"")
	res.AssertContains("\n\n&lt;/textarea&gt;&lt;script&gt;</textarea>")
	res.AssertContains("value=\"-0000\"")
	res.AssertNotContains("<script>")
}

func TestMalformedText(t *testing.T) {
	s := apptest.New(t)
	account := s.Fixtures().Account("first")
	for _, body := range []string{"private\x00", "private\xff"} {
		memo := s.Post("/memos", apptest.Form{
			"title":" ", "body":body, "rank":"-73012", "label":"private",
		}).AssertStatus(422)
		memo.AssertNotContains("private")
		memo.AssertNotContains("-73012")
		invoice := s.Post(routes.AccountInvoicesPath(account.ID), apptest.Form{
			"status":body, "amount_cents":"-73012",
		}).AssertStatus(422)
		invoice.AssertContains("<turbo-frame id=\"invoices\"")
		invoice.AssertContains("Text must be valid UTF-8")
		invoice.AssertNotContains("private")
		invoice.AssertNotContains("-73012")
	}
}

func TestAmounts(t *testing.T) {
	s := apptest.New(t)
	account := s.Fixtures().Account("first")
	credit := s.Fixtures().Invoice("credit")
	if credit.AccountID != account.ID || credit.AmountCents != -9007199254740993 {
		t.Fatal("credit fixture lost its amount or account")
	}
	other, err := models.Accounts().Create(s, models.AccountParams{Name:"Other"})
	if err != nil {
		t.Fatal(err)
	}
	path := routes.AccountInvoicesPath(account.ID)
	s.Post(path, apptest.Form{"amount_cents":"42", "status":" "}).AssertStatus(422)
	for _, amount := range []int64{math.MinInt64, 0, 9007199254740993, math.MaxInt64} {
		value := strconv.FormatInt(amount, 10)
		s.Post(path+"?amount_cents=7", apptest.Form{
			"account_id":strconv.FormatInt(other.ID, 10), "amount_cents":value, "status":"sent",
		}).AssertRedirect(routes.AccountPath(account.ID))
		got := apptest.Last(s, account.Invoices())
		if got.AccountID != account.ID || got.AmountCents != amount || got.Status != "sent" {
			t.Fatalf("wrong invoice for %s", value)
		}
		s.Get(path).AssertContains("<p>"+value+"</p>")
	}
	s.Get(routes.AccountPath(other.ID)).AssertNotContains("sent")
	s.Get(routes.AccountPath(account.ID)).AssertContains("-9007199254740993")

	const points = "-9007199254740993"
	res := s.Post("/scores", apptest.Form{"points":points})
	score := apptest.Last(s, models.Scores())
	res.AssertRedirect(routes.ScorePath(score.ID))
	scores := s.Get("/scores").AssertStatus(200)
	scores.AssertHeader("Cache-Control", "no-store")
	scores.AssertContains(points)
	s.Get(routes.ScorePath(score.ID)).AssertContains("<title>"+points+"</title>")
}

// A page can look right even when its query loads every invoice.
type invoiceRead struct {
	context.Context
	db.Executor
	query string
}

func (r *invoiceRead) DB() db.Executor { return r }

func (r *invoiceRead) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	r.query = query
	return r.Executor.QueryContext(ctx, query, args...)
}

func TestInvoicePage(t *testing.T) {
	s := apptest.NewWithSQLCounts(t)
	account := s.Fixtures().Account("first")
	other, err := models.Accounts().Create(s, models.AccountParams{Name: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	save := func(owner models.Account, amount int64) models.Invoice {
		t.Helper()
		row, err := owner.Invoices().Create(s, models.InvoiceParams{AmountCents: amount, Status: "draft", Recurring: true})
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	check := func(owner models.Account, before, wantOlder int64, want []models.Invoice) int64 {
		t.Helper()
		read := &invoiceRead{Context: s, Executor: s.DB()}
		var items []models.Invoice
		var older int64
		var err error
		calls := s.CountSQLCalls(func() {
			items, older, err = owner.Invoices().Page(read, before)
		})
		if err != nil {
			t.Fatal(err)
		}
		if calls != 1 || !strings.HasPrefix(read.query, "SELECT ") || !strings.HasSuffix(read.query, " LIMIT 21") {
			t.Fatalf("want one SELECT ending in LIMIT 21, got %d SQL calls and query %q", calls, read.query)
		}
		if len(items) != len(want) || older != wantOlder {
			t.Fatalf("account %d before %d got count %d and older %d, want count %d and older %d",
				owner.ID, before, len(items), older, len(want), wantOlder)
		}
		for i, item := range items {
			expected := want[len(want)-1-i]
			if item.ID != expected.ID || item.AccountID != owner.ID {
				t.Fatalf("before %d row %d got invoice %d for account %d, want invoice %d for account %d",
					before, i, item.ID, item.AccountID, expected.ID, owner.ID)
			}
			if item.AmountCents != expected.AmountCents || !item.Recurring {
				t.Fatalf("invoice %d got %d cents and recurring %t, want %d cents and true",
					item.ID, item.AmountCents, item.Recurring, expected.AmountCents)
			}
		}
		return older
	}

	var saved, others []models.Invoice
	for i := range 20 {
		saved = append(saved, save(account, int64(1000+i)))
		if i == 0 || i == 10 {
			others = append(others, save(other, int64(5000+i)))
		}
	}
	check(account, 0, 0, saved)
	check(other, 0, 0, others)
	saved = append(saved, save(account, 1020))
	older := check(account, 0, saved[1].ID, saved[1:])

	path := routes.AccountPath(account.ID)
	s.Post(routes.AccountPaymentsPath(account.ID), apptest.Form{"amount_cents":"7300"}).AssertRedirect(path)
	page := s.Get(path)
	page.AssertContains("<p>7300</p>")
	page.AssertContains("<p>1020</p>")
	page.AssertContains("<p>1001</p>")
	page.AssertNotContains("<p>1000</p>")
	s.Get(routes.AccountInvoicesPath(account.ID)).AssertContains("<p>1000</p>")

	save(account, 1021)
	check(account, older, 0, saved[:1])
}

func TestRecurringInvoice(t *testing.T) {
	s := apptest.New(t)
	account := s.Fixtures().Account("first")
	path := routes.AccountInvoicesPath(account.ID)
	s.Post(path, apptest.Form{"amount_cents":"-42", "status":"credit", "recurring":"true"}).AssertRedirect(routes.AccountPath(account.ID))
	s.Post(path+"?recurring=true", apptest.Form{"amount_cents":"81", "status":"sent"}).AssertRedirect(routes.AccountPath(account.ID))
	s.Post(path, apptest.Form{"amount_cents":"10", "status":"draft", "recurring":[]string{"true", "false"}}).AssertStatus(400)

	got, err := account.Invoices().All(s)
	if err != nil || len(got) != 2 {
		t.Fatalf("expected two invoices, got %v, %v", got, err)
	}
	if !got[0].Recurring || got[0].AmountCents != -42 || got[0].Status != "credit" ||
		got[1].Recurring || got[1].AmountCents != 81 || got[1].Status != "sent" {
		t.Fatalf("wrong invoices: %+v", got)
	}
}

func TestRequiredAmount(t *testing.T) {
	s := apptest.New(t)
	account := s.Fixtures().Account("first")
	path := routes.AccountInvoicesPath(account.ID)
	for _, form := range []apptest.Form{
		{"status":"draft"},
		{"status":"draft", "amount_cents":""},
		{"status":"draft", "amount_cents":[]string{"1", "2"}},
		{"status":"draft", "amount_cents":[]string{"1", "1"}},
		{"status":"draft", "amount_cents":"bad-amount"},
		{"status":"draft", "amount_cents":"1.2"},
		{"status":"draft", "amount_cents":"9223372036854775808"},
	} {
		s.Post(path, form).AssertStatus(400).AssertNotContains("bad-amount")
	}
	s.Post(path+"?amount_cents=1", apptest.Form{"status":"draft"}).AssertStatus(400).AssertNotContains("bad-amount")
	s.Get(path).AssertNotContains("draft")

	saved := s.Post(path, apptest.Form{"status":"draft", "amount_cents":"+4900"})
	saved.AssertRedirect(routes.AccountPath(account.ID))
	saved.AssertStatus(303).AssertNotContains("bad-amount")
	if got := apptest.Last(s, account.Invoices()); got.AmountCents != 4900 {
		t.Fatalf("saved %d cents, want 4900", got.AmountCents)
	}
}
`
