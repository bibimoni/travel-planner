package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

func writeYAML(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	return p
}

func TestCORSOrigins(t *testing.T) {
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")

	t.Run("production without origins is rejected", func(t *testing.T) {
		_, err := config.Load(writeYAML(t, "environment: production\nserver: {port: 8080}\n"), "missing.env")
		assert.ErrorContains(t, err, "cors.allowed_origins")
	})

	t.Run("development needs no origins", func(t *testing.T) {
		cfg, err := config.Load(writeYAML(t, "environment: development\nserver: {port: 8080}\n"), "missing.env")
		require.NoError(t, err)
		assert.True(t, cfg.IsDevelopment())
	})

	t.Run("environment variable splits on commas", func(t *testing.T) {
		t.Setenv("HARMOTREK_CORS__ALLOWED_ORIGINS", "https://a.example,https://b.example")
		cfg, err := config.Load(writeYAML(t, "environment: production\nserver: {port: 8080}\n"), "missing.env")
		require.NoError(t, err)
		assert.Equal(t, []string{"https://a.example", "https://b.example"}, cfg.CORS.AllowedOrigins)
	})
}
