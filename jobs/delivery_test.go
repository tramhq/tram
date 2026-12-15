package jobs

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/serve"
	"github.com/tramhq/tram/mail"
)

func deliveryDB(t *testing.T) *db.Database {
	t.Helper()
	for _, name := range []string{serve.DevMarkerEnv, "TRAM_SMTP_ADDR", "TRAM_SMTP_USERNAME", "TRAM_SMTP_PASSWORD"} {
		t.Setenv(name, "")
	}
	url := databaseURL(t)
	must(t, db.Migrate(t.Context(), "", Schema))
	return open(t, url)
}

func TestDeliveryKeysInstallation(t *testing.T) {
	ctx := t.Context()
	database := deliveryDB(t)
	send := func(context.Context, string, mail.Message) error { return nil }
	boot := func(f deliveryFunc, want string) {
		t.Helper()
		err := ServeWithDelivery(ctx, "invalid", database, http.NotFoundHandler(), f)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected %q before listening, got %v", want, err)
		}
	}
	boot(nil, "non-nil")
	t.Setenv("TRAM_SMTP_ADDR", "127.0.0.1:2525")
	boot(send, "TRAM_SMTP")
	t.Setenv("TRAM_SMTP_ADDR", "")
	boot(send, "jobs.DeliveryKeys")
	t.Setenv(serve.DevMarkerEnv, "dev")
	if _, ok := errors.AsType[*net.OpError](ServeWithDelivery(ctx, "invalid", database, http.NotFoundHandler(), send)); !ok {
		t.Fatal("development required delivery keys")
	}
	t.Setenv(serve.DevMarkerEnv, "")
	exec(t, database, "ALTER TABLE _tram_mail ADD COLUMN delivery_key TEXT")
	boot(send, "no migration record")
	if database.Migrate(ctx, Schema, DeliveryKeys) == nil {
		t.Fatal("adopted an unowned column")
	}
	exec(t, database, "ALTER TABLE _tram_mail DROP COLUMN delivery_key")
	for range 2 {
		must(t, database.Migrate(ctx, Schema, DeliveryKeys))
	}
	exec(t, database, "ALTER TABLE _tram_mail DROP COLUMN delivery_key")
	boot(send, "restore")
	exec(t, database, "ALTER TABLE _tram_mail ADD COLUMN delivery_key TEXT DEFAULT 'shared'")
	boot(send, "restore")
	if database.Migrate(ctx, Schema, DeliveryKeys) == nil {
		t.Fatal("accepted a shared default key")
	}
}

func TestDeliveryKeysRetry(t *testing.T) {
	database := deliveryDB(t)
	ctx := t.Context()
	q := queue{database, mailQueue}
	enqueue(t, q, "private")
	must(t, database.Migrate(ctx, Schema, DeliveryKeys))
	enqueue(t, q, "private")
	if integer(t, database, "SELECT count(*) FROM _tram_mail WHERE delivery_key IS NULL") != 2 {
		t.Fatal("migration rewrote pending work")
	}
	database.SetMaxOpenConns(1)
	worker, cancel := context.WithCancel(ctx)
	defer cancel()
	var logs bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&logs)
	var calls []string
	w := mailWorker{queue: q, sendKeyed: func(ctx context.Context, key string, m mail.Message) error {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > 30*time.Second || m != message("private") || key == "" || database.Stats().InUse != 0 {
			t.Fatal("wrong message, deadline or connection held")
		}
		calls = append(calls, key)
		switch len(calls) {
		case 1:
			panic("private panic")
		case 2:
			return errors.New("private error")
		case 3:
			cancel()
			if !errors.Is(ctx.Err(), context.Canceled) {
				t.Fatal("delivery outlived worker cancellation")
			}
		}
		return nil
	}}
	before := integer(t, database, "SELECT "+q.now())
	for i := range 2 {
		must(t, w.deliver(worker, nil))
		const failed = " FROM _tram_mail WHERE attempts = 1 AND delivery_key IS NOT NULL"
		if integer(t, database, "SELECT count(*)"+failed) != int64(i+1) ||
			integer(t, database, "SELECT min(available_at)"+failed) < before+2 {
			t.Fatal("failure lost mail, key or retry delay")
		}
	}
	if len(calls) != 2 || calls[0] == calls[1] || strings.Contains(logs.String(), "private") || strings.Count(logs.String(), "will retry") != 2 {
		t.Fatal("shared key or unsafe diagnostics")
	}
	exec(t, database, "UPDATE _tram_mail SET available_at=0")
	first, err := w.claim(ctx)
	must(t, err)
	exec(t, database, "UPDATE _tram_mail SET available_at=0")
	second, err := w.claim(ctx)
	must(t, err)
	if first.key != calls[0] || second.key != first.key || second.id != first.id || second.attempt != 3 {
		t.Fatal("lost identity on lease expiry")
	}
	must(t, w.finish(ctx, first, true))
	if integer(t, database, "SELECT count(*) FROM _tram_mail") != 2 {
		t.Fatal("late completion deleted newer attempt")
	}
	must(t, w.finish(ctx, second, true))
	must(t, w.deliver(worker, nil))
	if len(calls) != 3 || calls[2] != calls[1] || integer(t, database, "SELECT count(*) FROM _tram_mail") != 0 {
		t.Fatal("lost acknowledgement during shutdown")
	}
}

