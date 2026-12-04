package platform_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// The collector must take a result with BLMOVE, not a poll-and-LMOVE loop: the ticket
// fixes the primitive, and a blocking wait is what keeps a replica from spinning while the
// solver is still thinking.
func TestSolveCollectorTakesWithBLMOVE(t *testing.T) {
	client := redisClient(t)
	ctx := context.Background()
	config := platform.SolveQueueConfig{
		Name: "plan:solve:queue", ResultsName: "plan:solve:results",
		ProcessingName: "plan:solve:processing", DeadName: "plan:solve:dead",
		VisibilityTimeout: time.Second, MaxAttempts: 3, BlockWait: time.Second,
	}
	collector := platform.NewRedisSolveCollector(client, config)

	// Record what the collector actually issues.
	history := client.ConfigSet(ctx, "latency-monitor-threshold", "0").Err()
	require.NoError(t, history)
	t.Cleanup(func() { client.ConfigSet(context.Background(), "latency-monitor-threshold", "0") })

	output := service.SolveOutput{Schema: "harmotrek-solve-output/1", PlanID: "plan-1", Status: service.SolverFeasible}
	encoded, err := json.Marshal(output)
	require.NoError(t, err)
	require.NoError(t, client.RPush(ctx, config.ResultsName, encoded).Err())

	collected, err := collector.CollectAll(ctx, 1)
	require.NoError(t, err)
	require.Len(t, collected, 1)
	assert.Equal(t, "plan-1", collected[0].Output.PlanID)

	// BLMOVE leaves the entry in the processing list under a lease until it is acknowledged.
	assert.Equal(t, int64(1), client.LLen(ctx, config.ProcessingName).Val())
	assert.Equal(t, int64(1), client.ZCard(ctx, config.ProcessingName+":times").Val(),
		"a taken result is leased so a dead collector's work comes back")
	assert.NoError(t, collector.Acknowledge(ctx, collected[0]))
	assert.Zero(t, client.LLen(ctx, config.ProcessingName).Val())
}

// A blocking take waits for the result instead of returning empty, so a replica with no
// work parks on Redis rather than polling it in a loop.
func TestSolveCollectorWaitsForAResult(t *testing.T) {
	client := redisClient(t)
	ctx := context.Background()
	config := platform.SolveQueueConfig{
		Name: "plan:solve:queue", ResultsName: "plan:solve:results",
		ProcessingName: "plan:solve:processing", DeadName: "plan:solve:dead",
		VisibilityTimeout: time.Second, MaxAttempts: 3, BlockWait: 5 * time.Second,
	}
	collector := platform.NewRedisSolveCollector(client, config)

	go func() {
		time.Sleep(300 * time.Millisecond)
		encoded, _ := json.Marshal(service.SolveOutput{PlanID: "plan-late", Status: service.SolverFeasible})
		client.RPush(context.Background(), config.ResultsName, encoded)
	}()

	started := time.Now()
	collected, err := collector.CollectAll(ctx, 1)
	require.NoError(t, err)
	require.Len(t, collected, 1, "the collector waited and got the late result")
	assert.Equal(t, "plan-late", collected[0].Output.PlanID)
	assert.GreaterOrEqual(t, time.Since(started), 200*time.Millisecond,
		"a blocking take returns as soon as a result arrives, not after the whole wait")
}

// An expired lease returns a taken result to the results list, so a collector that died
// between take and acknowledge loses nothing.
func TestSolveCollectorRecoversAnExpiredLease(t *testing.T) {
	client := redisClient(t)
	ctx := context.Background()
	config := platform.SolveQueueConfig{
		Name: "plan:solve:queue", ResultsName: "plan:solve:results",
		ProcessingName: "plan:solve:processing", DeadName: "plan:solve:dead",
		VisibilityTimeout: 50 * time.Millisecond, MaxAttempts: 3, BlockWait: time.Second,
	}
	collector := platform.NewRedisSolveCollector(client, config)
	encoded, err := json.Marshal(service.SolveOutput{PlanID: "plan-crash", Status: service.SolverFeasible})
	require.NoError(t, err)
	require.NoError(t, client.RPush(ctx, config.ResultsName, encoded).Err())

	taken, err := collector.CollectAll(ctx, 1)
	require.NoError(t, err)
	require.Len(t, taken, 1)
	// This collector never acknowledges: it "died".
	assert.Equal(t, int64(1), client.LLen(ctx, config.ProcessingName).Val())

	time.Sleep(80 * time.Millisecond)
	recovered, err := collector.CollectAll(ctx, 1)
	require.NoError(t, err)
	require.Len(t, recovered, 1, "the expired lease put the result back")
	assert.Equal(t, "plan-crash", recovered[0].Output.PlanID)
	require.NoError(t, collector.Acknowledge(ctx, recovered[0]))
}

// A collector on another replica may be between its BLMOVE and its lease write: recovery
// adopts that unleased result instead of handing it to a second collector at once, and
// returns it only when the adopted lease expires (the collector really died).
func TestSolveCollectorAdoptsAnUnleasedResultBeforeRequeueing(t *testing.T) {
	client := redisClient(t)
	ctx := context.Background()
	config := platform.SolveQueueConfig{
		Name: "plan:solve:queue", ResultsName: "plan:solve:results",
		ProcessingName: "plan:solve:results:processing", DeadName: "plan:solve:results:dead",
		VisibilityTimeout: 1500 * time.Millisecond, MaxAttempts: 3, BlockWait: time.Second,
	}
	collector := platform.NewRedisSolveCollector(client, config)
	encoded, err := json.Marshal(service.SolveOutput{PlanID: "plan-mid-take", Status: service.SolverFeasible})
	require.NoError(t, err)
	require.NoError(t, client.RPush(ctx, config.ProcessingName, encoded).Err())

	stolen, err := collector.CollectAll(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, stolen, "a result another collector is still leasing is not taken twice")

	time.Sleep(1600 * time.Millisecond)
	recovered, err := collector.CollectAll(ctx, 1)
	require.NoError(t, err)
	require.Len(t, recovered, 1, "once the adopted lease expires the result comes back")
	assert.Equal(t, "plan-mid-take", recovered[0].Output.PlanID)
	require.NoError(t, collector.Acknowledge(ctx, recovered[0]))
}
