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

var commentButton = edit{"app/views/partials/comments.html", "Add comment", "<button>Add comment</button>", "<button>Add comment</button>"}

// Keep the first family unchanged as more parents and their children arrive.
func growRelated(ctx context.Context, parent, tram string, n int) error {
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
			cmd := command(ctx, dir, append([]string{tram, "generate", "scaffold"}, args...)...)
			cmd.Stdout = nil
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("scaffold %s: %w", args[0], err)
			}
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
		headings := liveCheck{}.checkSaves(ctx, dir, s, log)
		edited, err := growthFiles(dir)
		if err != nil {
			return errors.Join(headings, err)
		}
		delta := growthChanges(before, edited, controllerEdit.file, viewEdit.file, "app/views/posts/index_gen.go")

		// Warm the focused test after the heading edits. Only the shared
		// comment view changes between here and the next test run.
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
		return errors.Join(result, growthChanges(edited, after, commentButton.file, "app/views/partials/comments_gen.go"))
	})
	return errors.Join(live, check(), testFamilies(ctx, dir, families))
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
	fmt.Println("tram dev save to parent HTTP:", commentButton.file)
	var totals []time.Duration
	defer func() { err = errors.Join(commentButton.report(totals), err) }()
	for i := range 5 {
		changed, want := commentButton.change(original)
		save := time.Now()
		if err := os.WriteFile(file, changed, 0644); err != nil {
			return err
		}
		written := time.Now()
		if err := s.awaitText(ctx, post, want); err != nil {
			return err
		}
		end := time.Now()
		totals = append(totals, end.Sub(save))
		fmt.Printf("  %d: %v\n", i+1, totals[i].Round(time.Millisecond))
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
	}
	return nil
}
