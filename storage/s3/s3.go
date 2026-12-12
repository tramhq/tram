// Package s3 stores Tram attachments in a private S3-compatible bucket.
package s3

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"regexp"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/s3utils"
	"github.com/tramhq/tram/storage"
)

// Config uses explicit credentials. SessionToken is optional.
type Config struct {
	Endpoint     string
	Bucket       string
	Region       string
	AccessKey    string
	SecretKey    string
	SessionToken string
}

type store struct {
	client *minio.Core
	bucket string
}

// New checks configuration without contacting the service. The bucket must
// already exist, be private and enforce conditional writes.
func New(c Config) (storage.Store, error) {
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Path != "" && u.Path != "/") ||
		strings.ContainsAny(c.Endpoint, "?#") ||
		(u.Scheme != "https" && !(u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback())) {
		return nil, errors.New("s3: endpoint must be an HTTPS origin (HTTP allowed on loopback IPs only)")
	}
	if s3utils.CheckValidBucketNameStrict(c.Bucket) != nil {
		return nil, errors.New("s3: a valid bucket name is required")
	}
	if strings.TrimSpace(c.Region) == "" || strings.TrimSpace(c.AccessKey) == "" || strings.TrimSpace(c.SecretKey) == "" {
		return nil, errors.New("s3: region, access key and secret key are required")
	}
	client, err := minio.NewCore(u.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(c.AccessKey, c.SecretKey, c.SessionToken),
		Secure: u.Scheme == "https",
		Region: c.Region,
	})
	if err != nil {
		return nil, errors.New("s3: invalid endpoint")
	}
	return &store{client: client, bucket: c.Bucket}, nil
}

var keyPattern = regexp.MustCompile("^[a-f0-9]{32}$")
var errKey = errors.New("s3: invalid object key")

func (s *store) Put(ctx context.Context, key string, body []byte) error {
	if !keyPattern.MatchString(key) {
		return errKey
	}
	// Core sends one PUT. Supply the full SHA-256 in the signature instead
	// of letting the SDK sign individual chunks on HTTP.
	opts := minio.PutObjectOptions{DisableContentSha256: true}
	opts.SetMatchETagExcept("*")
	hash := fmt.Sprintf("%x", sha256.Sum256(body))
	_, err := s.client.PutObject(ctx, s.bucket, key, bytes.NewReader(body), int64(len(body)), "", hash, opts)
	return result(ctx, "put", err)
}

func (s *store) Get(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	if !keyPattern.MatchString(key) {
		return nil, errKey
	}
	if maxBytes <= 0 || maxBytes == math.MaxInt64 {
		return nil, errors.New("s3: invalid read limit")
	}
	body, _, _, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, result(ctx, "get", err)
	}
	b, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err = errors.Join(err, body.Close()); err != nil {
		return nil, result(ctx, "read", err)
	}
	if int64(len(b)) > maxBytes {
		return nil, errors.New("s3: object exceeds read limit")
	}
	return b, nil
}

func (s *store) Delete(ctx context.Context, key string) error {
	if !keyPattern.MatchString(key) {
		return errKey
	}
	err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
	return result(ctx, "delete", err)
}

// Provider messages can echo credentials. Keep the status and operation only.
func result(ctx context.Context, op string, err error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if status := minio.ToErrorResponse(err).StatusCode; status != 0 {
		return fmt.Errorf("s3: %s failed (HTTP %d)", op, status)
	}
	return fmt.Errorf("s3: %s failed", op)
}
