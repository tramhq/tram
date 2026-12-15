// Command tram manages a Tram application from its module root.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/tramhq/tram/internal/dev"
	"github.com/tramhq/tram/internal/generate"
	"github.com/tramhq/tram/internal/project"
	"golang.org/x/mod/modfile"
)

var usage = errors.New("usage: tram new [--reader] NAME | generate [--check | auth [--keep-custom-startup] | dockerfile | migration add table field:type | scaffold Model field:type ...] | db:status | db:migrate | routes | dev | test\nRun tram --help for details.")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err == nil {
		return
	}
	if errors.Is(err, usage) {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	fmt.Fprintln(os.Stderr, "tram:", err)
	os.Exit(1)
}

func run(ctx context.Context, args []string) error {
	if text := helpText(args); text != "" {
		_, err := fmt.Println(text)
		return err
	}
	if len(args) > 0 && args[0] == "new" {
		args = args[1:]
		create := project.New
		if len(args) > 0 && args[0] == "--reader" {
			create = project.NewReader
			args = args[1:]
		}
		if len(args) != 1 {
			return usage
		}
		name := args[0]
		if err := create(ctx, ".", name); err != nil {
			return err
		}
		fmt.Printf("Created %s. Run cd %s and go tool tram test.\n", name, name)
		return nil
	}
	// A bare name asks Go to choose the app's tool. An explicit path,
	// including one supplied by go tool or go run, already chose a CLI.
	// Without a module, keep routes and the normal root diagnostics.
	if os.Args[0] == "tram" && len(args) > 0 {
		if _, err := os.Stat("go.mod"); !errors.Is(err, os.ErrNotExist) {
			return appTool(ctx, args)
		}
	}
	if len(args) >= 2 && args[0] == "generate" && args[1] == "auth" {
		keep := len(args) == 3 && args[2] == "--keep-custom-startup"
		if len(args) != 2 && !keep {
			return usage
		}
		if err := requireMigrationCommand(ctx, args[0]); err != nil {
			return err
		}
		result, err := generate.Auth(ctx, ".", keep)
		if err != nil {
			return err
		}
		for _, name := range result.Files {
			fmt.Println(name)
		}
		if len(result.StartupExamples) > 0 {
			fmt.Println("\nTram kept your custom startup files. Merge these examples by hand before migrating. Keep your hooks and schedules.")
			for _, example := range result.StartupExamples {
				fmt.Printf("\n// %s\n%s", example.Name, example.Source)
			}
			fmt.Println("\nAfter merging the startup changes, run")
		} else {
			fmt.Println("\nReview these files, then run")
		}
		fmt.Println(`  go get ./cmd/migrate
  go tool tram db:migrate
  go tool tram test
  go run . account:add --dev
  go tool tram dev

Sign in or sign out at http://127.0.0.1:3000/sessions
Request a reset at /passwords and find the code at /_tram/mail.
Public actions remain public. Call auth.Require(ctx) in each action you want to protect.`)
		return nil
	}
	if len(args) == 2 && args[0] == "generate" && args[1] == "--check" {
		if err := requireAppRoot(ctx, args[0]); err != nil {
			return err
		}
		return generate.Check(ctx, ".")
	}
	if len(args) == 2 && args[0] == "generate" && args[1] == "dockerfile" {
		if err := requireAppRoot(ctx, args[0]); err != nil {
			return err
		}
		if err := generate.Dockerfile(ctx, "."); err != nil {
			return err
		}
		fmt.Println("Dockerfile")
		fmt.Println("Review the build and run commands at the top of Dockerfile.")
		return nil
	}
	if len(args) == 5 && args[0] == "generate" && args[1] == "migration" && args[2] == "add" {
		if err := requireMigrationCommand(ctx, args[0]); err != nil {
			return err
		}
		path, err := generate.AddColumn(ctx, ".", args[3], args[4], registeredVersions)
		if err != nil {
			return err
		}
		_, err = fmt.Printf("%s\nReview the migration and check DATABASE_URL, then run go tool tram db:migrate and go tool tram test.\n", path)
		return err
	}
	if len(args) >= 3 && args[0] == "generate" && args[1] == "scaffold" {
		if err := requireMigrationCommand(ctx, args[0]); err != nil {
			return err
		}
		files, err := generate.Scaffold(ctx, ".", args[2], args[3:], registeredVersions)
		if err != nil {
			return err
		}
		for _, name := range files {
			fmt.Println(name)
		}
		fmt.Println("Scaffold actions stay public. Anyone can submit forms and see saved values. Use go tool tram generate auth for credentials.")
		fmt.Println("Run go tool tram db:migrate after your last scaffold, then go tool tram test.")
		return nil
	}
	if len(args) != 1 {
		return usage
	}
	switch args[0] {
	case "routes":
		// A route declaration alone is enough, even without a module.
		err := generate.ListRoutes(ctx, ".", os.Stdout)
		if errors.Is(err, os.ErrNotExist) {
			if _, modErr := os.Stat("go.mod"); errors.Is(modErr, os.ErrNotExist) {
				return fmt.Errorf("%w. Run go tool tram routes from the app folder containing go.mod", err)
			}
		}
		return err
	case "dev":
		if err := requireAppRoot(ctx, args[0]); err != nil {
			return err
		}
		// A controlling process can close its pipe to stop dev, including on
		// Windows. A terminal or a redirected file has no such meaning.
		if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeNamedPipe != 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithCancel(ctx)
			defer cancel()
			go func() {
				io.Copy(io.Discard, os.Stdin)
				cancel()
			}()
		}
		return dev.Run(ctx, ".", os.Getenv("ADDR"))
	case "generate":
		if err := requireAppRoot(ctx, args[0]); err != nil {
			return err
		}
		return generate.Run(ctx, ".")
	case "db:status":
		if err := requireMigrationCommand(ctx, args[0]); err != nil {
			return err
		}
		return migrationStatus(ctx)
	case "db:migrate":
		if err := requireMigrationCommand(ctx, args[0]); err != nil {
			return err
		}
		if err := migrateAndDump(ctx); err != nil {
			return err
		}
		if err := generate.Run(ctx, "."); err != nil {
			switch {
			case errors.Is(err, generate.ErrModelFields):
				return fmt.Errorf("database migrated and schema saved: %w. Check the recorded schema. Editing a recorded version has no effect on this database. Plan and test a safe repair on a copy.", err)
			case errors.Is(err, generate.ErrNoWritableField):
				return fmt.Errorf("database migrated and schema saved: %w", err)
			}
			return fmt.Errorf("database migrated and schema saved, fix the input and run go tool tram generate: %w", err)
		}
		return nil
	case "test":
		if err := requireAppRoot(ctx, args[0]); err != nil {
			return err
		}
		if err := generate.Run(ctx, "."); err != nil {
			return err
		}
		return goCommand(ctx, "test", "-count=1", "./...")
	default:
		return usage
	}
}

