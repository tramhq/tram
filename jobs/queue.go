package jobs

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

const (
	mailQueue    = "smtp"
	previewQueue = "preview"
)

type queue struct {
	database *db.Database
	name     string
}

type deliveryFunc func(context.Context, string, mail.Message) error

type mailWorker struct {
	queue
	sendKeyed deliveryFunc
}

func (q mailWorker) EnqueueMail(ctx context.Context, tx *sql.Tx, m mail.Message) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if q.sendKeyed != nil {
		_, err := tx.ExecContext(ctx, `INSERT INTO _tram_mail (queue, sender, recipient, subject, body, available_at, delivery_key)
			VALUES ($1, $2, $3, $4, $5, `+q.now()+`, $6)`, q.name, m.From, m.To, m.Subject, m.Text, rand.Text())
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO _tram_mail (queue, sender, recipient, subject, body, available_at)
		VALUES ($1, $2, $3, $4, $5, `+q.now()+`)`, q.name, m.From, m.To, m.Subject, m.Text)
	return err
}

// Use one clock across all processes sharing the queue (Unix seconds).
func (q queue) now() string {
	if q.database.IsPostgres() {
		return "CAST(FLOOR(EXTRACT(EPOCH FROM statement_timestamp())) AS BIGINT)"
	}
	return "unixepoch()"
}

type delivery struct {
	key         string
	id, attempt int64
	message     mail.Message
}

// Even an UPDATE matching no rows acquires a SQLite writer lock. Check
// before opening a transaction so we never have to upgrade a read lock.
func (q queue) ready(ctx context.Context, conn db.Executor) error {
	var ready int
	return conn.QueryRowContext(ctx, "SELECT 1 FROM _tram_mail WHERE queue = $1 AND available_at <= "+q.now()+" LIMIT 1", q.name).Scan(&ready)
}

func (q mailWorker) claim(ctx context.Context) (delivery, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := q.ready(ctx, q.database); err != nil {
		return delivery{}, err
	}
	// UPDATE can succeed even when reading its RETURNING row fails.
	// Keep the lease provisional until we have the whole message.
	tx, err := q.database.BeginTx(ctx, nil)
	if err != nil {
		return delivery{}, err
	}
	defer tx.Rollback()
	d, err := q.claimOn(ctx, tx)
	if err != nil {
		return delivery{}, err
	}
	if err := tx.Commit(); err != nil {
		// If the outcome is unknown, leave recovery to lease expiry.
		return delivery{}, err
	}
	return d, nil
}

// The second deadline check protects against racing PostgreSQL updates.
// A claim lasts twice SMTP's 30 second timeout. A crashed worker leaves the
// message eligible for another attempt, even after a process restart.
func (q mailWorker) claimOn(ctx context.Context, tx *sql.Tx) (delivery, error) {
	var d delivery
	now := q.now()
	// A PostgreSQL worker that waits for another claim can miss the next
	// due message and sleep until the next poll. SQLite serializes writers.
	lock := ""
	if q.database.IsPostgres() {
		// The claim changes no key. Keep it compatible with FOR KEY SHARE.
		lock = " FOR NO KEY UPDATE SKIP LOCKED"
	}
	// Older writers omit the key. Assign it atomically with the lease
	// so an interrupted send can be retried on any copy.
	set, returning := "", ""
	args := []any{q.name}
	dest := []any{&d.id, &d.attempt, &d.message.From, &d.message.To, &d.message.Subject, &d.message.Text}
	if q.sendKeyed != nil {
		set = ", delivery_key = COALESCE(delivery_key, $2)"
		returning = ", delivery_key"
		args = append(args, rand.Text())
		dest = append(dest, &d.key)
	}
	err := tx.QueryRowContext(ctx, `UPDATE _tram_mail
		SET available_at = `+now+` + 60, attempts = attempts + 1`+set+`
		WHERE id = (SELECT id FROM _tram_mail WHERE queue = $1 AND available_at <= `+now+`
			ORDER BY available_at, id LIMIT 1`+lock+`)
		AND available_at <= `+now+`
		RETURNING id, attempts, sender, recipient, subject, body`+returning, args...).Scan(dest...)
	return d, err
}

// Delivery is at least once. A crash between SMTP acceptance and deletion
// can repeat mail. A late completion must never change a newer attempt.
func (q queue) finish(ctx context.Context, d delivery, sent bool) error {
	return q.finishOn(ctx, q.database, d, sent)
}

func (q queue) finishOn(ctx context.Context, conn db.Executor, d delivery, sent bool) error {
	if !sent {
		return q.reschedule(ctx, conn, d, d.attempt)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := conn.ExecContext(ctx, "DELETE FROM _tram_mail WHERE id = $1 AND attempts = $2", d.id, d.attempt)
	return err
}

func (q queue) reschedule(ctx context.Context, conn db.Executor, d delivery, expected int64) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// Retry indefinitely, doubling the delay from two seconds to ~17 minutes.
	delay := 1 << min(d.attempt, 10)
	_, err := conn.ExecContext(ctx, `UPDATE _tram_mail SET available_at = `+q.now()+` + $1, attempts = $2
		WHERE id = $3 AND queue = $4 AND attempts = $5`, delay, d.attempt, d.id, q.name, expected)
	return err
}

func (f deliveryFunc) attempt(ctx context.Context, d delivery) bool {
	defer func() { recover() }()
	if d.key == "" || d.message.Validate() != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return f(ctx, d.key, d.message) == nil
}

func (q mailWorker) send(ctx context.Context, sender mail.Sender, d delivery) bool {
	var sent bool
	if q.sendKeyed != nil {
		sent = q.sendKeyed.attempt(ctx, d)
	} else {
		sent = sender.Send(ctx, d.message) == nil
	}
	if !sent && ctx.Err() == nil {
		log.Print("jobs: mail delivery failed, will retry")
	}
	return sent
}

// Only the in-memory inbox can run inside the claim transaction. If the
// commit fails, another worker can display the same preview again.
func (q mailWorker) preview(ctx context.Context, inbox *mail.Preview) error {
	claim, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// Bound the connection wait with the claim timeout. The transaction
	// itself follows worker cancellation through acknowledgement.
	conn, err := q.database.Conn(claim)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := q.ready(claim, conn); err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	d, err := q.claimOn(claim, tx)
	if err != nil {
		return err
	}
	sent := q.send(ctx, inbox, d)
	if err := ctx.Err(); err != nil {
		return err
	}
	err = q.finishOn(ctx, tx, d, sent)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil && ctx.Err() == nil {
		// A failed acknowledgement can roll back the claim too. Back off
		// only if the original row remains and no other worker claimed it.
		tx.Rollback()
		conn.Close()
		return errors.Join(err, q.reschedule(ctx, q.database, d, d.attempt-1))
	}
	return err
}

func (q mailWorker) deliver(ctx context.Context, sender mail.Sender) error {
	if inbox, ok := sender.(*mail.Preview); ok && q.name == previewQueue {
		return q.preview(ctx, inbox)
	}
	d, err := q.claim(ctx)
	if err != nil {
		return err
	}
	// The claim released its connection before any network I/O.
	sent := q.send(ctx, sender, d)
	// Record accepted mail even if shutdown raced the response.
	return q.finish(context.WithoutCancel(ctx), d, sent)
}

func (q mailWorker) run(ctx context.Context, sender mail.Sender) {
	for ctx.Err() == nil {
		err := q.deliver(ctx, sender)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) && ctx.Err() == nil {
			log.Print("jobs: mail queue database error, will retry")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}
