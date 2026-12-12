package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
)

// Existing cmd/migrate programs can ignore flags and apply migrations.
// Build a separate main against the app's own registrations and Tram version.
func migrationStatus(ctx context.Context) error {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return err
	}
	module := modfile.ModulePath(data)
	if module == "" {
		return errors.New("missing module path in go.mod")
	}
	dir, err := os.MkdirTemp("", "tram-status-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	source := filepath.Join(dir, "main.go")
	main := strings.Replace(statusMain, "APP_MIGRATIONS", strconv.Quote(module+"/db/migrate"), 1)
	if err := os.WriteFile(source, []byte(main), 0600); err != nil {
		return err
	}
	bin := filepath.Join(dir, "status.exe")
	// Let Go select the same dependencies as the app, including vendor.
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, source)
	if err := build.Run(); err != nil {
		return fmt.Errorf("cannot build db:status, check the app's Tram version and run go build ./db/migrate: %w", err)
	}
	cmd := exec.CommandContext(ctx, bin)
	var diagnostic bytes.Buffer
	cmd.Stdout, cmd.Stderr = os.Stdout, &diagnostic
	if err := cmd.Run(); err != nil {
		if diagnostic.Len() != 0 {
			return errors.New(strings.TrimSpace(diagnostic.String()))
		}
		return err
	}
	return nil
}

const statusMain = `package main

import (
	"bufio"
	"context"
	"fmt"
	"os"

	_ APP_MIGRATIONS
	"github.com/tramhq/tram/db"
)

func main() {
	versions, err := db.MigrationStatus(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := bufio.NewWriter(os.Stdout)
	if len(versions) == 0 {
		fmt.Fprintln(out, "No app migrations registered.")
	}
	for _, version := range versions {
		state := "pending"
		if version.Applied {
			state = "applied"
		}
		fmt.Fprintf(out, "%s %q\n", state, version.Version)
	}
	if err := out.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "cannot write migration status")
		os.Exit(1)
	}
}
`
