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

func (s *redisCodeStore) Save(ctx context.Context, key, code string, metadata map[string]string, ttl time.Duration) error {
	if ttl <= 0 {
		return fmt.Errorf("code ttl must be positive")
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("encode code metadata: %w", err)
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

var verifyCode = redis.NewScript(`
local stored = redis.call('HGET', KEYS[1], 'hash')
if not stored then return {0, ''} end
if stored ~= ARGV[1] then
  local attempts = redis.call('HINCRBY', KEYS[1], 'attempts', 1)
  if attempts >= tonumber(ARGV[2]) then
    redis.call('DEL', KEYS[1])
    return {3, ''}
  end
  return {2, ''}
end
local metadata = redis.call('HGET', KEYS[1], 'metadata') or '{}'
redis.call('DEL', KEYS[1])
return {1, metadata}
`)

func (s *redisCodeStore) Verify(ctx context.Context, key, code string, maxAttempts int) (map[string]string, error) {
	if maxAttempts <= 0 {
		return nil, fmt.Errorf("code attempt limit must be positive")
	}
	raw, err := verifyCode.Run(ctx, s.client, []string{codePrefix + key}, hashCode(code), maxAttempts).Result()
	if err != nil {
		return nil, fmt.Errorf("verify code: %w", err)
	}
	values, ok := raw.([]interface{})
	if !ok || len(values) != 2 {
		return nil, fmt.Errorf("verify code: unexpected Redis result")
	}
	status, ok := values[0].(int64)
	if !ok {
		return nil, fmt.Errorf("verify code: unexpected Redis status")
	}
	switch status {
	case 0, 3:
		return nil, service.ErrCodeNotFound
	case 2:
		return nil, service.ErrCodeMismatch
	case 1:
		var metadata map[string]string
		text, _ := values[1].(string)
		if err := json.Unmarshal([]byte(text), &metadata); err != nil {
			return nil, fmt.Errorf("decode code metadata: %w", err)
		}
		return metadata, nil
	default:
		return nil, fmt.Errorf("verify code: unknown status %d", status)
	}
}

var checkCode = redis.NewScript(`
local stored = redis.call('HGET', KEYS[1], 'hash')
if not stored then return {0, ''} end
if stored ~= ARGV[1] then
  local attempts = redis.call('HINCRBY', KEYS[1], 'attempts', 1)
  if attempts >= tonumber(ARGV[2]) then
    redis.call('DEL', KEYS[1])
    return {3, ''}
  end
  return {2, ''}
end
local metadata = redis.call('HGET', KEYS[1], 'metadata') or '{}'
return {1, metadata}
`)

func (s *redisCodeStore) Check(ctx context.Context, key, code string, maxAttempts int) (map[string]string, error) {
	return verifyCodeWith(ctx, s, checkCode, key, code, maxAttempts)
}

func verifyCodeWith(ctx context.Context, store *redisCodeStore, script *redis.Script, key, code string, maxAttempts int) (map[string]string, error) {
	if maxAttempts <= 0 {
		return nil, fmt.Errorf("code attempt limit must be positive")
	}
	raw, err := script.Run(ctx, store.client, []string{codePrefix + key}, hashCode(code), maxAttempts).Result()
	if err != nil {
		return nil, fmt.Errorf("verify code: %w", err)
	}
	return decodeCodeResult(raw)
}

func decodeCodeResult(raw any) (map[string]string, error) {
	values, ok := raw.([]interface{})
	if !ok || len(values) != 2 {
		return nil, fmt.Errorf("verify code: unexpected Redis result")
	}
	status, ok := values[0].(int64)
	if !ok {
		return nil, fmt.Errorf("verify code: unexpected Redis status")
	}
	switch status {
	case 0, 3:
		return nil, service.ErrCodeNotFound
	case 2:
		return nil, service.ErrCodeMismatch
	case 1:
		var metadata map[string]string
		text, _ := values[1].(string)
		if err := json.Unmarshal([]byte(text), &metadata); err != nil {
			return nil, fmt.Errorf("decode code metadata: %w", err)
		}
		return metadata, nil
	default:
		return nil, fmt.Errorf("verify code: unknown status %d", status)
	}
}

func (s *redisCodeStore) Delete(ctx context.Context, key string) error {
	if err := s.client.Del(ctx, codePrefix+key).Err(); err != nil {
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

func (s *memoryCodeStore) Verify(_ context.Context, key, code string, maxAttempts int) (map[string]string, error) {
	if maxAttempts <= 0 {
		return nil, fmt.Errorf("code attempt limit must be positive")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, ok := s.codes[key]
	if !ok || time.Now().After(stored.expiresAt) {
		delete(s.codes, key)
		return nil, service.ErrCodeNotFound
	}
	if stored.hash != hashCode(code) {
		stored.attempts++
		if stored.attempts >= maxAttempts {
			delete(s.codes, key)
			return nil, service.ErrCodeNotFound
		}
		s.codes[key] = stored
		return nil, service.ErrCodeMismatch
	}
	delete(s.codes, key)
	return cloneStrings(stored.metadata), nil
}

func (s *memoryCodeStore) Check(_ context.Context, key, code string, maxAttempts int) (map[string]string, error) {
	if maxAttempts <= 0 {
		return nil, fmt.Errorf("code attempt limit must be positive")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, ok := s.codes[key]
	if !ok || time.Now().After(stored.expiresAt) {
		delete(s.codes, key)
		return nil, service.ErrCodeNotFound
	}
	if stored.hash != hashCode(code) {
		stored.attempts++
		if stored.attempts >= maxAttempts {
			delete(s.codes, key)
			return nil, service.ErrCodeNotFound
		}
		s.codes[key] = stored
		return nil, service.ErrCodeMismatch
	}
	return cloneStrings(stored.metadata), nil
}

func (s *memoryCodeStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.codes, key)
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
