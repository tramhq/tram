package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const deskController = "app/controllers/publishing/posts.go"

// Move just the parent before scaffolding its children. Their controllers
// should follow it. The other desks keep the default package.
func movePublishingDesk(dir string) error {
	old := filepath.Join(dir, "app/controllers/posts.go")
	next := filepath.Join(dir, deskController)
	src, err := os.ReadFile(old)
	if err != nil {
		return err
	}
	if err := os.Mkdir(filepath.Dir(next), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(next, []byte(strings.Replace(string(src), "package controllers", "package publishing", 1)), 0644); err != nil {
		return err
	}
	if err := os.Remove(old); err != nil {
		return err
	}
	routes := filepath.Join(dir, "config/routes.go")
	data, err := os.ReadFile(routes)
	if err != nil {
		return err
	}
	changed := strings.Replace(string(data), `Name: "posts",`, `Name: "posts", ControllerPackage: "publishing",`, 1)
	if changed == string(data) {
		return errors.New("missing posts route")
	}
	return os.WriteFile(routes, []byte(changed), 0644)
}

func checkDeskForm(ctx context.Context, dir string, s *server, log string, before map[string]string) (err error) {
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

	// Explain an existing validation failure on just this form. Adding a
	// controller method can invalidate the full router through the aliases.
	const create = "func (c *PostsController) Create("
	const helper = `func (c *PostsController) publishError(invalid app.Invalid) string {
	return "Story not published. " + invalid.Error()
}

`
	src := before[deskController]
	if strings.Count(src, create) != 1 || strings.Count(src, "invalid.Error()") != 1 {
		return errors.New("expected one scaffold Create and error message")
	}
	changed := strings.Replace(src, "invalid.Error()", "c.publishError(invalid)", 1)
	changed = strings.Replace(changed, create, helper+create, 1)
	target := edit{file: deskController}
	elapsed, err := target.saveModel(dir, log, "PostsController.Create", []byte(changed), func() error {
		return s.checkPostAlert(ctx, "/posts", "", "Story not published. "+bodyRequired)
	})
	if err != nil {
		return err
	}
	fmt.Printf("  1: %v\n", elapsed)
	defer func() { err = errors.Join(target.checkBudget([]time.Duration{elapsed}), err) }()

	if err := s.checkPostAlert(ctx, "/post01s", "", bodyRequired); err != nil {
		return err
	}
	for _, path := range desks {
		if err := s.createPost(ctx, path, "Run", "Second "+path, 2); err != nil {
			return err
		}
		if err := s.get(ctx, path+"/1", "<p>First "+path+"</p>"); err != nil {
			return err
		}
	}
	after, err := growthFiles(dir)
	if err != nil {
		return err
	}
	if after[target.file] != changed {
		return errors.New("lost publishing controller edit")
	}
	return growthChanges(before, after, target.file)
}
