package main

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

const (
	tramModule        = "github.com/tramhq/tram"
	consumerInitial   = "v0.0.0-20260101000000-0123456789ab"
	consumerUpgrade   = "v0.0.1-local"
	upgradeDependency = "github.com/chromedp/cdproto"
)

// Both synthetic versions contain today's framework. This catches mistakes in
// module packaging, version selection and upgrades with existing data. A real
// release still needs a consumer of the actual distributed versions.
func consumer(ctx context.Context) (err error) {
	dir, err := os.MkdirTemp("", "tram-consumer-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, removeTemp(dir)) }()
	proxy := filepath.Join(dir, "proxy")
	if err := consumerProxy(ctx, proxy); err != nil {
		return err
	}

	// Warm public dependencies (including tests needed by go mod tidy) against
	// the repository sums. Only local file proxies can serve the installed app.
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(proxy, name), data, 0644); err != nil {
			return err
		}
	}
	if err := command(ctx, proxy, "go", "mod", "download", "all").Run(); err != nil {
		return err
	}
	cache := command(ctx, ".", "go", "env", "GOMODCACHE")
	cache.Stdout = nil
	out, err := cache.Output()
	if err != nil {
		return err
	}
	download := filepath.Join(strings.TrimSpace(string(out)), "cache", "download")
	// Reuse public checksum proofs for offline runs when available.
	proofs := filepath.Join(dir, "mod", "cache", "download", "sumdb")
	if err := os.CopyFS(proofs, os.DirFS(filepath.Join(download, "sumdb"))); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	env := []string{
		"GOBIN=" + dir, "GOMODCACHE=" + filepath.Join(dir, "mod"), "GOFLAGS=-modcacherw",
		"GOPROXY=" + fileProxy(proxy) + "," + fileProxy(download),
		"GONOPROXY=none", "GONOSUMDB=" + tramModule, "GOTOOLCHAIN=local",
	}
	install := command(ctx, dir, "go", "install", tramModule+"/cmd/tram@"+consumerInitial)
	install.Env = append(install.Env, env...)
	if err := install.Run(); err != nil {
		return fmt.Errorf("go install: %w", err)
	}
	cli := filepath.Join(dir, "tram")
	if runtime.GOOS == "windows" {
		cli += ".exe"
	}
	return databases(ctx, dir, func(database string) error {
		root, err := os.MkdirTemp(dir, "user-*")
		if err != nil {
			return err
		}
		step := func(cwd string, args ...string) error {
			cmd := command(ctx, cwd, args...)
			cmd.Env = append(cmd.Env, env...)
			cmd.Env = append(cmd.Env, "DATABASE_URL="+database)
			if strings.HasPrefix(database, "postgres") {
				cmd.Env = append(cmd.Env, "TRAM_TEST_POSTGRES_URL="+database)
			}
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("%s: %w", filepath.Base(args[0])+" "+strings.Join(args[1:], " "), err)
			}
			return nil
		}
		return consumerApp(ctx, root, cli, database, step)
	})
}

