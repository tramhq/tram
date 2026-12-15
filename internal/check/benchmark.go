package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Install outside the empty app directory. A stale CLI can copy yesterday's
// embedded starter even when go.mod points at this checkout.
func benchmark(ctx context.Context) (err error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	bin, err := os.MkdirTemp("", "tram-bin-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, removeTemp(bin)) }()
	if strings.ContainsRune(bin, os.PathListSeparator) {
		return fmt.Errorf("cannot put %q on PATH: choose a temporary directory without %q", bin, os.PathListSeparator)
	}
	install := command(ctx, ".", "go", "install", "./cmd/tram")
	install.Env = append(install.Env, "GOBIN="+bin)
	start := time.Now()
	if err := install.Run(); err != nil {
		return fmt.Errorf("go install ./cmd/tram: %w", err)
	}
	fmt.Printf("Installed tram from this checkout in %s\n", time.Since(start).Round(time.Millisecond))

	// CommandContext resolves names before cmd.Env is set. Keep argv[0]
	// bare so app commands still ask Go to run the app's tool.
	path := os.Getenv("PATH")
	if err := os.Setenv("PATH", bin+string(os.PathListSeparator)+path); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Setenv("PATH", path)) }()
	cli, err := exec.LookPath("tram")
	if err != nil {
		return err
	}
	if filepath.Dir(cli) != filepath.Clean(bin) {
		return fmt.Errorf("PATH selected %q instead of tram installed in %q", cli, bin)
	}
	return emptyDirectory(ctx)
}

// Never seed the Section 10 app with reference sources, routes, SQL or a database.
func emptyDirectory(ctx context.Context) (err error) {
	started := time.Now()
	dir, err := os.MkdirTemp("", "tram-15-minute-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, removeTemp(dir)) }()
	step := func(dir string, args ...string) error {
		fmt.Println("$", strings.Join(args, " "))
		if err := command(ctx, dir, args...).Run(); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(args, " "), err)
		}
		return nil
	}
	if err := step(dir, "tram", "new", "blog"); err != nil {
		return err
	}
	blog := filepath.Join(dir, "blog")
	if err := step(blog, "tram", "generate", "scaffold", "Post", "title:string", "body:text"); err != nil {
		return err
	}
	if err := step(blog, "tram", "generate", "scaffold", "Comment", "post:references", "body:text"); err != nil {
		return err
	}
	if err := checkCommentRoute(ctx, blog); err != nil {
		return err
	}
	if err := step(blog, "tram", "db:migrate"); err != nil {
		return err
	}
	module := command(ctx, blog, "go", "list", "-m", "-f", "{{.Path}}")
	module.Stdout = nil
	name, err := module.Output()
	if err != nil {
		return err
	}
	test := strings.ReplaceAll(controllerTest, "BLOG/", strings.TrimSpace(string(name))+"/")
	if err := os.WriteFile(filepath.Join(blog, "app", "controllers", "acceptance_test.go"), []byte(test), 0644); err != nil {
		return err
	}
	if err := step(blog, "tram", "test"); err != nil {
		return err
	}
	if err := step(blog, "go", "test", "-count=1", "./app/controllers"); err != nil {
		return err
	}
	deploy := filepath.Join(dir, "deploy")
	if err := os.Mkdir(deploy, 0755); err != nil {
		return err
	}
	binary := filepath.Join(deploy, "standalone.exe")
	if err := step(blog, "go", "build", "-o", binary, "."); err != nil {
		return err
	}
	if err := verifyBinary(binary); err != nil {
		return err
	}
	if err := checkDeployment(ctx, blog, deploy, binary); err != nil {
		return err
	}
	fmt.Printf("Empty directory to a saved browser reply in %s\n", time.Since(started).Round(time.Millisecond))
	if err := pendingComment(ctx, deploy, binary, filepath.Join(blog, "test.sqlite3")); err != nil {
		return err
	}
	return liveEdits(ctx, blog, "tram")
}

