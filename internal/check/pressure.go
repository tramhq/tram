package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/tramhq/tram/internal/testdb"
)

// The interrupted SMTP lease takes a minute to expire on each database.
// Keep this out of the default checks and ordinary blog test discovery.
func pressure(ctx context.Context, dir string) error {
	binary := filepath.Join(dir, "pressure.test")
	if err := command(ctx, dir, "go", "test", "-c", "-o", binary, "./testdata/pressure").Run(); err != nil {
		return err
	}
	err := databases(ctx, dir, func(database string) error {
		cmd := command(ctx, dir, binary, "-test.run=^TestReplyPressure$", "-test.v", "-test.parallel=5", "-test.timeout=2m", "-pressure")
		cmd.Stdin = strings.NewReader(database)
		var log strings.Builder
		cmd.Stdout = io.MultiWriter(cmd.Stdout, &log)
		if err := cmd.Run(); err != nil {
			fmt.Println("pressure test process:", err)
			return err
		}
		// The Go test binary exits successfully even for a skipped or missing test.
		if !strings.Contains(log.String(), "\n--- PASS: TestReplyPressure (") {
			fmt.Println("TestReplyPressure did not run to completion")
			return errors.New("missing test result")
		}
		return nil
	})
	if err != nil {
		// Schema setup and cleanup errors can contain connection details.
		return errors.New(testdb.Diagnostic("pressure failed. Check test output and disposable database permissions", err))
	}
	return nil
}
