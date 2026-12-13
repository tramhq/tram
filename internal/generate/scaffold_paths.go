package generate

import (
	"errors"
	"fmt"
	"go/build"
	"io"
	"io/fs"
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

// Don't seed a second copy alongside an older scaffold, or edit a parent
// when a different build could pick up the old controller as well.
func controllerStem(src fs.FS, table string) (string, error) {
	base := "app/controllers/" + table
	stem := "app/controllers/" + scaffoldStem(table)
	if stem != base {
		for _, suffix := range []string{".go", "_test.go"} {
			if err := checkOldPath(src, base+suffix, stem+suffix); err != nil {
				return "", err
			}
		}
	}
	return stem, nil
}

func modelStem(src fs.FS, key string) (string, error) {
	base := "app/models/" + key
	// The generated model must also fit after migration. An old PracticeGen
	// scaffold, for instance, could already own Practice's practice_gen.go.
	if err := checkGeneratedModel(src, base+"_gen.go"); err != nil {
		return "", err
	}
	stem := "app/models/" + scaffoldStem(key)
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
