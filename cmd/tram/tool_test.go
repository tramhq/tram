//go:build unix

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstalledCommand(t *testing.T) {
	want, err := os.ReadFile("../../blog/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	dir := t.TempDir()
	cli := filepath.Join(dir, "tram")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", cli, ".").CombinedOutput(); err != nil {
		t.Fatalf("build installed CLI: %v\n%s", err, out)
	}
	t.Chdir(dir)
	if err := run(t.Context(), []string{"new", "journal"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("journal")
	// Keep real Tram for an explicit go tool -modfile invocation. Give
	// the default tool a different recipe so a stale write is visible.
	for _, ext := range []string{".mod", ".sum"} {
		if err := os.Rename("go"+ext, "original"+ext); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, contents string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	const mod = "module github.com/tramhq/tram\n\ngo 1.26.0\n"
	const tool = "tool github.com/tramhq/tram/cmd/tram\n"
	write("go.mod", mod+tool)
	if err := os.Mkdir("cmd/tram", 0755); err != nil {
		t.Fatal(err)
	}
	write("cmd/tram/main.go", `package main
import "os"
func main() {
	if err := os.WriteFile("Dockerfile", []byte("# upgraded"), 0644); err != nil { panic(err) }
}
`)
	bare := func() ([]byte, error) {
		cmd := exec.CommandContext(t.Context(), cli, "generate", "dockerfile")
		cmd.Args[0] = "tram"
		return cmd.CombinedOutput()
	}
	check := func(want []byte) {
		t.Helper()
		if got, err := os.ReadFile("Dockerfile"); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("wrong Dockerfile: %v\n%s", err, got)
		}
		if err := os.Remove("Dockerfile"); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := bare(); err != nil {
		t.Fatalf("tram: %v\n%s", err, out)
	}
	check([]byte("# upgraded"))
	if out, err := exec.CommandContext(t.Context(), "go", "tool", "-modfile=original.mod", "tram", "generate", "dockerfile").CombinedOutput(); err != nil {
		t.Fatalf("explicit tool: %v\n%s", err, out)
	}
	check(want)

	// A sibling can make the exact tool available to Go even when
	// this app has no tool directive of its own.
	write("go.mod", mod+"// "+tool)
	write("../go.mod", "module example.com/other\n\ngo 1.26.0\n"+tool)
	write("../go.work", "go 1.26.0\nuse .\nuse ./journal\n")
	t.Setenv("GOWORK", filepath.Join(dir, "go.work"))
	if out, err := exec.CommandContext(t.Context(), "go", "tool", "tram", "generate", "dockerfile").CombinedOutput(); err != nil {
		t.Fatalf("workspace tool: %v\n%s", err, out)
	}
	check([]byte("# upgraded"))
	if out, err := bare(); err == nil || !strings.Contains(string(out), strings.TrimSpace(tool)) {
		t.Errorf("expected guidance to restore the local tool: %v\n%s", err, out)
	}
	if _, err := os.Stat("Dockerfile"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected Dockerfile after refusal: %v", err)
	}
}