func consumerApp(ctx context.Context, root, cli, database string, step func(string, ...string) error) error {
	app := filepath.Join(root, "journal")
	deploy := filepath.Join(root, "deploy")
	if err := os.Mkdir(deploy, 0755); err != nil {
		return err
	}
	if err := step(root, cli, "new", "journal"); err != nil {
		return err
	}
	binary := filepath.Join(deploy, "journal.exe")
	deployJournal := func(version string) error {
		if err := step(app, "go", "tool", "tram", "test"); err != nil {
			return err
		}
		if err := step(app, "go", "build", "-o", binary, "."); err != nil {
			return err
		}
		if err := verifyBinary(binary); err != nil {
			return err
		}
		if err := verifyTram(binary, version); err != nil {
			return err
		}
		return step(deploy, binary, "migrate")
	}
	var path string
	for _, version := range []string{consumerInitial, consumerUpgrade} {
		fmt.Println("Deploying", tramModule, version)
		if version == consumerInitial {
			if err := step(app, "go", "tool", "tram", "generate", "scaffold", "Post", "title:string", "body:text"); err != nil {
				return err
			}
			if err := step(app, "go", "tool", "tram", "generate", "scaffold", "Comment", "post:references", "body:text"); err != nil {
				return err
			}
		} else {
			if err := verifyUpgradeSum(app, consumerInitial); err != nil {
				return err
			}
			if err := step(app, "go", "get", tramModule+"@"+consumerUpgrade); err != nil {
				return err
			}
			// Resolve new tool imports before running the upgraded CLI.
			if err := step(app, "go", "mod", "tidy"); err != nil {
				return err
			}
			if err := verifyUpgradeSum(app, consumerUpgrade); err != nil {
				return err
			}
			if err := step(app, "go", "tool", "tram", "generate", "scaffold", "Note", "body:text"); err != nil {
				return err
			}
			if err := step(app, "go", "tool", "tram", "generate", "migration", "add", "posts", "reading_minutes:integer"); err != nil {
				return err
			}
			// Make the old post exercise the new field after upgrade and auth.
			show, err := os.OpenFile(filepath.Join(app, "app/views/posts/show.html"), os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				return err
			}
			_, err = show.WriteString("{{ if record.ReadingMinutes == 0 }}<p>Reading time not supplied</p>{{ end }}\n")
			if err := errors.Join(err, show.Close()); err != nil {
				return err
			}
			// Build the status helper with the upgraded module and pending Note.
			if err := step(app, "go", "tool", "tram", "db:status"); err != nil {
				return err
			}
		}
		if err := step(app, "go", "tool", "tram", "db:migrate"); err != nil {
			return err
		}
		if err := step(app, "go", "mod", "tidy"); err != nil {
			return err
		}
		if err := deployJournal(version); err != nil {
			return err
		}
		var err error
		path, err = consumerRequest(ctx, binary, database, path)
		if err != nil {
			return err
		}
	}

	// Opt in only after proving the anonymous app and its upgrade.
	if err := step(app, "go", "tool", "tram", "generate", "auth"); err != nil {
		return err
	}
	if err := step(app, "go", "get", "./cmd/migrate"); err != nil {
		return err
	}
	if err := step(app, "go", "tool", "tram", "db:migrate"); err != nil {
		return err
	}
	// The blog and journal compile different account views. Check the journal
	// with its pinned tool before testing or deploying the migrated app.
	if err := step(app, "go", "tool", "tram", "generate", "--check"); err != nil {
		return err
	}
	if err := compareAuth(app); err != nil {
		return err
	}
	if err := deployJournal(consumerUpgrade); err != nil {
		return err
	}
	return consumerAuth(ctx, binary, database, path)
}

// A go.mod checksum alone won't let Go build the pinned tool.
func verifyUpgradeSum(app, version string) error {
	sums, err := os.ReadFile(filepath.Join(app, "go.sum"))
	if err != nil {
		return err
	}
	found := false
	for line := range strings.Lines(string(sums)) {
		fields := strings.Fields(line)
		if len(fields) == 3 && fields[0] == upgradeDependency && !strings.HasSuffix(fields[1], "/go.mod") {
			found = true
			break
		}
	}
	if found != (version == consumerUpgrade) {
		return fmt.Errorf("expected a checksum for %s only after upgrade, checking %s", upgradeDependency, version)
	}
	return nil
}

func verifyTram(binary, version string) error {
	info, err := buildinfo.ReadFile(binary)
	if err != nil {
		return err
	}
	for _, dep := range info.Deps {
		if dep.Path == tramModule && dep.Version == version && dep.Replace == nil && dep.Sum != "" {
			return nil
		}
	}
	return fmt.Errorf("expected an unreplaced dependency on %s@%s", tramModule, version)
}

