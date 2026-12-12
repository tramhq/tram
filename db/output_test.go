package db

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func refuseOutput(t *testing.T, path string) {
	t.Helper()
	original := migrations
	defer func() { migrations = original }()
	Migration("pending", func(*Migrator) error {
		t.Fatal("ran app migration")
		return nil
	})
	err := Migrate(t.Context(), path, func(context.Context, *Database) ([]string, error) {
		t.Fatal("installed system tables")
		return nil, nil
	})
	for _, hint := range []string{"DATABASE_URL", "db/schema.json", "empty", "deployment"} {
		if err == nil || !strings.Contains(err.Error(), hint) || strings.Contains(err.Error(), path) {
			t.Fatal("expected safe schema output diagnostic with recovery instructions")
		}
	}
}

func TestSQLiteOutputCollision(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("db", 0700); err != nil {
		t.Fatal(err)
	}
	const path = "db/schema.json"
	for _, name := range []string{"", path, "file:db/%73chema.json", "db/../db/schema.json"} {
		t.Setenv("DATABASE_URL", name)
		output := path
		if name == "" {
			output = "tram.sqlite3"
		}
		refuseOutput(t, "./"+output)
		if _, err := os.Stat(output); !os.IsNotExist(err) {
			t.Fatal("created database")
		}
	}
	t.Setenv("DATABASE_URL", path)
	for _, suffix := range []string{"-journal", "-wal", "-shm"} {
		refuseOutput(t, path+suffix)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	refuseOutput(t, "./"+path)
	if err := os.Link(path, "alias"); err != nil {
		t.Skip("hard links unavailable")
	}
	refuseOutput(t, "alias")
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Fatal("changed empty database")
	}
}

func TestSQLiteOutputLinks(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("real/sub", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real/sub", "alias"); err != nil {
		t.Skip("symlinks unavailable")
	}
	t.Setenv("DATABASE_URL", "real/sub/new")
	refuseOutput(t, "alias/new")
	t.Setenv("DATABASE_URL", "real/new")
	// Some platforms resolve .. before following the symlink.
	actual, err := os.Stat("alias/..")
	real, realErr := os.Stat("real")
	if err == nil && realErr == nil && os.SameFile(actual, real) {
		refuseOutput(t, "alias/../new")
	}
	if err := os.Symlink("real/new", "link"); err != nil {
		t.Fatal(err)
	}
	refuseOutput(t, "link")
	t.Setenv("DATABASE_URL", "link")
	refuseOutput(t, "real/new")
	if _, err := os.Stat("real/new"); !os.IsNotExist(err) {
		t.Fatal("created database through symlink")
	}
}

func TestOtherSQLiteOutput(t *testing.T) {
	target := migrationTarget(t)
	path := filepath.Join(t.TempDir(), "custom")
	other, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	runSQL(t, other, "CREATE TABLE posts (id INTEGER PRIMARY KEY)", "INSERT INTO posts VALUES (1)")
	if err := other.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	refuseOutput(t, path)
	after, err := os.ReadFile(path)
	if err != nil || string(before) != string(after) {
		t.Fatal("changed unrelated SQLite database")
	}
	if _, err := target.Exec("SELECT * FROM tram_migrations"); err == nil {
		t.Fatal("created tracker")
	}
	for _, stale := range []string{"", "interrupted", "{", "{\"old\": []}"} {
		if err := os.WriteFile(path, []byte(stale), 0600); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(t.Context(), path); err != nil {
			t.Fatal("failed to refresh custom output")
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != "{}\n" {
			t.Fatal("did not refresh stale dump")
		}
	}
}

func TestActiveSQLiteOutput(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "app")
	d, err := Open(t.Context(), "app")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	runSQL(t, d, "PRAGMA journal_mode=WAL", "CREATE TABLE tram_migrations (version TEXT PRIMARY KEY)")
	refuseOutput(t, "app")
	if err := os.Link("app-wal", "custom"); err != nil {
		t.Skip("WAL hard links unavailable")
	}
	refuseOutput(t, "custom")
	if _, err := d.Exec("SELECT * FROM tram_migrations"); err != nil {
		t.Fatal("lost database")
	}
}

