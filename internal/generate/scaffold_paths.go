package generate

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// Ask Go with no OS or architecture selected, so even a suffix matching
// the host is detected. Scaffold identifiers never contain hyphens.
func scaffoldStem(name string) string {
	i := strings.LastIndexByte(name, '_')
	if i < 0 {
		return name
	}
	ctxt := build.Context{OpenFile: func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("package scaffold\n")), nil
	}}
	ok, err := ctxt.MatchFile("", name+".go")
	if err != nil || !ok || name[i:] == "_test" || name[i:] == "_gen" {
		return name[:i] + "-" + name[i+1:]
	}
	return name
}

// A controller directory may use another package name. Named models
// must match their directory because app imports use that spelling.
func scaffoldPackage(src fs.FS, dir, pkg string) (string, error) {
	if err := checkDirs(src, dir); errors.Is(err, fs.ErrNotExist) {
		return path.Base(dir), nil
	} else if err != nil {
		return "", err
	}
	entries, err := fs.ReadDir(src, dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		file := dir + "/" + name
		var data string
		ctxt := build.Default
		ctxt.OpenFile = func(string) (io.ReadCloser, error) {
			var err error
			data, err = readOutput(src, file)
			return io.NopCloser(strings.NewReader(data)), err
		}
		match, err := ctxt.MatchFile("", name)
		if err != nil {
			return "", err
		}
		if !match {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, data, parser.PackageClauseOnly)
		if err != nil {
			return "", err
		}
		got := f.Name.Name
		if strings.HasSuffix(name, "_test.go") && got != pkg {
			got = strings.TrimSuffix(got, "_test")
		}
		if got == "main" || got == "_" {
			return "", fmt.Errorf("%s: choose an importable package name instead of %s", file, got)
		}
		if pkg != "" && got != pkg {
			return "", fmt.Errorf("%s declares package %s, use package %s or choose another directory", file, f.Name.Name, pkg)
		}
		pkg = got
	}
	if pkg == "" {
		pkg = path.Base(dir)
	}
	return pkg, nil
}

// Don't seed a second copy alongside an older scaffold, or edit a parent
// when a different build could pick up the old controller as well.
func controllerStem(src fs.FS, pkg, table string) (string, error) {
	dir := path.Join("app/controllers", pkg)
	if err := checkDirs(src, dir); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	base := dir + "/" + table
	stem := dir + "/" + scaffoldStem(table)
	if stem != base {
		for _, suffix := range []string{".go", "_test.go"} {
			if err := checkOldPath(src, base+suffix, stem+suffix); err != nil {
				return "", err
			}
		}
	}
	return stem, nil
}

func modelStem(src fs.FS, pkg, key string) (string, error) {
	dir := modelDir(pkg)
	base := dir + "/" + key
	// The generated model must also fit after migration. An old PracticeGen
	// scaffold, for instance, could already own Practice's practice_gen.go.
	if err := checkGeneratedModel(src, base+"_gen.go"); err != nil {
		return "", err
	}
	stem := dir + "/" + scaffoldStem(key)
	switch {
	case stem == base, strings.HasSuffix(key, "_test"):
		// practice_test.go can contain ordinary tests for Practice.
		return stem, nil
	case strings.HasSuffix(key, "_gen"):
		return stem, checkGeneratedModel(src, base+".go")
	default:
		return stem, checkOldPath(src, base+".go", stem+".go")
	}
}

func checkGeneratedModel(src fs.FS, path string) error {
	_, err := readGenerated(src, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func checkOldPath(src fs.FS, old, next string) error {
	_, err := fs.Lstat(src, old)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("found %s: check for an older scaffold and resolve it before using %s", old, next)
}

// The new parent helper and child views share their packages with editable
// code. Check declarations without loading a package or its dependencies.
// Generated views can be stale, so use the signature in the HTML instead.
func checkViewNames(src fs.FS, dir, helperImport string, names ...string) error {
	if err := checkDirs(src, dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	entries, err := fs.ReadDir(src, dir)
	if err != nil {
		return err
	}
	// The new import can conflict with an existing package declaration,
	// but two files may import packages under the same name.
	reserved := names
	if helperImport != "" {
		reserved = append(names, helperImport)
	}
	pkg := path.Base(dir)
	for _, entry := range entries {
		path := dir + "/" + entry.Name()
		html := strings.HasSuffix(path, ".html")
		// Go always ignores these prefixes. Build tags and platform suffixes
		// can still select a file on another build.
		goFile := strings.HasSuffix(path, ".go") && !strings.HasPrefix(entry.Name(), ".") && !strings.HasPrefix(entry.Name(), "_")
		if entry.IsDir() || (!html && !goFile) {
			continue
		}
		data, err := readOutput(src, path)
		if err != nil {
			return err
		}
		if html {
			first, _, _ := strings.Cut(data, "\n")
			sig, _ := directive(first, "view")
			fn := viewFunction(sig)
			if fn == "" {
				continue
			}
			for _, name := range reserved {
				if name == fn || name == templateName(fn) {
					return fmt.Errorf("%s already declares %s", path, name)
				}
			}
			continue
		}
		// An unfinished edit in an unrelated helper need not block a scaffold.
		if !slices.ContainsFunc(reserved, func(name string) bool { return strings.Contains(data, name) }) {
			continue
		}
		if strings.HasSuffix(path, "_gen.go") && generatedViewPackage(path, data) == pkg {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, data, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("cannot check view names in %s: %w", path, err)
		}
		if f.Name.Name == pkg {
			if name := viewNameConflict(f, reserved, names); name != "" {
				return fmt.Errorf("%s already declares %s", path, name)
			}
		}
	}
	return nil
}

// Visit package declarations and explicit imports, not methods or locals.
func viewNameConflict(file *ast.File, reserved, declarations []string) string {
	var conflict string
	check := func(id *ast.Ident) {
		if id != nil && slices.Contains(reserved, id.Name) {
			conflict = id.Name
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch d := n.(type) {
		case *ast.File, *ast.GenDecl:
			return true
		case *ast.FuncDecl:
			if d.Recv == nil {
				check(d.Name)
			}
		case *ast.ImportSpec:
			if d.Name != nil && slices.Contains(declarations, d.Name.Name) {
				conflict = d.Name.Name
			}
		case *ast.TypeSpec:
			check(d.Name)
		case *ast.ValueSpec:
			for _, id := range d.Names {
				check(id)
			}
		}
		return false
	})
	return conflict
}
