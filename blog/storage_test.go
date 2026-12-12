package main

import (
	"maps"
	"strings"
	"testing"

	"github.com/tramhq/tram/storage"
)

func TestAttachmentStore(t *testing.T) {
	t.Run("server", func(t *testing.T) { testAttachmentStore(t, "var/storage") })
	t.Run("check", func(t *testing.T) { testAttachmentStore(t, "") })
}

func testAttachmentStore(t *testing.T, defaultRoot string) {
	configure := func(env map[string]string) (storage.Store, error) {
		return attachmentStore(func(name string) (string, bool) {
			value, set := env[name]
			return value, set
		}, defaultRoot)
	}
	for _, env := range []map[string]string{nil, {"BLOG_STORAGE_ROOT": ""}} {
		got, err := configure(env)
		if defaultRoot == "" {
			if err == nil || got != nil {
				t.Fatalf("expected explicit storage choice, got %v, %v", got, err)
			}
		} else if err != nil || got != (storage.Local{Root: defaultRoot}) {
			t.Fatalf("server default: %v, %v", got, err)
		}
	}
	for _, root := range []string{"var/storage", "custom"} {
		got, err := configure(map[string]string{"BLOG_STORAGE_ROOT": root})
		if err != nil || got != (storage.Local{Root: root}) {
			t.Fatalf("local root %q: %v, %v", root, got, err)
		}
	}
	remote := map[string]string{
		"BLOG_S3_ENDPOINT":   "https://objects.example",
		"BLOG_S3_REGION":     "us-east-1",
		"BLOG_S3_BUCKET":     "attachments",
		"BLOG_S3_ACCESS_KEY": "example-access",
		"BLOG_S3_SECRET_KEY": "example-secret",
	}
	reject := func(t *testing.T, env map[string]string) {
		t.Helper()
		if _, err := configure(env); err == nil || strings.Contains(err.Error(), "example") {
			t.Fatalf("expected safe configuration error, got %v", err)
		}
	}
	for name := range remote {
		t.Run(name, func(t *testing.T) {
			partial := maps.Clone(remote)
			delete(partial, name)
			reject(t, partial)
			reject(t, map[string]string{name: ""})
		})
	}
	reject(t, map[string]string{"BLOG_S3_SESSION_TOKEN": "example-token"})
	for _, token := range []string{"", "example-token"} {
		if token != "" {
			remote["BLOG_S3_SESSION_TOKEN"] = token
		}
		got, err := configure(remote)
		if _, local := got.(storage.Local); local || err != nil || got == nil {
			t.Fatalf("expected remote storage, got %T, %v", got, err)
		}
	}
	remote["BLOG_STORAGE_ROOT"] = "custom"
	reject(t, remote)
}
