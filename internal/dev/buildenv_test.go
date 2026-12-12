package dev

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNeedsGCCGoProbe(t *testing.T) {
	const release = "6.1-microsoft-standard-WSL2\n"
	const path = "PATH=/usr/bin:/mnt/c/Program Files/bin"
	for _, test := range []struct {
		release string
		env     []string
		want    bool
	}{
		{release, []string{path}, true},
		{release, []string{"PATH=/mnt/D:/usr/bin"}, true},
		{"6.1-linux", []string{path}, false},
		{release, []string{path, "GCCGO=/opt/bin/gccgo"}, false},
		{release, []string{path, "GCCGO="}, false},
		{release, []string{"PATH=/usr/bin:/mnt/cache"}, false},
		{release, []string{"PATH=/bin:/mnt/c"}, false},
		{release, []string{path + ":."}, false},
		{release, []string{path + ":"}, false},
	} {
		if got := needsGCCGoProbe(test.release, test.env); got != test.want {
			t.Errorf("%q %q: got %v, want %v", test.release, test.env, got, test.want)
		}
	}
}

func TestDefaultGCCGoMissing(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux Go toolchain")
	}
	dir := t.TempDir()
	config := filepath.Join(dir, "go.env")
	if err := os.WriteFile(config, []byte("GCCGO=custom-gccgo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// Resolve the real Go binary first, then give it an empty directory
	// to search so this test works even on hosts with gccgo installed.
	cmd := exec.CommandContext(t.Context(), "go", "build", ".")
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + dir, "HOME=" + dir, "CGO_ENABLED=0", "GOENV=off", "GOTOOLCHAIN=local"}
	if !defaultGCCGoMissing(t.Context(), cmd) {
		t.Fatal("unresolved default gccgo was not detected")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if defaultGCCGoMissing(ctx, cmd) {
		t.Fatal("used a failed probe")
	}
	for _, env := range []string{"GOENV=" + config, "GOFLAGS=-compiler=gccgo", "GCCGO=/opt/bin/gccgo"} {
		cmd.Env = append(cmd.Env, env)
		if defaultGCCGoMissing(t.Context(), cmd) {
			t.Errorf("ignored %s", env)
		}
		cmd.Env = cmd.Env[:len(cmd.Env)-1]
	}
}
