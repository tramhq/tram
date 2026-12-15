package project

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/tramhq/tram/apptest"
)

func TestInheritedSessions(t *testing.T) {
	target := apptest.SharedDatabaseURL(t)
	a := newWorkflowOn(t, "notice", target)
	a.tram("generate", "scaffold", "Label", "name:string")
	if err := os.CopyFS(a.dir, os.DirFS("testdata/inherited")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TRAM_ARCHIVE_FIXTURE", target)
	a.run("test", "-count=1", "./db/migrate")
	t.Setenv("TRAM_ARCHIVE_FIXTURE", "")
	a.tram("db:migrate")
	a.tram("generate", "--check")
	out := a.run("test", "-v", "-count=1", "./app/controllers")
	tests := []string{"TestCreateLabel", "TestInheritedPost"}
	for _, name := range tests {
		if !strings.Contains(out, "--- PASS: "+name+" (") {
			t.Fatal(out)
		}
	}

	reject := func(name, path, old, replacement, want string) {
		t.Helper()
		original := a.read(path)
		a.write(path, strings.Replace(original, old, replacement, 1))
		defer a.write(path, original)
		cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-run", "^"+name+"$", "./app/controllers")
		cmd.Dir = a.dir
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "DATABASE_URL=unused")
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), want) {
			t.Fatalf("expected %s to fail with %q, got %v\n%s", name, want, err, out)
		}
	}
	// Both session constructors must honor the app's archive check.
	for _, name := range tests {
		reject(name, "db/fixture/load.go", "Harbour", "Station", "expected Harbour in the archive")
	}
	// A loader must not supply its own recorded versions. The normal
	// session must still check every later migration.
	reject("TestCreateLabel", "db/fixture/load.go", "return nil", "return db.Apply(ctx, d)",
		"Load supplied recorded Tram migrations")
	reject("TestCreateLabel", "db/migrate/archive.go", "t.References", `t.String("note"); t.References`, "post_labels.note")
}
