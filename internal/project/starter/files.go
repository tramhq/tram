// Package starter shares the originals used by tram new with generators
// that need to distinguish untouched starter files from app code.
package starter

import (
	"embed"
	"errors"
	"io/fs"
	"path"
	"strings"
)

//go:embed .gitattributes .gitignore *.tmpl app db cmd config
var FS embed.FS

//go:embed reader
var reader embed.FS

// RenderReader overrides selected starter files and shares the rest.
func RenderReader(file, module string) (string, error) {
	data, err := render(reader, "reader/"+file, module)
	if errors.Is(err, fs.ErrNotExist) {
		return Render(file, module)
	}
	return data, err
}

func Render(file, module string) (string, error) {
	return render(FS, file, module)
}

func render(files embed.FS, file, module string) (string, error) {
	data, err := files.ReadFile(file)
	if err != nil {
		return "", err
	}
	name := path.Base(module)
	words := strings.Split(name, "_")
	for i, word := range words {
		if word != "" {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	repl := strings.NewReplacer("APP/", module+"/", "APP_NAME", name, "APP_TITLE", strings.Join(words, " "))
	return repl.Replace(string(data)), nil
}
