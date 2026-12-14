package dev

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/tramhq/tram/internal/generate"
	"github.com/tramhq/tram/internal/serve"
)

type child struct {
	proxy       http.Handler
	mailPreview bool
	cancel      context.CancelFunc
	done        chan error
	remove      func()
	requests    sync.WaitGroup
	workerPipe  io.Closer

	started                        time.Time
	generation, buildTime, startup time.Duration
	goBuild                        *commandTiming
}

type commandTiming struct {
	start, end time.Time
}

func devTimings() (goBuild *commandTiming, trace bool) {
	mode := os.Getenv("_TRAM_DEV_TIMINGS")
	if mode == "1" || mode == "trace" {
		return &commandTiming{}, mode == "trace"
	}
	return nil, false
}

// Measure elapsed time in the whole command, including process startup
// and waiting for it to exit. Both overlay paths use these boundaries.
func (t *commandTiming) run(cmd *exec.Cmd) error {
	if t == nil {
		return cmd.Run()
	}
	t.start = time.Now()
	err := cmd.Run()
	t.end = time.Now()
	return err
}

func (c *child) stop() {
	c.cancel()
	<-c.done
	c.remove()
}

type builder struct {
	BuildEnv
	generation     generate.Session
	overlayFiles   map[string][]byte
	checkedOverlay bool
	userOverlay    bool
	failedTests    testFiles
}

// Generation reads the app itself for directory and ownership checks.
// Even if a save is undone by the time Go finishes, a different version
// must not have supplied the bytes for a generated view, model or route.
func (env *builder) generate(ctx context.Context, dir string, sources snapshot) error {
	views := make(map[string]bool)
	for name := range sources {
		if strings.HasSuffix(name, ".html") {
			views[name] = true
		}
	}
	err := env.generation.RunSources(ctx, dir, func(name string, data []byte) error {
		file, ok := sources[name]
		if ok && !bytes.Equal(file.data, data) || !ok && addedSource(dir, name) {
			return errSuperseded
		}
		delete(views, name)
		return nil
	})
	if err != nil {
		if errors.Is(err, errSuperseded) || sources.superseded(ctx, dir) {
			return errSuperseded
		}
		return fmt.Errorf("generate: %w", err)
	}
	if len(views) != 0 {
		return errSuperseded
	}
	return nil
}

func (env *builder) build(ctx context.Context, dir, work string, public net.Addr, log io.Writer, removals *sync.WaitGroup, sources snapshot) (*child, error) {
	env.failedTests = nil
	start := time.Now()
	if err := env.generate(ctx, dir, sources); err != nil {
		return nil, err
	}
	generated := time.Now()
	// Windows cannot replace a running executable. Each build keeps its
	// own directory only until its process has been reaped.
	scratch, err := os.MkdirTemp(work, "build-*")
	if err != nil {
		return nil, err
	}
	// Windows may keep an executable locked briefly after Wait. Retry
	// off the reload path. Run reports failures left at final cleanup.
	remove := func() {
		removals.Go(func() {
			err := os.RemoveAll(scratch)
			for delay := 50 * time.Millisecond; err != nil && delay <= time.Second; delay *= 2 {
				time.Sleep(delay)
				err = os.RemoveAll(scratch)
			}
		})
	}
	binary := filepath.Join(scratch, "app.exe")
	cmd := exec.CommandContext(ctx, "go", "build", "-ldflags=-s -w", "-o", binary)
	goBuild, trace := devTimings()
	if trace {
		cmd.Args = slices.Insert(cmd.Args, 2, "-debug-actiongraph="+binary+".json")
	}
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "CGO_ENABLED=0")
	env.Apply(ctx, cmd)
	tests := testFiles{}
	tests.observe(ctx, dir)
	err = env.compile(ctx, cmd, work, sources, log, goBuild)
	if sources.superseded(ctx, dir) {
		remove()
		return nil, errSuperseded
	}
	if err != nil {
		remove()
		if cmd.ProcessState != nil {
			// A new test can arrive during any attempt, even a retry.
			tests.observe(ctx, dir)
			env.failedTests = tests
		}
		return nil, fmt.Errorf("go build: %w", err)
	}
	built := time.Now()
	if trace {
		// Publish only successful builds. Keep each graph through retirement
		// so the check can read it after HTTP without relying on app logs.
		name := fmt.Sprintf("%d-%d-%d-%s.json", generated.UnixNano(), built.UnixNano(), built.Sub(generated).Nanoseconds(), filepath.Base(scratch))
		if err := os.Rename(binary+".json", filepath.Join(dir, ".tram-watchtrace", name)); err != nil {
			// A missing graph fails the diagnostic after HTTP, never the reload.
			fmt.Fprintln(log, "tram dev: cannot save go build action graph")
		}
	}
	app := &child{remove: remove, done: make(chan error, 1)}
	if err := app.start(ctx, dir, binary, public, log); err != nil {
		remove()
		return nil, err
	}
	app.started = start
	app.generation = generated.Sub(start)
	app.buildTime = built.Sub(generated)
	app.startup = time.Since(built)
	app.goBuild = goBuild
	return app, nil
}

