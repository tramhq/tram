package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
)

func appModulePath() (string, error) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return "", err
	}
	module := modfile.ModulePath(data)
	if module == "" {
		return "", errors.New("missing module path in go.mod")
	}
	return module, nil
}

// Existing cmd/migrate programs can ignore flags and apply migrations.
// Build a separate main against the app's own registrations and Tram version.
func migrationTool(ctx context.Context, dir, command, program string) (*exec.Cmd, error) {
	module, err := appModulePath()
	if err != nil {
		return nil, err
	}
	source := filepath.Join(dir, "main.go")
	main := strings.Replace(program, "APP_MIGRATIONS", strconv.Quote(module+"/db/migrate"), 1)
	if err := os.WriteFile(source, []byte(main), 0600); err != nil {
		return nil, err
	}
	bin := filepath.Join(dir, "inspect.exe")
	// Let Go select the same dependencies as the app, including vendor.
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, source)
	if err := build.Run(); err != nil {
		return nil, fmt.Errorf("cannot build %s, check the app's Tram version and run go build ./db/migrate: %w", command, err)
	}
	return exec.CommandContext(ctx, bin), nil
}

// Use a private file because package initialization can write to either
// output stream. Keep both streams out of diagnostics and version names.
func registeredVersions(ctx context.Context) ([]string, error) {
	dir, err := os.MkdirTemp("", "tram-versions-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	cmd, err := migrationTool(ctx, dir, "migration inspector (requires db.RegisteredMigrationVersions)", versionsMain)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "versions.json")
	cmd.Args = append(cmd.Args, path)
	if err := cmd.Run(); err != nil {
		return nil, errors.New("cannot read migration versions, check db/migrate initialization and duplicate or invalid registrations")
	}
	data, err := os.ReadFile(path)
	var versions []string
	if err != nil || json.Unmarshal(data, &versions) != nil || versions == nil {
		return nil, errors.New("missing or invalid migration versions from db/migrate")
	}
	return versions, nil
}

const versionsMain = `package main

import (
	"encoding/json"
	"os"

	_ APP_MIGRATIONS
	"github.com/tramhq/tram/db"
)

func main() {
	versions, err := db.RegisteredMigrationVersions()
	if err != nil {
		os.Exit(1)
	}
	data, err := json.Marshal(versions)
	if err != nil || os.WriteFile(os.Args[1], data, 0600) != nil {
		os.Exit(1)
	}
}
`

func migrationStatus(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "tram-status-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cmd, err := migrationTool(ctx, dir, "db:status", statusMain)
	if err != nil {
		return err
	}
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
