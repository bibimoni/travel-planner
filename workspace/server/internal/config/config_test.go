package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

const validTestConfig = `
environment: development
server: {port: 8080}
database: {slow_query_threshold: 200ms}
users: {search_result_limit: 50}
smtp: {dial_timeout: 10s, io_timeout: 10s}
storage: {avatar_output_side: 512, avatar_max_axis: 10000, avatar_max_pixels: 25000000}
notifications:
  default_page_size: 20
  max_page_size: 50
  heartbeat_interval: 25s
  email: {poll_interval: 100ms, requeue_timeout: 5s}
cors: {max_age: 12h}
`

func writeYAML(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	return p
}

func TestCORSOrigins(t *testing.T) {
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	production := strings.Replace(validTestConfig, "environment: development", "environment: production", 1)

	t.Run("production without origins is rejected", func(t *testing.T) {
		_, err := config.Load(writeYAML(t, production), "missing.env")
		assert.ErrorContains(t, err, "cors.allowed_origins")
	})

	t.Run("development needs no origins", func(t *testing.T) {
		cfg, err := config.Load(writeYAML(t, validTestConfig), "missing.env")
		require.NoError(t, err)
		assert.True(t, cfg.IsDevelopment())
	})

	t.Run("environment variable splits on commas", func(t *testing.T) {
		t.Setenv("HARMOTREK_CORS__ALLOWED_ORIGINS", "https://a.example,https://b.example")
		cfg, err := config.Load(writeYAML(t, production), "missing.env")
		require.NoError(t, err)
		assert.Equal(t, []string{"https://a.example", "https://b.example"}, cfg.CORS.AllowedOrigins)
	})
}

func TestTunableValidation(t *testing.T) {
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	for _, tc := range []struct {
		name    string
		setting string
	}{
		{name: "database.slow_query_threshold", setting: "slow_query_threshold: 200ms"},
		{name: "users.search_result_limit", setting: "search_result_limit: 50"},
		{name: "storage.avatar_output_side", setting: "avatar_output_side: 512"},
		{name: "storage.avatar_max_axis", setting: "avatar_max_axis: 10000"},
		{name: "storage.avatar_max_pixels", setting: "avatar_max_pixels: 25000000"},
		{name: "notifications.default_page_size", setting: "default_page_size: 20"},
		{name: "notifications.max_page_size", setting: "max_page_size: 50"},
		{name: "notifications.heartbeat_interval", setting: "heartbeat_interval: 25s"},
		{name: "smtp.dial_timeout", setting: "dial_timeout: 10s"},
		{name: "smtp.io_timeout", setting: "io_timeout: 10s"},
		{name: "notifications.email.poll_interval", setting: "poll_interval: 100ms"},
		{name: "notifications.email.requeue_timeout", setting: "requeue_timeout: 5s"},
		{name: "cors.max_age", setting: "max_age: 12h"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := strings.SplitN(tc.setting, ": ", 2)[0] + ": 0"
			body := strings.Replace(validTestConfig, tc.setting, invalid, 1)
			require.NotEqual(t, validTestConfig, body)
			_, err := config.Load(writeYAML(t, body), "missing.env")
			assert.ErrorContains(t, err, tc.name+" must be positive")
		})
	}

	t.Run("default page size cannot exceed maximum", func(t *testing.T) {
		body := strings.Replace(validTestConfig, "default_page_size: 20", "default_page_size: 51", 1)
		_, err := config.Load(writeYAML(t, body), "missing.env")
		assert.ErrorContains(t, err, "notifications.default_page_size must not exceed notifications.max_page_size")
	})
}
