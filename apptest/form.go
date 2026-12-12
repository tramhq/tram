package apptest

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/url"
	"os"
	"path/filepath"
)

// Form accepts strings, repeated fields ([]string) and File uploads.
// Post sends each slice in order, omits empty slices and uses multipart
// encoding only when the form includes a File.
type Form map[string]any

// File names a local test fixture. Post reads it and sends only its base name.
type File string

func (form Form) fields() (url.Values, map[string]File, error) {
	values := make(url.Values)
	files := make(map[string]File)
	for name, value := range form {
		switch v := value.(type) {
		case string:
			values.Set(name, v)
		case []string:
			for _, item := range v {
				values.Add(name, item)
			}
		case File:
			files[name] = v
		default:
			return nil, nil, fmt.Errorf("apptest: field %q needs a string, []string or apptest.File, got %T", name, v)
		}
	}
	return values, files, nil
}

func multipartBody(values url.Values, files map[string]File) (*bytes.Buffer, string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for name, items := range values {
		for _, item := range items {
			if err := w.WriteField(name, item); err != nil {
				return nil, "", err
			}
		}
	}
	for name, file := range files {
		path := string(file)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, "", err
		}
		part, err := w.CreateFormFile(name, filepath.Base(path))
		if err != nil {
			return nil, "", err
		}
		if _, err := part.Write(data); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return &body, w.FormDataContentType(), nil
}