func checkCommentRoute(ctx context.Context, blog string) error {
	fmt.Println("$ tram routes")
	cmd := command(ctx, blog, "tram", "routes")
	cmd.Stdout = nil
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("tram routes: %w", err)
	}
	const want = "POST /posts/{post_id}/comments CommentsController.Create PostCommentsPath(postID) body"
	for line := range strings.Lines(string(out)) {
		if strings.Join(strings.Fields(line), " ") == want {
			return nil
		}
	}
	return fmt.Errorf("tram routes before migration: missing %q in\n%s", want, out)
}

func checkDeployment(ctx context.Context, blog, deploy, binary string) (err error) {
	// Use the database created by the CLI, with just the executable in the
	// working directory. Nothing in the deployed tree can serve source files.
	s, err := start(ctx, deploy, binary, filepath.Join(blog, "test.sqlite3"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
	path, err := publish(ctx, s, url.Values{})
	if err != nil {
		return err
	}
	if err := inlineComment(ctx, s, path); err != nil {
		return err
	}
	return browserComment(ctx, s, path)
}

const controllerTest = `package controllers_test

import (
	"testing"
	"BLOG/app/models"
	"BLOG/apptest"
	"BLOG/routes"
)

func TestAcceptance(t *testing.T) {
	for _, title := range []string{"First", "Second"} {
		t.Run(title, func(t *testing.T) {
			t.Parallel()
			s := apptest.New(t)
			before, err := models.Posts().All(s)
			if err != nil || len(before) != 0 {
				t.Fatalf("unclean state: %v, %v", before, err)
			}
			res := s.Post(routes.PostsPath(), apptest.Form{"title":title, "body":"Text"})
			post := apptest.Last(s, models.Posts())
			res.AssertRedirect(routes.PostPath(post.ID))
			s.Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": "A reply"})
			if apptest.Last(s, post.Comments()).Body != "A reply" {
				t.Fatal("reply was not saved")
			}
			after, err := models.Posts().All(s)
			if err != nil || len(after) != 1 || after[0].Title != title {
				t.Fatalf("unexpected state: %v, %v", after, err)
			}
		})
	}
}

func TestNamedFixture(t *testing.T) {
	for _, reply := range []string{"Private A", "Private B"} {
		t.Run(reply, func(t *testing.T) {
			t.Parallel()
			s := apptest.New(t)
			before, err := models.Posts().All(s)
			if err != nil || len(before) != 0 {
				t.Fatalf("unclean state: %v, %v", before, err)
			}
			var post models.Post = s.Fixtures().Post("first")
			s.Get(routes.PostPath(post.ID)).AssertContains(post.Published())
			s.Post(routes.PostCommentsPath(post.ID), apptest.Form{"body": reply}).AssertRedirect(routes.PostPath(post.ID))

			again := s.Fixtures().Post("first")
			rows, err := models.Posts().All(s)
			if err != nil || len(rows) != 1 || rows[0] != post || again != post || post.Title == "" || post.Body == "" {
				t.Fatalf("first: %+v, again: %+v, saved: %+v, %v", post, again, rows, err)
			}
			comments, err := again.Comments().All(s)
			if err != nil || len(comments) != 1 || comments[0].Body != reply {
				t.Fatalf("comments: %+v, %v", comments, err)
			}
		})
	}
}
`

func inlineComment(ctx context.Context, s *server, path string) error {
	page, err := s.page(ctx, path)
	if err != nil {
		return err
	}
	frames := regexp.MustCompile(`(?s)<turbo-frame\b[^>]*\bid=["']([^"']+)["'][^>]*>(.*?)</turbo-frame>`)
	for _, match := range frames.FindAllStringSubmatch(page, -1) {
		if !strings.Contains(match[2], path+"/comments") {
			continue
		}
		values := url.Values{"body": {"Inline reply"}}
		req, err := http.NewRequestWithContext(ctx, "POST", s.url+path+"/comments", strings.NewReader(values.Encode()))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Turbo-Frame", match[1])
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		for _, reply := range frames.FindAllStringSubmatch(string(body), -1) {
			if res.StatusCode == http.StatusOK && reply[1] == match[1] && strings.Contains(reply[2], "Inline reply") {
				return nil
			}
		}
		return errors.New("comment did not update the same Turbo Frame")
	}
	return errors.New("missing inline comment form in a Turbo Frame")
}
