package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// The solver runs somewhere else and answers on a Redis list, so collecting has to survive
// the collector dying: a result is taken into a processing list under a lease and only
// removed after the database write committed.

// TestUC_07_0001_Extra_ResultSurvivesACollectorThatDied takes a result and never settles
// it, the way a killed replica would, and proves the next pass still delivers the plan.
func TestUC_07_0001_Extra_ResultSurvivesACollectorThatDied(t *testing.T) {
	app, _, worker := newPlanApp(t, func(c *config.Config) {
		c.Plans.Queue.VisibilityTimeout = 50 * time.Millisecond
		c.Plans.SuggestTimeout = 20 * time.Second
	})
	member := seedRequestUser(t, app, "durable-crash", "Sinh")
	worker.keepSilent()
	// One replica only: this test's own collector, which is the one that will "die".
	app.stopPlanCollector(t)

	// The suggestion is queued and waits; the worker takes it and publishes the answer.
	go func() {
		_ = suggestByButton(t, app, member, map[string]any{"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20"})
	}()
	job := waitForJob(t, worker)
	worker.respond(func(service.SolverJob) any { return nil })
	worker.publishResult(t, job.PlanID, placePoolIDs(job, 2))
	waitForResults(t, app, 1)

	// A replica takes the result and dies before the database write: the entry stays in
	// the processing list, under its lease. The wait is bounded so the test never parks.
	taken, err := collectWithShortWait(t, app, 1)
	require.NoError(t, err)
	require.Len(t, taken, 1)
	processing := app.Redis.LLen(context.Background(), app.SolveQueueConfig.ProcessingName).Val()
	require.Equal(t, int64(1), processing, "a taken result waits in the processing list")
	assert.Zero(t, app.Redis.LLen(context.Background(), app.SolveQueueConfig.ResultsName).Val(),
		"and nothing is left on the results list: the entry exists only as the lease")

	// The lease ends and the restarted replica's next pass recovers it: the result was
	// never lost, only invisible to the collector that died holding it.
	time.Sleep(80 * time.Millisecond)
	assert.Equal(t, int64(1), app.Redis.LLen(context.Background(), app.SolveQueueConfig.ProcessingName).Val(),
		"the dead collector's entry is still only in the processing list just before recovery")
	app.resumePlanCollector(t)
	plan := waitForPlan(t, app, member, job.PlanID)
	assert.Equal(t, "suggested", plan.Data.Status)
	assert.NotEmpty(t, plan.Data.Days)
	assert.Zero(t, app.Redis.LLen(context.Background(), app.SolveQueueConfig.ResultsName).Val(),
		"nothing is left waiting")
	assert.Zero(t, app.Redis.LLen(context.Background(), app.SolveQueueConfig.ProcessingName).Val(),
		"and nothing is left taken")
}

// TestUC_07_0001_Extra_ResultCollectorLeavesWorkerJobsAlone keeps the two BLMOVE queues
// independent: an in-flight worker job is not an unleased API result and must not be swept
// into the API's result or dead-letter lists.
func TestUC_07_0001_Extra_ResultCollectorLeavesWorkerJobsAlone(t *testing.T) {
	app := newTestApp(t)
	app.stopPlanCollector(t)
	ctx := context.Background()
	entry, err := json.Marshal(service.SolverJobEntry{Job: service.SolverJob{
		PlanID: "worker-owned-job", TripID: "trip", Instance: json.RawMessage(`{}`),
	}})
	require.NoError(t, err)
	const workerProcessing, workerDead = "plan:solve:processing", "plan:solve:dead"
	require.NoError(t, app.Redis.RPush(ctx, workerProcessing, entry).Err())

	taken, err := collectWithShortWait(t, app, 1)
	require.NoError(t, err)
	assert.Empty(t, taken, "there is no result to collect")
	assert.Equal(t, int64(1), app.Redis.LLen(ctx, workerProcessing).Val(),
		"the worker still owns its in-flight job")
	assert.Zero(t, app.Redis.LLen(ctx, app.SolveQueueConfig.ResultsName).Val())
	assert.Zero(t, app.Redis.LLen(ctx, workerDead).Val(), "the job was not mistaken for a malformed result")
}

