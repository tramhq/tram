package main

import (
	"slices"
	"testing"
)

func TestPressureTrials(t *testing.T) {
	if got := pressureTests("copies"); !slices.Equal(got, []string{"TestMailCopies1x1", "TestMailCopies2x2", "TestMailCopies4x2", "TestMailCopies8x2", "TestMailCopies8x8"}) {
		t.Fatalf("incomplete copies comparison: %v", got)
	}
	if got := pressureTests("backfill"); !slices.Equal(got, []string{"TestBackfillBaseline", "TestBackfillUnpaced", "TestBackfillPaced"}) {
		t.Fatalf("incomplete comparison: %v", got)
	}
}

func TestCopiesNeedsFinishedTrial(t *testing.T) {
	const name = "TestMailCopies8x2"
	const pass = "\n--- PASS: TestMailCopies8x2 (15.00s)\n"
	const count = "verified 102 messages and 306 guest requests, copies x relay slots="
	for _, log := range []string{"", pass, count + "8x2", count + "8x8" + pass, count + "8x2\n--- SKIP: TestMailCopies8x2 (0.00s)\n"} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete trial %q", log)
		}
	}
	if !pressureFinished(name, count+"8x2"+pass) {
		t.Fatal("rejected completed trial")
	}
}

func TestBackfillNeedsFinishedTrial(t *testing.T) {
	const name = "TestBackfillPaced"
	const pass = "\n--- PASS: TestBackfillPaced (31.00s)\n"
	const count = "verified 900 guest requests and 150 deliveries, maintenance=true pause=20ms"
	for _, log := range []string{"", pass, count, "verified 900 guest requests and 150 deliveries, maintenance=false pause=0s" + pass, count + "\n--- PASS: TestBackfillBaseline (31.00s)\n"} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete trial %q", log)
		}
	}
	if !pressureFinished(name, count+pass) {
		t.Fatal("rejected completed trial")
	}
}

func TestTakeoverNeedsFinishedTrial(t *testing.T) {
	const name = "TestMailTakeover"
	const pass = "\n--- PASS: TestMailTakeover (62.00s)\n"
	const count = "verified Busy/Quiet replies=1/1 DATA=2/1 accepted=2/1 pending=0"
	for _, log := range []string{"", pass, count, count + "\n--- SKIP: TestMailTakeover (0.00s)\n", count + "\n--- PASS: TestReplyPressure (62.00s)\n"} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete trial %q", log)
		}
	}
	if !pressureFinished(name, count+pass) {
		t.Fatal("rejected completed trial")
	}
}

func TestRestoredReplyNeedsFinishedTrial(t *testing.T) {
	const name = "TestRestoredReply"
	const pass = "\n--- PASS: TestRestoredReply (0.30s)\n"
	const broken = "missing index caused 2 HTTP 500 responses without saving\n"
	const repaired = "after repair: earlier form redirects=1, new form redirects=2, one reply, receipt and pending notification each\n"
	const lost = "missing receipt caused two replies and notifications for one form, earlier mail, job and schedule unchanged\n"
	const short = "after repair: earlier form redirects=1, new form redirects=1, one reply, receipt and pending notification each\n"
	for _, log := range []string{
		pass, broken + repaired + pass, repaired + lost + pass, broken + lost + pass,
		broken + short + lost + pass, broken + repaired + lost + "--- SKIP: TestRestoredReply (0.00s)\n",
	} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete restore trial %q", log)
		}
	}
	if !pressureFinished(name, broken+repaired+lost+pass) {
		t.Fatal("rejected completed trial")
	}
}