// The child always listens on loopback. Only the actual public listener
// determines whether local-only features may be exposed through the proxy.
func localListener(public net.Addr) bool {
	addr, ok := public.(*net.TCPAddr)
	return ok && addr != nil && addr.IP.IsLoopback()
}

func localFlag(public net.Addr) string {
	if localListener(public) {
		return "_TRAM_DEV_LOCAL=1"
	}
	return "_TRAM_DEV_LOCAL=0"
}

func (c *child) previewURL(public net.Addr) string {
	if !c.mailPreview || !localListener(public) {
		return ""
	}
	return "http://" + public.String() + serve.MailPreviewPath
}

func (c *child) start(ctx context.Context, dir, binary string, public net.Addr, log io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, binary)
	cmd.Dir = dir
	marker := rand.Text()
	cmd.Env = append(cmd.Environ(), "ADDR=127.0.0.1:0", serve.DevMarkerEnv+"="+marker, serve.DevWorkerPipeEnv+"="+marker, localFlag(public))
	cmd.Stderr = log
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}
	// No bytes travel on this pipe. Apps using jobs.Serve observe EOF
	// when they retire. Cmd.Wait also closes it if the child exits first.
	pipe, err := cmd.StdinPipe()
	if err != nil {
		out.Close()
		cancel()
		return err
	}
	c.workerPipe = pipe
	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}

	c.cancel = cancel
	ready := make(chan string, 1)
	go func() {
		// Only the marked loopback announcement is a readiness signal.
		// Keep draining stdout for the whole process, including user logs.
		reader := bufio.NewReader(out)
		for {
			line, err := reader.ReadString('\n')
			// User output immediately before Serve may lack a newline.
			if prefix, addr, ok := strings.Cut(line, marker+serve.Listening); ok {
				addr, preview := strings.CutSuffix(strings.TrimSpace(addr), serve.MailPreviewPath)
				ap, parseErr := netip.ParseAddrPort(addr)
				if parseErr == nil && ap.Addr().IsLoopback() && ap.Port() != 0 {
					if prefix != "" {
						fmt.Fprintln(log, prefix)
					}
					c.mailPreview = preview
					ready <- addr
					io.Copy(log, reader)
					break
				}
			}
			fmt.Fprint(log, line)
			if err != nil {
				break
			}
		}
		err := cmd.Wait()
		c.done <- err
		close(c.done)
	}()

	select {
	case addr := <-ready:
		c.proxy = childProxy(addr)
		return nil
	case err := <-c.done:
		cancel()
		return fmt.Errorf("app exited before listening: %v", err)
	case <-time.After(10 * time.Second):
		cancel()
		<-c.done
		return fmt.Errorf("app did not announce a listener within 10s")
	case <-ctx.Done():
		cancel()
		<-c.done
		return ctx.Err()
	}
}

func childProxy(addr string) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		// Keep the original Host. Browser origin checks need the
		// address the user actually visited, including the public port.
		r.Out.URL.Scheme, r.Out.URL.Host = "http", addr

		// The server already enforces Content-Length. After the last byte,
		// a response flush can close the incoming body before the transport
		// checks for extra data. Reading it again can abort a valid response.
		if n := r.Out.ContentLength; n > 0 {
			body := r.Out.Body
			r.Out.Body = struct {
				io.Reader
				io.Closer
			}{io.LimitReader(body, n), body}
		}
	}}
}
