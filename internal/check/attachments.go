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
	"golang.org/x/net/html"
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
		notes := filepath.Join(dir, notesFile)
		want, err := os.ReadFile(notes)
		if err != nil {
			return err
		}
		path, err := uploadAcrossCopies(ctx, serve, binary, database, notes, want)
		if err != nil {
			return err
		}

		// Both copies have stopped. Leave only the stored file for restore and restart.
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
		fmt.Println("Verified owner-only upload in Chrome, duplicate rejection and public downloads on a second copy and after restart")
		return nil
	})
}

func uploadAcrossCopies(ctx context.Context, serve func() (*server, error), binary, database, notes string, want []byte) (path string, err error) {
	// Keep the same reader running from publication through the writer's exit.
	reader, err := serve()
	if err != nil {
		return "", fmt.Errorf("starting the reading copy: %w", err)
	}
	defer func() { err = errors.Join(err, reader.stop(), reader.verifyStopped()) }()

	writer, err := serve()
	if err != nil {
		return "", fmt.Errorf("starting the uploading copy: %w", err)
	}
	path, uploadErr := uploadInChrome(ctx, writer, reader, binary, database, notes, want)
	if err := errors.Join(uploadErr, writer.stop(), writer.verifyStopped()); err != nil {
		return "", err
	}
	if err := readSharedNotes(ctx, reader, path, want); err != nil {
		return "", fmt.Errorf("second copy after uploader stopped: %w", err)
	}
	return path, nil
}

func readSharedNotes(ctx context.Context, reader *server, path string, want []byte) error {
	page, err := reader.page(ctx, path)
	if err != nil {
		return err
	}
	if !strings.Contains(page, html.EscapeString(chromePostBody)) || strings.Contains(page, `name="attachment"`) {
		return errors.New("expected the published post without upload controls")
	}
	endpoint := path + "/attachments"
	if err := checkNotesLink(page, endpoint, want != nil); err != nil {
		return err
	}
	if want == nil {
		_, err := reader.expect(ctx, "GET", endpoint, nil, http.StatusNotFound)
		return err
	}
	return checkNotes(ctx, reader, endpoint, want)
}

// Check the guest response itself, before a live update can change the page.
func checkNotesLink(page, endpoint string, attached bool) error {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return err
	}
	found := false
links:
	for a := range doc.Descendants() {
		if a.Type != html.ElementNode || a.Data != "a" {
			continue
		}
		inStory := false
		for parent := range a.Ancestors() {
			if parent.Data == "template" {
				continue links
			}
			if parent.Data == "article" {
				inStory = true
			}
		}
		var href string
		var download bool
		for _, attr := range a.Attr {
			switch attr.Key {
			case "href":
				href = attr.Val
			case "download":
				download = true
			}
		}
		if href != endpoint {
			continue
		}
		var label strings.Builder
		for node := range a.Descendants() {
			if node.Type == html.TextNode {
				label.WriteString(node.Data)
			}
		}
		if found || !attached || !inStory || !download || strings.Join(strings.Fields(label.String()), " ") != "Download notes.txt" {
			return errors.New("unexpected attachment link on the guest page")
		}
		found = true
	}
	if attached && !found {
		return errors.New("missing notes.txt download link on the guest page")
	}
	return nil
}

func uploadInChrome(ctx context.Context, guest, peer *server, binary, database, notes string, want []byte) (string, error) {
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

		if err := readSharedNotes(tab, peer, path, nil); err != nil {
			return fmt.Errorf("second copy before upload: %w", err)
		}
		if err := attachNotes(tab, endpoint, notes); err != nil {
			return err
		}
		if err := readSharedNotes(tab, peer, path, want); err != nil {
			return fmt.Errorf("second copy while uploader is running: %w", err)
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
