package jobs

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"sync"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/serve"
	"github.com/tramhq/tram/mail"
)

// Serve runs the HTTP app and its job and mail queues against the same database.
// Without SMTP configuration, deployments leave committed mail pending.
func Serve(ctx context.Context, addr string, database *db.Database, handler http.Handler, schedules ...Schedule) error {
	return serveApp(ctx, addr, database, handler, nil, schedules)
}

// ServeWithDelivery runs [Serve] with send in place of SMTP for deployed
// requests and jobs. Install [DeliveryKeys] after [Schema] before deploying.
// Supply a non-nil send and leave TRAM_SMTP_* unset. Development keeps its
// normal preview behavior and never calls send.
//
// Each enqueue gets its own opaque key, even for identical messages. Pass the
// key and a stable payload to a service that recognizes retries. Older rows
// get a key on their first claim by this worker. Restoring a backup taken
// before that claim can give them a different key.
//
// Return nil only after acceptance. Errors and panics leave mail pending for
// retry. Honor the context (30 seconds or earlier shutdown). The server waits
// for send to return. Another worker can retry after the 60-second lease.
//
// Delivery remains at least once. Acceptance can outlive a timeout or a
// service's deduplication window. All copies share the deployment queue,
// including SMTP workers. Before switching services or accounts, stop
// producers, drain or reconcile outstanding mail and retire the old workers.
func ServeWithDelivery(ctx context.Context, addr string, database *db.Database, handler http.Handler,
	send func(ctx context.Context, key string, message mail.Message) error, schedules ...Schedule) error {
	if send == nil {
		return errors.New("jobs: ServeWithDelivery requires a non-nil send function")
	}
	return serveApp(ctx, addr, database, handler, send, schedules)
}

func serveApp(ctx context.Context, addr string, database *db.Database, handler http.Handler, sendKeyed deliveryFunc, schedules []Schedule) error {
	name, sender, handler, err := deliveryMode(handler)
	if err != nil {
		return err
	}
	if name == previewQueue {
		sendKeyed = nil
	} else if sender != nil && sendKeyed != nil {
		return errors.New("jobs: unset TRAM_SMTP_* before using ServeWithDelivery")
	}
	p, err := (queue{database, name}).register(schedules)
	if err != nil {
		return err
	}
	if err := checkSchema(ctx, database); err != nil {
		return err
	}
	if sendKeyed != nil {
		if err := checkDeliveryKeys(ctx, database, database.IsPostgres()); err != nil {
			return err
		}
		p.sendKeyed = sendKeyed
	}
	// A mail-only application never claims scheduled work and can still
	// serve with the previous version of the queues.
	if len(schedules) > 0 {
		if err := checkClaimIndex(ctx, database, database.IsPostgres()); err != nil {
			return err
		}
	}
	if p.hasIDs {
		if err := checkRecordID(ctx, database, database.IsPostgres()); err != nil {
			return err
		}
	}
	listener, err := serve.Listen(ctx, addr)
	if err != nil {
		return err
	}
	worker, cancel := workerContext(ctx, os.Stdin)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
	}()
	if len(schedules) > 0 {
		if err := p.install(ctx); err != nil {
			listener.Close()
			return err
		}
		wg.Go(func() { p.run(worker, true) })
		for range 2 {
			wg.Go(func() { p.run(worker, false) })
		}
	}
	if sender != nil || sendKeyed != nil {
		wg.Go(func() { p.mailWorker.run(worker, sender) })
	}
	handler = app.WithMailQueue(handler, p)
	if _, preview := sender.(*mail.Preview); preview {
		return serve.RunWithDevLink(ctx, listener, handler, serve.MailPreviewPath)
	}
	return serve.Run(ctx, listener, handler)
}

func workerContext(ctx context.Context, pipe io.Reader) (context.Context, context.CancelFunc) {
	worker, cancel := context.WithCancel(ctx)
	if marker := os.Getenv(serve.DevMarkerEnv); marker != "" && marker == os.Getenv(serve.DevWorkerPipeEnv) {
		// A retiring app can finish HTTP requests for several seconds,
		// but its private mail preview is no longer reachable.
		go func() {
			io.Copy(io.Discard, pipe)
			cancel()
		}()
	}
	return worker, cancel
}

func deliveryMode(handler http.Handler) (string, mail.Sender, http.Handler, error) {
	if os.Getenv(serve.DevMarkerEnv) != "" {
		if os.Getenv("_TRAM_DEV_LOCAL") != "1" {
			return previewQueue, nil, handler, nil
		}
		preview := mail.NewPreview()
		return previewQueue, preview, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == serve.MailPreviewPath {
				preview.ServeHTTP(w, r)
				return
			}
			handler.ServeHTTP(w, r)
		}), nil
	}
	smtp := mail.SMTP{
		Addr:     os.Getenv("TRAM_SMTP_ADDR"),
		Username: os.Getenv("TRAM_SMTP_USERNAME"),
		Password: os.Getenv("TRAM_SMTP_PASSWORD"),
	}
	if smtp == (mail.SMTP{}) {
		return mailQueue, nil, handler, nil
	}
	if err := smtp.Validate(); err != nil {
		return "", nil, nil, err
	}
	return mailQueue, smtp, handler, nil
}