func appTool(ctx context.Context, args []string) error {
	if err := requireAppRoot(ctx, args[0]); err != nil {
		return err
	}
	// A sibling in the workspace can supply a tool the app never declared.
	const path = "github.com/tramhq/tram/cmd/tram"
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return err
	}
	mod, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(mod.Tool, func(tool *modfile.Tool) bool { return tool.Path == path }) {
		return errors.New("check the app folder and restore 'tool " + path + "' in go.mod")
	}
	goPath, err := exec.LookPath("go")
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return syscall.Exec(goPath, append([]string{"go", "tool", path}, args...), os.Environ())
}

// Go can find the enclosing module from a subdirectory. Tram's file names
// and relative database paths are resolved from the current directory.
func requireAppRoot(ctx context.Context, command string) error {
	stat := os.Stat
	if command == "db:migrate" {
		// Regeneration reads go.mod through os.Root. Reject a link it cannot
		// follow before running the migration, while status can still work.
		root, err := os.OpenRoot(".")
		if err != nil {
			return err
		}
		defer root.Close()
		stat = root.Stat
	}
	info, err := stat("go.mod")
	if errors.Is(err, os.ErrNotExist) {
		if command == "db:migrate" || command == "db:status" {
			return fmt.Errorf("go.mod: %w. In the app folder containing go.mod, check DATABASE_URL, then run go tool tram %s. Relative paths start there", os.ErrNotExist, command)
		}
		return fmt.Errorf("%w. Run go tool tram --help from the app folder containing go.mod", err)
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("expected go.mod to be a regular file")
	}
	included, err := workspaceIncludesApp(ctx)
	if err == nil && included {
		return nil
	}
	inspect := "Run go env GOWORK and go list -m for details. Confirm the app folder"
	retry := "..."
	if command == "db:migrate" || command == "db:status" {
		inspect += " and DATABASE_URL"
		retry = command
	}
	if err != nil {
		return errors.New("cannot verify go.mod against the Go workspace. " + inspect)
	}
	return fmt.Errorf("the active Go workspace has no match for this folder and module path. %s. To use this app alone, retry with GOWORK=off go tool tram %s", inspect, retry)
}