// Exercise the actual startup wiring. A request-only override misses the job.
func TestDeliveryKeysRequestAndJob(t *testing.T) {
	database := deliveryDB(t)
	must(t, database.Migrate(t.Context(), Schema, DeliveryKeys))
	type result struct{ key, subject string }
	exec(t, database, "CREATE TABLE queued (subject TEXT PRIMARY KEY, delivery_key TEXT NOT NULL)")
	enqueue := func(tx *app.Tx, subject string) error {
		if err := message(subject).DeliverLater(tx); err != nil {
			return err
		}
		// Record the key before the worker can claim this message.
		_, err := tx.DB().ExecContext(tx, `INSERT INTO queued
			SELECT subject, delivery_key FROM _tram_mail WHERE subject=$1`, subject)
		return err
	}
	job := Define("digest", func(tx *app.Tx) error { return enqueue(tx, "digest") })
	router := app.NewRouter(database)
	router.Handle("POST /reply", func(c *app.Context) error {
		return c.Transaction(func(tx *app.Tx) error {
			if err := enqueue(tx, "reply"); err != nil {
				return err
			}
			return job.PerformLater(tx)
		})
	})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	deliveries := make(chan result, 2)
	send := func(ctx context.Context, key string, m mail.Message) error {
		select {
		case deliveries <- result{key, m.Subject}:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	// Read the assigned port instead of releasing a reserved port before startup.
	reader, writer, err := os.Pipe()
	must(t, err)
	defer reader.Close()
	output := os.Stdout
	os.Stdout = writer
	done := make(chan error, 1)
	go func() {
		done <- ServeWithDelivery(ctx, "127.0.0.1:0", database, router, send, OnDemand(job))
		writer.Close()
	}()
	defer func() {
		cancel()
		err := <-done
		os.Stdout = output
		must(t, err)
	}()
	line, err := bufio.NewReader(reader).ReadString('\n')
	must(t, err)
	addr, ok := strings.CutPrefix(strings.TrimSpace(line), serve.Listening+"127.0.0.1:")
	if !ok {
		t.Fatal("missing loopback listener")
	}
	req, err := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:"+addr+"/reply", nil)
	must(t, err)
	res, err := http.DefaultClient.Do(req)
	must(t, err)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("failed to enqueue reply and digest")
	}
	keys := map[string]string{}
	for range 2 {
		select {
		case got := <-deliveries:
			keys[got.subject] = got.key
		case <-ctx.Done():
			t.Fatal("missing delivery")
		}
	}
	for subject, key := range keys {
		var saved string
		must(t, database.QueryRowContext(ctx, "SELECT delivery_key FROM queued WHERE subject=$1", subject).Scan(&saved))
		if key != saved {
			t.Fatal("delivery changed the key saved at enqueue")
		}
	}
	if keys["reply"] == "" || keys["digest"] == "" || keys["reply"] == keys["digest"] {
		t.Fatal("expected distinct reply and digest keys")
	}
}
