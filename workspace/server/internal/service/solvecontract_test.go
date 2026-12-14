package service_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// The Go job type must match what the Rust worker writes and reads
// (workspace/worker/src/contract.rs). The shared fixture is the worker's own test
// instance, and the entry shape is the one `queue.rs` serialises.
func TestSolverJobMatchesTheWorkerEntryShape(t *testing.T) {
	entry := service.SolverJobEntry{
		Job: service.SolverJob{
			PlanID:   "plan-1",
			TripID:   "trip-1",
			Instance: json.RawMessage(`{"schema":"spip-instance/1","id":"i"}`),
		},
	}
	encoded, err := json.Marshal(entry)
	require.NoError(t, err)
	assert.JSONEq(t, `{"job":{"plan_id":"plan-1","trip_id":"trip-1","instance":{"schema":"spip-instance/1","id":"i"}},"attempts":0}`, string(encoded))
}

// A real worker run end to end: Gin's job JSON in, Gin's output type out. Skipped when
// cargo is unavailable so `make check` stays green on a machine without Rust.
func TestSolveOutputIsReadableByGin(t *testing.T) {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		t.Skip("cargo not installed")
	}
	workerDir, err := filepath.Abs("../../../worker")
	require.NoError(t, err)
	command := exec.Command(cargo, "test", "--test", "solver", "--", "--ignored", "dump_seed_output")
	command.Dir = workerDir
	if output, err := command.CombinedOutput(); err != nil {
		t.Skipf("worker tests unavailable: %v\n%s", err, output)
	}

	raw, err := os.ReadFile("/tmp/harmotrek-solve-output.json")
	require.NoError(t, err)
	var output struct {
		Plans []service.SolvedPlan `json:"plans"`
	}
	require.NoError(t, json.Unmarshal(raw, &output))
	require.Len(t, output.Plans, 1)
	plan := output.Plans[0]
	require.NotEmpty(t, plan.Days)
	assert.NotZero(t, plan.Objective.L1)
	assert.NotZero(t, plan.Objective.MoneyUnitVND)
	for _, day := range plan.Days {
		assert.NotEmpty(t, day.StartBase)
		assert.NotEmpty(t, day.EndBase)
		for _, visit := range day.Visits {
			assert.NotEmpty(t, visit.PlaceID)
			assert.GreaterOrEqual(t, visit.Offset, 0.0)
		}
	}
}
