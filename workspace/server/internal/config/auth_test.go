package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

func TestAuthPlatformDefaults(t *testing.T) {
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	t.Setenv("HARMOTREK_REDIS__URL", "redis://:test@localhost:6379/0")
	t.Setenv("HARMOTREK_AUTH__ACCESS_TOKEN_SECRET", "test-access-secret")
	t.Setenv("HARMOTREK_SMTP__USERNAME", "smtp-user")
	t.Setenv("HARMOTREK_SMTP__PASSWORD", "smtp-password")
	t.Setenv("HARMOTREK_STORAGE__ACCESS_KEY", "storage-key")
	t.Setenv("HARMOTREK_STORAGE__SECRET_KEY", "storage-secret")

	t.Setenv("HARMOTREK_PLANS__WORKER_CONFIG_PATH", "../../../config/worker/config.yaml")
	cfg, err := config.Load("../../../config/api/config.yaml", "missing.env")
	require.NoError(t, err)

	assert.Equal(t, cfg.Redis.URL, "redis://:test@localhost:6379/0")
	assert.Equal(t, 24*time.Hour, cfg.Auth.RegistrationCodeTTL)
	assert.Equal(t, 30*time.Minute, cfg.Auth.ResetCodeTTL)
	assert.Equal(t, 15*time.Minute, cfg.Auth.AccessTokenTTL)
	assert.Equal(t, 30*24*time.Hour, cfg.Auth.RefreshTokenTTL)
	assert.Equal(t, 30*time.Second, cfg.Auth.RefreshReuseGraceWindow)
	assert.Equal(t, time.Hour, cfg.Auth.SessionCleanupInterval)
	assert.Equal(t, 24*time.Hour, cfg.Auth.SessionHistoryRetention)
	assert.Equal(t, 1000, cfg.Auth.PasswordResetQueue.Capacity)
	assert.Equal(t, 100*time.Millisecond, cfg.Auth.PasswordResetQueue.PollInterval)
	assert.Equal(t, 3, cfg.Auth.PasswordResetQueue.MaxAttempts)
	assert.Equal(t, 30*time.Second, cfg.Auth.PasswordResetQueue.VisibilityTimeout)
	assert.Equal(t, 5, cfg.Auth.AttemptLimit)
	assert.Equal(t, "test-access-secret", cfg.Auth.AccessTokenSecret)

	assert.Equal(t, 5, cfg.RateLimit.Register.Count)
	assert.Equal(t, 15*time.Minute, cfg.RateLimit.Register.Window)
	assert.Equal(t, 10, cfg.RateLimit.RegisterVerify.Count)
	assert.Equal(t, 10, cfg.RateLimit.Login.Count)
	assert.Equal(t, 50, cfg.RateLimit.Login.EmailCount)
	assert.Equal(t, 5, cfg.RateLimit.Forgot.Count)
	assert.Equal(t, 10, cfg.RateLimit.Reset.Count)

	assert.Equal(t, "mailpit", cfg.SMTP.Host)
	assert.Equal(t, 1025, cfg.SMTP.Port)
	assert.Equal(t, "no-reply@harmotrek.local", cfg.SMTP.From)
	assert.Equal(t, "smtp-user", cfg.SMTP.Username)
	assert.Equal(t, "smtp-password", cfg.SMTP.Password)
	assert.Equal(t, "http://seaweedfs:8333", cfg.Storage.Endpoint)
	assert.Equal(t, "harmotrek", cfg.Storage.Bucket)
	assert.Equal(t, "/storage", cfg.Storage.PublicBasePath)
	assert.Equal(t, int64(5<<20), cfg.Storage.AvatarMaxBytes)
	assert.Equal(t, int64(64<<10), cfg.Storage.AvatarMultipartOverheadBytes)
	assert.Equal(t, 512, cfg.Storage.AvatarOutputSide)
	assert.Equal(t, 10_000, cfg.Storage.AvatarMaxAxis)
	assert.Equal(t, int64(25_000_000), cfg.Storage.AvatarMaxPixels)
	assert.Equal(t, 2, cfg.Storage.AvatarMaxConcurrentDecodes)
	assert.Equal(t, 15*time.Second, cfg.Storage.StartupTimeout)
	assert.Equal(t, 100*time.Millisecond, cfg.Storage.RetryInterval)
	assert.Equal(t, "storage-key", cfg.Storage.AccessKey)
	assert.Equal(t, "storage-secret", cfg.Storage.SecretKey)
	assert.Equal(t, 500, cfg.Notifications.BatchSize)
	assert.Equal(t, 20, cfg.Notifications.DefaultPageSize)
	assert.Equal(t, 50, cfg.Notifications.MaxPageSize)
	assert.Equal(t, 25*time.Second, cfg.Notifications.HeartbeatInterval)
	assert.Equal(t, 64, cfg.Notifications.StreamBufferSize)
	assert.Equal(t, 50, cfg.Notifications.Email.BatchSize)
	assert.Equal(t, 10, cfg.Notifications.Email.RatePerSec)
	assert.Equal(t, 100*time.Millisecond, cfg.Notifications.Email.PollInterval)
	assert.Equal(t, 3, cfg.Notifications.Email.MaxAttempts)
	assert.Equal(t, 30*time.Second, cfg.Notifications.Email.VisibilityTimeout)
	assert.Equal(t, 50, cfg.Users.SearchResultLimit)
	assert.Equal(t, 200, cfg.Users.SearchQueryMaxLength)
	assert.Equal(t, 10*time.Second, cfg.SMTP.DialTimeout)
	assert.Equal(t, 10*time.Second, cfg.SMTP.IOTimeout)
	assert.Equal(t, 200*time.Millisecond, cfg.Database.SlowQueryThreshold)
	assert.Equal(t, 25, cfg.Database.MaxOpenConns)
	assert.Equal(t, 10, cfg.Database.MaxIdleConns)
	assert.Equal(t, 30*time.Minute, cfg.Database.ConnMaxLifetime)
	assert.Equal(t, 12*time.Hour, cfg.CORS.MaxAge)
}
