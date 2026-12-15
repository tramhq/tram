package db

import (
	"os"
	"runtime"
	"testing"
)

func TestUnsupportedDatabaseURL(t *testing.T) {
	ctx := t.Context()
	t.Chdir(t.TempDir())
	// Make pq reject its configuration without dialing even if validation regresses.
	t.Setenv("PGCONNECT_TIMEOUT", "invalid")
	const conflict = "conflicting PostgreSQL URL options. Use one value per option, regardless of capitalization."
	const malformed = "invalid PostgreSQL URL. Check the encoding and use option names without spaces or equals signs."
	const truncated = "invalid PostgreSQL URL. Remove NUL bytes and encode literal # characters as %23."
	const supported = "Expected a SQLite filename or PostgreSQL URL"
	for _, tc := range []struct{ name, want string }{
		{"mysql://sentinel/db", "MySQL is not yet supported. " + supported},
		{"mysql2:///db?option=sentinel", "MySQL is not yet supported. " + supported},
		{"sentinel:///db", "unsupported database URL. " + supported},
		{"postgres:///db?search_path=morning&search_path=evening", conflict},
		{"postgresql:///db?search_path=morning&%53EARCH_PATH=evening", conflict},
		{"postgres:///db?lock_timeout=0&LOCK_TIMEOUT=1s", conflict},
		{"postgres:///db?lock_timeout=0&lock_timeout+=1s", malformed},
		{"postgres:///db?sentinel=first&sentinel=first&sentinel=last", conflict},
		{"postgres:///db?search_path=%zz", malformed},
		{"postgres:///db?search_path=morning#&lock_timeout=1s", truncated},
		{"postgres:///db?search_path=morning%00evening", truncated},
		{"postgres:///db?=evening", malformed},
		{"postgres:///db?search_path%3Devening=morning", malformed},
		{"postgres:///db?search_path=morning;lock_timeout=1s", malformed},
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

func TestPostgresURLOptions(t *testing.T) {
	for _, name := range []string{
		"postgres:///db?host=%2Fvar%2Frun%2Fpostgresql&search_path=morning,shared",
		"postgresql:///db?options=-c+lock_timeout%3D1s&options=-c%20lock_timeout=1s",
		"postgres:///db?search_path=morning&%53EARCH_PATH=morn%69ng",
		"postgres:///db?application_name=morning%23edition",
	} {
		if driver, err := databaseDriver(name); err != nil || driver != "postgres" {
			t.Errorf("rejected %s", name)
		}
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
