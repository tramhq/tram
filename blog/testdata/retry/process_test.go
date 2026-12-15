package retry

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"
)

// Each command starts in an empty directory. Only the database is shared.
// Keep the digest idle and leave mail delivery disabled.
func command(t *testing.T, database, bin string, args ...string) *exec.Cmd {
	t.Helper()
	// t.Context is canceled before cleanup. Let the server handle the
	// interrupt below, with a separate deadline for a hung process.
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"DATABASE_URL=" + database, "ADDR=127.0.0.1:0", "BLOG_DIGEST_CRON=drain"}
	return cmd
}

func start(t *testing.T, database, bin string) string {
	t.Helper()
	cmd := command(t, database, bin)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		t.Fatal("could not start blog")
	}
	// Read only the listener announcement. Discard all other process
	// output, including on failure, as it can contain private data.
	deadline := time.AfterFunc(10*time.Second, func() { out.Close() })
	line, err := bufio.NewReader(io.LimitReader(out, 128)).ReadString('\n')
	deadline.Stop()
	drained := make(chan struct{})
	go func() { defer close(drained); io.Copy(io.Discard, out) }()
	t.Cleanup(func() {
		timer := time.AfterFunc(5*time.Second, func() { cmd.Process.Kill(); out.Close() })
		defer timer.Stop()
		signal := cmd.Process.Signal(os.Interrupt)
		<-drained
		if cmd.Wait() != nil || signal != nil {
			t.Error("blog did not exit cleanly")
		}
	})
	match := regexp.MustCompile(`^Listening on (http://127\.0\.0\.1:[1-9][0-9]{0,4})\n$`).FindStringSubmatch(line)
	if err != nil || match == nil {
		t.Fatal("blog did not announce a loopback listener")
	}
	return match[1]
}
