package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/tramhq/tram/internal/schema"
)

var commentButton = edit{"app/views/comments/list.html", "Add comment", "<button>Add comment</button>", "<button>Add comment</button>"}

// Keep the first family unchanged as more parents and their children arrive.
func growRelated(ctx context.Context, parent, tram string, n int, name string) error {
	if err := command(ctx, parent, tram, "new", "blog").Run(); err != nil {
		return err
	}
	dir := filepath.Join(parent, "blog")
	var families []string
	for i := range n / 4 {
		suffix := ""
		if i > 0 {
			suffix = fmt.Sprintf("%02d", i)
		}
		families = append(families, suffix)
		ref := "post" + suffix + ":references"
		for _, args := range [][]string{
			{"Post" + suffix, "title:string", "body:text"},
			{"Comment" + suffix, ref, "body:text"},
			{"Review" + suffix, ref, "rating:integer", "feedback:text"},
			{"Bookmark" + suffix, ref, "label:string"},
		} {
			if name == "deskmodel" && args[0] == "Post" {
				args[0] = "publishing.Post"
			}
			cmd := command(ctx, dir, append([]string{tram, "generate", "scaffold"}, args...)...)
			cmd.Stdout = nil
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("scaffold %s: %w", args[0], err)
			}
			if name == "deskform" && args[0] == "Post" {
				if err := movePublishingDesk(dir); err != nil {
					return err
				}
			}
		}
	}
	if name == "editions" {
		if err := prepareEditions(ctx, parent); err != nil {
			return err
		}
	}
	if err := command(ctx, dir, tram, "db:migrate").Run(); err != nil {
		return err
	}
	check := func() error { return command(ctx, dir, tram, "generate", "--check").Run() }
	if err := check(); err != nil {
		return err
	}
	before, err := growthFiles(dir)
	if err != nil {
		return err
	}
	if err := checkFamilies(before["db/schema.json"], n, families); err != nil {
		return err
	}
	live := withDev(ctx, dir, tram, []string{"_TRAM_DEV_TIMINGS=1"}, func(ctx context.Context, s *server, log string) error {
		switch name {
		case "editions":
			return checkEditions(ctx, dir, s, log, before)
		case "deskform":
			return checkDeskForm(ctx, dir, s, log, before)
		case "modelgrowth":
			return checkModelSaves(ctx, dir, s, log, before, "app/models/post.go")
		case "deskmodel":
			return checkModelSaves(ctx, dir, s, log, before, "app/models/publishing/post.go")
		}
		headings := liveCheck{}.checkSaves(ctx, dir, s, log)
		edited, err := growthFiles(dir)
		if err != nil {
			return errors.Join(headings, err)
		}
		delta := growthChanges(before, edited, controllerEdit.file, viewEdit.file, "app/views/posts/index_gen.go")

		// Warm the focused test after the heading edits. The temporary test
		// is gone before the next run, leaving just the shared view edit.
		test, relation := "TestCreateBookmark", "same parent"
		if n > 4 {
			test, relation = "TestCreateBookmark01", "unrelated parent"
		}
		fmt.Println("Focused test:", test, "("+relation+")")
		warm := growthTest(ctx, dir, test, "before comment edits")
		comments := checkCommentSaves(ctx, dir, s, log)
		result := errors.Join(headings, delta, warm, comments,
			growthTest(ctx, dir, test, "after comment edits"),
			growthTest(ctx, dir, test, "unchanged repeat"))
		after, err := growthFiles(dir)
		if err != nil {
			return errors.Join(result, err)
		}
		return errors.Join(result, growthChanges(edited, after, commentButton.file, "app/views/comments/list_gen.go"))
	})
	fresh := check()
	start := time.Now()
	tests := testFamilies(ctx, dir, families)
	if name == "deskform" {
		fmt.Println("Scaffold creation tests including build:", time.Since(start))
	}
	return errors.Join(live, fresh, tests)
}

// Exercise every create route through the scaffold's own controller test.
// A successful go test can still mean a particular test was missing or skipped.
func testFamilies(ctx context.Context, dir string, families []string) error {
	cmd := command(ctx, dir, "go", "test", "-count=1", "-v", "-run", "^TestCreate", "./app/controllers")
	cmd.Stdout = nil
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("scaffold tests: %w\n%s", err, out)
	}
	if err := checkCreateTests(out, families); err != nil {
		return err
	}
	fmt.Printf("Passed all %d scaffold creation tests\n", len(families)*4)
	return nil
}

func checkCreateTests(out []byte, families []string) error {
	for _, suffix := range families {
		for _, model := range []string{"Post", "Comment", "Review", "Bookmark"} {
			name := "TestCreate" + model + suffix
			if !bytes.Contains(out, []byte("\n--- PASS: "+name+" (")) {
				return fmt.Errorf("missing pass for %s", name)
			}
		}
	}
	return nil
}

