package generate

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

type seedPlan struct {
	root         *os.Root
	before, next files
	owners       modelPackages
}

func newSeedPlan(root *os.Root) *seedPlan {
	return &seedPlan{root: root, before: files{}, next: files{}}
}

// Only explicitly read integration points are eligible for edits.
// A newly seeded file must never replace an existing name, even a symlink.
func (p *seedPlan) read(name string) (string, error) {
	if err := checkDirs(p.root.FS(), path.Dir(name)); err != nil {
		return "", err
	}
	path := filepath.FromSlash(name)
	info, err := p.root.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("refusing to edit %s", name)
	}
	b, err := p.root.ReadFile(path)
	if err != nil {
		return "", err
	}
	p.before[name] = string(b)
	return string(b), nil
}

func (p *seedPlan) checkTarget(name string, dirs moduleDirs) error {
	if err := dirs.check(p.root.FS(), path.Dir(name)); err != nil {
		return err
	}
	if _, edit := p.before[name]; !edit {
		if _, err := p.root.Lstat(filepath.FromSlash(name)); err == nil {
			return fmt.Errorf("refusing to replace %s", name)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	// Leave room for generation after migration, even when the schema
	// and controllers are still incomplete.
	var targets []string
	switch {
	case name == "config/routes.go":
		targets = []string{"routes/paths_gen.go", "internal/router/router_gen.go", controllerAliases, "apptest/app_gen.go"}
		routes, err := readRoutes([]byte(p.next[name]))
		if err != nil {
			return err
		}
		for _, pkg := range slices.Sorted(maps.Keys(controllerGroups(routes))) {
			targets = append(targets, groupFile(pkg), groupAliases(pkg))
		}
	case strings.HasSuffix(name, ".html"):
		targets = []string{strings.TrimSuffix(name, ".html") + "_gen.go"}
	}
	for _, target := range targets {
		if err := dirs.check(p.root.FS(), path.Dir(target)); err != nil {
			return err
		}
		if _, err := readGenerated(p.root.FS(), target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (p *seedPlan) apply(ctx context.Context, module string) ([]string, error) {
	dirs := moduleDirs{}
	names := slices.Sorted(maps.Keys(p.next))
	for _, name := range names {
		if err := p.checkTarget(name, dirs); err != nil {
			return nil, err
		}
		if strings.HasSuffix(name, ".html") {
			if _, err := p.owners.compileView(module, name, p.next[name]); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	// Normally write new files before modifying existing sources. Undo only our
	// own writes on failure; never erase a simultaneous edit.
	var written []string
	rollback := func(cause error) error {
		for _, name := range slices.Backward(written) {
			path := filepath.FromSlash(name)
			b, err := p.root.ReadFile(path)
			if err != nil || string(b) != p.next[name] {
				cause = errors.Join(cause, fmt.Errorf("%s changed during generation, check it before retrying", name))
				continue
			}
			if old, edit := p.before[name]; edit {
				cause = errors.Join(cause, p.edit(path, p.next[name], old))
			} else {
				cause = errors.Join(cause, p.root.Remove(path))
			}
		}
		return cause
	}
	// Install the package declaration before a running older watcher
	// can generate flat models from the new sources. Roll it back last.
	const routes = "config/routes.go"
	if len(p.owners) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := p.edit(routes, p.before[routes], p.next[routes]); err != nil {
			return nil, err
		}
		written = append(written, routes)
	}
	for _, edit := range []bool{false, true} {
		for _, name := range names {
			if len(p.owners) > 0 && name == routes {
				continue
			}
			old, exists := p.before[name]
			if exists != edit {
				continue
			}
			if err := ctx.Err(); err != nil {
				return nil, rollback(err)
			}
			path := filepath.FromSlash(name)
			var err error
			if edit {
				err = p.edit(path, old, p.next[name])
			} else if err = p.root.MkdirAll(filepath.Dir(path), 0755); err == nil {
				err = p.create(path, p.next[name], 0644)
			}
			if err != nil {
				return nil, rollback(fmt.Errorf("seed %s: %w", name, err))
			}
			written = append(written, name)
		}
	}
	return written, nil
}

func (p *seedPlan) create(path, data string, mode fs.FileMode) error {
	f, err := p.root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = f.WriteString(data)
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, p.root.Remove(path))
	}
	return nil
}

func (p *seedPlan) edit(path, old, data string) error {
	info, err := p.root.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("refusing to edit %s", path)
	}
	tmp := path + "." + rand.Text() + ".tmp"
	if err := p.create(tmp, data, info.Mode().Perm()); err != nil {
		return err
	}
	defer p.root.Remove(tmp)
	b, err := p.root.ReadFile(path)
	if err != nil {
		return err
	}
	if string(b) != old {
		return fmt.Errorf("%s changed during generation", path)
	}
	return p.root.Rename(tmp, path)
}
