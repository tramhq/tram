package db

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"

	dumpformat "github.com/tramhq/tram/internal/schema"
)

func TestIntegerMigration(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	create := migration{"01", func(m *Migrator) error {
		return m.CreateTable("invoices", func(t *Table) {
			t.Integer("amount_cents").Null(false)
		})
	}}
	if err := apply(ctx, database, []migration{create}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, "INSERT INTO invoices DEFAULT VALUES"); err == nil {
		t.Fatal("missing required amount accepted")
	}
	const oldInsert = "INSERT INTO invoices (amount_cents) VALUES ($1)"
	if _, err := database.ExecContext(ctx, oldInsert, int64(math.MinInt64)); err != nil {
		t.Fatal(err)
	}
	add := migration{"02", func(m *Migrator) error { return m.AddInteger("invoices", "tax_cents") }}
	for range 2 {
		if err := apply(ctx, database, []migration{create, add}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.ExecContext(ctx, oldInsert, int64(math.MaxInt64)); err != nil {
		t.Fatal(err)
	}
	for _, amount := range []int64{math.MinInt64, math.MaxInt64} {
		var tax int64
		err := database.QueryRowContext(ctx, "SELECT tax_cents FROM invoices WHERE amount_cents = $1", amount).Scan(&tax)
		if err != nil || tax != 0 {
			t.Fatalf("invoice %d: expected zero tax, got %d, %v", amount, tax, err)
		}
		err = database.QueryRowContext(ctx, "UPDATE invoices SET tax_cents = $1 WHERE amount_cents = $1 RETURNING tax_cents", amount).Scan(&tax)
		if err != nil || tax != amount {
			t.Fatalf("tax %d came back as %d, %v", amount, tax, err)
		}
	}

	want := []dumpformat.Column{
		{Name: "id", Type: "integer", PrimaryKey: true},
		{Name: "amount_cents", Type: "integer"},
		{Name: "tax_cents", Type: "integer", Default: "0"},
	}
	if got := invoiceColumns(t, database); !slices.Equal(got, want) {
		t.Fatalf("unexpected integer columns: %+v", got)
	}
}

func invoiceColumns(t *testing.T, database *Database) []dumpformat.Column {
	t.Helper()
	data, err := schema(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]dumpformat.Column
	if err := json.Unmarshal(data, &tables); err != nil {
		t.Fatal(err)
	}
	return tables["invoices"]
}

func TestIntegerKeyAndDefaultMetadata(t *testing.T) {
	t.Parallel()
	database := isolated(t)
	runSQL(t, database,
		"CREATE TABLE accounts (id INTEGER PRIMARY KEY)",
		"CREATE TABLE invoices (id INTEGER PRIMARY KEY, account_id INTEGER NOT NULL REFERENCES accounts(id), amount_cents BIGINT DEFAULT 10)")
	want := []dumpformat.Column{
		{Name: "id", Type: "integer", PrimaryKey: true},
		{Name: "account_id", Type: "integer", References: "accounts"},
		{Name: "amount_cents", Type: "integer", Nullable: true, Default: "10"},
	}
	if got := invoiceColumns(t, database); !slices.Equal(got, want) {
		t.Fatalf("unexpected integer columns: %+v", got)
	}
}

func TestInvalidIntegerNames(t *testing.T) {
	for _, name := range []string{"", "bad name", "name\"", strings.Repeat("x", 64)} {
		m := new(Migrator)
		if m.AddInteger(name, "amount") == nil || m.AddInteger("invoices", name) == nil {
			t.Errorf("accepted invalid identifier %q", name)
		}
	}
}

func TestIntegerWidth(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	runSQL(t, database, "CREATE TABLE invoices (amount_cents INTEGER NOT NULL)")
	data, err := schema(ctx, database)
	if database.IsPostgres() {
		if err == nil || !strings.Contains(err.Error(), "invoices.amount_cents") {
			t.Fatalf("expected error for narrow PostgreSQL integer, got %s, %v", data, err)
		}
	} else if err != nil || !strings.Contains(string(data), `"type": "integer"`) {
		t.Fatalf("expected SQLite integer, got %s, %v", data, err)
	}
}

func TestIntegerMigrationRetry(t *testing.T) {
	t.Parallel()
	ctx, database := t.Context(), isolated(t)
	accounts := migration{"01", func(m *Migrator) error {
		return m.CreateTable("accounts", func(*Table) {})
	}}
	if err := apply(ctx, database, []migration{accounts}); err != nil {
		t.Fatal(err)
	}
	reject := func(step migration, reason string) {
		t.Helper()
		if err := apply(ctx, database, []migration{step}); err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("expected %q, got %v", reason, err)
		}
		var recorded bool
		err := database.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM tram_migrations WHERE version = $1)", step.version).Scan(&recorded)
		if err != nil || recorded {
			t.Fatalf("version %s recorded after rejection: %v, %v", step.version, recorded, err)
		}
	}
	create := func(define func(*Table)) migration {
		return migration{"02", func(m *Migrator) error { return m.CreateTable("invoices", define) }}
	}
	badNames := []string{"editor_id", "i_d", "owner_i_d", "validate", "tax__cents", "tax_1", "tax_"}
	for _, name := range badNames {
		reject(create(func(t *Table) { t.Integer(name).Null(false) }), name)
	}
	reject(create(func(t *Table) { t.Integer("amount_cents") }), "Null(false)")
	reject(create(func(t *Table) { t.Integer("amount_cents").Null(true) }), "Null(false)")
	step := create(func(t *Table) {
		t.References("account").Null(false).ForeignKey(true)
		t.Integer("amount_cents").Null(false)
	})
	if err := apply(ctx, database, []migration{step}); err != nil {
		t.Fatal(err)
	}

	add := func(name string) migration {
		return migration{"03", func(m *Migrator) error { return m.AddInteger("invoices", name) }}
	}
	for _, name := range badNames {
		reject(add(name), name)
	}
	if err := apply(ctx, database, []migration{add("tax_cents")}); err != nil {
		t.Fatal(err)
	}
	want := []dumpformat.Column{
		{Name: "id", Type: "integer", PrimaryKey: true},
		{Name: "account_id", Type: "integer", References: "accounts"},
		{Name: "amount_cents", Type: "integer"},
		{Name: "tax_cents", Type: "integer", Default: "0"},
	}
	if got := invoiceColumns(t, database); !slices.Equal(got, want) {
		t.Fatalf("unexpected columns after retry: %+v", got)
	}
}

func TestIntegerRulesLeaveReferencesAlone(t *testing.T) {
	t.Parallel()
	database := isolated(t)
	step := migration{"01", func(m *Migrator) error {
		return m.CreateTable("invoices", func(t *Table) {
			t.References("account")
			t.References("owner").Null(false)
		})
	}}
	if err := apply(t.Context(), database, []migration{step}); err != nil {
		t.Fatal(err)
	}
	want := []dumpformat.Column{
		{Name: "id", Type: "integer", PrimaryKey: true},
		{Name: "account_id", Type: "integer", Nullable: true},
		{Name: "owner_id", Type: "integer"},
	}
	if got := invoiceColumns(t, database); !slices.Equal(got, want) {
		t.Fatalf("unexpected reference columns: %+v", got)
	}
}
