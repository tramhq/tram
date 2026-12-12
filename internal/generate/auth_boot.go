package generate

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/tramhq/tram/internal/project/starter"
)

//go:embed auth_boot
var authBootFiles embed.FS

// StartupExample shows how to connect a file that belongs to the app.
type StartupExample struct {
	Name, Source string
}

// Only replace untouched tram new entry points. Leave every other edit
// to the owner, even if the file looks like it already installs auth.
func authBoot(plan *seedPlan, module string, keepCustomStartup bool) ([]StartupExample, error) {
	var examples []StartupExample
	repl := strings.NewReplacer("APP/", module+"/", "APP_NAME", path.Base(module))
	for _, name := range []string{"main.go", "cmd/migrate/main.go", "db/setup/setup.go"} {
		data, err := authBootFiles.ReadFile("auth_boot/" + name + ".tmpl")
		if err != nil {
			return nil, err
		}
		want := repl.Replace(strings.ReplaceAll(string(data), "\r\n", "\n"))
		old, err := plan.read(name)
		if errors.Is(err, fs.ErrNotExist) {
			if name != "db/setup/setup.go" {
				return nil, fmt.Errorf("missing %s. Restore it or add this file and rerun go tool tram generate auth:\n%s", name, want)
			}
			plan.next[name] = want
			continue
		}
		if err != nil {
			return nil, err
		}
		if matchesStartup(name, old, want) {
			continue
		}
		if name != "db/setup/setup.go" {
			original, err := starter.Render(name+".tmpl", module)
			if err != nil {
				return nil, err
			}
			if matchesStartup(name, old, strings.ReplaceAll(original, "\r\n", "\n")) {
				plan.next[name] = lineEndings(want, old)
				continue
			}
		}
		if !keepCustomStartup {
			return nil, fmt.Errorf("%s has custom startup code. No files changed. To keep custom startup files and get examples to merge by hand, run go tool tram generate auth --keep-custom-startup", name)
		}
		examples = append(examples, StartupExample{name, want})
	}
	return examples, nil
}

func matchesStartup(name, old, template string) bool {
	return old == lineEndings(template, old) ||
		name == "main.go" && old == lineEndings(beforeSIGTERM(template), old)
}

// Reconstruct the previous main.go from Tram's template only. Never
// remove or normalize signal handling in an app's own startup code.
func beforeSIGTERM(src string) string {
	return strings.NewReplacer(
		"\t\"syscall\"\n", "",
		"\tctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM)\n\tdefer stop()\n", "",
	).Replace(src)
}