func TestRestoredAccountNeedsFinishedTrial(t *testing.T) {
	const name = "TestRestoredAccount"
	const pass = "\n--- PASS: TestRestoredAccount (0.30s)\n"
	const broken = "extra index blocked a second story and left both lists and drafts intact\n"
	const saved = "after repair saved Busy 2 times, reader sees Busy then Quiet, other reader sees only Busy\n"
	const draft = "draft revision 2 advanced to 3 and rejected the earlier edit\n"
	for _, log := range []string{
		"", pass, saved + draft + pass, broken + draft + pass, broken + saved + pass,
		broken + saved + draft + "--- SKIP: TestRestoredAccount (0.00s)\n",
	} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete account trial %q", log)
		}
	}
	if !pressureFinished(name, broken+saved+draft+pass) {
		t.Fatal("rejected completed account trial")
	}
}

func TestQueuedRepliesNeedsFinishedTrial(t *testing.T) {
	const name = "TestQueuedReplies"
	const pass = "\n--- PASS: TestQueuedReplies (0.20s)\n"
	const read = "read 2 story pages and the list within 2s each while one reply held the connection and three waited\n"
	const saved = "verified 4 replies, receipts and pending notifications after 0 retries\n"
	const retried = "verified 4 replies, receipts and pending notifications after 4 retries\n"
	for _, log := range []string{
		pass, read + saved + pass, read + retried + pass, saved + retried + pass,
		read + saved + retried + "--- SKIP: TestQueuedReplies (0.00s)\n",
		read + saved + "verified 4 replies, receipts and pending notifications after 3 retries" + pass,
	} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete trial %q", log)
		}
	}
	if !pressureFinished(name, read+saved+retried+pass) {
		t.Fatal("rejected completed trial")
	}
}

func TestOverlapNeedsFinishedTrial(t *testing.T) {
	const name = "TestReplyOverlap"
	const pass = "\n--- PASS: TestReplyOverlap (0.20s)\n"
	const read = "read Quiet, Busy and the index within 2s each on 4 copies with 8 connections while 8 replies waited\n"
	const warm = "copy 1 showed the Quiet reply and a fresh form within 2s after copy 4 redirected\n"
	const cold = "copy 3 showed the Quiet reply and a fresh form on its first Quiet read within 2s\n"
	const follow = warm + cold
	const quiet = "verified one Quiet reply, receipt and pending notification before releasing Busy\n"
	const saved = "verified 9 replies, receipts and pending notifications after 0 retries\n"
	const stop = "stopped an original copy before retries\n"
	const stopped = stop + stop + stop
	const retried = "verified 9 replies, receipts and pending notifications after 9 retries\n"
	for _, log := range []string{
		pass,
		read + quiet + saved + stopped + retried + pass,
		warm + read + quiet + saved + stopped + retried + pass,
		cold + read + quiet + saved + stopped + retried + pass,
		follow + read + saved + stopped + retried + pass,
		follow + read + quiet + saved + stopped + pass,
		follow + read + quiet + stopped + retried + pass,
		follow + quiet + saved + stopped + retried + pass,
		follow + read + quiet + saved + stop + stop + retried + pass,
		follow + read + quiet + saved + stopped + retried + "--- SKIP: TestReplyOverlap (0.00s)\n",
		follow + read + quiet + saved + stopped + "verified 9 replies, receipts and pending notifications after 8 retries" + pass,
	} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete trial %q", log)
		}
	}
	if !pressureFinished(name, follow+read+quiet+saved+stopped+retried+pass) {
		t.Fatal("rejected completed trial")
	}
}

func TestJobWaitNeedsFinishedTrial(t *testing.T) {
	const name = "TestJobWait"
	const pass = "\n--- PASS: TestJobWait (2.00s)\n"
	const waiting = "observed reply and paused handler before release\n"
	const saved = "verified both changes, completed job, reply, receipt and pending notification\n"
	const calls = "observed both handwritten updates\n"
	for _, log := range []string{
		pass, waiting + saved + pass, saved + calls + pass, waiting + calls + pass,
		waiting + saved + calls + "--- SKIP: TestJobWait (0.00s)\n",
	} {
		if pressureFinished(name, log) {
			t.Fatalf("accepted incomplete trial %q", log)
		}
	}
	if !pressureFinished(name, waiting+saved+calls+pass) {
		t.Fatal("rejected completed trial")
	}
}
