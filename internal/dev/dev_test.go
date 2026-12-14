package dev

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tramhq/tram/internal/project"
)

type diagnostics struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (d *diagnostics) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.text.Write(p)
}

func (d *diagnostics) String() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.text.String()
}

func newWatchStarter(t *testing.T, parent string) string {
	t.Helper()
	if err := project.New(t.Context(), parent, "starter"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "starter")
	// The watcher builds without cgo or -race, even under go test -race.
	// Build the router and its dependencies before the live test timeout starts.
	cmd := exec.CommandContext(t.Context(), "go", "build", "./internal/router")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build starter router: %v\n%s", err, out)
	}
	return dir
}

func TestWatch(t *testing.T) {
	t.Setenv("DATABASE_URL", ":memory:")
	t.Setenv("_TRAM_DEV_LOCAL", "1")
	t.Setenv("_TRAM_DEV_TIMINGS", "1")
	parent := t.TempDir()
	staging := newWatchStarter(t, parent)
	root := filepath.Join(parent, "moved")
	main := filepath.Join(staging, "main.go")
	src, err := os.ReadFile(main)
	if err != nil {
		t.Fatal(err)
	}
	save := func(code string) {
		t.Helper()
		if err := os.WriteFile(main, []byte(code), 0644); err != nil {
			t.Fatal(err)
		}
	}
	save(string(src) + "\nvar _ = badFirstEdit\n")

	proxy := newHandler(t.Context(), &net.TCPAddr{IP: net.IPv4zero})
	var log diagnostics
	front := httptest.NewServer(proxy)
	defer front.Close()
	ctx, stop := context.WithTimeout(t.Context(), time.Minute)
	done := make(chan struct{})
	work := t.TempDir()
	go func() {
		defer close(done)
		watch(ctx, root, work, proxy, &log, subscribe)
	}()
	defer func() {
		stop()
		<-done
	}()

	waitFor := func(message string) {
		t.Helper()
		for !strings.Contains(log.String(), message) {
			select {
			case <-ctx.Done():
				t.Fatalf("timeout waiting for %q, got %s", message, log.String())
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	page := func(want int) string {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, "GET", front.URL+"/pages", nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := front.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want {
			t.Fatalf("got %d %s (%v), log: %s", res.StatusCode, body, err, log.String())
		}
		return string(body)
	}

	waitFor("reading sources:")
	if err := os.Rename(staging, root); err != nil {
		t.Fatal(err)
	}
	main = filepath.Join(root, "main.go")
	waitFor("undefined: badFirstEdit")
	if !strings.Contains(log.String(), "main.go:") || strings.Contains(page(503), "badFirstEdit") {
		t.Fatalf("expected private compiler diagnostics, got %s", log.String())
	}
	save(string(src))
	waitFor("app ready")
	before := page(200)
	if !strings.Contains(before, "Welcome to Tram") {
		t.Fatalf("unexpected page %q", before)
	}

	save(string(src) + "\nfunc init() { os.Exit(42) }\n")
	waitFor("exit status 42")
	if page(200) != before {
		t.Fatal("startup failure replaced the last working app")
	}
	save(string(src) + "\nvar _ = badNextEdit\n")
	waitFor("undefined: badNextEdit")
	if page(200) != before {
		t.Fatal("compile failure replaced the last working app")
	}
	// Another service can announce its listener, and a startup log can
	// share a line with the real app's readiness message.
	save(string(src) + `
func init() {
	fmt.Println("Listening on http://127.0.0.1:8080")
	fmt.Print("recovered local=", os.Getenv("_TRAM_DEV_LOCAL"))
}
`)
	waitFor("recovered")
	if !strings.Contains(log.String(), "recovered local=0") {
		t.Fatal("child inherited a loopback flag without a loopback listener")
	}
	if !strings.Contains(log.String(), "Listening on http://127.0.0.1:8080") {
		t.Fatal("mistook a startup log for the app listener")
	}
	waitReady := func(count int) {
		t.Helper()
		for strings.Count(log.String(), "app ready") < count {
			if ctx.Err() != nil || strings.Contains(log.String(), "did not announce") {
				t.Fatalf("app did not recover: %s", log.String())
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitReady(2)
	if strings.Count(log.String(), "[before go build ") != 2 {
		t.Fatalf("expected timings for the two successful recoveries: %s", log.String())
	}
	if page(200) != before {
		t.Fatal("unexpected page after recovery")
	}

	// Generated files do not trigger reloads. The next controller save must
	// repair an owned file even when the view and output size are unchanged.
	generated := filepath.Join(root, "app/views/pages/index_gen.go")
	original, err := os.ReadFile(generated)
	if err != nil {
		t.Fatal(err)
	}
	damaged := bytes.ReplaceAll(original, []byte("Welcome to Tram"), []byte("Welcome to Spam"))
	if bytes.Equal(damaged, original) {
		t.Fatal("missing welcome text in generated page")
	}
	if err := os.WriteFile(generated, damaged, 0644); err != nil {
		t.Fatal(err)
	}

	controller := filepath.Join(root, "app/controllers/pages.go")
	code, err := os.ReadFile(controller)
	if err != nil {
		t.Fatal(err)
	}
	edited := bytes.Replace(code, []byte("ctx.HTML("), []byte("ctx.HTMLStatus(202, "), 1)
	if bytes.Equal(edited, code) {
		t.Fatal("missing page response in controller")
	}
	if err := os.WriteFile(controller, edited, 0644); err != nil {
		t.Fatal(err)
	}
	waitReady(3)
	if restored, err := os.ReadFile(generated); err != nil {
		t.Fatal(err)
	} else if !bytes.Equal(restored, original) {
		t.Error("controller save did not restore the generated page")
	}
	if page(202) != before {
		t.Fatal("controller edit served a stale view")
	}
	// Go reads test package declarations during a build. Fix just the
	// test and expect the pending controller edit without another save.
	noise := filepath.Join(root, "noise_test.go")
	if err := os.WriteFile(noise, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(controller, code, 0644); err != nil {
		t.Fatal(err)
	}
	waitFor("noise_test.go:")
	if page(202) != before {
		t.Fatal("test package error replaced the last working app")
	}
	if err := os.WriteFile(noise, []byte("package main\n"), 0644); err != nil {
		t.Fatal(err)
	}
	waitReady(4)
	if page(200) != before {
		t.Fatal("fixing the test did not recover the controller edit")
	}
	if strings.Contains(log.String(), "/_tram/mail") {
		t.Fatal("advertised mail preview for a starter app")
	}
	stop()
	<-done
	if entries, err := os.ReadDir(work); err != nil || len(entries) != 0 {
		t.Fatalf("builds left behind %v, %v", entries, err)
	}
}

func TestOccupiedAddress(t *testing.T) {
	port, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer port.Close()
	if err := Run(t.Context(), t.TempDir(), port.Addr().String()); err == nil {
		t.Fatal("expected listen error")
	}
}

func TestSwitchDuringRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		stopped := make(chan error)
		old := &child{
			proxy:  http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-stopped }),
			remove: func() {},
			cancel: func() { close(stopped) },
			done:   stopped,
		}
		var h handler
		h.use(ctx, old)
		go h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
		synctest.Wait()
		// Keep the watcher free to swap twice while the first app drains.
		middleDone := make(chan error)
		h.use(ctx, &child{
			proxy:  http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
			remove: func() {},
			cancel: func() { close(middleDone) },
			done:   middleDone,
		})
		h.use(ctx, &child{proxy: http.NotFoundHandler()})
		synctest.Wait()

		// New requests must reach the latest app while the old one drains.
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest("GET", "/", nil))
		if res.Code != 404 {
			t.Fatalf("replacement returned %d", res.Code)
		}
		select {
		case <-stopped:
			t.Fatal("interrupted in-flight request")
		default:
		}
		select {
		case <-middleDone:
		default:
			t.Fatal("second app still running with no requests")
		}
		cancel()
		synctest.Wait()
		select {
		case <-stopped:
		default:
			t.Fatal("shutdown did not stop the first app")
		}
		h.retirements.Wait()
	})
}

func TestInputs(t *testing.T) {
	root := t.TempDir()
	read := func() snapshot {
		t.Helper()
		got, err := inputs(t.Context(), root, false)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	save := func(name, contents string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(1000000000, 0)
		if err := os.Chtimes(file, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{
		"app/views/posts/index_gen.go", "posts_test.go", "tram.sqlite3",
		".git/skip.go", "vendor/pkg/file.go", "var/storage/stray.go",
	} {
		save(name, "x")
	}
	if got := read(); len(got) != 0 {
		t.Fatalf("unexpected inputs %v", got)
	}
	for _, name := range []string{
		"app/views/posts/index.html", "app/controllers/posts.go", "config/routes.go",
		"db/schema.json", "go.mod", "go.sum", "var/example.go", "other/var/storage/kept.go",
	} {
		save(name, "a")
		before := read()
		save(name, "b")
		if before.sameContents(read()) {
			t.Errorf("missed same-size edit to %s with unchanged timestamp", name)
		}
	}
}

func TestWatchCoalescesPartialSaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir, work := t.TempDir(), t.TempDir()
		save := func(contents string) {
			t.Helper()
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(contents), 0644); err != nil {
				t.Fatal(err)
			}
		}
		advance := func(d time.Duration) {
			time.Sleep(d)
			synctest.Wait()
		}
		// No schema: each build attempt produces one generation diagnostic
		// without running a real compiler on the fake clock.
		save("module example.com/site\n")
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var log diagnostics
		proxy := newHandler(ctx, nil)
		// Keep the fake clock independent of kernel notifications.
		go watch(ctx, dir, work, proxy, &log, func(context.Context, string) sourceEvents { return sourceEvents{} })
		page := httptest.NewRecorder()
		go proxy.ServeHTTP(page, httptest.NewRequest("GET", "/", nil))
		advance(50 * time.Millisecond)
		if page.Code != 503 || !strings.Contains(page.Body.String(), "tram dev terminal") {
			t.Fatalf("first build failure got %d %q", page.Code, page.Body.String())
		}

		// The poll at 75ms lands between truncation and the final write.
		advance(24 * time.Millisecond)
		save("")
		advance(time.Millisecond)
		save("module example.com/edi")
		advance(5 * time.Millisecond)
		save("module example.com/edited\n")
		advance(50 * time.Millisecond)
		if strings.Count(log.String(), "tram dev: generate:") != 2 || strings.Contains(log.String(), "missing module path") {
			t.Fatalf("expected one initial attempt and one edit, got %s", log.String())
		}

		// An empty file that stays empty is itself a real edit.
		save("")
		advance(50 * time.Millisecond)
		if !strings.Contains(log.String(), "missing module path") {
			t.Fatalf("missed empty file: %s", log.String())
		}
	})
}

