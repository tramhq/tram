package storage

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"mime/multipart"
	"strconv"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/watch"
)

// Store keeps immutable objects under random 32-digit lowercase hex keys.
// Get must bound its read and reject objects larger than maxBytes.
type Store interface {
	Put(ctx context.Context, key string, body []byte) error
	Get(ctx context.Context, key string, maxBytes int64) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

type Context interface {
	db.Context
	Storage() Store
}

// Attachment names one field on a saved record. Record is the app table
// passed to Schema. The database blocks deletion while a file is attached.
//
// Files are buffered up to MaxBytes. Types accepts text/plain (.txt, UTF-8),
// application/pdf (.pdf), image/png (.png) and image/jpeg (.jpg or .jpeg).
// Detection checks signatures only. Serve downloads as untrusted attachments.
type Attachment struct {
	Record   string
	ID       int64
	Field    string
	MaxBytes int64
	Types    []string
}

type Info struct {
	Name string
	Type string
	Size int64
}

var ErrConflict = errors.New("storage: this field already has an attachment")

// Attach writes the object before publishing its key. Only a confirmed losing
// insert can safely delete its object. A crash, rollback, failed cleanup or
// ambiguous provider or database error can leave an unlinked private object.
// Reconcile keys with _tram_attachments_<record> while all writers are stopped.
func (a Attachment) Attach(ctx Context, h *multipart.FileHeader) error {
	table, err := attachmentTable(a.Record)
	if err != nil {
		return err
	}
	if a.Field == "" || a.ID <= 0 || a.MaxBytes <= 0 || len(a.Types) == 0 {
		return errors.New("storage: incomplete attachment definition or unsaved record")
	}
	info, body, err := a.upload(h)
	if err != nil {
		return err
	}
	store := ctx.Storage()
	if store == nil {
		return errors.New("storage: no store configured")
	}
	var token [16]byte
	rand.Read(token[:])
	key := hex.EncodeToString(token[:])
	if err := store.Put(ctx, key, body); err != nil {
		return err
	}
	result, err := ctx.DB().ExecContext(ctx, `INSERT INTO "`+table+`"
		(record_id,field,object_key,filename,media_type,size_bytes,digest)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (record_id,field) DO NOTHING`,
		a.ID, a.Field, key, info.Name, info.Type, info.Size, digest(body))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		if err := store.Delete(ctx, key); err != nil {
			return errors.Join(ErrConflict, err)
		}
		return ErrConflict
	}
	return nil
}

func digest(body []byte) string { return fmt.Sprintf("%x", sha256.Sum256(body)) }

type object struct {
	Info
	key, digest string
}

func (a Attachment) lookup(ctx db.Context) (object, error) {
	var o object
	table, err := attachmentTable(a.Record)
	if err != nil {
		return o, err
	}
	err = ctx.DB().QueryRowContext(ctx, `SELECT object_key, filename, media_type, size_bytes, digest
		FROM "`+table+`" WHERE record_id=$1 AND field=$2`,
		a.ID, a.Field).Scan(&o.key, &o.Name, &o.Type, &o.Size, &o.digest)
	return o, err
}

// Info returns zero metadata for an empty field without accessing the store.
func (a Attachment) Info(ctx db.Context) (Info, error) {
	o, err := a.lookup(ctx)
	if r, ok := ctx.(*watch.Read); ok {
		marker := strconv.FormatBool(err == nil)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			marker = ""
		}
		r.Record(field{a.Record, a.Field}, a.ID, marker)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Info{}, nil
	}
	return o.Info, err
}

// Read returns sql.ErrNoRows for an empty field. A missing or changed object
// behind a committed association is a storage failure.
func (a Attachment) Read(ctx Context) (Info, []byte, error) {
	o, err := a.lookup(ctx)
	if err != nil {
		return Info{}, nil, err
	}
	return o.read(ctx, ctx.Storage(), a.MaxBytes)
}

func (o object) read(ctx context.Context, store Store, maxBytes int64) (Info, []byte, error) {
	if !objectKey.MatchString(o.key) || !validName(o.Name) || o.Size <= 0 || o.Size > maxBytes {
		return Info{}, nil, errors.New("storage: invalid attachment metadata")
	}
	if store == nil {
		return Info{}, nil, errors.New("storage: no store configured")
	}
	b, err := store.Get(ctx, o.key, o.Size)
	if err != nil {
		return Info{}, nil, err
	}
	if int64(len(b)) != o.Size || digest(b) != o.digest {
		return Info{}, nil, errors.New("storage: object differs from upload")
	}
	return o.Info, b, nil
}
