package storage

import (
	"bytes"
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tramhq/tram/db"
)

// A fixed list keeps extension handling independent of the host's MIME database.
var fileTypes = map[string]string{
	".txt":  "text/plain",
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
}

func validName(name string) bool {
	return name != "" && len(name) <= 255 && utf8.ValidString(name) &&
		strings.TrimSpace(name) == name && !strings.HasPrefix(name, ".") &&
		!strings.ContainsAny(name, `/\:<>"|?*`) &&
		strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) == -1
}

func (a Attachment) upload(h *multipart.FileHeader) (Info, []byte, error) {
	if h == nil || h.Size == 0 {
		return Info{}, nil, db.Invalid("Choose a non-empty file.")
	}
	if h.Size < 0 || h.Size > a.MaxBytes {
		return Info{}, nil, db.Invalid("The file is too large.")
	}
	// multipart strips directory components before filling Filename.
	_, params, err := mime.ParseMediaType(h.Header.Get("Content-Disposition"))
	if err != nil || params["filename"] != h.Filename || !validName(h.Filename) {
		return Info{}, nil, db.Invalid("Choose a file with a valid name.")
	}
	kind := fileTypes[strings.ToLower(filepath.Ext(h.Filename))]
	const invalidType = db.Invalid("Choose a supported file with a matching extension.")
	if kind == "" || !slices.Contains(a.Types, kind) {
		return Info{}, nil, invalidType
	}
	f, err := h.Open()
	if err != nil {
		return Info{}, nil, err
	}
	defer f.Close()
	b, err := readBounded(f, h.Size)
	if errors.Is(err, errSize) || (err == nil && int64(len(b)) != h.Size) {
		return Info{}, nil, db.Invalid("The file size does not match the upload.")
	}
	if err != nil {
		return Info{}, nil, err
	}
	detected, _, _ := strings.Cut(http.DetectContentType(b), ";")
	if detected != kind || (kind == "text/plain" && (!utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0)) {
		return Info{}, nil, invalidType
	}
	return Info{Name: h.Filename, Type: kind, Size: h.Size}, b, nil
}
