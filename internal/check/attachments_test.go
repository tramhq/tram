package main

import (
	"slices"
	"strings"
	"testing"
)

func TestChecksIgnoreStorageAndCacheEnvironment(t *testing.T) {
	for _, key := range []string{"BLOG_CACHE", "BLOG_STORAGE_ROOT", "BLOG_S3_ENDPOINT", "BLOG_S3_SECRET_KEY", "BLOG_S3_SESSION_TOKEN", "blog_s3_extra"} {
		t.Setenv(key, "inherited")
	}
	cmd := command(t.Context(), t.TempDir(), "go", "version")
	for _, entry := range cmd.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(strings.ToUpper(key), "BLOG_S3_") || strings.EqualFold(key, "BLOG_STORAGE_ROOT") || strings.EqualFold(key, "BLOG_CACHE") {
			t.Fatal("ordinary check inherited a storage or cache setting")
		}
	}
}

func TestAttachmentsS3RequiresExplicitLocalSettings(t *testing.T) {
	want := []string{
		"BLOG_S3_ENDPOINT=http://127.0.0.1:9000",
		"BLOG_S3_BUCKET=notes",
		"BLOG_S3_REGION=test",
		"BLOG_S3_ACCESS_KEY=example",
		"BLOG_S3_SECRET_KEY=example",
	}
	for _, entry := range want {
		key, value, _ := strings.Cut(entry, "=")
		t.Setenv(key, value)
	}
	t.Setenv("BLOG_STORAGE_ROOT", "ignored")
	t.Setenv("BLOG_S3_SESSION_TOKEN", "ignored")
	got, err := localS3Env()
	if err != nil || !slices.Equal(got, want) {
		t.Fatal("expected only the five explicit S3 settings")
	}
	for _, entry := range want {
		key, _, _ := strings.Cut(entry, "=")
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, " ")
			if env, err := localS3Env(); err == nil || env != nil || strings.Contains(err.Error(), "example") {
				t.Fatal("expected a configuration error without credentials")
			}
		})
	}
	for _, endpoint := range []string{
		"", "https://127.0.0.1:9000", "http://localhost:9000", "http://outside.invalid:9000",
		"http://127.0.0.1", "http://127.0.0.1:0", "http://127.0.0.1:65536", "http://127.0.0.1:9000/",
		"http://127.0.0.1:9000@example.invalid", "http://127.0.0.1:9000?key=example",
	} {
		t.Setenv("BLOG_S3_ENDPOINT", endpoint)
		if env, err := localS3Env(); err == nil || env != nil || strings.Contains(err.Error(), "example") {
			t.Fatal("expected a loopback endpoint error without credentials")
		}
	}
}

func TestSharedNotesLink(t *testing.T) {
	const endpoint = "/posts/1/attachments"
	const link = `<a href="/posts/1/attachments" download>Download notes.txt</a>`
	for _, tc := range []struct {
		name, markup string
		attached, ok bool
	}{
		{"empty", "", false, true},
		{"too soon", link, false, false},
		{"reordered", `<a download  href='/posts/1/attachments'> Download  notes.txt </a>`, true, true},
		{"missing", "", true, false},
		{"comment", "<!--" + link + "-->", true, false},
		{"template", "<template>" + link + "</template>", true, false},
		{"duplicate", link + link, true, false},
		{"outside story", "</article>" + link, true, false},
		{"wrong name", strings.Replace(link, "notes.txt", "other.txt", 1), true, false},
		{"wrong target", strings.Replace(link, "/1/", "/2/", 1), true, false},
		{"no download", strings.Replace(link, " download", "", 1), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkNotesLink("<article>"+tc.markup+"</article>", endpoint, tc.attached)
			if (err == nil) != tc.ok {
				t.Fatalf("expected success %t, got %v", tc.ok, err)
			}
		})
	}
}
