// Package objstore is a small generic S3/MinIO-compatible object store used by
// the Lore service (E8) to keep original uploaded documents so a Lore can be
// re-indexed after its embedding model changes, and so .lorepack exports can
// carry the source files.
//
// "Empty endpoint = disabled" contract, matching shared/pkg/config: New
// returns (nil, nil) when no endpoint is configured, and every method on a nil
// *Store is a no-op / ErrNotFound so callers run without object storage in dev.
package objstore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// ErrNotFound signals the object is absent, as opposed to the store being
// unreachable — callers fall through to another tier instead of failing.
var ErrNotFound = errors.New("objstore: not found")

// Store wraps a MinIO client scoped to one private bucket.
type Store struct {
	mc     *minio.Client
	bucket string
}

// New builds a client and ensures the bucket exists. Returns (nil, nil) when
// endpoint is empty. No bucket policy is applied — reads go through the owning
// service, never the browser.
func New(endpoint, accessKey, secretKey, bucket string) (*Store, error) {
	if strings.TrimSpace(endpoint) == "" {
		return nil, nil
	}
	mc, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: false,
	})
	if err != nil {
		return nil, fmt.Errorf("objstore init: %w", err)
	}
	ctx := context.Background()
	exists, err := mc.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("objstore bucket check: %w", err)
	}
	if !exists {
		if err := mc.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("objstore make bucket: %w", err)
		}
	}
	return &Store{mc: mc, bucket: bucket}, nil
}

// Enabled reports whether this store is usable (non-nil).
func (s *Store) Enabled() bool { return s != nil }

// Put stores data at key. No-op error on a nil store.
func (s *Store) Put(ctx context.Context, key string, data []byte, contentType string) error {
	if s == nil {
		return errors.New("objstore: disabled")
	}
	_, err := s.mc.PutObject(ctx, s.bucket, key, bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return fmt.Errorf("objstore put %q: %w", key, err)
	}
	return nil
}

// Get reads an object back. A missing object yields ErrNotFound.
func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	if s == nil {
		return nil, ErrNotFound
	}
	if _, err := s.mc.StatObject(ctx, s.bucket, key, minio.StatObjectOptions{}); err != nil {
		if isNoSuch(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("objstore stat %q: %w", key, err)
	}
	obj, err := s.mc.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("objstore get %q: %w", key, err)
	}
	defer obj.Close()
	data, err := io.ReadAll(obj)
	if err != nil {
		if isNoSuch(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("objstore read %q: %w", key, err)
	}
	return data, nil
}

// GetWithContentType reads an object back along with its stored content type,
// falling back to a guess from key's extension when MinIO reports an empty or
// generic type (e.g. an object PUT without an explicit ContentType). Additive
// alongside Get — agent-service's generated-image reader needs the type to set
// the HTTP response header; Lore's document store does not and keeps using
// the plain Get above.
func (s *Store) GetWithContentType(ctx context.Context, key string) ([]byte, string, error) {
	if s == nil {
		return nil, "", ErrNotFound
	}
	stat, err := s.mc.StatObject(ctx, s.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		if isNoSuch(err) {
			return nil, "", ErrNotFound
		}
		return nil, "", fmt.Errorf("objstore stat %q: %w", key, err)
	}
	obj, err := s.mc.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", fmt.Errorf("objstore get %q: %w", key, err)
	}
	defer obj.Close()
	data, err := io.ReadAll(obj)
	if err != nil {
		if isNoSuch(err) {
			return nil, "", ErrNotFound
		}
		return nil, "", fmt.Errorf("objstore read %q: %w", key, err)
	}
	contentType := stat.ContentType
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = contentTypeForExt(path.Ext(key))
	}
	return data, contentType, nil
}

// contentTypeForExt maps a file extension to an image MIME type — used only
// by GetWithContentType's fallback (ported from agent-service's objstore.go).
func contentTypeForExt(ext string) string {
	switch strings.ToLower(strings.TrimPrefix(ext, ".")) {
	case "png":
		return "image/png"
	case "webp":
		return "image/webp"
	case "jpg", "jpeg":
		return "image/jpeg"
	default:
		return "application/octet-stream"
	}
}

// Delete removes an object. Absent objects are not an error.
func (s *Store) Delete(ctx context.Context, key string) error {
	if s == nil {
		return nil
	}
	if err := s.mc.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		if isNoSuch(err) {
			return nil
		}
		return fmt.Errorf("objstore delete %q: %w", key, err)
	}
	return nil
}

func isNoSuch(err error) bool {
	r := minio.ToErrorResponse(err)
	return r.Code == "NoSuchKey" || r.Code == "NoSuchBucket" || r.StatusCode == http.StatusNotFound
}