func consumerRequest(ctx context.Context, binary, database, path string) (published string, err error) {
	s, err := start(ctx, filepath.Dir(binary), binary, database)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, s.stop(), s.verifyStopped()) }()
	if _, err := s.expect(ctx, "GET", "/sessions", nil, http.StatusNotFound); err != nil {
		return "", fmt.Errorf("before generate auth: %w", err)
	}
	if path == "" {
		path, err = publish(ctx, s, url.Values{})
		if err != nil {
			return "", err
		}
		return path, inlineComment(ctx, s, path)
	}
	return path, verifyJournal(ctx, s, path)
}

func verifyJournal(ctx context.Context, s *server, path string) error {
	page, err := s.page(ctx, path)
	if err != nil {
		return err
	}
	for _, want := range []string{"<h1>Tram &lt;news&gt;</h1>", "First edition", "Inline reply", "Reading time not supplied"} {
		if strings.Count(page, want) != 1 {
			return fmt.Errorf("after upgrade: expected %q once on %s", want, path)
		}
	}
	return s.get(ctx, "/notes", `name="body"`)
}

func fileProxy(dir string) string {
	return (&url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(dir), "/")}).String()
}

type moduleFile string

func (f moduleFile) Path() string                 { return string(f) }
func (f moduleFile) Lstat() (os.FileInfo, error)  { return os.Lstat(f.Path()) }
func (f moduleFile) Open() (io.ReadCloser, error) { return os.Open(f.Path()) }

type upgradeFile struct{ moduleFile }

func (upgradeFile) Path() string { return "cmd/tram/upgrade.go" }

func consumerProxy(ctx context.Context, root string) error {
	// Include only the Go sources and embedded files in the public packages
	// and CLI dependency graph. No Git history, blog or local app files.
	const files = `{{if and .Module .Module.Main}}{{range .GoFiles}}{{$.ImportPath}}/{{.}}{{"\n"}}{{end}}{{range .EmbedFiles}}{{$.ImportPath}}/{{.}}{{"\n"}}{{end}}{{end}}`
	list := command(ctx, ".", "go", "list", "-mod=readonly", "-deps", "-f", files, "./cmd/tram", "./app", "./apptest/...", "./auth", "./cache", "./db", "./jobs", "./mail", "./route", "./storage/...", "./view")
	list.Stdout = nil
	out, err := list.Output()
	if err != nil {
		return err
	}
	sources := []zip.File{moduleFile("go.mod"), moduleFile("go.sum")}
	for name := range strings.Lines(string(out)) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(name), tramModule+"/"); ok {
			sources = append(sources, moduleFile(path))
		}
	}
	dir := filepath.Join(root, tramModule, "@v")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		return err
	}
	for _, version := range []string{consumerInitial, consumerUpgrade} {
		if version == consumerUpgrade {
			// Make the upgraded CLI need a new checksum. Only our browser
			// checks normally import this module, so it's already cached.
			extra := filepath.Join(root, "upgrade.go")
			source := fmt.Sprintf("package main\nimport _ %q\n", upgradeDependency+"/cdp")
			if err := os.WriteFile(extra, []byte(source), 0644); err != nil {
				return err
			}
			sources = append(sources, upgradeFile{moduleFile(extra)})
		}
		prefix := filepath.Join(dir, version)
		info := fmt.Sprintf(`{"Version":%q,"Time":"2026-01-01T00:00:00Z"}`, version)
		if err := os.WriteFile(prefix+".info", []byte(info), 0644); err != nil {
			return err
		}
		if err := os.WriteFile(prefix+".mod", mod, 0644); err != nil {
			return err
		}
		f, err := os.Create(prefix + ".zip")
		if err != nil {
			return err
		}
		if err := errors.Join(zip.Create(f, module.Version{Path: tramModule, Version: version}, sources), f.Close()); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "list"), []byte(consumerUpgrade+"\n"), 0644)
}
