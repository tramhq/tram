package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/chromedp/chromedp"
)

const notesFile = "app/controllers/testdata/notes.txt"

func attachments(ctx context.Context, dir string) error {
	return checkAttachments(ctx, dir, nil)
}

func attachmentsS3(ctx context.Context) error {
	env, err := localS3Env()
	if err != nil {
		return err
	}
	return inBlog(ctx, func(ctx context.Context, dir string) error {
		return checkAttachments(ctx, dir, env)
	})
}

// Only use an explicitly configured disposable server. Reject credentials
// in URLs, hostnames, paths and alternate loopback spellings before building.
func localS3Env() ([]string, error) {
	endpoint := os.Getenv("BLOG_S3_ENDPOINT")
	suffix, ok := strings.CutPrefix(endpoint, "http://127.0.0.1:")
	port, err := strconv.ParseUint(suffix, 10, 16)
	if !ok || err != nil || port == 0 || strconv.FormatUint(port, 10) != suffix {
		return nil, errors.New("attachments-s3 requires BLOG_S3_ENDPOINT=http://127.0.0.1:port")
	}
	env := []string{"BLOG_S3_ENDPOINT=" + endpoint}
	for _, key := range []string{"BLOG_S3_BUCKET", "BLOG_S3_REGION", "BLOG_S3_ACCESS_KEY", "BLOG_S3_SECRET_KEY"} {
		value := os.Getenv(key)
		if strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("attachments-s3 requires %s", key)
		}
		env = append(env, key+"="+value)
	}
	return env, nil
}

func checkAttachments(ctx context.Context, dir string, s3 []string) error {
	return withDeployment(ctx, dir, func(binary, database string) (err error) {
		env := s3
		var root string
		if s3 == nil {
			root, err = os.MkdirTemp(dir, "objects-*")
			if err != nil {
				return err
			}
			env = []string{"BLOG_STORAGE_ROOT=" + root}
		}
		serve := func() (*server, error) {
			// Restart from a fresh directory so a silent fallback to
			// relative local storage cannot pass the S3 check.
			cwd, err := os.MkdirTemp(dir, "run-*")
			if err != nil {
				return nil, err
			}
			return start(ctx, cwd, binary, database, env...)
		}
		s, err := serve()
		if err != nil {
			return err
		}
		notes := filepath.Join(dir, notesFile)
		path, uploadErr := uploadInChrome(ctx, s, binary, database, notes)
		if err := errors.Join(uploadErr, s.stop(), s.verifyStopped()); err != nil {
			return err
		}

		// Leave only the stored copy. A fresh client has no author cookies.
		want, err := os.ReadFile(notes)
		if err != nil {
			return err
		}
		if err := os.Remove(notes); err != nil {
			return err
		}
		defer func() { err = errors.Join(err, os.WriteFile(notes, want, 0600)) }()
		if s3 == nil {
			objects, err := os.ReadDir(root)
			if err != nil {
				return err
			}
			if len(objects) != 1 || !objects[0].Type().IsRegular() || objects[0].Name() == "notes.txt" {
				return errors.New("expected one private object under BLOG_STORAGE_ROOT with an opaque name")
			}
			if err := checkRestoredAttachments(ctx, binary, database, root, objects[0].Name(), strings.TrimPrefix(path, "/posts/")); err != nil {
				return fmt.Errorf("attachments:check: %w", err)
			}
		}
		reader, err := serve()
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, reader.stop(), reader.verifyStopped()) }()
		if err := downloadNotes(ctx, reader, path, chromePostBody, want); err != nil {
			return err
		}
		fmt.Println("Verified owner-only upload in Chrome, duplicate rejection and public download after restart")
		return nil
	})
}