func TestLocalFlag(t *testing.T) {
	for _, test := range []struct {
		addr net.Addr
		want string
	}{
		{&net.TCPAddr{IP: net.ParseIP("127.0.0.1")}, "1"},
		{&net.TCPAddr{IP: net.IPv6loopback}, "1"},
		{&net.TCPAddr{IP: net.IPv4zero}, "0"},
		{&net.TCPAddr{IP: net.IPv6unspecified}, "0"},
		{&net.TCPAddr{IP: net.ParseIP("192.0.2.5")}, "0"},
		{&net.TCPAddr{IP: net.IP{127}}, "0"},
		{&net.UDPAddr{IP: net.IPv6loopback}, "0"},
		{nil, "0"},
	} {
		if got := localFlag(test.addr); got != "_TRAM_DEV_LOCAL="+test.want {
			t.Errorf("localFlag(%v) = %q, want %s", test.addr, got, test.want)
		}
	}
}

func TestPreviewURL(t *testing.T) {
	for _, test := range []struct {
		enabled bool
		ip      net.IP
		want    string
	}{
		{true, net.IPv6loopback, "http://[::1]:43210/_tram/mail"},
		{true, net.ParseIP("127.0.0.1"), "http://127.0.0.1:43210/_tram/mail"},
		{false, net.IPv6loopback, ""},
		{true, net.IPv4zero, ""},
		{true, net.IPv6unspecified, ""},
	} {
		c := child{mailPreview: test.enabled}
		public := &net.TCPAddr{IP: test.ip, Port: 43210}
		if got := c.previewURL(public); got != test.want {
			t.Errorf("preview %t on %v: got %q, want %q", test.enabled, public, got, test.want)
		}
	}
}

