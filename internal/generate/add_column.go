package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"strings"
	"time"

	"github.com/tramhq/tram/internal/schema"
)

// AddColumn seeds one editable migration. Check the dump before building
// and initializing the app's migration package to read its registrations.
func AddColumn(ctx context.Context, dir, table, field string, registered func(context.Context) ([]string, error)) (string, error) {
	name, kind, _ := strings.Cut(field, ":")
	if !schema.ValidTableName(table) || !schema.ValidColumnName(name) {
		return "", fmt.Errorf("expected a table and field like posts reading_minutes:integer")
	}
	if exported(name) == "Published" {
		return "", fmt.Errorf("published conflicts with the scaffold's Published method, choose another name or write the migration by hand if the method is absent")
	}
	var method string
	switch kind {
	case "string", "text":
		kind, method = "text", "AddString"
	case "integer", "boolean":
		method = "Add" + exported(kind)
	default:
		return "", fmt.Errorf("unsupported field %q, use string, text, integer or boolean", field)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	plan := newSeedPlan(root)
	dump, err := plan.read("db/schema.json")
	if err != nil {
		return "", fmt.Errorf("check the development database and run go tool tram db:migrate to refresh db/schema.json: %w", err)
	}
	var tables map[string][]schema.Column
	if err := json.Unmarshal([]byte(dump), &tables); err != nil {
		return "", fmt.Errorf("db/schema.json: %w", err)
	}
	columns, ok := tables[table]
	if !ok {
		return "", fmt.Errorf("db/schema.json: missing table %q, check the name or apply pending migrations first with go tool tram db:migrate", table)
	}
	tables[table] = append(columns, schema.Column{Name: name, Type: kind})
	if _, err := describeModel(table, tables[table]); err != nil {
		return "", err
	}
	if err := validateTables(tables, nil); err != nil {
		return "", err
	}
	if err := checkDirs(root.FS(), "db/migrate"); err != nil {
		return "", err
	}

	versions, err := registered(ctx)
	if err != nil {
		return "", err
	}
	version, err := addColumnVersion(table, name, versions, time.Now())
	if err != nil {
		return "", err
	}
	source, err := format.Source(fmt.Appendf(nil, `package migrate

import "github.com/tramhq/tram/db"

func init() {
	db.Migration(%q, func(m *db.Migrator) error {
		return m.%s(%q, %q)
	})
}
`, version, method, table, name))
	if err != nil {
		return "", err
	}
	// A table like windows would otherwise restrict this file to one GOOS.
	path := "db/migrate/" + version + "_migration.go"
	plan.next[path] = string(source)
	if _, err := plan.apply(ctx, ""); err != nil {
		return "", err
	}
	return path, nil
}

func addColumnVersion(table, name string, versions []string, now time.Time) (string, error) {
	legacy := "_add_" + name + "_to_" + table
	suffix := legacy
	if ambiguousAddition(name, table) {
		suffix = "_add_" + name + "__to__" + table
	}
	for _, version := range versions {
		if matchesMigration(version, suffix) {
			return "", fmt.Errorf("migration to add %s.%s already registered, check db/migrate", table, name)
		}
		if matchesMigration(version, legacy) {
			return "", fmt.Errorf("ambiguous migration %q, check which column it adds in db/migrate and write any missing migration by hand", version)
		}
	}
	return migrationVersion(suffix, versions, now)
}

// A single _to_ may belong to either identifier. Try each separator,
// including overlapping ones in _to_to_. Double underscores never occur
// in a valid identifier.
func ambiguousAddition(name, table string) bool {
	return validAdditionSplit(name+"_to_"+table, len(name))
}

func validAdditionSplit(pair string, skip int) bool {
	for i := range pair {
		if i != skip && strings.HasPrefix(pair[i:], "_to_") &&
			schema.ValidColumnName(pair[:i]) && schema.ValidTableName(pair[i+4:]) {
			return true
		}
	}
	return false
}