func uploadInChrome(ctx context.Context, guest *server, binary, database, notes string) (string, error) {
	password := rand.Text()
	owner, token, err := signIn(ctx, guest, binary, database, password)
	if err != nil {
		return "", err
	}
	other, err := addAndSignIn(ctx, guest, binary, database, "author:add", "reader@example.test", rand.Text())
	if err != nil {
		return "", err
	}
	otherToken, err := other.formToken(ctx, "/posts")
	if err != nil {
		return "", err
	}

	var path string
	err = withBrowser(ctx, func(tab context.Context) error {
		if err := publishInChrome(tab, guest, password); err != nil {
			return fmt.Errorf("publishing in Chrome: %w", err)
		}
		path, err = chromedp.Run(tab, chromedp.Evaluate[string]("location.pathname"))
		if err != nil {
			return err
		}
		if !regexp.MustCompile(`^/posts/[1-9][0-9]*$`).MatchString(path) {
			return fmt.Errorf("unexpected post location: %q", path)
		}
		endpoint := path + "/attachments"
		if err := owner.get(tab, path, `enctype="multipart/form-data"`); err != nil {
			return fmt.Errorf("author's attachment form: %w", err)
		}
		for _, reader := range []*server{guest, other} {
			page, err := reader.page(tab, path)
			if err != nil {
				return err
			}
			if strings.Contains(page, `name="attachment"`) || strings.Contains(page, endpoint) {
				return errors.New("attachment controls visible to a reader before upload")
			}
		}
		if err := rejectUpload(tab, guest, endpoint, "", http.StatusUnauthorized); err != nil {
			return err
		}
		if err := rejectUpload(tab, other, endpoint, otherToken, http.StatusForbidden); err != nil {
			return err
		}
		if err := rejectUpload(tab, owner, endpoint, "", http.StatusForbidden); err != nil {
			return err
		}
		if _, err := guest.expect(tab, "GET", endpoint, nil, http.StatusNotFound); err != nil {
			return err
		}

		if err := attachNotes(tab, endpoint, notes); err != nil {
			return err
		}
		return rejectUpload(tab, owner, endpoint, token, http.StatusConflict)
	})
	return path, err
}

func attachNotes(tab context.Context, endpoint, notes string) error {
	form := `form[action="` + endpoint + `"][enctype="multipart/form-data"]`
	path := strings.TrimSuffix(endpoint, "/attachments")
	if err := checkPostDownloads(tab, path, false); err != nil {
		return fmt.Errorf("downloads before upload: %w", err)
	}
	if err := submitForm(tab, "submitting notes.txt", chromedp.CSS(`article a[download][href="`+endpoint+`"]`),
		chromedp.SetUploadFiles(chromedp.CSS(form+` input[type=file][name=attachment]`), []string{notes}),
		chromedp.Click(chromedp.CSS(form+" button")),
	); err != nil {
		return err
	}
	return checkPostDownloads(tab, path, true)
}

func rejectUpload(ctx context.Context, s *server, path, token string, want int) error {
	return uploadFile(ctx, s, path, token, "replacement.txt", "Different content", want)
}

func uploadFile(ctx context.Context, s *server, path, token, filename, content string, want int) error {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("_csrf", token); err != nil {
		return err
	}
	file, err := form.CreateFormFile("attachment", filename)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(file, content); err != nil {
		return err
	}
	if err := form.Close(); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", s.url+path, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != want {
		return fmt.Errorf("POST %s: expected %d, got %s", path, want, res.Status)
	}
	return nil
}

func downloadNotes(ctx context.Context, reader *server, path, body string, want []byte) error {
	endpoint := path + "/attachments"
	if err := withBrowser(ctx, func(tab context.Context) error {
		if err := chromedp.Do(tab, chromedp.Navigate(reader.url+path)); err != nil {
			return err
		}
		if err := checkPostDownloads(tab, path, true); err != nil {
			return fmt.Errorf("downloads after restart: %w", err)
		}
		return downloadMarkdown(tab, path, body)
	}); err != nil {
		return err
	}
	return checkNotes(ctx, reader, endpoint, want)
}

func checkNotes(ctx context.Context, reader *server, endpoint string, want []byte) error {
	return checkDownload(ctx, reader, endpoint, "notes.txt", want)
}

func checkDownload(ctx context.Context, reader *server, endpoint, filename string, want []byte) error {
	req, err := http.NewRequestWithContext(ctx, "GET", reader.url+endpoint, nil)
	if err != nil {
		return err
	}
	res, err := reader.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	kind, params, err := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	if res.StatusCode != http.StatusOK || err != nil || kind != "attachment" || params["filename"] != filename ||
		res.Header.Get("Content-Type") != "application/octet-stream" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		return fmt.Errorf("GET %s: expected %s as a nosniff binary attachment, got %s", endpoint, filename, res.Status)
	}
	got, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		return errors.New("downloaded bytes differ from the uploaded file")
	}
	return nil
}