// TestUC_07_0001_Extra_MalformedResultIsDeadLetteredAlone keeps one unreadable entry from
// starving the good results behind it.
func TestUC_07_0001_Extra_MalformedResultIsDeadLetteredAlone(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "durable-malformed", "Tâm")
	worker.keepSilent()
	app.stopPlanCollector(t)
	go func() {
		_ = suggestByButton(t, app, member, map[string]any{"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20"})
	}()
	job := waitForJob(t, worker)

	ctx := context.Background()
	// A result with no plan id cannot be routed, and one that is not JSON at all cannot be
	// read; both are dead-lettered on sight.
	require.NoError(t, app.Redis.RPush(ctx, app.SolveQueueConfig.ResultsName, `{"status":"feasible"}`).Err())
	require.NoError(t, app.Redis.RPush(ctx, app.SolveQueueConfig.ResultsName, `not-json`).Err())
	worker.publishResult(t, job.PlanID, placePoolIDs(job, 2))

	app.resumePlanCollector(t)
	plan := waitForPlan(t, app, member, job.PlanID)
	assert.NotEmpty(t, plan.Data.Days, "the good result behind the bad ones is still delivered")
	assert.Equal(t, int64(2), app.Redis.LLen(ctx, app.SolveQueueConfig.DeadName).Val(),
		"each unreadable entry is dead-lettered alone")
	assert.Zero(t, app.Redis.LLen(ctx, app.SolveQueueConfig.ResultsName).Val())
}

// TestUC_07_0001_Extra_AnyReplicaCollectsAnyResult is the multi-replica rule: a result is
// bound to the plan, not to the replica that queued it, so whichever replica takes it first
// delivers it and the waiting caller learns through the database.
func TestUC_07_0001_Extra_AnyReplicaCollectsAnyResult(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "durable-replicas", "Uyên")
	worker.keepSilent()
	// The waiting caller is on one replica; the collector that answers it is another.
	app.stopPlanCollector(t)
	go func() {
		_ = suggestByButton(t, app, member, map[string]any{"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20"})
	}()
	job := waitForJob(t, worker)
	worker.publishResult(t, job.PlanID, placePoolIDs(job, 2))
	waitForResults(t, app, 1)

	// A second collector stands in for the other replica: it takes and settles the result
	// the first replica's caller is still waiting for, and that caller still gets the plan.
	plan := waitForPlanWith(t, app, member, job.PlanID, func(planID string) {
		taken, err := collectWithShortWait(t, app, 10)
		require.NoError(t, err)
		for _, result := range taken {
			outcome, err := app.Plans.Collect(context.Background(), service.SolvedOutput{Output: result.Output})
			require.NoError(t, err)
			require.True(t, outcome.Settled)
			require.NoError(t, app.SolveCollector.Acknowledge(context.Background(), result))
		}
	})
	assert.NotEmpty(t, plan.Data.Days)

	// The plan's own row is the single source of truth: a second collection finds nothing
	// left to do, so two replicas never write one result twice.
	again, err := collectWithShortWait(t, app, 10)
	require.NoError(t, err)
	assert.Empty(t, again)
}

// TestUC_05_0007_Extra_FinishedRunNeverLeavesAStreamingAnswer is ticket 03's follow-up at
// the seam that can actually be reached through HTTP: the run writes part of an answer and
// then fails, and the stored answer message must end in the request's terminal state rather
// than `streaming`. (A cancel tears its upstream run down, so a cancelled run produces no
// late answer; the persistence rule for that ordering is pinned in
// repository.TestSaveAnswerWritesATerminalStatusWhenTheRequestAlreadyEnded.)
func TestUC_05_0007_Extra_FinishedRunNeverLeavesAStreamingAnswer(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "ai-status", "Vân")

	// A partial answer, then the run errors: the request is lỗi, and its answer is too.
	failed := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi lỗi"), func() {
		call := poller.next(t)
		events := append([]string{runStarted(call.RunID)}, strings.Split(textMessage("answer", "một phần"), "\n")...)
		events = append(events, `{"type":"RUN_ERROR","message":"hết thời gian chờ"}`)
		require.Equal(t, http.StatusOK, poller.postEvents(t, call, events...))
	})
	failedID := requestIDFromRunStarted(t, failed)
	require.Equal(t, "failed", waitForRequest(t, app, member, failedID))
	assertLateAnswerIsTerminal(t, app, failedID, "failed", "một phần")

	// A completed run's answer ends completed.
	done := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, "xong"))
	})
	doneID := requestIDFromRunStarted(t, done)
	require.Equal(t, "completed", waitForRequest(t, app, member, doneID))
	assertLateAnswerIsTerminal(t, app, doneID, "completed", "xong")
}

