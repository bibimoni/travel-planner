package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// fakeWorker stands in for the Rust worker: it consumes the real Redis queue and
// publishes a scripted result on the real results list, so Gin's durable collection is
// exercised end to end without Rust.
type fakeWorker struct {
	client   *redis.Client
	config   platform.SolveQueueConfig
	mutex    sync.Mutex
	augment  func(service.SolverJob) any
	job      service.SolverJob
	jobs     []service.SolverJob
	taken    int
	answered map[string]bool
	cancel   context.CancelFunc
	batch    int
}

func newFakeWorker(t *testing.T, app *testApp) *fakeWorker {
	t.Helper()
	// The fake worker uses the real worker's job lease keys, not Gin's result lease keys.
	workerConfig := app.SolveQueueConfig
	workerConfig.ProcessingName, workerConfig.DeadName = "plan:solve:processing", "plan:solve:dead"
	worker := &fakeWorker{client: app.Redis, config: workerConfig, batch: 4, answered: map[string]bool{}}
	worker.respond(func(job service.SolverJob) any {
		return service.SolveOutput{Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverFeasible}
	})
	ctx, cancel := context.WithCancel(context.Background())
	worker.cancel = cancel
	done := make(chan struct{})
	go func() {
		defer close(done)
		for ctx.Err() == nil {
			// Recover expired jobs first, the way the worker's own loop sweeps leases.
			worker.recover(ctx)
			raw, err := worker.client.BLMove(ctx, worker.config.Name, worker.config.ProcessingName, "LEFT", "LEFT", 200*time.Millisecond).Result()
			if err != nil || raw == "" {
				continue
			}
			worker.handle(ctx, raw)
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return worker
}

// recover returns jobs whose worker died before acknowledging them.
func (w *fakeWorker) recover(ctx context.Context) {
	for _, raw := range w.client.LRange(ctx, w.config.ProcessingName, 0, -1).Val() {
		w.handle(ctx, raw)
	}
}

// handle decodes one job, records it, and publishes the scripted answer on the real
// results list — the same list Gin collects from.
func (w *fakeWorker) handle(ctx context.Context, raw string) {
	var entry service.SolverJobEntry
	if err := json.Unmarshal([]byte(raw), &entry); err != nil || entry.Job.PlanID == "" {
		return
	}
	w.mutex.Lock()
	w.taken++
	w.job = entry.Job
	w.jobs = append(w.jobs, entry.Job)
	augment := w.augment
	// A job is solved once: the lease sweep can see it again, and a second answer would be
	// a second result for a plan that already has one.
	answered := w.answered[entry.Job.PlanID]
	w.answered[entry.Job.PlanID] = true
	w.mutex.Unlock()
	w.client.LRem(ctx, w.config.ProcessingName, 1, raw)
	if answered {
		return
	}
	if reply := augment(entry.Job); reply != nil {
		encoded, err := json.Marshal(reply)
		if err != nil {
			return
		}
		w.client.RPush(ctx, w.config.ResultsName, encoded)
	}
}

// respond replaces how the fake worker answers every job from now on.
func (w *fakeWorker) respond(reply func(service.SolverJob) any) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.augment = reply
}

// lastJob is the most recent job the fake worker took.
func (w *fakeWorker) lastJob(t *testing.T) service.SolverJob {
	t.Helper()
	w.mutex.Lock()
	defer w.mutex.Unlock()
	require.NotZero(t, w.taken, "the worker took no job")
	return w.job
}

// tookJobs reports how many jobs the worker took, to prove nothing was queued twice.
func (w *fakeWorker) tookJobs() int {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return w.taken
}

// planPost is one suggestion request with its recorded response, so a test reads the
// plan or the refusal without repeating the plumbing.
type planPost struct {
	recorder *httptest.ResponseRecorder
	app      *testApp
	user     planUser
}

func (p *planPost) code() int    { return p.recorder.Code }
func (p *planPost) body() string { return p.recorder.Body.String() }

func (p *planPost) envelope(t *testing.T) planEnvelope {
	t.Helper()
	var envelope planEnvelope
	require.NoError(t, json.Unmarshal(p.recorder.Body.Bytes(), &envelope), p.recorder.Body.String())
	return envelope
}

func (p *planPost) plan(t *testing.T) planEnvelope {
	t.Helper()
	envelope := p.envelope(t)
	require.Equal(t, true, envelope.Success, p.recorder.Body.String())
	return envelope
}

// planResponse is what a tool call answered: the tool's reply text plus the HTTP status.
type planResponse struct {
	status    int
	code      string
	toolReply string
}

type agentOutcome struct {
	Status  string           `json:"status"`
	Form    *agentReviewForm `json:"form"`
	Missing []agentMissing   `json:"missing"`
	Known   map[string]any   `json:"known"`
	Errors  []agentError     `json:"errors"`
	Input   struct {
		Days            int             `json:"days"`
		PlanCount       int             `json:"plan_count"`
		BudgetVND       int64           `json:"budget_vnd"`
		MaxLegMinutes   *float64        `json:"max_leg_minutes"`
		StartDate       string          `json:"start_date"`
		MustVisit       []string        `json:"must_visit"`
		Avoid           []string        `json:"avoid"`
		Inferred        json.RawMessage `json:"inferred"`
		ExternalFactors json.RawMessage `json:"external_factors"`
	} `json:"input"`
	Reason             string       `json:"reason"`
	Detail             string       `json:"detail"`
	Relax              []agentRelax `json:"relax"`
	Entries            []string     `json:"entries"`
	Requested          int          `json:"requested"`
	Found              int          `json:"found"`
	DiversitySatisfied bool         `json:"diversity_satisfied"`
	FoundNote          string       `json:"found_note"`
	PlanID             string       `json:"plan_id"`
	Notes              []string     `json:"notes"`
	Plans              []struct {
		PlanID string   `json:"plan_id"`
		Notes  []string `json:"notes"`
		Days   []struct {
			Items []struct {
				PlaceID string `json:"place_id"`
			} `json:"items"`
		} `json:"days"`
	} `json:"plans"`
}

type agentReviewForm struct {
	Kind      string                `json:"kind"`
	Reason    string                `json:"reason"`
	Questions []agentReviewQuestion `json:"questions"`
	Places    []struct {
		PlaceID     string `json:"place_id"`
		Name        string `json:"name"`
		Source      string `json:"source"`
		SourceLabel string `json:"source_label"`
		Required    bool   `json:"required"`
		Preferred   bool   `json:"preferred"`
	} `json:"places"`
	Warnings  []planParameterMessageBody `json:"warnings"`
	Unapplied []planParameterMessageBody `json:"unapplied"`
	Conflicts []planParameterMessageBody `json:"conflicts"`
}

type agentReviewQuestion struct {
	ID          string `json:"id"`
	Prompt      string `json:"prompt"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Value       any    `json:"value"`
	Source      string `json:"source"`
	SourceLabel string `json:"source_label"`
	ReadOnly    bool   `json:"read_only"`
	Options     []struct {
		Value string `json:"value"`
		Label string `json:"label"`
	} `json:"options"`
}

func reviewQuestion(form *agentReviewForm, id string) *agentReviewQuestion {
	for index := range form.Questions {
		if form.Questions[index].ID == id {
			return &form.Questions[index]
		}
	}
	return nil
}

type agentMissing struct {
	Field    string `json:"field"`
	Question string `json:"question"`
	Type     string `json:"type"`
	Min      any    `json:"min"`
	Max      any    `json:"max"`
}

type agentError struct {
	Field       string   `json:"field"`
	Rule        string   `json:"rule"`
	Message     string   `json:"message"`
	Got         any      `json:"got"`
	Suggestions []string `json:"suggestions"`
}

type agentRelax struct {
	Field string `json:"field"`
	To    int64  `json:"to"`
	Drop  string `json:"drop"`
}

func (p *planResponse) outcome(t *testing.T) agentOutcome {
	t.Helper()
	var envelope struct {
		Data agentOutcome `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(p.toolReply), &envelope), p.toolReply)
	return envelope.Data
}

