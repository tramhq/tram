package dev

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// A command-line overlay overrides GOFLAGS, including flags persisted
// through GOENV. Ask the app's own toolchain once per watcher.
func (env *builder) checkOverlay(ctx context.Context, cmd *exec.Cmd, log io.Writer) error {
	if env.checkedOverlay {
		return nil
	}
	probe := exec.CommandContext(ctx, cmd.Path, "env", "GOFLAGS")
	probe.Dir, probe.Env = cmd.Dir, cmd.Environ()
	flags, err := probe.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go env GOFLAGS: %w: %s", err, flags)
	}
	// GOFLAGS allows quotes around an entire flag, including its value.
	for _, flag := range regexp.MustCompile(`"[^"]*"|'[^']*'|[^ \t\r\n]+`).FindAllString(string(flags), -1) {
		name, _, _ := strings.Cut(strings.Trim(flag, "\"'"), "=")
		if name == "-overlay" || name == "--overlay" {
			env.userOverlay = true
			fmt.Fprintln(log, "tram dev: using -overlay from GOFLAGS. Concurrent saves may affect compilation.")
			break
		}
	}
	env.checkedOverlay = true
	return nil
}

// Go hashes a file for the build cache before the compiler reads it. If a
// save lands in between, even retrying can return the wrong cached binary.
// Keep the app's module directory and give both readers the same bytes.
func (env *builder) compile(ctx context.Context, cmd *exec.Cmd, work string, sources snapshot, log io.Writer, timing *commandTiming) error {
	if err := env.checkOverlay(ctx, cmd, log); err != nil {
		return err
	}
	if env.userOverlay {
		cmd.Stdout, cmd.Stderr = log, log
		cmd.Args = append(cmd.Args, ".")
		return timing.run(cmd)
	}
	root, err := filepath.Abs(filepath.Join(work, ".src"))
	if err != nil {
		return err
	}
	app, err := filepath.Abs(cmd.Dir)
	if err != nil {
		return err
	}
	path := filepath.Join(root, ".overlay.json")
	if err := env.writeOverlay(ctx, app, root, path, sources); err != nil {
		return err
	}
	cmd.Args = append(cmd.Args, "-overlay="+path, ".")
	// Compiler diagnostics, including relative //line directives in
	// generated views, can name the backing files. Show app paths.
	var diagnostics bytes.Buffer
	cmd.Stdout, cmd.Stderr = &diagnostics, &diagnostics
	err = timing.run(cmd)
	if diagnostics.Len() > 0 {
		text := diagnostics.String()
		sep := string(filepath.Separator)
		text = strings.ReplaceAll(text, root+sep, "."+sep)
		if rel, e := filepath.Rel(app, root); e == nil {
			text = strings.NewReplacer("."+sep+rel+sep, "."+sep, rel+sep, "."+sep).Replace(text)
		}
		fmt.Fprint(log, text)
	}
	return err
}

// One watcher runs one compiler at a time. Reuse its private files between
// builds. Recreate the tree after a rename or failed write so an old file
// can never hide a directory or supply the contents of a new source.
func (env *builder) writeOverlay(ctx context.Context, app, root, path string, sources snapshot) error {
	files := make(map[string][]byte, len(sources))
	for name, file := range sources {
		if name != "go.mod" && name != "go.sum" {
			files[name] = file.data
		}
	}
	for name, data := range env.generation.Outputs() {
		files[name] = data
	}
	previous := env.overlayFiles
	env.overlayFiles = nil
	for name := range previous {
		if _, ok := files[name]; !ok {
			previous = nil
			break
		}
	}
	if previous == nil {
		if err := os.RemoveAll(root); err != nil {
			return err
		}
	}
	overlay := struct{ Replace map[string]string }{make(map[string]string, len(files))}
	for name, data := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		dst := filepath.Join(root, filepath.FromSlash(name))
		overlay.Replace[name] = dst
		if old, ok := previous[name]; ok && bytes.Equal(old, data) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return err
		}
		if strings.HasSuffix(name, ".go") {
			data = linePaths(filepath.Dir(filepath.Join(app, filepath.FromSlash(name))), data)
		}
		if err := os.WriteFile(dst, data, 0600); err != nil {
			return err
		}
	}
	if previous == nil || len(previous) != len(files) {
		config, err := json.Marshal(overlay)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, config, 0600); err != nil {
			return err
		}
	}
	env.overlayFiles = files
	return nil
}

// A relative line directive resolves beside the compiler's input file.
// Keep stack traces pointing into the app, even when another build reuses
// Go's cache. Only rewrite comments, never matching text in a raw string.
func linePaths(dir string, data []byte) []byte {
	if !bytes.Contains(data, []byte("//line ")) && !bytes.Contains(data, []byte("/*line ")) {
		return data
	}
	file := token.NewFileSet().AddFile("", -1, len(data))
	var scan scanner.Scanner
	scan.Init(file, data, func(token.Position, string) {}, scanner.ScanComments)
	var out bytes.Buffer
	prev := 0
	for {
		pos, tok, lit := scan.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.COMMENT {
			continue
		}
		offset := file.Offset(pos)
		if !(strings.HasPrefix(lit, "/*line ") || strings.HasPrefix(lit, "//line ") && (offset == 0 || data[offset-1] == '\n')) {
			continue
		}
		name := lit[len("//line "):]
		if !strings.Contains(name, ":") || strings.HasPrefix(name, ":") || filepath.IsAbs(name) {
			continue
		}
		start := offset + len("//line ")
		out.Write(data[prev:start])
		out.WriteString(dir)
		out.WriteByte(filepath.Separator)
		prev = start
	}
	if prev == 0 {
		return data
	}
	out.Write(data[prev:])
	return out.Bytes()
}
