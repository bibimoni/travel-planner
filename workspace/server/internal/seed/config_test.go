package seed_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/seed"
)

const workerConfig = "../../../config/worker/config.yaml"

// The seed converts fees with the same money unit the worker reads, so the operator
// changes one key. A second default in the seed command would drift silently.
func TestSeedReadsTheMoneyUnitFromTheWorkerConfig(t *testing.T) {
	path, err := filepath.Abs(workerConfig)
	require.NoError(t, err)
	unit, err := seed.MoneyUnitVND(path)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), unit, "config/worker/config.yaml solver.money_unit_vnd")

	// The command must not carry its own copy of the number.
	mainSource, err := os.ReadFile("../../cmd/seed/main.go")
	require.NoError(t, err)
	assert.NotRegexp(t, regexp.MustCompile(`money-unit-vnd`), string(mainSource),
		"cmd/seed must take the money unit from the worker config, not a flag")
}