func TestLogReady(t *testing.T) {
	for _, mode := range []string{"", "1", "trace"} {
		t.Setenv("_TRAM_DEV_TIMINGS", mode)
		synctest.Test(t, func(t *testing.T) {
			cmd, trace := devTimings()
			if trace != (mode == "trace") {
				t.Fatalf("mode %q: trace = %t", mode, trace)
			}
			c := child{
				started:    time.Now(),
				generation: 4 * time.Millisecond,
				buildTime:  510 * time.Millisecond,
				startup:    7 * time.Millisecond,
				goBuild:    cmd,
			}
			if cmd != nil {
				cmd.start = c.started.Add(7_400 * time.Microsecond)
				cmd.end = c.started.Add(512 * time.Millisecond)
			}
			time.Sleep(523 * time.Millisecond)
			var log bytes.Buffer
			c.logReady(&log)
			want := "tram dev: app ready\n"
			if mode != "" {
				want = fmt.Sprintf("tram dev: app ready (generate 4ms, build 510ms, startup 7ms, swap 2ms) [start %d ready %d] "+
					"[before go build 3ms, go build 505ms, after go build 2ms]\n", c.started.UnixNano(), time.Now().UnixNano())
			}
			if got := log.String(); got != want {
				t.Fatalf("mode %q: got %q, want %q", mode, got, want)
			}
		})
	}
}

