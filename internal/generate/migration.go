package generate

import (
	"fmt"
	"strings"
	"time"

	"github.com/tramhq/tram/internal/schema"
)

const migrationTimestamp = "20060102150405"

// For generated versions and filenames, compare the whole operation.
// A table or field name can itself contain "_create_" or "_add_".
// Keep the conservative suffix check for other naming conventions.
func matchesMigration(value, suffix string) bool {
	if !strings.HasSuffix(value, suffix) {
		return false
	}
	prefix, operation, _ := strings.Cut(value, "_")
	if _, err := time.Parse(migrationTimestamp, prefix); err != nil || value == prefix+suffix {
		return true
	}
	return !generatedOperation(operation)
}

func generatedOperation(operation string) bool {
	if stem, file := strings.CutSuffix(operation, ".go"); file {
		operation = strings.ReplaceAll(stem, "-", "_")
		// Only scaffold filenames end directly in the table name.
		if !strings.HasPrefix(operation, "create_") || (stem != operation && scaffoldStem(operation) != stem) {
			return false
		}
	}
	if table, ok := strings.CutPrefix(operation, "create_"); ok {
		return schema.ValidTableName(table)
	}
	if pair, ok := strings.CutPrefix(operation, "add_"); ok {
		if name, table, split := strings.Cut(pair, "__to__"); split {
			return schema.ValidColumnName(name) && schema.ValidTableName(table) && ambiguousAddition(name, table)
		}
		return validAdditionSplit(pair, -1)
	}
	return false
}

// Place both kinds of generated migration after every registered version,
// including pending steps and versions without a timestamp.
func migrationVersion(suffix string, versions []string, now time.Time) (string, error) {
	next := now.UTC()
	var last string
	for _, version := range versions {
		last = max(last, version)
		prefix, _, _ := strings.Cut(version, "_")
		if stamp, err := time.Parse(migrationTimestamp, prefix); err == nil && stamp.Add(time.Second).After(next) {
			next = stamp.Add(time.Second)
		}
	}
	version := next.Format(migrationTimestamp) + suffix
	if next.Year() > 9999 || version <= last {
		return "", fmt.Errorf("cannot place a timestamp after all registered versions, write a later migration by hand")
	}
	return version, nil
}
