package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/tramhq/tram/app"
)

// Invoked by docker exec in the isolated network. The first probe receives
// the password on stdin and prints the post path for subsequent probes.
func probeContainer(ctx context.Context, args []string) error {
	if len(args) != 2 {
		return errors.New("expected mode and post path")
	}
	mode, path := args[0], args[1]
	guest := &server{client: direct, url: "http://127.0.0.1:3000"}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	for {
		if _, err := guest.page(ctx, "/posts"); err == nil {
			break
		} else if ctx.Err() != nil {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
	// Exceed the multipart parser's 1 MiB memory budget to exercise /tmp.
	notes := strings.Repeat("Notes from the deployed blog.\n", 50000)
	switch mode {
	case "publish":
		password, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		author, err := login(ctx, guest, authorEmail, string(password))
		if err != nil {
			return err
		}
		token, err := author.formToken(ctx, "/posts")
		if err != nil {
			return err
		}
		path, err = publish(ctx, author, url.Values{"_csrf": {token}})
		if err != nil {
			return err
		}
		if err := uploadFile(ctx, author, path+"/attachments", token, "notes.txt", notes, http.StatusSeeOther); err != nil {
			return err
		}
		fmt.Println(path)
	case "replace":
	case "empty-SQLite":
		if _, err := guest.expect(ctx, "GET", path, nil, http.StatusNotFound); err != nil {
			return err
		}
		_, err := guest.expect(ctx, "GET", path+"/attachments", nil, http.StatusNotFound)
		return err
	case "empty-PostgreSQL":
		// Losing the volume preserves the SQL association but loses its object.
		if err := guest.get(ctx, path, "First edition"); err != nil {
			return err
		}
		_, err := guest.expect(ctx, "GET", path+"/attachments", nil, http.StatusInternalServerError)
		return err
	default:
		return errors.New("unknown probe mode")
	}
	page, err := guest.page(ctx, path)
	if err != nil {
		return err
	}
	if !strings.Contains(page, "First edition") || !strings.Contains(page, "Download notes.txt") {
		return fmt.Errorf("GET %s: expected post and attachment", path)
	}
	for _, module := range []string{"/_tram/turbo.js", "/_tram/streams.js"} {
		if !strings.Contains(page, `src="`+module+`"`) {
			return fmt.Errorf("GET %s: missing %s", path, module)
		}
		if err := checkModule(ctx, guest, module); err != nil {
			return err
		}
	}
	return checkNotes(ctx, guest, path+"/attachments", []byte(notes))
}

func checkModule(ctx context.Context, guest *server, path string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", guest.url+path, nil)
	if err != nil {
		return err
	}
	res, err := guest.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	want := httptest.NewRecorder()
	app.NewRouter(nil).ServeHTTP(want, httptest.NewRequest("GET", path, nil))
	if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/javascript") || !bytes.Equal(body, want.Body.Bytes()) {
		return fmt.Errorf("GET %s: expected embedded JavaScript", path)
	}
	return nil
}
