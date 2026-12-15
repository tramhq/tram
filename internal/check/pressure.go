package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tramhq/tram/internal/testdb"
)

// The interrupted SMTP lease takes a minute to expire on each database.
// Keep this out of the default checks and ordinary blog test discovery.
func pressureTests(name string) []string {
	if name == "copies" {
		return []string{"TestMailCopies1x1", "TestMailCopies2x2", "TestMailCopies4x2", "TestMailCopies8x2", "TestMailCopies8x8"}
	}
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
			run := func(database string) error {
				cmd := command(ctx, dir, binary, "-test.run=^"+test+"$", "-test.v", "-test.parallel=8", "-test.timeout=2m", "-pressure")
				cmd.Stdin = strings.NewReader(database)
				var log strings.Builder
				burst := test == "TestMailBurst" || name == "copies"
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
					if strings.HasPrefix(line, "===") || strings.HasPrefix(strings.TrimSpace(line), "--- PASS: "+test+"/") || strings.Contains(line, " 3 requests max=") {
						continue
					}
					fmt.Print(line)
				}
				if name == "copies" {
					return schemaWork(ctx, database)
				}
				return nil
			}
			if name == "copies" || test == "TestReplyOverlap" {
				err = postgresTrial(ctx, run)
			} else {
				err = databases(ctx, fixture, run)
			}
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
	if test == "TestReplyOverlap" {
		return strings.Contains(log, "copy 1 showed the Quiet reply and a fresh form within 2s after copy 4 redirected\n") &&
			strings.Contains(log, "copy 3 showed the Quiet reply and a fresh form on its first Quiet read within 2s\n") &&
			strings.Contains(log, "read Quiet, Busy and the index within 2s each on 4 copies with 8 connections while 8 replies waited\n") &&
			strings.Contains(log, "verified one Quiet reply, receipt and pending notification before releasing Busy\n") &&
			strings.Contains(log, "verified 9 replies, receipts and pending notifications after 0 retries\n") &&
			strings.Count(log, "stopped an original copy before retries\n") == 3 &&
			strings.Contains(log, "verified 9 replies, receipts and pending notifications after 9 retries\n")
	}
	if test == "TestJobWait" {
		return strings.Contains(log, "observed reply and paused handler before release\n") &&
			strings.Contains(log, "verified both changes, completed job, reply, receipt and pending notification\n") &&
			strings.Contains(log, "observed both handwritten updates\n")
	}
	if test == "TestQueuedReplies" {
		return strings.Contains(log, "read 2 story pages and the list within 2s each while one reply held the connection and three waited\n") &&
			strings.Contains(log, "verified 4 replies, receipts and pending notifications after 0 retries\n") &&
			strings.Contains(log, "verified 4 replies, receipts and pending notifications after 4 retries\n")
	}
	if test == "TestRestoredAccount" {
		return strings.Contains(log, "extra index blocked a second story and left both lists and drafts intact\n") &&
			strings.Contains(log, "after repair saved Busy 2 times, reader sees Busy then Quiet, other reader sees only Busy\n") &&
			strings.Contains(log, "draft revision 2 advanced to 3 and rejected the earlier edit\n")
	}
	if test == "TestRestoredReply" {
		return strings.Contains(log, "missing index caused 2 HTTP 500 responses without saving\n") &&
			strings.Contains(log, "after repair: earlier form redirects=1, new form redirects=2, one reply, receipt and pending notification each\n") &&
			strings.Contains(log, "missing receipt caused two replies and notifications for one form, earlier mail, job and schedule unchanged\n")
	}
	if test == "TestMailTakeover" {
		return strings.Contains(log, "verified Busy/Quiet replies=1/1 DATA=2/1 accepted=2/1 pending=0\n")
	}
	if size, ok := strings.CutPrefix(test, "TestMailCopies"); ok {
		return strings.Contains(log, "verified 102 messages and 306 guest requests, copies x relay slots="+size+"\n")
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

// The services have exited. Allow their PostgreSQL table counters to catch up
// before reporting the entire trial, including setup, polling and verification.
func schemaWork(ctx context.Context, url string) error {
	d, err := sql.Open("postgres", url)
	if err != nil {
		return err
	}
	defer d.Close()
	deadline := time.Now().Add(3 * time.Second)
	for _, table := range []string{"_tram_mail", "all"} {
		for {
			var scans, rows, indexes, fetched, inserted, updated, deleted int64
			err := d.QueryRowContext(ctx, `SELECT sum(seq_scan), sum(seq_tup_read),
				sum(idx_scan), sum(idx_tup_fetch), sum(n_tup_ins), sum(n_tup_upd), sum(n_tup_del)
				FROM pg_stat_user_tables WHERE schemaname=current_schema() AND ($1='all' OR relname=$1)`, table).
				Scan(&scans, &rows, &indexes, &fetched, &inserted, &updated, &deleted)
			if err != nil {
				return err
			}
			if table == "_tram_mail" && (inserted != 102 || updated != 102 || deleted != 102) {
				if time.Now().Before(deadline) {
					time.Sleep(100 * time.Millisecond)
					continue
				}
				fmt.Printf("incomplete mail statistics, want 102 inserts/updates/deletes, got %d/%d/%d\n", inserted, updated, deleted)
				return errors.New("incomplete mail statistics")
			}
			fmt.Printf("trial schema %s sequential scans/rows=%d/%d index scans/fetches=%d/%d inserts/updates/deletes=%d/%d/%d\n",
				table, scans, rows, indexes, fetched, inserted, updated, deleted)
			break
		}
	}
	return nil
}
