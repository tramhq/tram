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
func pressure(test string) func(context.Context, string) error {
	return func(ctx context.Context, dir string) error {
		binary := filepath.Join(dir, "pressure.test")
		if err := command(ctx, dir, "go", "test", "-c", "-o", binary, "./testdata/pressure").Run(); err != nil {
			return err
		}
		err := databases(ctx, dir, func(database string) error {
			cmd := command(ctx, dir, binary, "-test.run=^"+test+"$", "-test.v", "-test.parallel=5", "-test.timeout=2m", "-pressure")
			cmd.Stdin = strings.NewReader(database)
			var log strings.Builder
			burst := test == "TestMailBurst"
			if burst {
				cmd.Stdout = &log
			} else {
				cmd.Stdout = io.MultiWriter(cmd.Stdout, &log)
			}
			if err := cmd.Run(); err != nil {
				if burst {
					fmt.Print(log.String())
				}
				fmt.Println(test, "test process:", err)
				return err
			}
			// The Go test binary exits successfully even for a skipped or missing test.
			if !strings.Contains(log.String(), "\n--- PASS: "+test+" (") || (burst && !strings.Contains(log.String(), "verified 102 messages and 306 guest requests")) {
				if burst {
					fmt.Print(log.String())
				}
				fmt.Println(test, "did not run to completion")
				return errors.New("missing test result")
			}
			// On success keep the burst summary readable without hundreds
			// of Go test scheduling lines. Failures retain the entire trace.
			if !burst {
				return nil
			}
			for line := range strings.Lines(log.String()) {
				if strings.HasPrefix(line, "===") || strings.HasPrefix(strings.TrimSpace(line), "--- PASS: TestMailBurst/") || strings.Contains(line, " 3 requests max=") {
					continue
				}
				fmt.Print(line)
			}
			return nil
		})
		if err != nil {
			// Schema setup and cleanup errors can contain connection details.
			return errors.New(testdb.Diagnostic(test+" failed. Check test output and disposable database permissions", err))
		}
		return nil
	}
}
