package db

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Opening SQLite can remove or recover side files before any migration runs.
func TestSQLiteMigrationSideFiles(t *testing.T) {
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		const main = "sales"
		side := main + suffix
		for _, tc := range []struct {
			name, target, existing string
			wal                    bool
		}{
			{"select-side-file", side, main, false},
			{"new-target", main, side, false},
			{"existing-target", main, side, true},
		} {
			for mode, dump := range map[string]string{"deploy": "", "generate": "schema.json"} {
				t.Run(tc.name+suffix+"/"+mode, func(t *testing.T) {
					t.Chdir(t.TempDir())
					t.Setenv("DATABASE_URL", tc.target)
					// A tracked WAL database can use all three companion names.
					var target []byte
					if tc.wal {
						target = seedSideFileDatabase(t, main, "PRAGMA journal_mode=WAL",
							"CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)",
							"INSERT INTO tram_migrations VALUES ('tram:test:v1')")
					}
					other := seedSideFileDatabase(t, tc.existing, "CREATE TABLE reports (id INTEGER PRIMARY KEY)",
						"INSERT INTO reports VALUES (123)")

					if err := Migrate(t.Context(), dump); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
						t.Errorf("expected a refusal naming DATABASE_URL, got %v", err)
					}
					for path, before := range map[string][]byte{tc.existing: other, tc.target: target, "schema.json": nil} {
						after, err := os.ReadFile(path)
						if before == nil {
							if !os.IsNotExist(err) {
								t.Errorf("expected %s to remain absent, got %v", path, err)
							}
						} else if err != nil || !bytes.Equal(before, after) {
							t.Errorf("database %s changed or disappeared: %v", path, err)
						}
					}
				})
			}
		}
	}
}

func seedSideFileDatabase(t *testing.T, name string, statements ...string) []byte {
	t.Helper()
	d, err := Open(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	runSQL(t, d, statements...)
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
