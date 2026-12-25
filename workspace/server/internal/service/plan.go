package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// PlanService owns PHƯƠNG ÁN LỊCH TRÌNH: building the solver instance, queueing it,
// collecting the result durably, and keeping, listing and reading the plans.
type PlanService interface {
	// Suggest is UC-07-0001: build the instance, store the plan row, queue the job and
	// wait for the solver until the configured deadline.
	Suggest(ctx context.Context, in SuggestParams) ([]model.Plan, error)
	// Collect settles one result a replica took from the Redis results list.
	Collect(ctx context.Context, solved SolvedOutput) (CollectOutcome, error)
	// Expire fails every solve past its deadline and reports how many it ended.
	Expire(ctx context.Context) (int64, error)
	Get(ctx context.Context, planID, tripID string) (model.Plan, error)
	ListKept(ctx context.Context, tripID string) ([]model.Plan, error)
	// History is UC-07-0001 10.2: the member's earlier gợi ý of this trip, newest first.
	History(ctx context.Context, tripID, userID string) ([]model.SuggestionRun, error)
	// RecordSuggestion keeps a gợi ý asked from the button findable by its sender.
	RecordSuggestion(ctx context.Context, senderID string, plans []model.Plan, forGroup bool) error
	// Invalidate is UC-07-0001 1.2: the nhóm lost a member, so phương án built on their declaration are
	// marked mất hiệu lực. It returns what the latest gợi ý asked for, or nil when there is nothing to suggest again.
	Invalidate(ctx context.Context, tripID, userID string) (*SuggestParams, error)
	// Costs tells what this phương án, or a copy of it without some of its stops, costs each person of a nhóm of a size.
	Costs(ctx context.Context, plan model.Plan) (func(plan model.Plan, people int) int64, error)
	// CostPerPerson is what the phương án costs each person of a nhóm of this size.
	CostPerPerson(ctx context.Context, plan model.Plan, people int) (int64, error)
	// Keep is UC-07-0002: the plan joins the trip's kept list, owned by this member.
	Keep(ctx context.Context, in KeepParams) (model.Plan, error)
	Delete(ctx context.Context, in DeletePlanParams) (DeletePlanResult, error)
}

// SuggestParams is one suggestion: which trip, which request asked for it, and on what
// parameters. Dates come from the trip, never from the body.
type SuggestParams struct {
	TripID          string
	RequestID       string
	Request         model.PlanRequest
	StartDate       time.Time
	Inferred        *ConditionSet
	ExternalFactors map[string]any
	// Declared is what the form took from the members' declarations at that moment.
	Declared DeclaredValues
}

// SolvedOutput is one collected result with how many times Gin already tried it.
type SolvedOutput struct {
	Output   SolveOutput
	Attempts int
}

// CollectOutcome tells the collector what to do with the Redis entry.
type CollectOutcome struct {
	// Settled means the database no longer needs it: remove the entry.
	Settled bool
	// Discard means it can never be applied: dead-letter it at once.
	Discard bool
	Reason  string
}

// KeepParams is one Giữ phương án with the member's optional name.
type KeepParams struct {
	TripID         string
	ConversationID string
	PlanID         string
	UserID         string
	Name           string
}

type DeletePlanParams struct {
	PlanID      string
	TripID      string
	UserID      string
	CanModerate bool
}

type DeletePlanResult struct {
	KeptBy string
	Title  string
}

// MaxPlanDays is the longest chuyến đi the builder plans; the worker dead-letters a longer
// instance, so the two limits are the same report rule.
const MaxPlanDays = model.MaxPlanDays

// KeepEventType is the "đã giữ" event the hội thoại records (slice 3 posts it to Matrix).
const KeepEventType = "itinerary_plan_kept"

// PlanConfig holds the builder defaults and how often a waiting suggestion re-reads its
// solve row (the collector may be another replica).
type PlanConfig struct {
	Defaults       InstanceDefaults
	EmbeddingModel string
	SuggestTimeout time.Duration
	PollInterval   time.Duration
	// HistoryRuns is how many gợi ý History goes back.
	HistoryRuns int
}

