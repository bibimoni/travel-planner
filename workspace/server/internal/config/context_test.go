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

const contextTestModels = `{"providers":{"harmotrek":{"models":[{"id":"kimi-k3.1-pro","contextWindow":1000,"maxTokens":200}]}}}`

func loadContextConfig(t *testing.T, mutate func(*config.Config)) config.Config {
	t.Helper()
	setProductionSecrets(t)
	dir := t.TempDir()
	models := filepath.Join(dir, "models.json")
	prompt := filepath.Join(dir, "SYSTEM.md")
	harness := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(models, []byte(contextTestModels), 0o600))
	require.NoError(t, os.WriteFile(prompt, []byte("system prompt"), 0o600))
	require.NoError(t, os.WriteFile(harness, []byte("max_run_tokens: 2000\n"), 0o600))
	cfg, err := config.Load(writeYAML(t, validTestConfig), "missing.env")
	require.NoError(t, err)
	cfg.Agent.Context.ModelsPath = models
	cfg.Agent.Context.ServiceArea = "khu vực thử"
	cfg.Agent.Context.SystemPromptPath = prompt
	cfg.Harness.ConfigPath = harness
	if mutate != nil {
		mutate(&cfg)
	}
	return cfg
}

func TestAgentContextBootLoadsSystemAndValidatesModelLimits(t *testing.T) {
	cfg := loadContextConfig(t, func(cfg *config.Config) {
		cfg.Agent.Context.CompactAtTokens = 400
		cfg.Agent.Context.MaxInputTokens = 600
		cfg.Agent.Context.KeepRecentTokens = 100
	})
	require.NoError(t, cfg.LoadAgentContext())
	assert.Equal(t, "system prompt", cfg.Agent.Context.SystemPrompt)
}

func TestAgentContextBootRejectsInvalidInequalities(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*config.Config)
		want   string
	}{
		{name: "compaction at ceiling", mutate: func(cfg *config.Config) { cfg.Agent.Context.CompactAtTokens = cfg.Agent.Context.MaxInputTokens }, want: "compact_at_tokens < max_input_tokens"},
		{name: "model reserve", mutate: func(cfg *config.Config) { cfg.Agent.Context.MaxInputTokens = 800 }, want: "max_input_tokens < contextWindow - maxTokens"},
		{name: "recent window", mutate: func(cfg *config.Config) { cfg.Agent.Context.KeepRecentTokens = cfg.Agent.Context.CompactAtTokens }, want: "keep_recent_tokens < compact_at_tokens"},
		{name: "repeated turn budget", mutate: func(cfg *config.Config) { cfg.Agent.Context.MinTurnsPerRun = 4 }, want: "max_input_tokens * min_turns_per_run + summary_max_tokens <= harness max_run_tokens"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := loadContextConfig(t, tc.mutate)
			err := cfg.LoadAgentContext()
			require.Error(t, err)
			assert.True(t, strings.Contains(err.Error(), tc.want), "%q does not contain %q", err, tc.want)
		})
	}
}