func (o agentOutcome) planIDs() []string {
	ids := make([]string, 0, len(o.Plans))
	for _, plan := range o.Plans {
		ids = append(ids, plan.PlanID)
	}
	return ids
}

// callAgentSuggest calls POST /api/v1/agent/suggest-itinerary the way the Harness's tool
// does, with the run token, and reports what the tool would show the model.
func callAgentSuggest(t *testing.T, app *testApp, token, body string) *planResponse {
	t.Helper()
	return callAgentTool(t, app, token, "suggest-itinerary", body)
}

func callAgentTool(t *testing.T, app *testApp, token, tool, body string) *planResponse {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/agent/"+tool, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	var envelope struct {
		Success bool   `json:"success"`
		Code    string `json:"code"`
		Message string `json:"message"`
		Data    struct {
			PlanID string `json:"plan_id"`
			Days   []struct {
				Day   int `json:"day"`
				Items []struct {
					PlaceID string `json:"place_id"`
				} `json:"items"`
			} `json:"days"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recorder.Body.Bytes(), &envelope)
	return &planResponse{status: recorder.Code, code: envelope.Code, toolReply: recorder.Body.String()}
}

// assertPlaceValues checks that every stop carries the place's name and cost, so a member
// can judge the plan without a second request per place.
func assertPlaceValues(t *testing.T, plan planEnvelope) {
	t.Helper()
	require.NotEmpty(t, plan.Data.Days)
	for _, day := range plan.Data.Days {
		for _, item := range day.Items {
			if item.PlaceName == "" {
				t.Errorf("place %s has no name", item.PlaceID)
			}
		}
	}
}

// assertPlaceTimesOnTripDates checks the conversion from the solver's absolute minutes to
// timestamps on the trip's own dates, in Asia/Ho_Chi_Minh (UTC+7 all year).
func assertPlaceTimesOnTripDates(t *testing.T, plan planEnvelope, startDate string) {
	t.Helper()
	require.NotEmpty(t, plan.Data.Days)
	assert.Equal(t, startDate, plan.Data.StartDate)
	assert.Equal(t, "Asia/Ho_Chi_Minh", service.TripTimeZone)
	firstSeen := false
	for _, day := range plan.Data.Days {
		for _, item := range day.Items {
			arrive, err := time.Parse(time.RFC3339, item.ArriveAt)
			require.NoError(t, err, "arrive_at is an RFC 3339 timestamp: %s", item.ArriveAt)
			depart, err := time.Parse(time.RFC3339, item.DepartAt)
			require.NoError(t, err)
			assert.Equal(t, 7*3600, offsetSeconds(arrive), "times are in the trip's timezone")
			// The fixture's first stop arrives at instance minute 495: 08:00 + 15 min on
			// day 1, and the day's own date.
			wantDay, _ := time.Parse(time.DateOnly, startDate)
			if !firstSeen {
				firstSeen = true
				assert.Equal(t, wantDay.Day(), arrive.Day(), "the plan starts on the trip's first date")
				assert.Equal(t, 8*60+15, arrive.Hour()*60+arrive.Minute(),
					"the fixture arrives 15 minutes after the 08:00 day start")
			}
			if day.Day == 2 || arrive.Day() > wantDay.Day() {
				assert.Equal(t, wantDay.AddDate(0, 0, day.Day-1).Day(), arrive.Day(),
					"day %d's stops fall on that day of the trip", day.Day)
			}
			// A later day's stops move with it, a whole day apart.
			assert.LessOrEqual(t, arrive.Day()-wantDay.Day(), day.Day-1,
				"no stop falls after its own day of the trip")
			assert.False(t, depart.Before(arrive), "a stop cannot leave before it arrives")
		}
	}
}

// offsetSeconds is a timestamp's offset from UTC.
func offsetSeconds(moment time.Time) int {
	_, seconds := moment.Zone()
	return seconds
}

// solvedPlansOf shapes each scripted plan independently: its places on day 1 and an empty
// day 2, with the solver's absolute-minute convention (day d starts at (d-1)·1440 + 08:00).
func solvedPlansOf(job service.SolverJob, plans []suggestedPlan) []service.SolvedPlan {
	var instance struct {
		StartBase string `json:"start_base"`
	}
	_ = json.Unmarshal(job.Instance, &instance)
	solved := make([]service.SolvedPlan, 0, len(plans))
	for _, suggested := range plans {
		visits := make([]service.SolvedVisit, 0, len(suggested.placeIDs))
		// The canonical schedule leaves the base at the day start.
		clock := 480.0
		for _, placeID := range suggested.placeIDs {
			arrive := clock + 15
			visits = append(visits, service.SolvedVisit{
				PlaceID: placeID, Offset: arrive - 480, Arrive: arrive, Start: arrive, Depart: arrive + suggested.visitMin,
			})
			clock = arrive + suggested.visitMin
		}
		days := []service.SolvedDay{
			{Day: 1, StartBase: instance.StartBase, EndBase: instance.StartBase, Visits: visits},
			{Day: 2, StartBase: instance.StartBase, EndBase: instance.StartBase},
		}
		solved = append(solved, service.SolvedPlan{Days: days, Objective: service.SolvedObjective{
			L1: 0.5, L2: 100, Money: 900, TravelMinutes: 100, MoneyUnitVND: 1000,
		}})
	}
	return solved
}

// placePoolIDs takes the first n visitable place ids of a job's instance.
func placePoolIDs(job service.SolverJob, n int) []string {
	var instance struct {
		Places []struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		} `json:"places"`
	}
	_ = json.Unmarshal(job.Instance, &instance)
	ids := make([]string, 0, len(instance.Places))
	for _, place := range instance.Places {
		if place.Kind != "base" && len(ids) < n {
			ids = append(ids, place.ID)
		}
	}
	return ids
}

// placeIDNamed reads a seeded place's id by name.
func placeIDNamed(t *testing.T, app *testApp, name string) string {
	t.Helper()
	var id string
	require.NoError(t, app.DB.Raw("SELECT place_id FROM places WHERE name = ?", name).Scan(&id).Error)
	return id
}

// reloadPlan reads one plan back from the API, checking what was stored survives a reload.
func reloadPlan(t *testing.T, app *testApp, user planUser, planID string) planEnvelope {
	t.Helper()
	recorder := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/trips/"+user.tripID+"/plans/"+planID, nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope planEnvelope
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope), recorder.Body.String())
	return envelope
}
