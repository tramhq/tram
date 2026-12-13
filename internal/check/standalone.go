package main

import (
	"context"
	"crypto/rand"
	"debug/buildinfo"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
)

func standalone(ctx context.Context, dir string) error {
	if err := deployedBlog(ctx, dir, false); err != nil {
		return err
	}
	return checkArchiveSource(ctx, dir, deployedBinary(dir))
}

func browser(ctx context.Context, dir string) error {
	return deployedBlog(ctx, dir, true)
}

func deployedBlog(ctx context.Context, dir string, useBrowser bool) error {
	return withDeployment(ctx, dir, func(binary, database string) (err error) {
		s, err := start(ctx, filepath.Dir(binary), binary, database)
		if err != nil {
			return err
		}
		defer func() {
			// The SIGTERM check waits for the process itself.
			if s.cmd.ProcessState == nil {
				err = errors.Join(err, s.stop())
			}
			err = errors.Join(err, s.verifyStopped())
		}()
		author, token, err := signIn(ctx, s, binary, database, rand.Text())
		if err != nil {
			return err
		}
		path, err := publish(ctx, author, url.Values{"_csrf": {token}, "byline": {"Drew & team"}})
		if err != nil {
			return err
		}
		location, err := s.post(ctx, path+"/comments", url.Values{"body": {"Hello & welcome"}})
		if err != nil {
			return err
		}
		if location != path {
			return fmt.Errorf("comment redirected to %q instead of %q", location, path)
		}
		if err := s.get(ctx, path, "Hello &amp; welcome"); err != nil {
			return err
		}
		if err := s.get(ctx, path+"/comments", "By Drew &amp; team"); err != nil {
			return err
		}
		if err := s.get(ctx, path+"/comments", "Hello &amp; welcome"); err != nil {
			return err
		}
		if err := inlineComment(ctx, s, path); err != nil {
			return err
		}
		if useBrowser {
			if err := browserComment(ctx, s, path); err != nil {
				return err
			}
			if err := browserComment(ctx, s, path+"/comments"); err != nil {
				return err
			}
			if runtime.GOOS != "linux" {
				return nil
			}
			story, err := author.post(ctx, "/posts", url.Values{
				"_csrf": {token}, "title": {"Morning edition"}, "body": {"Local news"},
			})
			if err != nil {
				return err
			}
			return browserMaintenance(ctx, s, binary, database, story)
		}
		if err := compareArchive(ctx, s, binary, database); err != nil {
			return err
		}
		if runtime.GOOS == "linux" {
			return replyDuringShutdown(ctx, s, binary, database, path)
		}
		return nil
	})
}

func deployedBinary(dir string) string {
	return filepath.Join(dir, "deploy", "blog.exe")
}

func withDeployment(ctx context.Context, dir string, check func(binary, database string) error) error {
	deploy := filepath.Join(dir, "deploy")
	if err := os.Mkdir(deploy, 0755); err != nil {
		return err
	}
	binary := deployedBinary(dir)
	if err := command(ctx, dir, "go", "build", "-o", binary, ".").Run(); err != nil {
		return err
	}
	if err := verifyBinary(binary); err != nil {
		return err
	}
	return databases(ctx, dir, func(database string) (err error) {
		cmd := command(ctx, deploy, binary, "migrate")
		cmd.Env = append(cmd.Env, "DATABASE_URL="+database)
		if err := cmd.Run(); err != nil {
			return err
		}
		return check(binary, database)
	})
}

const postTitle = "Tram <news>"

func publish(ctx context.Context, s *server, form url.Values) (string, error) {
	if err := s.get(ctx, "/posts", `name="title"`); err != nil {
		return "", err
	}
	form.Set("title", postTitle)
	form.Set("body", "First edition")
	path, err := s.post(ctx, "/posts", form)
	if err != nil {
		return "", err
	}
	if !regexp.MustCompile(`^/posts/[1-9][0-9]*$`).MatchString(path) {
		return "", fmt.Errorf("unexpected post location: %q", path)
	}
	for _, check := range []struct{ path, text string }{
		{"/posts", "Tram &lt;news&gt;"},
		{"/posts", `href="` + path + `"`},
		{path, "First edition"},
		{path, `action="` + path + `/comments"`},
	} {
		if err := s.get(ctx, check.path, check.text); err != nil {
			return "", err
		}
	}
	return path, nil
}

func verifyBinary(binary string) error {
	info, err := buildinfo.ReadFile(binary)
	if err != nil {
		return err
	}
	if !slices.Contains(info.Settings, debug.BuildSetting{Key: "CGO_ENABLED", Value: "0"}) {
		return errors.New("standalone binary is missing CGO_ENABLED=0")
	}
	return nil
}
