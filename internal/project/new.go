// Package project creates an independent Tram app from the CLI's starter.
package project

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/tramhq/tram/internal/generate"
	"github.com/tramhq/tram/internal/project/starter"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

const tram = "github.com/tramhq/tram"

var appName = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z][a-z0-9]*)*$`)

// New publishes a fully generated module in a new directory.
func New(ctx context.Context, parent, name string) error {
	return newApp(ctx, parent, name, false)
}

// NewReader creates an app that reads a schema owned by another app.
func NewReader(ctx context.Context, parent, name string) error {
	return newApp(ctx, parent, name, true)
}

// Work in a sibling so the relative replacement is correct before and after rename.
func newApp(ctx context.Context, parent, name string, reader bool) error {
	if !appName.MatchString(name) || !filepath.IsLocal(name) {
		return fmt.Errorf("expected a lower_case app name, got %q", name)
	}
	dest, err := filepath.Abs(filepath.Join(parent, name))
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dest); err == nil {
		return fmt.Errorf("%s already exists, choose a new directory", name)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	dir, err := os.MkdirTemp(filepath.Dir(dest), ".tram-new-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	app := "example.com/" + name
	mod, err := moduleFile(dir, app)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), mod, 0644); err != nil {
		return err
	}
	render := starter.Render
	if reader {
		render = starter.RenderReader
	}
	err = fs.WalkDir(starter.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if reader && path == "cmd/migrate" {
				return fs.SkipDir
			}
			return nil
		}
		data, err := render(path, app)
		if err != nil {
			return err
		}
		path = strings.TrimSuffix(path, ".tmpl")
		file := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			return err
		}
		return os.WriteFile(file, []byte(data), 0644)
	})
	if err != nil {
		return err
	}
	if err := generate.Run(ctx, dir); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "go", "mod", "tidy")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("resolve app dependencies: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(dir, dest)
}

func moduleFile(dir, app string) ([]byte, error) {
	f := new(modfile.File)
	if err := f.AddModuleStmt(app); err != nil {
		return nil, err
	}
	if err := f.AddGoStmt("1.26.0"); err != nil {
		return nil, err
	}
	info, _ := debug.ReadBuildInfo()
	_, file, _, _ := runtime.Caller(0)
	version, checkout, err := framework(info, file)
	if err != nil {
		return nil, err
	}
	if err := f.AddRequire(tram, version); err != nil {
		return nil, err
	}
	if checkout != "" {
		rel, err := filepath.Rel(dir, checkout)
		if err != nil {
			// Windows temp directories and the checkout can be on different drives.
			rel = checkout
		} else if !strings.HasPrefix(rel, "..") {
			rel = "." + string(filepath.Separator) + rel
		}
		if err := f.AddReplace(tram, "", filepath.ToSlash(rel), ""); err != nil {
			return nil, err
		}
	}
	if err := f.AddTool(tram + "/cmd/tram"); err != nil {
		return nil, err
	}
	return f.Format()
}

// Source builds can use an unpublished checkout from any working directory.
// A versioned installation must depend on its version, never a module cache.
func framework(info *debug.BuildInfo, file string) (version, checkout string, err error) {
	unavailable := errors.New("cannot locate the Tram checkout, rebuild the CLI there without -trimpath")
	if info == nil || info.Main.Path != tram {
		return "", "", unavailable
	}
	main := info.Main
	if main.Replace != nil && main.Replace.Version != "(devel)" && main.Replace.Version != "" {
		return "", "", unavailable
	}
	// Go also stamps local builds with a VCS pseudo-version. Only a
	// downloaded module carries a checksum for that version.
	if main.Sum == "" && filepath.IsAbs(file) {
		root := filepath.Dir(filepath.Dir(filepath.Dir(file)))
		if v, ok := strings.CutPrefix(filepath.Base(root), "tram@"); !ok || module.CanonicalVersion(v) == "" {
			data, err := os.ReadFile(filepath.Join(root, "go.mod"))
			if err == nil && modfile.ModulePath(data) == tram {
				return "v0.0.0", root, nil
			}
		}
	}
	v := main.Version
	if main.Replace == nil && v != "" && module.CanonicalVersion(v) == v &&
		(main.Sum != "" || !module.IsPseudoVersion(v)) {
		return v, "", nil
	}
	return "", "", unavailable
}
