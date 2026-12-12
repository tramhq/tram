---
type: Reference
title: "Store and serve attachments"
description: "Trace upload and retrieval through the blog and compare local and S3 storage. Include validation and recovery."
verified:
  - by: openwiki/0.9.0
    at: 2026-12-12T23:12:04.493Z
sources:
  - id: openwiki-source-ef6ce20e2ec3c4c5c6ce52af
    resource: repo://blog/app/controllers/attachments.go
  - id: openwiki-source-22a81df57d636b97e3626c11
    resource: repo://blog/attachments_check.go
  - id: openwiki-source-2ecfd9be2892ca3e12e923a9
    resource: repo://blog/storage.go
  - id: openwiki-source-3fb2c6e97990e5f474ae18fb
    resource: repo://storage/attachment.go
  - id: openwiki-source-6074db2b4dfa4c39c4671d65
    resource: repo://storage/check.go
  - id: openwiki-source-7a5ea921b7a3378eea98bfe7
    resource: repo://storage/s3/s3.go
  - id: openwiki-source-51d33f218ce08a18b48e728c
    resource: repo://storage/upload.go
generated: { by: "tram-batch", at: "2026-12-12T23:12:04.493Z" }
---

# Store and serve attachments

## Where attachments live

The blog chooses its store in `blog/storage.go`. `attachmentStore` reads environment values through a lookup function:

- If any `BLOG_S3_*` variable is set (`ENDPOINT`, `BUCKET`, `REGION`, `ACCESS_KEY`, `SECRET_KEY`, `SESSION_TOKEN`), it builds an S3 store with `s3.New`.
- If `BLOG_STORAGE_ROOT` is also set, it refuses with "choose either BLOG_STORAGE_ROOT or BLOG_S3_*".
- Otherwise it returns `storage.Local{Root: root}`. An empty root falls back to the caller's `defaultRoot`. If that is also empty, it fails.

The check command in `blog/attachments_check.go` passes an empty default. That command therefore needs `BLOG_STORAGE_ROOT` or S3 settings explicitly. The server defaults to `var/storage` in `blog/main.go`. `storage/doc.go` shows `storage.Local{Root: "var/storage"}` wired in with `app.WithStorage`. It notes that path is relative to the working directory and must stay private, durable, outside the web root and out of Git.

## Upload path

`AttachmentsController.Create` in `blog/app/controllers/attachments.go` first calls `ownedPost` (defined in `blog/app/controllers/posts.go`), so ownership is enforced before writing. It then calls `post.Attachment().Attach(ctx, ctx.File("attachment"))`, broadcasts to the post's comments path and redirects to the post.

`Attach` in `storage/attachment.go` runs these steps in order:

1. It rejects incomplete definitions or unsaved records. This covers an empty `Field`, `ID <= 0`, `MaxBytes <= 0` or no `Types`.
2. It validates the file with `upload` from `storage/upload.go`:
   - The file must be non-empty and no larger than `MaxBytes`.
   - The filename must match the `Content-Disposition` header. It must be valid UTF-8 and at most 255 bytes. It cannot have a leading dot, surrounding spaces, path or reserved characters, or non-printable runes.
   - The extension must map through a fixed table (`.txt`, `.pdf`, `.png`, `.jpg`, `.jpeg`) to a type listed in `Types`.
   - The bytes are read with a bound and must match the declared size.
   - `http.DetectContentType` must agree with the extension. Text must also be valid UTF-8 with no NUL bytes.
3. It generates a random 16-byte key, hex-encoded to 32 characters, and calls `store.Put`.
4. It inserts the metadata, including a SHA-256 digest, with `ON CONFLICT (record_id,field) DO NOTHING`. If no row was inserted, it attempts to delete the new object and returns `ErrConflict` together with any cleanup error.

A second valid upload returns HTTP 409. An invalid file returns 422. The blog limits each file to 5 MiB in `blog/app/models/post.go`. Tram rejects multipart requests over 6 MiB with 413 before this code runs.

## Retrieval path

`AttachmentsController.Index` loads the post with `models.Posts().Find` and returns `ctx.Download(post.Attachment())`. It has no ownership or read check. `storage/doc.go` warns that anyone can download if you skip the read check.

`Attachment.Read` looks up the row and then calls `object.read`. That function revalidates the stored key pattern, filename and size against `MaxBytes`. It fetches with `store.Get(ctx, key, o.Size)` and rejects the result if its length or digest differs from the upload. For an empty field, `Read` returns `sql.ErrNoRows` and `Info` returns zero metadata. For an attached file, `Info` returns the stored database metadata without fetching the object.

## Local versus S3

| Concern | `storage/local.go` | `storage/s3/s3.go` |
|---|---|---|
| Setup | `MkdirAll(Root, 0700)` on first write | `New` validates config without contacting the service. The bucket must exist, be private and enforce conditional writes |
| Write | `O_CREATE\|O_EXCL`, mode 0600, `Sync`. Removes the file on failure | Single PUT with `If-None-Match: *` semantics (`SetMatchETagExcept("*")`) and a full SHA-256 signature |
| Read | `Lstat` must show a regular file, then `readBounded` | `LimitReader(maxBytes+1)`. Rejects objects over the limit |
| Key check | `^[a-f0-9]{32}$` | Same pattern |
| Errors | Raw OS errors | Reduced to operation plus HTTP status, because provider messages can echo credentials |

The S3 endpoint must be an HTTPS origin. Plain HTTP is accepted only for loopback IPs. Bucket names are checked strictly, and region, access key and secret key are required.

## Validation and recovery

`Attach` writes the object before publishing its key. A crash, rollback, failed cleanup or ambiguous error can therefore leave an unlinked object. `storage/attachment.go` says to reconcile keys with `_tram_attachments_<record>` while all writers are stopped.

`blog/attachments_check.go` exposes `blog attachments:check [--digest | --expect DIGEST]`. It opens `DATABASE_URL` read-only via `db.OpenReader` and calls `storage.CheckAttachments` with `models.Post{}.Attachment()`, which has ID zero.

`CheckAttachments` in `storage/check.go` reads one object at a time using the same checks as `Read`. A missing owner, unexpected field or unreadable object counts as a failure. The command reports verified and failed counts and the first failed post ID. With `--digest` it prints a digest of the verified set. With `--expect` it fails if the digest differs.

A restore can pass the basic check even if association rows are missing. To detect that loss, stop writers on the known-good original and capture `./blog attachments:check --digest` before backup. Save the digest and binary outside the backup. Keep writers stopped while backing up the database and files together.

Restore both into a separate location. Point the database and storage settings at the restored copies. Use the same binary with `./blog attachments:check --expect "$expected"`, where `expected` is the digest from the original. Never compute the expected value from the restore. This check does not find unlinked objects.

## In this guide

- [Run the reference blog](quickstart.md)
