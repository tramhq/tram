package main

import (
	"maps"
	"strings"
	"testing"

	"github.com/tramhq/tram/storage"
)

func TestAttachmentStore(t *testing.T) {
	configure := func(env map[string]string) (storage.Store, error) {
		return attachmentStore(func(name string) (string, bool) {
			value, set := env[name]
			return value, set
		})
	}
	for root, want := range map[string]string{"": "var/storage", "custom": "custom"} {
		env := map[string]string{}
		if root != "" {
			env["BLOG_STORAGE_ROOT"] = root
		}
		got, err := configure(env)
		if err != nil || got != (storage.Local{Root: want}) {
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