func TestMemoryOutput(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", ":memory:")
	if err := Migrate(t.Context(), "custom-wal"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("custom", []byte("ordinary text file"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(t.Context(), "custom-wal"); err != nil {
		t.Fatal(err)
	}
}

func TestOutputErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "missing/app")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Migrate(ctx, "missing/app"); err != context.Canceled {
		t.Fatal("lost cancellation")
	}
	if err := Migrate(t.Context(), "schema.json"); err == nil || err == errDumpPath {
		t.Fatal("expected database open error")
	}
}

func TestOutputCreatedByInstaller(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", ":memory:")
	err := Migrate(t.Context(), "custom", func(ctx context.Context, _ *Database) ([]string, error) {
		d, err := Open(ctx, "custom")
		if err != nil {
			t.Fatal(err)
		}
		runSQL(t, d, "CREATE TABLE posts (id INTEGER PRIMARY KEY)")
		return nil, d.Close()
	})
	if err != errDumpPath {
		t.Fatal("expected to preserve a newly created database")
	}
}

func TestOtherSQLiteSideFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "")
	d, err := Open(t.Context(), "other")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	runSQL(t, d, "PRAGMA journal_mode=WAL", "CREATE TABLE reports (id INTEGER)", "INSERT INTO reports VALUES (123)")
	before, err := os.ReadFile("other-wal")
	if err != nil || len(before) == 0 {
		t.Fatal("expected a live WAL")
	}
	for _, path := range []string{"other-wal", "other-shm", "other-journal", "other-WAL"} {
		refuseOutput(t, path)
	}
	after, err := os.ReadFile("other-wal")
	if err != nil || string(before) != string(after) {
		t.Fatal("changed live WAL")
	}
	if err := os.WriteFile("other-journal", nil, 0600); err != nil {
		t.Fatal(err)
	}
	refuseOutput(t, "other-journal")
	if _, err := os.Stat("tram.sqlite3"); !os.IsNotExist(err) {
		t.Fatal("opened default database")
	}
}

func TestSQLiteWriterTraversal(t *testing.T) {
	for _, via := range []string{"missing", "regular", "blocked"} {
		for _, state := range []string{"new", "existing"} {
			t.Run(via+"/"+state, func(t *testing.T) {
				t.Chdir(t.TempDir())
				if err := os.WriteFile("regular", nil, 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir("blocked", 0); err != nil {
					t.Fatal(err)
				}
				if state == "existing" {
					if err := os.WriteFile("source", nil, 0600); err != nil {
						t.Fatal(err)
					}
				}
				name := via + "/../source"
				if _, err := os.Stat(via + "/.."); err == nil {
					t.Skip("platform allows traversal")
				}
				t.Setenv("DATABASE_URL", name)
				if err := checkMigrationPaths("schema.json", name); err != errSQLitePath {
					t.Errorf("expected rejection before opening SQLite, got %v", err)
				}
				if d, err := Open(t.Context(), name); err == nil {
					d.Close()
					t.Error("opened inaccessible file")
				}
				if err := Migrate(t.Context(), ""); err == nil {
					t.Error("migrated inaccessible file")
				}
				info, err := os.Stat("source")
				if state == "existing" {
					if err != nil || info.Size() != 0 {
						t.Error("changed unrelated file")
					}
				} else if !os.IsNotExist(err) {
					t.Error("created unrelated file")
				}
			})
		}
	}
}

func TestSQLiteWriterLinkParent(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("real/sub", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real/sub", "link"); err != nil {
		t.Skip("symlinks unavailable")
	}
	const name = "link/../source"
	t.Setenv("DATABASE_URL", name)
	if err := Migrate(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(name); err != nil {
		t.Fatal(err)
	}
	d, err := Open(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if _, err := d.Exec("SELECT * FROM tram_migrations"); err != nil {
		t.Fatal(err)
	}
}
