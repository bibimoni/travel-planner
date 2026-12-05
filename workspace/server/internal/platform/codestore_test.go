package platform_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestCodeStore(t *testing.T) {
	for _, tc := range []struct {
		name string
		open func(t *testing.T) service.CodeStore
	}{
		{name: "memory", open: func(t *testing.T) service.CodeStore { return platform.NewMemoryCodeStore() }},
		{name: "redis", open: openRedisCodeStore},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := tc.open(t)
			ctx := context.Background()
			metadata := map[string]string{"accepted_terms_version": "2026-12-01"}

			require.NoError(t, store.Save(ctx, "registration:a@example.com", "012345", metadata, time.Minute))
			_, err := store.Check(ctx, "registration:a@example.com", "999999", 2)
			assert.ErrorIs(t, err, service.ErrCodeMismatch)
			got, err := store.Check(ctx, "registration:a@example.com", "012345", 2)
			require.NoError(t, err)
			assert.Equal(t, metadata, got.Metadata)
			_, err = store.Check(ctx, "registration:a@example.com", "012345", 2)
			assert.ErrorIs(t, err, service.ErrCodeNotFound, "a successful code cannot be reused")

			require.NoError(t, store.Save(ctx, "registration:a@example.com", "012345", nil, time.Minute))
			_, err = store.Check(ctx, "registration:a@example.com", "999999", 2)
			assert.ErrorIs(t, err, service.ErrCodeMismatch)
			_, err = store.Check(ctx, "registration:a@example.com", "999999", 2)
			assert.ErrorIs(t, err, service.ErrCodeNotFound, "the attempt limit cancels the code")
			_, err = store.Check(ctx, "registration:a@example.com", "012345", 2)
			assert.ErrorIs(t, err, service.ErrCodeNotFound)

			require.NoError(t, store.Save(ctx, "registration:a@example.com", "111111", nil, time.Minute))
			require.NoError(t, store.Save(ctx, "registration:a@example.com", "222222", nil, time.Minute))
			_, err = store.Check(ctx, "registration:a@example.com", "111111", 2)
			assert.ErrorIs(t, err, service.ErrCodeMismatch, "requesting a new code cancels the old one")
			_, err = store.Check(ctx, "registration:a@example.com", "222222", 2)
			require.NoError(t, err)
		})
	}
}

func TestCodeStoreCleanupDoesNotDeleteReplacementCode(t *testing.T) {
	for _, tc := range []struct {
		name string
		open func(t *testing.T) service.CodeStore
	}{
		{name: "memory", open: func(t *testing.T) service.CodeStore { return platform.NewMemoryCodeStore() }},
		{name: "redis", open: openRedisCodeStore},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := tc.open(t)
			ctx := context.Background()
			require.NoError(t, store.Save(ctx, "reset:a@example.com", "111111", nil, time.Minute))
			require.NoError(t, store.Save(ctx, "reset:a@example.com", "222222", nil, time.Minute))
			require.NoError(t, store.Delete(ctx, "reset:a@example.com", "111111"))
			checked, err := store.Check(ctx, "reset:a@example.com", "222222", 5)
			require.NoError(t, err, "a failed earlier send must not delete the newer code")
			assert.Positive(t, checked.TTL)
		})
	}
}

func TestCodeStoreExpiry(t *testing.T) {
	for _, tc := range []struct {
		name string
		open func(t *testing.T) service.CodeStore
	}{
		{name: "memory", open: func(t *testing.T) service.CodeStore { return platform.NewMemoryCodeStore() }},
		{name: "redis", open: openRedisCodeStore},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := tc.open(t)
			require.NoError(t, store.Save(context.Background(), "reset:a@example.com", "012345", nil, 20*time.Millisecond))
			require.Eventually(t, func() bool {
				_, err := store.Check(context.Background(), "reset:a@example.com", "012345", 5)
				return errors.Is(err, service.ErrCodeNotFound)
			}, time.Second, 10*time.Millisecond)
		})
	}
}

func TestRedisCodeStoreDoesNotStorePlaintext(t *testing.T) {
	client := redisClient(t)
	store := platform.NewRedisCodeStore(client)
	ctx := context.Background()
	require.NoError(t, store.Save(ctx, "registration:secret@example.com", "012345", map[string]string{"terms": "v1"}, time.Minute))

	var values []string
	for _, value := range client.HGetAll(ctx, "auth:code:registration:secret@example.com").Val() {
		values = append(values, value)
	}
	assert.NotContains(t, values, "012345")
	ttl := client.TTL(ctx, "auth:code:registration:secret@example.com").Val()
	assert.Greater(t, ttl, time.Duration(0))
	assert.LessOrEqual(t, ttl, time.Minute)
}

func openRedisCodeStore(t *testing.T) service.CodeStore {
	t.Helper()
	if os.Getenv("TEST_REDIS_URL") == "" {
		t.Skip("TEST_REDIS_URL not set")
	}
	return platform.NewRedisCodeStore(redisClient(t))
}

func TestRedisClientRejectsNonDisposableDatabases(t *testing.T) {
	for _, database := range []int{0, 1, 14} {
		t.Run(fmt.Sprint(database), func(t *testing.T) {
			const helper = "HARMOTREK_REDIS_DB_GUARD_HELPER"
			if os.Getenv(helper) == "1" {
				t.Setenv("TEST_REDIS_URL", fmt.Sprintf("redis://127.0.0.1:1/%d", database))
				redisClient(t)
				return
			}
			command := exec.Command(os.Args[0], "-test.run=^TestRedisClientRejectsNonDisposableDatabases$/"+fmt.Sprint(database)+"$")
			command.Env = append(os.Environ(), helper+"=1")
			output, err := command.CombinedOutput()
			require.Error(t, err)
			assert.Contains(t, string(output), fmt.Sprintf("refusing to use Redis database %d for tests", database))
		})
	}
}

func redisClient(t *testing.T) *redis.Client {
	t.Helper()
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL not set")
	}
	opts, err := redis.ParseURL(url)
	require.NoError(t, err)
	if opts.DB != 15 {
		t.Fatalf("refusing to use Redis database %d for tests: TEST_REDIS_URL must use disposable database 15 exactly", opts.DB)
	}
	client := redis.NewClient(opts)
	require.NoError(t, client.Ping(context.Background()).Err())
	require.NoError(t, client.FlushDB(context.Background()).Err())
	t.Cleanup(func() {
		_ = client.FlushDB(context.Background()).Err()
		_ = client.Close()
	})
	return client
}
