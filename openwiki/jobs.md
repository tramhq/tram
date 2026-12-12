---
type: Reference
title: "Deliver mail and scheduled jobs"
description: "Explain what is persisted, when a job can run, what retries and how the blog sends digests."
verified:
  - by: openwiki/0.9.0
    at: 2026-12-12T23:12:04.493Z
sources:
  - id: openwiki-source-e2de3bfad0e960cac4bf5477
    resource: repo://blog/app/jobs/digest.go
  - id: openwiki-source-8c72b245fff2116c353d0187
    resource: repo://blog/app/mailers/digest.go
  - id: openwiki-source-1b7dea26f409d7e683ed9add
    resource: repo://blog/main.go
  - id: openwiki-source-967d060a872bc4d8dabcacf0
    resource: repo://jobs/cron.go
  - id: openwiki-source-634c1e8ca0d9b105fbf85882
    resource: repo://jobs/queue.go
  - id: openwiki-source-92f518b32269893306b628e1
    resource: repo://jobs/serve.go
  - id: openwiki-source-82d6b8d14d2fce5347e52fba
    resource: repo://jobs/worker.go
  - id: openwiki-source-057e1034daa922437a4adbb0
    resource: repo://mail/preview.go
generated: { by: "tram-batch", at: "2026-12-12T23:12:04.493Z" }
---

# Deliver mail and scheduled jobs

## What Tram persists

Mail and scheduled work live in three tables in the app's own database. The HTTP app, the job workers and the mail sender all share it (`jobs/serve.go`).

- `_tram_mail` holds outgoing messages: `queue`, `sender`, `recipient`, `subject`, `body`, `available_at` and an `attempts` counter (`jobs/queue.go`).
- `_tram_jobs` stores each run under its own `id`. Only rows with `scheduled = true` must have a unique `(queue, name)` pair. Multiple manual runs can share that pair (`jobs/schema.go` and `jobs/cron.go`).
- `_tram_schedules` holds one row per `(queue, name)` with its cron `expression` and `next_at` deadline (`jobs/cron.go`).

Every timestamp is Unix seconds from the database clock. On PostgreSQL that is `statement_timestamp()`, otherwise `unixepoch()`. This gives all processes one shared clock (`jobs/queue.go`).

`EnqueueMail` validates the `mail.Message` and inserts it with the caller's `*sql.Tx`, so mail only exists once that transaction commits (`jobs/queue.go`, `mail/message.go`). `Message.Validate` requires bare ASCII addresses, a nonblank subject of at most 250 bytes without control characters, and UTF-8 text without NUL (`mail/message.go`).

## When a scheduled job can run

`jobs.Cron` accepts five UTC fields or a descriptor such as `@every 2s`. `parse` rejects several inputs:

- `TZ=` and `CRON_TZ=` prefixes
- `@every` intervals that are under one second or not whole seconds
- empty list items and ranges starting with `*-` or `?-`

`Serve` validates all schedules before starting any workers (`jobs/cron.go`).

If any schedules are registered, `Serve` calls `install`, then starts one scheduler goroutine and two job-performing goroutines (`jobs/serve.go`). `install` upserts each schedule. An unchanged expression keeps its existing `next_at` across restarts. A changed expression resets `next_at` and fences processes still running the old expression (`jobs/cron.go`).

The scheduler `tick` reads `next_at` for each entry. When `next_at <= now`, `advance` runs a conditional `UPDATE` that moves `next_at` forward. Only the process that wins that update inserts a `_tram_jobs` row, and `ON CONFLICT ... DO NOTHING` keeps it to one. Downtime is therefore coalesced into a single run, even while an earlier run is still retrying (`jobs/cron.go`).

A worker only claims a job when both of these hold:

- its `available_at` has passed;
- its schedule row still matches an expression this binary registered.

Work belonging to other app versions is left alone during a rollout (`jobs/cron.go`). `perform` rechecks the schedule under the write lock. On PostgreSQL it selects the job with `FOR UPDATE OF j SKIP LOCKED` and rechecks the schedule with `FOR SHARE SKIP LOCKED` (`jobs/worker.go`). Manual `EnqueueJob` fails unless the job was registered with `jobs.Serve` and the stored expression still matches (`jobs/cron.go`).

## What retries, and how

**Jobs.** The claim, the handler and the acknowledgement share one transaction with a 30 second timeout (`jobs/worker.go`). The handler runs after `SAVEPOINT tram_job`.

- On success the job row is deleted.
- On an error or a panic, Tram rolls back to the savepoint and sets `available_at` to now plus `1 << min(attempts, 10)` seconds.

If the commit itself fails, `retry` applies the same backoff outside the transaction. It does so only when the attempt counter has not advanced (`jobs/worker.go`).

**Mail.** A claim sets `available_at` to now + 60 and increments `attempts`. The code describes this as a lease of twice SMTP's 30 second timeout, so a crashed worker's message becomes eligible again (`jobs/queue.go`).

- On success the row is deleted, but only if `attempts` still matches.
- On failure it is rescheduled with delay `1 << min(attempt, 10)`. The comment says this retries indefinitely, doubling from two seconds to about 17 minutes.

Delivery is at least once: a crash between SMTP acceptance and deletion can repeat a message (`jobs/queue.go`).

## Delivery modes

`deliveryMode` in `jobs/serve.go` picks the queue and sender.

| Environment | Queue | Sender |
|---|---|---|
| Dev marker set and `_TRAM_DEV_LOCAL=1` | `preview` | in-memory `mail.Preview` inbox |
| Dev marker set, `_TRAM_DEV_LOCAL` not `1` | `preview` | none |
| Not dev, `TRAM_SMTP_ADDR`, `TRAM_SMTP_USERNAME` and `TRAM_SMTP_PASSWORD` all empty | `smtp` | none |
| Not dev, SMTP settings present | `smtp` | SMTP, after `Validate` |

With no sender, the mail loop never starts and committed mail stays pending.

The preview inbox keeps the latest 50 messages. It serves only loopback hosts and only `GET` or `HEAD` requests (`mail/preview.go`). Preview delivery runs inside the claim transaction, so a failed commit can show the same preview again (`jobs/queue.go`).

## Trace: the blog's editor digest

1. `blog/main.go` reads `BLOG_DIGEST_CRON`, which defaults to `0 8 * * *` (08:00 UTC under the cron rules above). It then calls `jobs.Serve(ctx, os.Getenv("ADDR"), database, handler, jobs.Cron(schedule, blogjobs.EditorDigest))`.
2. When `next_at` passes, the scheduler inserts an `editor_digest` row into `_tram_jobs` (`jobs/cron.go`).
3. A worker runs `EditorDigest` (`blog/app/jobs/digest.go`), which loads `models.JournalActivity(tx)`.
   - If `activity.Posts == 0`, it returns nil. The job is deleted and no mail is sent.
   - Otherwise it calls `mailers.EditorDigest(activity).DeliverLater(tx)`.
4. The message goes from `journal@example.test` to `editor@example.test` with subject `Tram Journal activity`. Its body lists posts, replies and the latest title (`blog/app/mailers/digest.go`).
5. `DeliverLater` enqueues through the job's transaction (`mail/message.go`). If the handler fails, the rollback to the savepoint also discards the queued mail (`jobs/worker.go`).

## In this guide

- [Run the reference blog](quickstart.md)