// assertLateAnswerIsTerminal is ticket 03's late-answer rule: a run whose answer arrives
// after a cancel or a failure still stores that answer, and its ai_messages.status is the
// terminal state of the request it belongs to — never `streaming`, never a finished_at from
// before the request ended.
func assertLateAnswerIsTerminal(t *testing.T, app *testApp, requestID, want, answer string) {
	t.Helper()
	var status, body string
	var finishedAt *time.Time
	require.NoError(t, app.DB.Raw(`SELECT a.status::text, a.finished_at, m.body FROM system_requests r
		JOIN ai_messages a ON a.message_id = r.result_message_id
		JOIN messages m ON m.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).
		Row().Scan(&status, &finishedAt, &body), "the answer must still be stored")
	assert.Equal(t, want, status, "a finished request never leaves its answer streaming")
	assert.NotNil(t, finishedAt, "a terminal answer records when it ended")
	assert.Equal(t, answer, body, "the part of the answer that arrived is kept")
}

// waitForJob waits until the fake worker took a job, and returns it.
func waitForJob(t *testing.T, worker *fakeWorker) service.SolverJob {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if worker.tookJobs() > 0 {
			return worker.lastJob(t)
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the worker never took a job")
	return service.SolverJob{}
}

// waitForPlan waits until the plan row carries its days.
func waitForPlan(t *testing.T, app *testApp, user planUser, planID string) planEnvelope {
	t.Helper()
	return waitForPlanWith(t, app, user, planID, nil)
}

// waitForPlanWith runs collect (when set) once, then waits for the plan to be readable.
func waitForPlanWith(t *testing.T, app *testApp, user planUser, planID string, collect func(planID string)) planEnvelope {
	t.Helper()
	if collect != nil {
		collect(planID)
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		recorder := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/trips/"+user.tripID+"/plans/"+planID, nil)
		if recorder.Code == http.StatusOK {
			var envelope planEnvelope
			decodeTestJSON(t, recorder, &envelope)
			if len(envelope.Data.Days) > 0 {
				return envelope
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("plan %s never became readable", planID)
	return planEnvelope{}
}

// publishResult answers a waiting job the way the worker does: one entry on the results list.
func (w *fakeWorker) publishResult(t *testing.T, planID string, placeIDs []string) {
	t.Helper()
	output := service.SolveOutput{
		Schema: "harmotrek-solve-output/1", PlanID: planID, Status: service.SolverFeasible,
		Metadata: service.SolverRunMetadata{Method: "fake", Seed: 1},
	}
	days := []service.SolvedDay{
		{Day: 1, StartBase: "base", EndBase: "base", Visits: make([]service.SolvedVisit, 0, len(placeIDs))},
		{Day: 2, StartBase: "base", EndBase: "base"},
	}
	clock := 480.0
	for _, placeID := range placeIDs {
		arrive := clock + 15
		days[0].Visits = append(days[0].Visits, service.SolvedVisit{
			PlaceID: placeID, Offset: arrive - 480, Arrive: arrive, Start: arrive, Depart: arrive + 60,
		})
		clock = arrive + 60
	}
	output.Plans = []service.SolvedPlan{{Days: days, Objective: service.SolvedObjective{
		L1: 0.5, L2: 100, Money: 900, TravelMinutes: 100, MoneyUnitVND: 1000,
	}}}
	encoded, err := json.Marshal(output)
	require.NoError(t, err)
	require.NoError(t, w.client.RPush(context.Background(), w.config.ResultsName, encoded).Err())
}

// waitForResults waits until the results list holds n entries, so a take never races the
// worker's publish.
func waitForResults(t *testing.T, app *testApp, n int64) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if app.Redis.LLen(context.Background(), app.SolveQueueConfig.ResultsName).Val() >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("the worker never published %d result(s)", n)
}

// collectWithShortWait takes results with the production collector but a short BLMOVE wait,
// so a test that is asserting about an empty queue does not park for the configured second.
func collectWithShortWait(t *testing.T, app *testApp, max int) ([]platform.CollectedResult, error) {
	t.Helper()
	config := app.SolveQueueConfig
	config.BlockWait = 50 * time.Millisecond
	return platform.NewRedisSolveCollector(app.Redis, config).CollectAll(context.Background(), max)
}