type planService struct {
	plans       repository.PlanRepository
	requests    repository.SystemRequestRepository
	places      repository.PlaceRepository
	preferences repository.PreferenceRepository
	scores      repository.PreferenceScoreRepository
	trips       repository.TripRepository
	queue       SolveQueue
	config      PlanConfig
}

func NewPlanService(
	plans repository.PlanRepository,
	requests repository.SystemRequestRepository,
	places repository.PlaceRepository,
	preferences repository.PreferenceRepository,
	scores repository.PreferenceScoreRepository,
	trips repository.TripRepository,
	queue SolveQueue,
	config PlanConfig,
) PlanService {
	return &planService{
		plans: plans, requests: requests, places: places, preferences: preferences, scores: scores,
		trips: trips, queue: queue, config: config,
	}
}

func (s *planService) History(ctx context.Context, tripID, userID string) ([]model.SuggestionRun, error) {
	plans, err := s.plans.ListSuggestedTo(ctx, tripID, userID, s.config.HistoryRuns)
	if err != nil {
		return nil, err
	}
	return model.SuggestionRuns(plans), nil
}

func (s *planService) RecordSuggestion(ctx context.Context, senderID string, plans []model.Plan, forGroup bool) error {
	ids := make([]string, 0, len(plans))
	for _, plan := range plans {
		ids = append(ids, plan.ID)
	}
	return s.plans.RecordSuggestion(ctx, senderID, ids, forGroup)
}

func (s *planService) Invalidate(ctx context.Context, tripID, userID string) (*SuggestParams, error) {
	instance, err := s.plans.Invalidate(ctx, tripID, userID)
	if err != nil || instance == nil {
		return nil, err
	}
	return askedFor(tripID, instance)
}

func (s *planService) CostPerPerson(ctx context.Context, plan model.Plan, people int) (int64, error) {
	cost, err := s.Costs(ctx, plan)
	if err != nil {
		return 0, err
	}
	return cost(plan, people), nil
}

// Costs counts as the solver does: a fee is per person or shared, and the lodging is shared.
// shortcut: lodging is the one configured price; read it from the phương án once a trip can choose its hotel.
func (s *planService) Costs(ctx context.Context, plan model.Plan) (func(plan model.Plan, people int) int64, error) {
	stops := allStops(plan)
	placeIDs := make([]string, 0, len(stops))
	for _, stop := range stops {
		placeIDs = append(placeIDs, stop.PlaceID)
	}
	places, err := s.places.List(ctx)
	if err != nil {
		return nil, err
	}
	closed, err := s.places.Closed(ctx, placeIDs)
	if err != nil {
		return nil, err
	}
	shared := map[string]bool{}
	for _, place := range append(places, closed...) {
		shared[place.PlaceID] = place.FeeKind != "per_person"
	}
	return func(plan model.Plan, people int) int64 {
		// A day left without a stop still has its lodging.
		nights := daysIn(model.DateRange{StartDate: plan.StartDate, EndDate: plan.EndDate})
		each, together := int64(0), s.config.Defaults.LodgingVND*int64(nights)
		for _, stop := range allStops(plan) {
			if shared[stop.PlaceID] {
				together += stop.EstCostVND
			} else {
				each += stop.EstCostVND
			}
		}
		return each + int64(math.Ceil(float64(together)/float64(people)))
	}, nil
}

// askedFor reads what a gợi ý asked for back from its instance; the members' own choices are not part of it.
func askedFor(tripID string, instance json.RawMessage) (*SuggestParams, error) {
	var stored struct {
		Config     solverConfig `json:"config"`
		Provenance struct {
			StartDate     string         `json:"start_date"`
			MoneyUnitVND  float64        `json:"money_unit_vnd"`
			AskedBy       string         `json:"asked_by"`
			MaxLegMinutes *float64       `json:"asked_max_leg_minutes"`
			MustVisit     []string       `json:"asked_must_visit"`
			Avoid         []string       `json:"asked_avoid"`
			Conditions    *ConditionSet  `json:"conditions"`
			Declared      DeclaredValues `json:"declared"`
		} `json:"provenance"`
	}
	if err := json.Unmarshal(instance, &stored); err != nil {
		return nil, fmt.Errorf("read plan instance: %w", err)
	}
	asked := stored.Provenance
	startDate, err := time.Parse(time.DateOnly, asked.StartDate)
	if err != nil {
		return nil, fmt.Errorf("read plan start date: %w", err)
	}
	return &SuggestParams{TripID: tripID, StartDate: startDate, Inferred: asked.Conditions, Declared: asked.Declared, Request: model.PlanRequest{
		Days: stored.Config.Days, PlanCount: stored.Config.KAlternatives,
		BudgetVND:     int64(math.Round(stored.Config.MoneyBudget * asked.MoneyUnitVND)),
		MaxLegMinutes: asked.MaxLegMinutes, MustVisit: asked.MustVisit, Avoid: asked.Avoid, AskedBy: asked.AskedBy,
	}}, nil
}

