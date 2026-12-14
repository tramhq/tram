package db

import (
	"os"
	"runtime"
	"testing"
)

func TestUnsupportedDatabaseURL(t *testing.T) {
	ctx := t.Context()
	t.Chdir(t.TempDir())
	const supported = "Expected a SQLite filename or PostgreSQL URL"
	for _, tc := range []struct{ name, want string }{
		{"mysql://sentinel/db", "MySQL is not yet supported. " + supported},
		{"mysql2:///db?option=sentinel", "MySQL is not yet supported. " + supported},
		{"sentinel:///db", "unsupported database URL. " + supported},
	} {
		t.Setenv("DATABASE_URL", tc.name)
		check := func(operation string, err error) {
			t.Helper()
			if err == nil || err.Error() != tc.want {
				t.Errorf("%s: got %v, want %q", operation, err, tc.want)
			}
		}
		d, err := Open(ctx, tc.name)
		if d != nil {
			d.Close()
		}
		check("Open", err)
		d, err = OpenReader(ctx, tc.name)
		if d != nil {
			d.Close()
		}
		check("OpenReader", err)
		_, err = MigrationStatus(ctx)
		check("MigrationStatus", err)
		check("Migrate", Migrate(ctx, "missing/schema.json"))
	}
}

func TestSQLiteFilenameWithColon(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows reserves colons in filenames")
	}
	t.Chdir(t.TempDir())
	const name = "mysql:archive.sqlite3"
	t.Setenv("DATABASE_URL", name)
	if err := Migrate(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(name); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrationStatus(t.Context()); err != nil {
		t.Fatal(err)
	}
}