func workspaceIncludesApp(ctx context.Context) (bool, error) {
	if os.Getenv("GOWORK") == "off" {
		return true, nil
	}
	// GOFLAGS can change the output format or hide an inherited workspace.
	work, err := exec.CommandContext(ctx, "go", "env", "-changed=false", "-json=false", "GOWORK").Output()
	if err != nil {
		return false, err
	}
	if name := strings.TrimSpace(string(work)); name == "" || name == "off" {
		return true, nil
	}

	// GOMOD can name this app even when Go resolves its imports from a
	// sibling copy. An overlay can change which folder owns the module path
	// Tram reads from disk. Match both names on the same main module.
	dir, err := os.Getwd()
	if err != nil {
		return false, err
	}
	module, err := appModulePath()
	if err != nil {
		return false, err
	}
	modules, err := exec.CommandContext(ctx, "go", "list", "-m", "-json=false", "-f", `{{printf "%q %q" .Dir .Path}}`).Output()
	if err != nil {
		return false, err
	}
	return slices.Contains(strings.Split(string(modules), "\n"), fmt.Sprintf("%q %q", dir, module)), nil
}

func requireMigrationCommand(ctx context.Context, command string) error {
	if err := requireAppRoot(ctx, command); err != nil {
		return err
	}
	// Check the package directory only. Its Go files may be renamed or broken.
	info, err := os.Stat("cmd/migrate")
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w. Readers skip this command. If this app owns its schema, restore cmd/migrate", err)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("expected cmd/migrate to be a directory")
	}
	return nil
}

// Generation refuses to write through a linked directory. Check before
// applying migrations, even when the link points back inside the app.
func statSchemaDump() (os.FileInfo, error) {
	dir, err := os.Lstat("db")
	if err != nil {
		return nil, err
	}
	if !dir.IsDir() {
		return nil, errors.New("use a directory for db. Generation cannot use a link")
	}
	return os.Lstat("db/schema.json")
}

// Only the migration entry point needs to build. Even a no-op refreshes
// the dump, so the entire command can be retried after a failure.
func migrateAndDump(ctx context.Context) error {
	before, err := statSchemaDump()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if before != nil && before.Mode().IsRegular() {
		// Keep the old file alive so its identity cannot be reused if
		// cmd/migrate replaces the dump more than once.
		old, err := os.Open("db/schema.json")
		if err != nil {
			return err
		}
		defer old.Close()
	}

	if err := goCommand(ctx, "run", "./cmd/migrate"); err != nil {
		return fmt.Errorf("migration or schema dump failed, fix it and retry go tool tram db:migrate: %w", err)
	}
	after, err := statSchemaDump()
	if err != nil || !after.Mode().IsRegular() || os.SameFile(before, after) {
		return errors.New(`cmd/migrate did not replace db/schema.json. Migrations may have committed. Check go tool tram db:status. Do not edit a recorded version. Pass "db/schema.json" to db.Migrate and retry go tool tram db:migrate.`)
	}
	return nil
}

func goCommand(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