func (s *planService) Suggest(ctx context.Context, in SuggestParams) ([]model.Plan, error) {
	members, err := s.preferences.ForTrip(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	places, startBase, err := s.placesFor(ctx)
	if err != nil {
		return nil, err
	}
	required := make(map[string]bool, len(in.Request.MustVisit))
	for _, placeID := range in.Request.MustVisit {
		required[placeID] = true
	}
	for _, member := range members {
		for _, placeID := range member.MustVisit {
			required[placeID] = true
		}
	}
	places = limitCandidatePlaces(places, startBase, s.config.Defaults.CandidateSize, required)
	placeIDs := make([]string, 0, len(places))
	for _, place := range places {
		placeIDs = append(placeIDs, place.PlaceID)
	}
	rows, err := s.scores.ScoreCandidates(ctx, in.TripID, placeIDs,
		s.config.EmbeddingModel, s.config.Defaults.ValueWeights.Similarity)
	if err != nil {
		return nil, err
	}
	scores := make(map[string]map[string]float64, len(members))
	for _, row := range rows {
		if scores[row.UserID] == nil {
			scores[row.UserID] = map[string]float64{}
		}
		scores[row.UserID][row.PlaceID] = row.Score
	}
	planID := uuid.NewString()
	instance, err := BuildInstance(InstanceInput{
		InstanceID: planID, StartDate: in.StartDate, Members: asPlanMembers(members),
		Request: in.Request, Places: places, Scores: scores, Inferred: in.Inferred, ExternalFactors: in.ExternalFactors, Declared: in.Declared,
		StartBase: startBase, EndBaseFixed: startBase, Defaults: s.config.Defaults,
	})
	if err != nil {
		return nil, err
	}
	// The plan and its solve land together, so a queued job always has a row.
	memberIDs := make([]string, 0, len(members))
	for _, member := range members {
		memberIDs = append(memberIDs, member.UserID)
	}
	err = s.plans.StoreSolve(ctx, repository.StoreSolveParams{
		PlanID: planID, TripID: in.TripID, RequestID: in.RequestID, MemberIDs: memberIDs,
		Instance: instance, DeadlineAt: time.Now().Add(s.config.SuggestTimeout),
	})
	if err != nil {
		return nil, err
	}
	if in.RequestID != "" {
		// The request owns its plan from creation, so a reader of the request finds it
		// while the solver is still working.
		if err := s.requests.LinkPlan(ctx, in.RequestID, planID); err != nil {
			return nil, err
		}
	}
	if err := s.queue.Enqueue(ctx, SolverJob{PlanID: planID, TripID: in.TripID, Instance: instance}); err != nil {
		_ = s.plans.MarkFailed(ctx, planID, err.Error())
		return nil, fmt.Errorf("queue suggestion: %w", model.ErrAssistantUnavailable)
	}
	return s.awaitSolve(ctx, planID)
}

// awaitSolve waits for this plan's solve to leave `queued`. The collector may run on any
// replica, so the caller reads the row instead of holding the result itself.
func (s *planService) awaitSolve(ctx context.Context, planID string) ([]model.Plan, error) {
	interval := s.config.PollInterval
	deadline := time.Now().Add(s.config.SuggestTimeout)
	for {
		solve, err := s.plans.Solve(ctx, planID)
		if err == nil && solve.Status != repository.SolveQueued {
			return s.settled(ctx, solve, planID)
		}
		if time.Now().After(deadline) {
			// A late result still lands in the row; the member is simply told it took too long.
			_ = s.plans.MarkFailed(ctx, planID, "the solver did not answer in time")
			return nil, fmt.Errorf("%w: the solver did not answer in time", model.ErrAssistantUnavailable)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
	}
}

func (s *planService) settled(ctx context.Context, solve repository.Solve, planID string) ([]model.Plan, error) {
	if solve.Status == repository.SolveNoPlan {
		output := SolveOutput{}
		if len(solve.Output) > 0 {
			if err := json.Unmarshal(solve.Output, &output); err != nil {
				return nil, fmt.Errorf("decode no-plan output: %w", err)
			}
		}
		return nil, infeasibleOutcome(output, solve.Reason)
	}
	if solve.Status != repository.SolveSolved {
		return nil, fmt.Errorf("%w: %s", model.ErrAssistantUnavailable, solve.FailedReason)
	}
	return s.plans.ListByInstance(ctx, planID)
}

// Collect applies one result. A feasible plan is written in one transaction, and only
// after it commits does the collector remove the Redis entry: a crash in between loses
// nothing, a failed write gives the entry back.
func (s *planService) Collect(ctx context.Context, solved SolvedOutput) (CollectOutcome, error) {
	output := solved.Output
	switch output.Status {
	case SolverNoFeasiblePlan:
		outcome := infeasibleOutcome(output, "")
		encoded, err := json.Marshal(output)
		if err != nil {
			return CollectOutcome{Reason: err.Error()}, err
		}
		if err := s.plans.MarkNoPlan(ctx, output.PlanID, outcome.Detail, encoded); err != nil {
			return CollectOutcome{Reason: err.Error()}, err
		}
		return CollectOutcome{Settled: true}, nil
	case SolverFeasible:
		if len(output.Plans) == 0 || slices.ContainsFunc(output.Plans, func(plan SolvedPlan) bool { return len(plan.Days) == 0 }) {
			_ = s.plans.MarkFailed(ctx, output.PlanID, "the solver answered without a plan")
			return CollectOutcome{Discard: true, Reason: "feasible answer without a plan"}, nil
		}
		if err := s.apply(ctx, output); err != nil {
			return CollectOutcome{Reason: err.Error()}, err
		}
		return CollectOutcome{Settled: true}, nil
	default:
		_ = s.plans.MarkFailed(ctx, output.PlanID, "unknown solver status "+string(output.Status))
		return CollectOutcome{Discard: true, Reason: "unknown solver status"}, nil
	}
}

// apply writes every found alternative and marks the primary solve solved in one transaction,
// so the waiting member never sees a partial result. Re-collecting an acknowledged result is a no-op.
func (s *planService) apply(ctx context.Context, output SolveOutput) error {
	solve, err := s.plans.Solve(ctx, output.PlanID)
	if err != nil {
		return err
	}
	if solve.Status == repository.SolveSolved {
		return nil
	}
	instance, err := decodeInstance(instanceSnapshot(solve))
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(output)
	if err != nil {
		return err
	}
	var primary repository.SavePlanParams
	for index, solved := range output.Plans {
		days, err := timestamps(instance.StartDate, []SolvedPlan{solved})
		if err != nil {
			return err
		}
		if err := s.placesByName(ctx, days); err != nil {
			return err
		}
		params := repository.SavePlanParams{
			PlanID: output.PlanID, TripID: solve.TripID, RequestID: solve.RequestID,
			StartDate: instance.StartDate, EndDate: instance.StartDate.AddDate(0, 0, len(days)-1),
			TotalCost: vndOf(solved.Objective), Instance: instanceSnapshot(solve), Itinerary: days,
			Output: encoded, SolveStatus: repository.SolveSolved,
		}
		if index == 0 {
			primary = params
		} else {
			params.PlanID = uuid.NewString()
			primary.Alternatives = append(primary.Alternatives, params)
		}
	}
	return s.plans.SavePlan(ctx, primary)
}

// placesByName fills in the names and costs the member reads, from the stored places.
func (s *planService) placesByName(ctx context.Context, days []model.PlanDay) error {
	places, err := s.places.List(ctx)
	if err != nil {
		return err
	}
	byID := make(map[string]repository.PlaceRow, len(places))
	for _, place := range places {
		byID[place.PlaceID] = place
	}
	for dayIndex := range days {
		for itemIndex := range days[dayIndex].Items {
			item := &days[dayIndex].Items[itemIndex]
			place, ok := byID[item.PlaceID]
			if !ok {
				continue
			}
			item.PlaceName, item.Category, item.EstCostVND = place.Name, place.Category, place.CostVND
		}
	}
	return nil
}

// instanceSnapshot is the instance stored with the plan row when it was created.
func instanceSnapshot(solve repository.Solve) json.RawMessage {
	if len(solve.Instance) > 0 {
		return solve.Instance
	}
	return nil
}

func (s *planService) Expire(ctx context.Context) (int64, error) {
	return s.plans.FailExpired(ctx, time.Now())
}

func (s *planService) Get(ctx context.Context, planID, tripID string) (model.Plan, error) {
	if _, err := uuid.Parse(planID); err != nil {
		return model.Plan{}, model.InvalidFields{"plan_id": model.RuleFormat}
	}
	return s.plans.Get(ctx, planID, tripID)
}

func (s *planService) ListKept(ctx context.Context, tripID string) ([]model.Plan, error) {
	return s.plans.ListKept(ctx, tripID)
}

// Keep is UC-07-0002: the plan joins the trip's kept list, owned by this member. The
// effective itinerary does not move — trips.schedule_id is only ever written by chốt.
func (s *planService) Keep(ctx context.Context, in KeepParams) (model.Plan, error) {
	title, err := model.NewPlanName(in.Name)
	if err != nil {
		return model.Plan{}, err
	}
	title, err = s.plans.Keep(ctx, repository.KeepPlanParams{
		PlanID: in.PlanID, TripID: in.TripID, KeptBy: in.UserID, Title: title,
	})
	if err != nil {
		return model.Plan{}, err
	}
	// A refused keep never reaches here, so the event means the plan is really in the list.
	// Its body names the plan and nothing else: the request behind it stays private.
	if in.ConversationID != "" {
		if err := s.plans.RecordKeepEvent(ctx, repository.KeepEventParams{
			MessageID: in.PlanID + ":kept", ConversationID: in.ConversationID,
			EventType: KeepEventType, Body: "Một phương án đã được giữ: " + title + ".",
			PlanID: in.PlanID,
		}); err != nil {
			// The plan is already kept; a lost event must not undo that (side effects are
			// logged, never returned).
			return s.plans.Get(ctx, in.PlanID, in.TripID)
		}
	}
	return s.plans.Get(ctx, in.PlanID, in.TripID)
}

func (s *planService) Delete(ctx context.Context, in DeletePlanParams) (DeletePlanResult, error) {
	deleted, err := s.plans.Delete(ctx, repository.DeletePlanParams{
		PlanID: in.PlanID, TripID: in.TripID, UserID: in.UserID, CanModerate: in.CanModerate,
	})
	return DeletePlanResult{KeptBy: deleted.KeptBy, Title: deleted.Title}, err
}

// infeasibleOutcome maps the worker's diagnosis once for every API replica and both routes.
func infeasibleOutcome(output SolveOutput, fallback string) *model.InfeasiblePlan {
	outcome := &model.InfeasiblePlan{Reason: model.ErrNoFeasiblePlan.Code,
		Detail: fallback, Relax: output.Relax}
	if outcome.Relax == nil {
		outcome.Relax = []model.PlanRelaxation{}
	}
	if output.Reason != nil && outcome.Detail == "" {
		outcome.Detail = *output.Reason
	}
	if output.Constraint == nil {
		return outcome
	}
	switch *output.Constraint {
	case "budget":
		outcome.Reason = "BUDGET_TOO_LOW"
		outcome.Detail = "Ngân sách không đủ cho các địa điểm bắt buộc."
		for _, relax := range output.Relax {
			if relax.Field == "budget_vnd" && relax.To != nil {
				outcome.Detail = "Cần ít nhất " + FormatVND(*relax.To) + " VND cho các địa điểm bắt buộc."
			}
		}
	case "time":
		outcome.Reason = "TIME_TOO_SHORT"
		outcome.Detail = "Thời gian chuyến đi không đủ cho các địa điểm bắt buộc."
		for _, relax := range output.Relax {
			if relax.Field == "days" && relax.To != nil {
				outcome.Detail = "Cần ít nhất " + strconv.FormatInt(*relax.To, 10) + " ngày cho các địa điểm bắt buộc."
			}
		}
	case "must_visit":
		outcome.Reason = "MUST_VISIT_UNSCHEDULABLE"
		outcome.Detail = "Không xếp được các địa điểm bắt buộc vào lịch trình."
		for _, relax := range output.Relax {
			if relax.Field == "must_visit" && relax.Drop != "" {
				outcome.Detail = "Có thể bỏ '" + relax.Drop + "' khỏi các địa điểm bắt buộc."
			}
		}
	}
	if output.Detail != nil && *output.Detail != "" {
		outcome.Detail = *output.Detail
	}
	return outcome
}

// FormatVND groups the digits of an amount in đồng.
func FormatVND(amount int64) string {
	digits := strconv.FormatInt(amount, 10)
	groups := make([]string, 0, (len(digits)+2)/3)
	for len(digits) > 3 {
		groups = append([]string{digits[len(digits)-3:]}, groups...)
		digits = digits[:len(digits)-3]
	}
	groups = append([]string{digits}, groups...)
	return strings.Join(groups, ".")
}

// vndOf turns the solver's money, in its money unit, into đồng.
func vndOf(objective SolvedObjective) int64 {
	if objective.MoneyUnitVND == 0 {
		return 0
	}
	return int64(math.Round(objective.Money * float64(objective.MoneyUnitVND)))
}

// limitCandidatePlaces keeps every required place even when that exceeds the ordinary cap.
func limitCandidatePlaces(places []Place, startBase string, limit int, required map[string]bool) []Place {
	if limit <= 0 {
		return places
	}
	pois := 0
	for _, place := range places {
		if place.Kind != "base" {
			pois++
		}
	}
	if pois <= limit {
		return places
	}
	selected := make([]Place, 0, limit+1)
	included := make(map[string]bool, limit+1)
	for _, place := range places {
		if place.Kind != "base" && place.PlaceID != startBase && !required[place.PlaceID] {
			continue
		}
		selected = append(selected, place)
		included[place.PlaceID] = true
	}
	kept := 0
	for _, place := range selected {
		if place.Kind != "base" {
			kept++
		}
	}
	for _, place := range places {
		if included[place.PlaceID] || place.Kind == "base" {
			continue
		}
		if kept >= limit {
			break
		}
		selected = append(selected, place)
		included[place.PlaceID] = true
		kept++
	}
	return selected
}

// placesFor reads the seeded places and the trip's base, the one place that is lodging.
func (s *planService) placesFor(ctx context.Context) ([]Place, string, error) {
	base, err := s.places.Base(ctx, s.config.Defaults.StartBaseRefID)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.places.List(ctx)
	if err != nil {
		return nil, "", err
	}
	return placesFromRows(rows), base.PlaceID, nil
}

func placesFromRows(rows []repository.PlaceRow) []Place {
	places := make([]Place, 0, len(rows))
	for _, row := range rows {
		place := Place{
			PlaceID: row.PlaceID, RefID: row.RefID, Name: row.Name, Category: row.Category,
			Kind: "poi", Lat: row.Lat, Lon: row.Lon, CostVND: row.CostVND,
			VisitMinutes: row.VisitMinutes, FeeKind: row.FeeKind, OSMTags: row.OSMTagMap,
		}
		if row.IsBase {
			place.Kind = "base"
		}
		for _, window := range row.Windows {
			place.Windows = append(place.Windows, Window{Open: window.OpenMinute, Close: window.CloseMinute})
		}
		places = append(places, place)
	}
	return places
}

func asPlanMembers(members []model.PlanMember) []PlanMember {
	plan := make([]PlanMember, 0, len(members))
	for _, member := range members {
		plan = append(plan, PlanMember{
			UserID: member.UserID, Pace: member.Pace,
			MustVisit: member.MustVisit, Preferred: member.Preferred,
		})
	}
	return plan
}