func TestReloadDisconnectsStreamsWhileHTTPDrains(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		stopped := make(chan error)
		finish := make(chan struct{})
		disconnected := make(chan struct{})
		worker, signal := io.Pipe()
		defer worker.Close()
		defer signal.Close()
		retired := make(chan struct{})
		go func() {
			io.Copy(io.Discard, worker)
			close(retired)
		}()
		old := &child{
			workerPipe: signal,
			proxy: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Upgrade") != "" {
					select {
					case <-r.Context().Done():
						close(disconnected)
					case <-stopped:
					}
					return
				}
				select {
				case <-r.Context().Done():
					t.Error("ordinary request cancelled")
				case <-stopped:
					t.Error("app stopped before HTTP drained")
				case <-finish:
					w.WriteHeader(http.StatusNoContent)
				}
			}),
			remove: func() {},
			cancel: func() { close(stopped) },
			done:   stopped,
		}
		var h handler
		h.use(ctx, old)
		page := httptest.NewRecorder()
		go h.ServeHTTP(page, httptest.NewRequest("GET", "/", nil))
		stream := httptest.NewRequest("GET", "/discussion", nil)
		stream.Header.Set("Connection", "Upgrade")
		stream.Header.Set("Upgrade", "websocket")
		go h.ServeHTTP(httptest.NewRecorder(), stream)
		synctest.Wait()
		h.use(ctx, &child{proxy: http.NotFoundHandler()})
		synctest.Wait()
		select {
		case <-disconnected:
		default:
			t.Error("live reader still attached to retired app")
		}
		select {
		case <-retired:
		default:
			t.Error("retired worker still able to claim preview mail")
		}
		close(finish)
		synctest.Wait()
		if page.Code != http.StatusNoContent {
			t.Errorf("ordinary response: %d", page.Code)
		}
		select {
		case <-stopped:
		default:
			t.Error("retired app still running after HTTP drained")
		}
		h.retirements.Wait()
	})
}

func TestFirstPage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHandler(t.Context(), nil)
		start := time.Now()
		time.AfterFunc(2*time.Second, func() {
			h.use(t.Context(), &child{proxy: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, r.URL.Path)
			})})
			close(h.firstBuild)
		})
		page := httptest.NewRecorder()
		h.ServeHTTP(page, httptest.NewRequest("GET", "/posts", nil))
		if page.Code != 200 || page.Body.String() != "/posts" || time.Since(start) != 2*time.Second {
			t.Fatalf("first visit got %d %q after %v", page.Code, page.Body.String(), time.Since(start))
		}
	})
}

func TestFirstBuildWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		h := newHandler(ctx, nil)
		start := time.Now()
		get := func(name, value string) *http.Request {
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set(name, value)
			return req
		}
		for _, req := range []*http.Request{
			httptest.NewRequest("POST", "/", nil),
			httptest.NewRequest("GET", "/", strings.NewReader("body")),
			get("Expect", "100-continue"),
			get("Upgrade", "websocket"),
			get("Connection", "keep-alive, Upgrade"),
		} {
			page := httptest.NewRecorder()
			h.ServeHTTP(page, req)
			if page.Code != 503 || time.Since(start) != 0 {
				t.Fatalf("%s %v got %d after %v", req.Method, req.Header, page.Code, time.Since(start))
			}
		}

		page := httptest.NewRecorder()
		h.ServeHTTP(page, httptest.NewRequest("GET", "/", nil))
		if page.Code != 503 || time.Since(start) != 30*time.Second {
			t.Fatalf("stuck build got %d after %v", page.Code, time.Since(start))
		}

		start = time.Now()
		request, disconnect := context.WithTimeout(t.Context(), time.Second)
		defer disconnect()
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(request, "GET", "/", nil))
		if time.Since(start) != time.Second {
			t.Fatalf("disconnected request took %v", time.Since(start))
		}

		start = time.Now()
		time.AfterFunc(time.Second, stop)
		page = httptest.NewRecorder()
		h.ServeHTTP(page, httptest.NewRequest("GET", "/", nil))
		if page.Code != 503 || time.Since(start) != time.Second {
			t.Fatalf("shutdown got %d after %v", page.Code, time.Since(start))
		}
	})
}

func TestGenerationDuringSave(t *testing.T) {
	parent := t.TempDir()
	if err := project.New(t.Context(), parent, "starter"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "starter")
	sources, err := inputs(t.Context(), dir, true)
	if err != nil {
		t.Fatal(err)
	}
	var env builder
	const view = "app/views/pages/index.html"
	generated := filepath.Join(dir, "app/views/pages/index_gen.go")
	original, err := os.ReadFile(generated)
	if err != nil {
		t.Fatal(err)
	}
	// A second file declaring Index can appear only during generation.
	// Do not leave a duplicate declaration behind after the editor undoes it.
	duplicate := filepath.Join(dir, "app/views/pages/duplicate.html")
	if err := os.WriteFile(duplicate, sources[view].data, 0600); err != nil {
		t.Fatal(err)
	}
	result := env.generate(t.Context(), dir, sources)
	if err := os.Remove(duplicate); err != nil {
		t.Fatal(err)
	}
	if result != errSuperseded || sources.superseded(t.Context(), dir) {
		t.Fatalf("added and removed view: %v", result)
	}
	if _, err := os.Stat(filepath.Join(dir, "app/views/pages/duplicate_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("unexpected generated view: %v", err)
	}

	// The final filesystem check cannot see an intermediate version
	// when an editor puts back the original file, including its identity.
	for _, name := range []string{"go.mod", "db/schema.json", "config/routes.go", view} {
		file := sources[name]
		delete(sources, name)
		if err := env.generate(t.Context(), dir, sources); err != errSuperseded {
			t.Fatalf("new source %s: %v", name, err)
		}
		sources[name] = file
		path := filepath.Join(dir, name)
		if err := os.Rename(path, path+".old"); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(string(sources[name].data)+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		result := env.generate(t.Context(), dir, sources)
		if err := os.Rename(path+".old", path); err != nil {
			t.Fatal(err)
		}
		if result != errSuperseded || sources.superseded(t.Context(), dir) {
			t.Fatalf("save and undo of %s: %v", name, result)
		}
	}
	if data, err := os.ReadFile(generated); err != nil || !bytes.Equal(data, original) {
		t.Fatalf("overlapping save changed the generated page: %v", err)
	}
	path := filepath.Join(dir, view)
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := env.generate(t.Context(), dir, sources); err != errSuperseded {
		t.Fatalf("missing view: %v", err)
	}
	if err := os.Rename(path+".old", path); err != nil {
		t.Fatal(err)
	}
	if err := env.generate(t.Context(), dir, sources); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(generated); err != nil || !bytes.Equal(data, original) {
		t.Fatalf("did not restore the generated page: %v", err)
	}
}
