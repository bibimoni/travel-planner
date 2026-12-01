package platform

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"sync"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type s3ObjectStore struct {
	client *minio.Client
	bucket string
}

func NewS3ObjectStore(endpoint, accessKey, secretKey, bucket string) (service.ObjectStore, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("parse S3 endpoint: %w", err)
	}
	var secure bool
	switch parsed.Scheme {
	case "http":
	case "https":
		secure = true
	default:
		return nil, fmt.Errorf("S3 endpoint must use http or https")
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("S3 endpoint has no host")
	}
	client, err := minio.New(parsed.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: secure,
	})
	if err != nil {
		return nil, fmt.Errorf("create S3 client: %w", err)
	}
	return &s3ObjectStore{client: client, bucket: bucket}, nil
}

func (s *s3ObjectStore) Put(ctx context.Context, key, contentType string, body io.Reader, size int64) error {
	if size < 0 {
		return fmt.Errorf("object size must not be negative")
	}
	_, err := s.client.PutObject(ctx, s.bucket, key, body, size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return fmt.Errorf("put object %s: %w", key, err)
	}
	return nil
}

func (s *s3ObjectStore) Delete(ctx context.Context, key string) error {
	if err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete object %s: %w", key, err)
	}
	return nil
}

type StoredObject struct {
	ContentType string
	Body        []byte
}

type MemoryObjectStore struct {
	mu      sync.Mutex
	objects map[string]StoredObject
	putErr  error
}

func NewMemoryObjectStore() *MemoryObjectStore {
	return &MemoryObjectStore{objects: map[string]StoredObject{}}
}

func (s *MemoryObjectStore) Put(ctx context.Context, key, contentType string, body io.Reader, size int64) error {
	if size < 0 {
		return fmt.Errorf("object size must not be negative")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	putErr := s.putErr
	s.mu.Unlock()
	if putErr != nil {
		return putErr
	}
	encoded, err := io.ReadAll(io.LimitReader(body, size))
	if err != nil {
		return fmt.Errorf("read object: %w", err)
	}
	if int64(len(encoded)) != size {
		return fmt.Errorf("read object: got %d bytes, expected %d", len(encoded), size)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = StoredObject{ContentType: contentType, Body: encoded}
	return nil
}

func (s *MemoryObjectStore) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}

func (s *MemoryObjectStore) Object(key string) (StoredObject, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	object, ok := s.objects[key]
	object.Body = append([]byte(nil), object.Body...)
	return object, ok
}

func (s *MemoryObjectStore) SetPutError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.putErr = err
}

func (s *MemoryObjectStore) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := make([]string, 0, len(s.objects))
	for key := range s.objects {
		keys = append(keys, key)
	}
	return keys
}
