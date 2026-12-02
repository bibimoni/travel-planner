// Package platform implements service-owned adapters for external infrastructure.
package platform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const codePrefix = "auth:code:"

type redisCodeStore struct{ client *redis.Client }

func NewRedisCodeStore(client *redis.Client) service.CodeStore {
	return &redisCodeStore{client: client}
}

func encodeCodeMetadata(metadata map[string]string) (string, error) {
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return "", fmt.Errorf("encode code metadata: %w", err)
	}
	return string(encoded), nil
}

func (s *redisCodeStore) Save(ctx context.Context, key, code string, metadata map[string]string, ttl time.Duration) error {
	if ttl <= 0 {
		return fmt.Errorf("code ttl must be positive")
	}
	encoded, err := encodeCodeMetadata(metadata)
	if err != nil {
		return err
	}
	_, err = s.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.HSet(ctx, codePrefix+key, "hash", hashCode(code), "metadata", encoded, "attempts", 0)
		pipe.PExpire(ctx, codePrefix+key, ttl)
		return nil
	})
	if err != nil {
		return fmt.Errorf("save verification code: %w", err)
	}
	return nil
}

var restoreCode = redis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 then return 0 end
redis.call('HSET', KEYS[1], 'hash', ARGV[1], 'metadata', ARGV[2], 'attempts', 0)
redis.call('PEXPIRE', KEYS[1], ARGV[3])
return 1
`)

func (s *redisCodeStore) Restore(ctx context.Context, key, code string, metadata map[string]string, ttl time.Duration) error {
	if ttl <= 0 {
		return service.ErrCodeNotFound
	}
	encoded, err := encodeCodeMetadata(metadata)
	if err != nil {
		return err
	}
	if err := restoreCode.Run(ctx, s.client, []string{codePrefix + key}, hashCode(code), encoded, ttl.Milliseconds()).Err(); err != nil {
		return fmt.Errorf("restore verification code: %w", err)
	}
	return nil
}

var checkCode = redis.NewScript(`
local stored = redis.call('HGET', KEYS[1], 'hash')
if not stored then return {0, '', 0} end
if stored ~= ARGV[1] then
  local attempts = redis.call('HINCRBY', KEYS[1], 'attempts', 1)
  if attempts >= tonumber(ARGV[2]) then
    redis.call('DEL', KEYS[1])
    return {3, '', 0}
  end
  return {2, '', 0}
end
local metadata = redis.call('HGET', KEYS[1], 'metadata') or '{}'
local ttl = redis.call('PTTL', KEYS[1])
redis.call('DEL', KEYS[1])
return {1, metadata, ttl}
`)

func (s *redisCodeStore) Check(ctx context.Context, key, code string, maxAttempts int) (service.CheckedCode, error) {
	if maxAttempts <= 0 {
		return service.CheckedCode{}, fmt.Errorf("code attempt limit must be positive")
	}
	raw, err := checkCode.Run(ctx, s.client, []string{codePrefix + key}, hashCode(code), maxAttempts).Result()
	if err != nil {
		return service.CheckedCode{}, fmt.Errorf("verify code: %w", err)
	}
	values, ok := raw.([]interface{})
	if !ok || len(values) != 3 {
		return service.CheckedCode{}, fmt.Errorf("verify code: unexpected Redis result")
	}
	status, ok := values[0].(int64)
	if !ok {
		return service.CheckedCode{}, fmt.Errorf("verify code: unexpected Redis status")
	}
	switch status {
	case 0, 3:
		return service.CheckedCode{}, service.ErrCodeNotFound
	case 2:
		return service.CheckedCode{}, service.ErrCodeMismatch
	case 1:
		var metadata map[string]string
		text, _ := values[1].(string)
		if err := json.Unmarshal([]byte(text), &metadata); err != nil {
			return service.CheckedCode{}, fmt.Errorf("decode code metadata: %w", err)
		}
		ttl, _ := values[2].(int64)
		return service.CheckedCode{Metadata: metadata, TTL: time.Duration(ttl) * time.Millisecond}, nil
	default:
		return service.CheckedCode{}, fmt.Errorf("verify code: unknown status %d", status)
	}
}

var deleteCode = redis.NewScript(`
if redis.call('HGET', KEYS[1], 'hash') == ARGV[1] then
  return redis.call('DEL', KEYS[1])
end
return 0
`)

func (s *redisCodeStore) Delete(ctx context.Context, key, code string) error {
	if err := deleteCode.Run(ctx, s.client, []string{codePrefix + key}, hashCode(code)).Err(); err != nil {
		return fmt.Errorf("delete verification code: %w", err)
	}
	return nil
}

type memoryCode struct {
	hash      string
	metadata  map[string]string
	attempts  int
	expiresAt time.Time
}

type memoryCodeStore struct {
	mu    sync.Mutex
	codes map[string]memoryCode
}

func NewMemoryCodeStore() service.CodeStore {
	return &memoryCodeStore{codes: map[string]memoryCode{}}
}

func (s *memoryCodeStore) Save(_ context.Context, key, code string, metadata map[string]string, ttl time.Duration) error {
	if ttl <= 0 {
		return fmt.Errorf("code ttl must be positive")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codes[key] = memoryCode{hash: hashCode(code), metadata: cloneStrings(metadata), expiresAt: time.Now().Add(ttl)}
	return nil
}

func (s *memoryCodeStore) Restore(_ context.Context, key, code string, metadata map[string]string, ttl time.Duration) error {
	if ttl <= 0 {
		return service.ErrCodeNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.codes[key]; ok && time.Now().Before(current.expiresAt) {
		return nil
	}
	s.codes[key] = memoryCode{hash: hashCode(code), metadata: cloneStrings(metadata), expiresAt: time.Now().Add(ttl)}
	return nil
}

func (s *memoryCodeStore) Check(_ context.Context, key, code string, maxAttempts int) (service.CheckedCode, error) {
	if maxAttempts <= 0 {
		return service.CheckedCode{}, fmt.Errorf("code attempt limit must be positive")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, ok := s.codes[key]
	if !ok || time.Now().After(stored.expiresAt) {
		delete(s.codes, key)
		return service.CheckedCode{}, service.ErrCodeNotFound
	}
	if stored.hash != hashCode(code) {
		stored.attempts++
		if stored.attempts >= maxAttempts {
			delete(s.codes, key)
			return service.CheckedCode{}, service.ErrCodeNotFound
		}
		s.codes[key] = stored
		return service.CheckedCode{}, service.ErrCodeMismatch
	}
	delete(s.codes, key)
	return service.CheckedCode{Metadata: cloneStrings(stored.metadata), TTL: time.Until(stored.expiresAt)}, nil
}

func (s *memoryCodeStore) Delete(_ context.Context, key, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if stored, ok := s.codes[key]; ok && stored.hash == hashCode(code) {
		delete(s.codes, key)
	}
	return nil
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func cloneStrings(source map[string]string) map[string]string {
	if source == nil {
		return nil
	}
	clone := make(map[string]string, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
}
