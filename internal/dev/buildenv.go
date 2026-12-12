package dev

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// BuildEnv belongs to one dev session in one app directory.
type BuildEnv struct {
	once         sync.Once
	missingGCCGo bool
}

// Apply configures only the go build command. Keep the full PATH available
// to Go, including wrappers and Git credential helpers on Windows drives.
func (e *BuildEnv) Apply(ctx context.Context, cmd *exec.Cmd) {
	e.once.Do(func() {
		if runtime.GOOS != "linux" {
			return
		}
		release, _ := os.ReadFile("/proc/sys/kernel/osrelease")
		if !needsGCCGoProbe(string(release), cmd.Environ()) {
			return
		}
		e.missingGCCGo = defaultGCCGoMissing(ctx, cmd)
	})
	if e.missingGCCGo {
		cmd.Env = append(cmd.Environ(), "GCCGO=/usr/bin/gccgo")
	}
}

// Go 1.26 and 1.27 search PATH for gccgo even with cgo disabled.
// Ask the selected Go toolchain once, honoring GOENV and GOFLAGS.
// An installed compiler resolves to a path. Only the unresolved
// default and empty flags let us stop at the usual /usr/bin candidate.
func defaultGCCGoMissing(ctx context.Context, cmd *exec.Cmd) bool {
	probe := exec.CommandContext(ctx, cmd.Path, "env", "GCCGO", "GOFLAGS")
	probe.Dir, probe.Env = cmd.Dir, cmd.Environ()
	out, err := probe.Output()
	return err == nil && string(out) == "gccgo\n\n"
}

func needsGCCGoProbe(release string, env []string) bool {
	if !strings.Contains(release, "WSL2") {
		return false
	}
	var path []string
	for _, entry := range env {
		if strings.HasPrefix(entry, "GCCGO=") {
			return false
		}
		if value, ok := strings.CutPrefix(entry, "PATH="); ok {
			path = strings.Split(value, ":")
		}
	}
	// With relative entries even an installed compiler can resolve to "gccgo".
	for _, dir := range path {
		if !strings.HasPrefix(dir, "/") {
			return false
		}
	}
	drive := regexp.MustCompile(`^/mnt/[A-Za-z](/|$)`)
	return slices.Contains(path, "/usr/bin") && slices.ContainsFunc(path, drive.MatchString)
}
