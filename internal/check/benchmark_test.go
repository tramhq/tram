//go:build unix

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBenchmarkInstallsThisCheckout(t *testing.T) {
	// Stop at the first command. Only this checkout's tram records argv[0].
	root := t.TempDir()
	t.Chdir(root)
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0755); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/check\n\ngo 1.26.0\n")
	write("cmd/tram/main.go", `package main
import "os"
func main() {
	if err := os.WriteFile(os.Getenv("RECORD"), []byte(os.Args[0]), 0600); err != nil { panic(err) }
	os.Exit(1)
}`)
	const old = "#!/bin/sh\nexit 2\n"
	write("tram", old)
	path := root + ":" + os.Getenv("PATH")
	t.Setenv("PATH", path)
	t.Setenv("GOBIN", root)
	t.Setenv("RECORD", filepath.Join(root, "argv"))
	if err := benchmark(t.Context()); err == nil {
		t.Fatal("expected tram new to fail")
	}
	if got, err := os.ReadFile("argv"); err != nil || string(got) != "tram" {
		t.Fatalf("want this checkout's command by name, got %q, %v", got, err)
	}
	if got, err := os.ReadFile("tram"); err != nil || string(got) != old {
		t.Fatalf("changed the existing installation: %v", err)
	}
	if os.Getenv("PATH") != path {
		t.Fatal("benchmark changed PATH for later checks")
	}
}
