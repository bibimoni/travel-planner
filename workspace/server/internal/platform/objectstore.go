package platform

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type s3ObjectStore struct {
	client *minio.Client
	bucket string
}

type S3Config struct {
	Endpoint       string
	AccessKey      string
	SecretKey      string
	Bucket         string
	StartupTimeout time.Duration
	RetryInterval  time.Duration
}

func NewS3ObjectStore(config S3Config) (service.ObjectStore, error) {
	parsed, err := url.Parse(config.Endpoint)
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
		Creds:  credentials.NewStaticV4(config.AccessKey, config.SecretKey, ""),
		Secure: secure,
	})
	if err != nil {
		return nil, fmt.Errorf("create S3 client: %w", err)
	}
	store := &s3ObjectStore{client: client, bucket: config.Bucket}
	if err := store.ensureBucket(config.StartupTimeout, config.RetryInterval); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *s3ObjectStore) ensureBucket(startupTimeout, retryInterval time.Duration) error {
	if startupTimeout <= 0 || retryInterval <= 0 {
		return fmt.Errorf("S3 startup timeout and retry interval must be positive")
	}
	ctx, cancel := context.WithTimeout(context.Background(), startupTimeout)
	defer cancel()
	for {
		exists, err := s.client.BucketExists(ctx, s.bucket)
		if err == nil && !exists {
			err = s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{})
			if err != nil && minio.ToErrorResponse(err).Code == "BucketAlreadyOwnedByYou" {
				err = nil
			}
		}
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("ensure S3 bucket %s: %w", s.bucket, errors.Join(ctx.Err(), err))
		case <-time.After(retryInterval):
		}
	}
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
	mu         sync.Mutex
	objects    map[string]StoredObject
	putErr     error
	putStarted chan<- struct{}
	putRelease <-chan struct{}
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
	putErr, putStarted, putRelease := s.putErr, s.putStarted, s.putRelease
	s.mu.Unlock()
	if putErr != nil {
		return putErr
	}
	if putStarted != nil {
		select {
		case putStarted <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if putRelease != nil {
		select {
		case <-putRelease:
		case <-ctx.Done():
			return ctx.Err()
		}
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

func (s *MemoryObjectStore) SetPutBarrier(started chan<- struct{}, release <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.putStarted, s.putRelease = started, release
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
