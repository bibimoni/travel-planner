package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

// A category holds places of both sorts, such as a museum and a monument, so it cannot tell what rain and heat matter for.
func TestOutdoorPlacesAreNotTakenByCategory(t *testing.T) {
	t.Setenv("HARMOTREK_PLANS__WORKER_CONFIG_PATH", "../../../config/worker/config.yaml")
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://x")
	t.Setenv("HARMOTREK_AUTH__ACCESS_TOKEN_SECRET", "test-access-secret")
	cfg, err := config.Load("../../../config/api/config.yaml", "missing.env")
	require.NoError(t, err)
	found := false
	for _, rule := range cfg.Plans.Defaults.PlaceTags {
		if rule.Tag == cfg.Trips.Warnings.OutdoorTag {
			found = true
			assert.Empty(t, rule.Categories)
			assert.NotContains(t, rule.OSMTags["tourism"], "museum")
			assert.Contains(t, rule.OSMTags["leisure"], "park")
		}
	}
	assert.True(t, found)
}