func checkFamilies(dump string, n int, families []string) error {
	tables, err := schema.Decode([]byte(dump))
	if err != nil {
		return err
	}
	if len(tables) != n || len(families)*4 != n {
		return fmt.Errorf("expected %d resources in groups of four, got %d tables", n, len(tables))
	}
	for _, suffix := range families {
		post := "post" + suffix
		for _, child := range []string{"comment", "review", "bookmark"} {
			name := child + suffix + "s"
			if tables[post+"s"] == nil || !slices.ContainsFunc(tables[name], func(c schema.Column) bool {
				return c.Name == post+"_id" && c.References == post+"s" && !c.Nullable
			}) {
				return fmt.Errorf("missing required reference from %s to %ss", name, post)
			}
		}
	}
	fmt.Printf("Verified %d parents and %d child collections\n", len(families), 3*len(families))
	return nil
}

func checkCommentSaves(ctx context.Context, dir string, s *server, log string) (err error) {
	post, err := publish(ctx, s, url.Values{})
	if err != nil {
		return err
	}
	for _, child := range []struct {
		path, value string
		form        url.Values
	}{
		{"/comments", "Great walk", url.Values{"body": {"Great walk"}}},
		{"/reviews", "Scenic", url.Values{"rating": {"5"}, "feedback": {"Scenic"}}},
		{"/bookmarks", "Weekend", url.Values{"label": {"Weekend"}}},
	} {
		path := post + child.path
		if err := s.get(ctx, post, `action="`+path+`"`); err != nil {
			return err
		}
		location, err := s.post(ctx, path, child.form)
		if err != nil {
			return err
		}
		if location != post {
			return fmt.Errorf("POST %s redirected to %q, want %q", path, location, post)
		}
		for _, page := range []string{post, path} {
			if err := s.get(ctx, page, child.value); err != nil {
				return err
			}
		}
	}

	file := filepath.Join(dir, commentButton.file)
	original, err := commentButton.read(file)
	if err != nil {
		return err
	}
	var totals []time.Duration
	measure := func(file string, changed []byte, want string) error {
		save := time.Now()
		if err := os.WriteFile(file, changed, 0644); err != nil {
			return err
		}
		written := time.Now()
		if err := s.awaitText(ctx, post, want); err != nil {
			return err
		}
		end := time.Now()
		elapsed := end.Sub(save)
		totals = append(totals, elapsed)
		fmt.Printf("  %d: %v\n", len(totals), elapsed.Round(time.Millisecond))
		if detail := slowLiveSave(log, save, written, end); detail != "" {
			fmt.Println(detail)
		}
		if err := s.get(ctx, post+"/comments", want); err != nil {
			return err
		}
		for _, path := range []string{post, post + "/comments"} {
			if err := s.get(ctx, path, "Great walk"); err != nil {
				return err
			}
		}
		return nil
	}

	fmt.Println("tram dev save to parent HTTP:", commentButton.file)
	var lastGood string
	for range 5 {
		changed, want := commentButton.change(original)
		if err := measure(file, changed, want); err != nil {
			return errors.Join(commentButton.report(totals), err)
		}
		lastGood = want
	}
	timing := commentButton.report(totals)
	totals = nil

	// Leave a sixth label pending. Only the test file may change after
	// the failed build, until the new label reaches both pages.
	repair := edit{file: "app/views/comments/repair_test.go"}
	defer func() { err = errors.Join(timing, repair.report(totals), err) }()
	test := filepath.Join(dir, repair.file)
	if err := os.WriteFile(test, nil, 0644); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Remove(test)) }()
	changed, want := commentButton.change(original)
	if err := os.WriteFile(file, changed, 0644); err != nil {
		return err
	}
	if err := awaitBrokenTest(ctx, log, filepath.Base(test)); err != nil {
		return err
	}
	if err := s.get(ctx, post, lastGood); err != nil {
		return fmt.Errorf("last good post with broken test: %w", err)
	}
	fmt.Println("tram dev test repair to parent HTTP:", repair.file)
	if err := measure(test, []byte("package comments\n"), want); err != nil {
		return fmt.Errorf("after repairing only %s: %w", repair.file, err)
	}
	return nil
}

func awaitBrokenTest(ctx context.Context, log, name string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for {
		output, err := os.ReadFile(log)
		if err != nil {
			return err
		}
		if brokenTestReported(output, name) {
			// Let the watcher return to idle before saving the fix.
			select {
			case <-time.After(time.Second):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for a build failure on %s: %w", name, ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func brokenTestReported(output []byte, name string) bool {
	_, diagnostic, found := bytes.Cut(output, []byte(name+":"))
	line, rest, _ := bytes.Cut(diagnostic, []byte("\n"))
	return found && bytes.Contains(line, []byte("expected 'package'")) &&
		bytes.Contains(rest, []byte("(waiting for an edit)"))
}
