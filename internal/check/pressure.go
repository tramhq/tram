package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tramhq/tram/internal/testdb"
)

// The interrupted SMTP lease takes a minute to expire on each database.
// Keep this out of the default checks and ordinary blog test discovery.
func pressureTests(name string) []string {
	if name == "backfill" {
		return []string{"TestBackfillBaseline", "TestBackfillUnpaced", "TestBackfillPaced"}
	}
	return []string{name}
}

func pressure(name string) func(context.Context, string) error {
	return func(ctx context.Context, dir string) error {
		dir, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		binary := filepath.Join(dir, "pressure.test")
		if err := command(ctx, dir, "go", "test", "-c", "-o", binary, "./testdata/pressure").Run(); err != nil {
			return err
		}
		for _, test := range pressureTests(name) {
			// Each comparison starts with a new SQLite file and a new PostgreSQL schema.
			fixture := dir
			if name == "backfill" {
				fixture = filepath.Join(dir, test)
				if err := os.Mkdir(fixture, 0700); err != nil {
					return err
				}
			}
			err := databases(ctx, fixture, func(database string) error {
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
				if !pressureFinished(test, log.String()) {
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
		}
		return nil
	}
}

func pressureFinished(test, log string) bool {
	if !strings.Contains(log, "\n--- PASS: "+test+" (") {
		return false
	}
	if test == "TestMailTakeover" {
		return strings.Contains(log, "verified Busy/Quiet replies=1/1 DATA=2/1 accepted=2/1 pending=0\n")
	}
	if strings.HasPrefix(test, "TestBackfill") {
		mode := map[string]string{
			"TestBackfillBaseline": "maintenance=false pause=0s",
			"TestBackfillUnpaced":  "maintenance=true pause=0s",
			"TestBackfillPaced":    "maintenance=true pause=20ms",
		}[test]
		return mode != "" && strings.Contains(log, "verified 900 guest requests and 150 deliveries, "+mode+"\n")
	}
	return test != "TestMailBurst" || strings.Contains(log, "verified 102 messages and 306 guest requests")
}
