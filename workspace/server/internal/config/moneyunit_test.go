package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

const workerConfig = "../../../config/worker/config.yaml"

// The worker solves with the money unit its own config names, so the operator changes
// one key and the worker and instance builder both follow.
func TestSeedMoneyUnitComesFromTheShippedWorkerConfig(t *testing.T) {
	path, err := filepath.Abs(workerConfig)
	require.NoError(t, err)
	unit, err := config.MoneyUnitVND(path)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), unit, "config/worker/config.yaml solver.money_unit_vnd")
}

func TestSeedMoneyUnitReadsTheKeyFromADocument(t *testing.T) {
	for _, tc := range []struct {
		name     string
		document string
		want     int64
	}{
		{
			name: "nested under solver with unrelated keys and comments",
			document: `# Rust worker configuration
redis_url: redis://localhost:6379/0

worker:
  concurrency: 2          # parallel takes

solver:
  method: alns            # anytime solver
  money_unit_vnd: 2000
  max_days: 7
`,
			want: 2000,
		},
		{
			name: "the only key",
			document: `solver:
  money_unit_vnd: 500
`,
			want: 500,
		},
		{
			name: "quoted number",
			document: `solver:
  money_unit_vnd: "1000"
`,
			want: 1000,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unit, err := config.MoneyUnitVND(writeConfig(t, tc.document))
			require.NoError(t, err)
			assert.Equal(t, tc.want, unit)
		})
	}
}

func TestSeedMoneyUnitRejectsAnUnusableValue(t *testing.T) {
	for _, tc := range []struct {
		name     string
		document string
	}{
		{name: "missing key", document: "solver:\n  max_days: 7\n"},
		{name: "missing section", document: "redis_url: redis://localhost:6379/0\n"},
		{name: "empty file", document: ""},
		{name: "zero", document: "solver:\n  money_unit_vnd: 0\n"},
		{name: "negative", document: "solver:\n  money_unit_vnd: -1000\n"},
		{name: "not a number", document: "solver:\n  money_unit_vnd: lots\n"},
		{name: "fraction", document: "solver:\n  money_unit_vnd: 1.5\n"},
		{name: "only a comment mentioning the key", document: "# solver:\n#   money_unit_vnd: 1000\n"},
		{name: "invalid yaml", document: "solver: [unclosed\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unit, err := config.MoneyUnitVND(writeConfig(t, tc.document))
			require.Error(t, err)
			assert.Zero(t, unit)
		})
	}
}

func TestSeedMoneyUnitRejectsAMissingFile(t *testing.T) {
	unit, err := config.MoneyUnitVND(filepath.Join(t.TempDir(), "absent.yaml"))
	require.Error(t, err)
	assert.Zero(t, unit)
}

func writeConfig(t *testing.T, document string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(document), 0o600))
	return path
}
