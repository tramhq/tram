package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

type server struct {
	client *http.Client
	url    string
	cmd    *exec.Cmd
	cancel context.CancelFunc
}

func start(ctx context.Context, dir, binary, database string, env ...string) (*server, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	cmd := command(ctx, dir, binary)
	cmd.Env = append(cmd.Env, "DATABASE_URL="+database)
	cmd.Env = append(cmd.Env, env...)
	return startCommand(cmd, cancel)
}

func startCommand(cmd *exec.Cmd, cancel context.CancelFunc) (*server, error) {
	return startAnnounced(cmd, cancel, "", "")
}

func startAnnounced(cmd *exec.Cmd, cancel context.CancelFunc, marker, path string) (*server, error) {
	cmd.Stdout = nil
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, err
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	announcement, ok := strings.CutPrefix(strings.TrimSpace(line), marker+"Listening on ")
	url, linked := strings.CutSuffix(announcement, path)
	if err != nil || !ok || !linked || !strings.HasPrefix(url, "http://127.0.0.1:") {
		cancel()
		return nil, errors.Join(fmt.Errorf("invalid startup message %q", line), err, cmd.Wait())
	}
	return &server{direct, url, cmd, cancel}, nil
}

func (s *server) stop() error {
	s.cancel()
	err := s.cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return err
	}
	return nil
}

func (s *server) verifyStopped() error {
	addr := strings.TrimPrefix(s.url, "http://")
	probe, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("port %s was not released: %w", addr, err)
	}
	return probe.Close()
}

func (s *server) get(ctx context.Context, path, want string) error {
	body, err := s.page(ctx, path)
	if err != nil {
		return err
	}
	if !strings.Contains(body, want) {
		return fmt.Errorf("GET %s: wanted %q", path, want)
	}
	return nil
}

func (s *server) page(ctx context.Context, path string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.url+path, nil)
	if err != nil {
		return "", err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		return "", fmt.Errorf("GET %s: expected HTML, got %s %s", path, res.Status, res.Header.Get("Content-Type"))
	}
	body, err := io.ReadAll(res.Body)
	return string(body), err
}

func (s *server) post(ctx context.Context, path string, values url.Values) (string, error) {
	return s.expect(ctx, "POST", path, values, http.StatusSeeOther)
}

// Never follow redirects here. We check the actual response from the app.
var direct = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (s *server) expect(ctx context.Context, method, path string, values url.Values, want int) (string, error) {
	req, err := http.NewRequestWithContext(ctx, method, s.url+path, strings.NewReader(values.Encode()))
	if err != nil {
		return "", err
	}
	if values != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	res, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != want {
		return "", fmt.Errorf("%s %s: expected %d, got %s", method, path, want, res.Status)
	}
	return res.Header.Get("Location"), nil
}
