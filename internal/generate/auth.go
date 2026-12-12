package generate

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/tramhq/tram/route"
)

//go:embed seed/auth/app seed/auth/apptest
var authFiles embed.FS

//go:embed seed/auth/routes.tmpl
var authRoutes string

type AuthResult struct {
	Files           []string
	StartupExamples []StartupExample
}

// Auth installs editable account forms without changing any resource's
// access policy. Migration and ordinary generation rebuild the derived Go.
func Auth(ctx context.Context, dir string, keepCustomStartup bool) (*AuthResult, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	module, err := modulePath(root.FS())
	if err != nil {
		return nil, err
	}
	plan := newSeedPlan(root)
	config, err := plan.read("config/routes.go")
	if err != nil {
		return nil, err
	}
	routes, err := readRoutes([]byte(config))
	if err != nil {
		return nil, fmt.Errorf("config/routes.go: %w", err)
	}
	config, err = appendRoutes(config, routes, false, func(bool) string {
		return strings.ReplaceAll(authRoutes, "\r\n", "\n")
	})
	if err != nil {
		return nil, err
	}
	plan.next["config/routes.go"] = config
	// A form cannot share a table name. The dump may be stale or
	// missing, so only check existing names, never require a migration.
	schema, err := root.ReadFile("db/schema.json")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		var tables map[string]json.RawMessage
		if err := json.Unmarshal(schema, &tables); err != nil {
			return nil, fmt.Errorf("db/schema.json: %w", err)
		}
		for name := range tables {
			if accountForm(name) {
				return nil, fmt.Errorf("db/schema.json: %s already has a table, choose a different name before generating auth", name)
			}
		}
	}
	for _, name := range []string{"routes/paths_gen.go", "internal/router/router_gen.go", "apptest/app_gen.go"} {
		if _, err := readGenerated(root.FS(), name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	examples, err := authBoot(plan, module, keepCustomStartup)
	if err != nil {
		return nil, err
	}
	err = fs.WalkDir(authFiles, "seed/auth", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := authFiles.ReadFile(path)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(strings.TrimPrefix(path, "seed/auth/"), ".tmpl")
		plan.next[name] = strings.ReplaceAll(string(data), "APP/", module+"/")
		return nil
	})
	if err != nil {
		return nil, err
	}
	files, err := plan.apply(ctx, module)
	if err != nil {
		return nil, err
	}
	return &AuthResult{Files: files, StartupExamples: examples}, nil
}

func accountForm(name string) bool {
	switch name {
	case "sessions", "sign_outs", "passwords", "password_resets":
		return true
	}
	return false
}

func onlyAccountForms(routes route.Map) bool {
	for _, r := range routes {
		if !r.Form || !accountForm(r.Name) {
			return false
		}
	}
	return true
}
