package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tramhq/tram/db"
)

func prepareEditions(ctx context.Context, parent string) error {
	// Replace just the two editable scaffold models in the disposable journal.
	for _, file := range []string{"post.go", "post01.go"} {
		if err := os.Remove(filepath.Join(parent, "blog/app/models", file)); err != nil {
			return err
		}
	}
	if err := os.CopyFS(parent, os.DirFS("internal/check/testdata/editions")); err != nil {
		return err
	}
	return checkPreview(ctx, parent, "ready")
}

func checkPreview(ctx context.Context, parent, want string) error {
	dir := filepath.Join(parent, "importer")
	cmd := command(ctx, dir, "go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", ".")
	cmd.Stdout = nil
	deps, err := cmd.Output()
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(deps)) != "example.com/blog/app/models/press\nexample.com/importer" {
		return fmt.Errorf("unexpected preview dependencies: %s", deps)
	}
	cmd = command(ctx, dir, "go", "run", ".")
	cmd.Stdout = nil
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	expected := fmt.Sprintf("Go: %s\n 雨🌲 : %s\nRun: ready\n", want, want)
	if string(out) != expected {
		return fmt.Errorf("import preview got %q, want %q", out, expected)
	}
	fmt.Printf("Import preview:\n%s", out)
	return nil
}

func checkEditions(ctx context.Context, dir string, s *server, log string, before map[string]string) (err error) {
	if err := s.awaitHeading(ctx, controllerEdit.html, true); err != nil {
		return err
	}
	desks := []string{"/posts", "/post01s"}
	for _, path := range desks {
		if err := s.createPost(ctx, path, "Go", "First "+path, 1); err != nil {
			return err
		}
		if err := s.checkPostAlert(ctx, path, "", bodyRequired); err != nil {
			return err
		}
	}

	target := edit{file: "app/models/press/title.go"}
	changed, err := os.ReadFile(filepath.Join(dir, "../edited/title.go"))
	if err != nil {
		return err
	}
	elapsed, err := target.saveModel(dir, log, "titleProblem", changed, func() error {
		return s.checkPostAlert(ctx, "/posts", "", shortTitle)
	})
	if err != nil {
		return err
	}
	fmt.Printf("  1: %v\n", elapsed)
	defer func() { err = errors.Join(target.checkBudget([]time.Duration{elapsed}), err) }()

	for _, path := range desks {
		if err := s.checkPostAlert(ctx, path, "Story", shortTitle); err != nil {
			return err
		}
		if err := s.createPost(ctx, path, "Run", "Second "+path, 2); err != nil {
			return err
		}
	}
	d, err := db.Open(ctx, filepath.Join(dir, "test.sqlite3"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, d.Close()) }()
	for _, path := range desks {
		var intact bool
		query := `SELECT count(*) = 2
			AND count(*) FILTER (WHERE id=1 AND title='Go' AND body=?) = 1
			AND count(*) FILTER (WHERE id=2 AND title='Run' AND body=?) = 1 FROM ` + path[1:]
		if err := d.QueryRowContext(ctx, query, "First "+path, "Second "+path).Scan(&intact); err != nil {
			return err
		}
		if !intact {
			return fmt.Errorf("%s: wanted only original Go and newly accepted Run", path)
		}
	}
	if err := checkPreview(ctx, filepath.Dir(dir), shortTitle); err != nil {
		return err
	}
	after, err := growthFiles(dir)
	if err != nil {
		return err
	}
	if after[target.file] != string(changed) {
		return fmt.Errorf("lost edits in %s", target.file)
	}
	return growthChanges(before, after, target.file)
}
