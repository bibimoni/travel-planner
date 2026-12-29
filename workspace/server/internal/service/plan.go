package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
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
	// DayEnergy is what the energy limits of the days of a lịch trình are judged with.
	DayEnergy(ctx context.Context, plan model.Plan) (DayEnergy, error)
	Get(ctx context.Context, planID, tripID string) (model.Plan, error)
	// Paths are the chặng of every day of the plan along the roads of today, straight where none is known.
	Paths(ctx context.Context, plan model.Plan) ([]model.DayPaths, error)
	ListKept(ctx context.Context, tripID string) ([]model.Plan, error)
	// History is UC-07-0001 10.2: the member's earlier gợi ý of this trip, newest first.
	History(ctx context.Context, tripID, userID string) ([]model.SuggestionRun, error)
	// RecordSuggestion keeps a gợi ý asked from the button findable by its sender.
	RecordSuggestion(ctx context.Context, senderID string, plans []model.Plan, forGroup bool) error
	// Invalidate is UC-07-0001 1.2: the nhóm lost a member, so phương án built on their declaration are
	// marked mất hiệu lực. It returns what the latest gợi ý asked for, or nil when there is nothing to suggest again.
	Invalidate(ctx context.Context, tripID, userID string) (*SuggestParams, error)
	// CostPerPerson is what the phương án, or a copy of it with other stops, costs each person of a nhóm of this size.
	CostPerPerson(plan model.Plan, people int) int64
	// Keep is UC-07-0002: the plan joins the trip's kept list, owned by this member.
	Keep(ctx context.Context, in KeepParams) (model.Plan, error)
	Delete(ctx context.Context, in DeletePlanParams) (DeletePlanResult, error)
	// Asked reads what the lịch trình in force was planned with, for planning its days from..to again.
	Asked(ctx context.Context, part PlanPart) (AskedBefore, error)
	// SaveChanged stores a phương án changed by hand as a new one, with a warning when it no longer fits the budget.
	SaveChanged(ctx context.Context, base, changed model.Plan) (model.Plan, error)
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
	// HotelPlaceID is the base the member chose for the trip; empty uses the điểm đến's hotel.
	HotelPlaceID string
	// DestinationID is the điểm đến of a chuyến đi that has none itself.
	DestinationID string
	// Part keeps the other days of a phương án; the request and StartDate then speak of the part alone.
	Part *PlanPart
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
	roads       RoadService
	fares       FareService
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
	roads RoadService,
	fares FareService,
	queue SolveQueue,
	config PlanConfig,
) PlanService {
	return &planService{
		plans: plans, requests: requests, places: places, preferences: preferences, scores: scores,
		trips: trips, roads: roads, fares: fares, queue: queue, config: config,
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
	latest, err := s.plans.Invalidate(ctx, tripID, userID)
	if err != nil || latest == nil {
		return nil, err
	}
	return askedFor(tripID, *latest)
}

// CostPerPerson shares the total as model.Plan.Cost counts it. A nhóm of another size needs another number of vehicles.
func (s *planService) CostPerPerson(plan model.Plan, people int) int64 {
	each, together := int64(0), float64(plan.LodgingVND+plan.Outline.TransferCost())
	for _, stop := range allStops(plan) {
		each += stop.EstCostVND
	}
	for _, leg := range allLegs(plan) {
		seats := s.config.Defaults.Modes[leg.Mode].Seats
		together += float64(leg.FareHighVND) * float64(vehiclesFor(people, seats)) / float64(vehiclesFor(plan.People, seats))
	}
	return each + int64(math.Ceil(together/float64(people)))
}

func memberIDs(members []model.PlanMember) []string {
	ids := make([]string, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.UserID)
	}
	return ids
}

func (s *planService) Suggest(ctx context.Context, in SuggestParams) ([]model.Plan, error) {
	if in.Part != nil && in.Part.Plan.Outline != nil {
		plans, err := s.suggestStays(ctx, in)
		if err != nil {
			return nil, err
		}
		return plans, s.withServed(ctx, in.TripID, plans)
	}
	return s.solve(ctx, in)
}

// solve plans one stretch of days around one hotel.
func (s *planService) solve(ctx context.Context, in SuggestParams) ([]model.Plan, error) {
	trip, err := s.trips.GetByID(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	members, err := s.preferences.ForTrip(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	rows, err := s.places.List(ctx)
	if err != nil {
		return nil, err
	}
	mets, err := s.places.ActivityMETs(ctx)
	if err != nil {
		return nil, err
	}
	leftElsewhere := 0
	if trip.DestinationID == "" && in.DestinationID != "" && in.Part == nil {
		// The sender named this điểm đến for one suggestion: what members declared for another place waits for its own.
		leftElsewhere = leaveOutElsewhere(rows, members, in.DestinationID)
	}
	if trip.DestinationID == "" || (in.Part != nil && in.Part.Plan.Outline != nil) {
		trip.DestinationID = in.DestinationID
	}
	wanted := append(uniqueIDs(in.Request.MustVisit, members, true), uniqueIDs(in.Request.PlaceIDs, members, false)...)
	destination, baseID, err := s.resolveBase(ctx, trip, rows, in.HotelPlaceID, wanted)
	if err != nil {
		return nil, err
	}
	var kept *KeptDays
	if in.Part != nil {
		if kept, err = in.Part.keep(&in.Request, len(members), s.config.Defaults.LodgingVND); err != nil {
			return nil, err
		}
		rows, members = kept.withoutVisited(in.Part.withoutElsewhere(rows, members, &in.Request), members, &in.Request)
		if in.Part.Rest != nil {
			kept.followPlan(*in.Part, members, in.Request)
			if skip := in.Part.Rest.Skip; skip != nil && in.Request.Limits.MaxStopsPerDay == 0 {
				in.Request.Limits.MaxStopsPerDay = skip.MaxStops
			}
		}
	}
	activeByID := make(map[string]repository.PlaceRow, len(rows))
	for _, row := range rows {
		activeByID[row.PlaceID] = row
	}
	requiredIDs := uniqueIDs(in.Request.MustVisit, members, true)
	preferredIDs := uniqueIDs(in.Request.PlaceIDs, members, false)
	inactiveIDs := make([]string, 0)
	for _, id := range append(append([]string{}, requiredIDs...), preferredIDs...) {
		if _, ok := activeByID[id]; !ok {
			inactiveIDs = append(inactiveIDs, id)
		}
	}
	lookupByID := make(map[string]repository.PlaceRow)
	if len(inactiveIDs) > 0 {
		inactive, err := s.places.ByIDs(ctx, inactiveIDs)
		if err != nil {
			return nil, err
		}
		for _, row := range inactive {
			lookupByID[row.PlaceID] = row
		}
	}
	for _, id := range requiredIDs {
		if row, ok := activeByID[id]; ok {
			if row.VisitMinutes <= 0 {
				return nil, requiredPlaceInfeasible(row.Name, "chưa có thời lượng tham quan")
			}
			if inOtherDestination(row, destination.ID) {
				return nil, requiredPlaceInfeasible(row.Name, "không nằm ở "+destination.Name)
			}
			continue
		}
		if row, ok := lookupByID[id]; ok {
			return nil, requiredPlaceInfeasible(row.Name, unavailableReason(row))
		}
		return nil, requiredPlaceInfeasible("địa điểm không xác định", "không còn trong danh bạ địa điểm")
	}
	keep := make(map[string]bool, len(requiredIDs)+len(preferredIDs))
	for _, placeID := range slices.Concat(requiredIDs, preferredIDs) {
		keep[placeID] = true
	}
	inDestination := make([]repository.PlaceRow, 0, len(rows))
	for _, row := range rows {
		if row.IsBase {
			if row.PlaceID == baseID {
				inDestination = append(inDestination, row)
			}
			continue
		}
		if keep[row.PlaceID] || (len(in.Request.PlaceIDs) == 0 && row.DestinationID == destination.ID) {
			inDestination = append(inDestination, row)
		}
	}
	candidates := inDestination
	roads, err := s.roads.Around(ctx, []string{baseID})
	if err != nil {
		return nil, err
	}
	if len(roads.Legs) == 0 {
		return nil, noRoadData(destination.Name)
	}
	fares, err := s.fares.For(ctx, destination.ID, len(members))
	if err != nil {
		return nil, err
	}
	ways, withoutFare := s.config.Defaults.waysFor(in.Request, fares)
	roadModes := []string{s.config.Defaults.roadMode(in.Request.OwnVehicle)}
	for _, mode := range ways {
		roadModes = append(roadModes, s.config.Defaults.roadMode(mode))
	}
	inDestination, noRoad, err := reachablePlaces(inDestination, roads, baseID, roadModes, requiredIDs)
	if err != nil {
		return nil, err
	}
	scoreIDs := make([]string, 0, len(inDestination))
	for _, row := range inDestination {
		if !row.IsBase {
			scoreIDs = append(scoreIDs, row.PlaceID)
		}
	}
	rowsScores, err := s.scores.ScoreCandidates(ctx, in.TripID, scoreIDs,
		s.config.EmbeddingModel, s.config.Defaults.ValueWeights.Similarity)
	if err != nil {
		return nil, err
	}
	scores := make(map[string]map[string]float64, len(members))
	for _, row := range rowsScores {
		if scores[row.UserID] == nil {
			scores[row.UserID] = map[string]float64{}
		}
		scores[row.UserID][row.PlaceID] = row.Score
	}
	groupScores := make(map[string]float64, len(scoreIDs))
	if len(members) > 0 {
		scoreCounts := make(map[string]int, len(scoreIDs))
		for _, row := range rowsScores {
			groupScores[row.PlaceID] += row.Score
			scoreCounts[row.PlaceID]++
		}
		for _, placeID := range scoreIDs {
			missing := len(members) - scoreCounts[placeID]
			groupScores[placeID] = (groupScores[placeID] + float64(missing)*neutralMemberValue) / float64(len(members))
		}
	}
	startBase := baseID
	if stop := kept.startsAt(); stop != "" {
		here, err := s.places.ByIDs(ctx, []string{stop})
		if err != nil {
			return nil, err
		}
		for _, row := range here {
			row.IsBase, startBase = true, stop
			inDestination = append(inDestination, row)
		}
	}
	servicePlaces, err := placesFromRows(inDestination, mets)
	if err != nil {
		return nil, err
	}
	selected := pickCandidatePlaces(servicePlaces, keep, groupScores,
		s.config.Defaults.CandidateSize, s.config.Defaults.CategoryVarietyShare)
	planID := uuid.NewString()
	instance, err := BuildInstance(InstanceInput{
		InstanceID: planID, StartDate: in.StartDate, Members: asPlanMembers(members),
		Request: in.Request, Places: selected, Roads: roads, Fares: fares, Scores: scores, ActivityMETs: mets,
		Inferred: in.Inferred, ExternalFactors: in.ExternalFactors, Declared: in.Declared, DestinationID: in.DestinationID,
		StartBase: startBase, EndBaseFixed: baseID, Defaults: s.config.Defaults, Kept: kept,
	})
	if err != nil {
		return nil, err
	}
	notes, err := s.suggestionNotes(destination, candidates, activeByID, lookupByID, preferredIDs, noRoad, instance, in.StartDate, in.Request, kept)
	if err != nil {
		return nil, err
	}
	if leftElsewhere > 0 {
		notes = append(notes, fmt.Sprintf("%d địa điểm trong khai báo không nằm ở %s nên không có trong phương án này.", leftElsewhere, destination.Name))
	}
	for _, mode := range withoutFare {
		notes = append(notes, noFareNote(mode, destination.Name))
	}
	// The plan and its solve land together, so a queued job always has a row.
	err = s.plans.StoreSolve(ctx, repository.StoreSolveParams{
		PlanID: planID, TripID: in.TripID, RequestID: in.RequestID, MemberIDs: memberIDs(members),
		Instance: instance, Notes: notes, DeadlineAt: time.Now().Add(s.config.SuggestTimeout),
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
		if output.Status == SolverNotFoundInTime {
			return nil, notFoundOutcome(output, solve.Reason)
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
	output, err := s.forWholeTrip(ctx, solved.Output)
	if err != nil {
		return CollectOutcome{Reason: err.Error()}, err
	}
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
	case SolverNotFoundInTime:
		outcome := notFoundOutcome(output, "")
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
	case SolverError:
		reason := "the solver output was rejected by the independent checker"
		if output.Reason != nil && *output.Reason != "" {
			reason = *output.Reason
		}
		if err := s.plans.MarkFailed(ctx, output.PlanID, reason); err != nil {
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
	var built solverInstance
	if err := json.Unmarshal(instanceSnapshot(solve), &built); err != nil {
		return fmt.Errorf("decode plan instance places: %w", err)
	}
	places, err := s.places.List(ctx)
	if err != nil {
		return err
	}
	byID := make(map[string]repository.PlaceRow, len(places))
	for _, place := range places {
		byID[place.PlaceID] = place
	}
	members, err := s.preferences.ForTrip(ctx, solve.TripID)
	if err != nil {
		return err
	}
	preferredIDs := uniqueIDs(instance.Shortlist, members, false)
	encoded, err := json.Marshal(output)
	if err != nil {
		return err
	}
	var primary repository.SavePlanParams
	for index, solved := range output.Plans {
		days, err := timestamps(instance.StartDate, []SolvedPlan{solved}, instance.Fares, instance.DayStartMinute)
		if err != nil {
			return err
		}
		fillPlaceInfo(days, byID)
		notes := append([]string{}, solve.Notes...)
		notes = append(notes, leftOutPreferredNotes(preferredIDs, built, days)...)
		notes = append(notes, longWalkNotes(solved)...)
		var outline *model.Outline
		startDate, endDate := instance.StartDate, instance.StartDate.AddDate(0, 0, len(days)-1)
		if kept := instance.Kept; kept != nil {
			days, startDate, endDate = kept.join(days), kept.StartDate, kept.EndDate
			notes, outline = unique(append(notes, kept.Notes...)), kept.Outline
		}
		notes = append(notes, s.fares.Notes(model.Plan{Days: days})...)
		params := repository.SavePlanParams{
			PlanID: output.PlanID, TripID: solve.TripID, RequestID: solve.RequestID,
			StartDate: startDate, EndDate: endDate,
			People: instance.People, LodgingVND: instance.NightVND * int64(model.Plan{StartDate: startDate, EndDate: endDate}.DayCount()),
			Instance: instanceSnapshot(solve), Itinerary: days,
			Notes: notes, Output: encoded, SolveStatus: repository.SolveSolved, Outline: outline,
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

// fillPlaceInfo fills in the names and costs the member reads, from the stored places.
func fillPlaceInfo(days []model.PlanDay, byID map[string]repository.PlaceRow) {
	for dayIndex := range days {
		for itemIndex := range days[dayIndex].Items {
			item := &days[dayIndex].Items[itemIndex]
			place, ok := byID[item.PlaceID]
			if !ok {
				continue
			}
			item.PlaceName, item.Category, item.EstCostVND = place.Name, place.Category, place.CostVND
			item.HoursUnknown = place.HoursState == model.PlaceFactUnknown
			item.FeeUnknown = place.FeeState == model.PlaceFactUnknown
			item.HoursFrom = model.NewPlaceFact(place.HoursState, place.HoursSource, place.HoursCheckedOn)
			item.FeeFrom = model.NewPlaceFact(place.FeeState, place.FeeSource, place.FeeCheckedOn)
		}
	}
}

// leftOutPreferredNotes names each shortlisted place the solver left out of this plan;
// places dropped before the solve already have their note from the suggestion.
func leftOutPreferredNotes(preferredIDs []string, built solverInstance, days []model.PlanDay) []string {
	scheduled := map[string]bool{}
	for _, day := range days {
		for _, item := range day.Items {
			scheduled[item.PlaceID] = true
		}
	}
	notes := []string{}
	for _, id := range preferredIDs {
		if scheduled[id] {
			continue
		}
		for _, place := range built.Places {
			if place.ID == id {
				notes = append(notes, placeNotScheduledPrefix(place.Name)+" này.")
				break
			}
		}
	}
	return notes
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
	plan, err := s.plans.Get(ctx, planID, tripID)
	if err != nil {
		return model.Plan{}, err
	}
	plans := []model.Plan{plan}
	err = s.withServed(ctx, tripID, plans)
	return plans[0], err
}

func (s *planService) ListKept(ctx context.Context, tripID string) ([]model.Plan, error) {
	plans, err := s.plans.ListKept(ctx, tripID)
	if err != nil {
		return nil, err
	}
	return plans, s.withServed(ctx, tripID, plans)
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

func (s *planService) SaveChanged(ctx context.Context, base, changed model.Plan) (model.Plan, error) {
	solve, err := s.plans.Solve(ctx, base.ID)
	if err != nil {
		return model.Plan{}, err
	}
	copied := repository.SavePlanParams{
		PlanID: uuid.NewString(), TripID: base.TripID, Title: base.Title, StartDate: base.StartDate, EndDate: base.EndDate,
		People: base.People, LodgingVND: base.LodgingVND, Itinerary: changed.Days, Notes: changed.Notes, Output: solve.Output, Outline: base.Outline,
	}
	if outline := base.Outline; outline != nil {
		if over := changed.Cost() - outline.BudgetVND; over > 0 {
			copied.Notes = append(copied.Notes, changeWarning("Chi phí có thể vượt ngân sách "+model.FormatVND(over)+" đ"))
		}
		copied.Output = nil
		if err := s.plans.SaveCopy(ctx, copied); err != nil {
			return model.Plan{}, err
		}
		return s.plans.Get(ctx, copied.PlanID, base.TripID)
	}
	// A copy of a lịch trình adjusted during the trip has no instance, so nobody knows its budget.
	if snapshot := instanceSnapshot(solve); snapshot != nil {
		over, err := overBudget(snapshot, solve.Output, changed)
		if err != nil {
			return model.Plan{}, err
		}
		if over > 0 {
			copied.Notes = append(copied.Notes, changeWarning("Chi phí có thể vượt ngân sách "+model.FormatVND(over)+" đ"))
		}
		if copied.Instance, err = datesAndBudget(snapshot, copied.PlanID); err != nil {
			return model.Plan{}, err
		}
	}
	if err := s.plans.SaveCopy(ctx, copied); err != nil {
		return model.Plan{}, err
	}
	return s.plans.Get(ctx, copied.PlanID, base.TripID)
}

// overBudget is by how much a plan with other ways of travelling costs more than the nhóm wanted to spend: the money
// the solver counted, with the fares of today instead of its own.
func overBudget(snapshot, solved json.RawMessage, changed model.Plan) (int64, error) {
	instance, err := decodeInstance(snapshot)
	if err != nil {
		return 0, err
	}
	var output SolveOutput
	if err := json.Unmarshal(solved, &output); err != nil {
		return 0, fmt.Errorf("decode the solver output of a changed plan: %w", err)
	}
	places := func(days []model.PlanDay) (ids []string) {
		for _, stop := range allStops(model.Plan{Days: days}) {
			ids = append(ids, stop.PlaceID)
		}
		return ids
	}
	_, now := changed.Fares()
	for _, candidate := range output.Plans {
		days, err := timestamps(instance.StartDate, []SolvedPlan{candidate}, instance.Fares, instance.DayStartMinute)
		if err != nil {
			return 0, err
		}
		if instance.Kept != nil {
			days = instance.Kept.join(days)
		}
		if slices.Equal(places(days), places(changed.Days)) {
			_, before := model.Plan{Days: days}.Fares()
			return vndOf(candidate.Objective) - before + now - instance.BudgetVND, nil
		}
	}
	return 0, nil
}

// datesAndBudget is what a copy keeps of the instance: enough to check the next change, with each member's limits,
// without places and roads.
func datesAndBudget(snapshot json.RawMessage, planID string) (json.RawMessage, error) {
	var instance map[string]json.RawMessage
	if err := json.Unmarshal(snapshot, &instance); err != nil {
		return nil, fmt.Errorf("read the instance of a changed plan: %w", err)
	}
	id, err := json.Marshal(planID)
	if err != nil {
		return nil, fmt.Errorf("name the instance of a changed plan: %w", err)
	}
	return json.Marshal(map[string]json.RawMessage{"id": id, "schema": instance["schema"], "config": instance["config"], "party": instance["party"], "provenance": instance["provenance"]})
}

func (s *planService) Delete(ctx context.Context, in DeletePlanParams) (DeletePlanResult, error) {
	deleted, err := s.plans.Delete(ctx, repository.DeletePlanParams{
		PlanID: in.PlanID, TripID: in.TripID, UserID: in.UserID, CanModerate: in.CanModerate,
	})
	return DeletePlanResult{KeptBy: deleted.KeptBy, Title: deleted.Title}, err
}

// notFoundOutcome maps a not-found-in-time result once for every API replica and both routes.
// The solver's relaxations are options that produced a plan, never claimed as the cause.
func notFoundOutcome(output SolveOutput, fallback string) *model.SolverNotFoundInTime {
	detail := fallback
	if detail == "" {
		detail = model.NotFoundInTimeFallback
	}
	if options := relaxOptions(output.Relax); len(options) > 0 {
		detail = model.NotFoundInTimePrefix + ". Có thể thử " +
			strings.Join(options, " hoặc ") + "."
	}
	relax := output.Relax
	if relax == nil {
		relax = []model.PlanRelaxation{}
	}
	return &model.SolverNotFoundInTime{Detail: detail, Relax: relax}
}

// relaxOptions words each relaxation as an option that produced a plan, not a proven minimum.
func relaxOptions(relax []model.PlanRelaxation) []string {
	options := make([]string, 0, len(relax))
	for _, item := range relax {
		switch item.Field {
		case "budget_vnd":
			if item.To != nil {
				options = append(options, "với ngân sách "+model.FormatVND(*item.To)+" VND")
			}
		case "days":
			if item.To != nil {
				options = append(options, "với "+strconv.FormatInt(*item.To, 10)+" ngày")
			}
		case "must_visit":
			if item.Drop != "" {
				options = append(options, "bỏ địa điểm bắt buộc '"+item.Drop+"'")
			}
		case "max_leg_minutes":
			if item.To != nil {
				options = append(options, "với giới hạn quãng di chuyển "+
					strconv.FormatInt(*item.To, 10)+" phút")
			}
		}
	}
	return options
}

// infeasibleOutcome maps the worker's proof-backed no-plan diagnosis once for every API replica and both routes.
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
				outcome.Detail = "Có thể thử với ngân sách " + model.FormatVND(*relax.To) + " VND cho các địa điểm bắt buộc."
			}
		}
	case "time":
		outcome.Reason = "TIME_TOO_SHORT"
		outcome.Detail = "Thời gian chuyến đi không đủ cho các địa điểm bắt buộc."
		for _, relax := range output.Relax {
			if relax.Field == "days" && relax.To != nil {
				outcome.Detail = "Có thể thử với " + strconv.FormatInt(*relax.To, 10) + " ngày cho các địa điểm bắt buộc."
			}
		}
	case "must_visit":
		outcome.Reason = model.PlanReasonMustVisitUnschedulable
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

// vndOf turns the solver's money, in its money unit, into đồng.
func vndOf(objective SolvedObjective) int64 {
	if objective.MoneyUnitVND == 0 {
		return 0
	}
	return int64(math.Round(objective.Money * float64(objective.MoneyUnitVND)))
}

func uniqueIDs(request []string, members []model.PlanMember, mustVisit bool) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, id := range request {
		add(id)
	}
	for _, member := range members {
		ids := member.Preferred
		if mustVisit {
			ids = member.MustVisit
		}
		for _, id := range ids {
			add(id)
		}
	}
	return out
}

func placeNotScheduledPrefix(name string) string {
	return "Địa điểm đã chọn '" + name + "' không được xếp vào lịch trình"
}

func mustVisitAdvice(name string) string {
	return "có thể bỏ '" + name + "' khỏi các địa điểm bắt buộc"
}

func requiredPlaceInfeasible(name, reason string) *model.InfeasiblePlan {
	return &model.InfeasiblePlan{
		Reason: model.PlanReasonMustVisitUnschedulable,
		Detail: "Địa điểm bắt buộc '" + name + "' " + reason + "; " + mustVisitAdvice(name) + ".",
		Relax:  []model.PlanRelaxation{{Field: "must_visit", Drop: name}},
	}
}

func inOtherDestination(row repository.PlaceRow, destinationID string) bool {
	return row.DestinationID != "" && row.DestinationID != destinationID
}

// leaveOutElsewhere drops the declared places outside a điểm đến and says how many there were.
func leaveOutElsewhere(rows []repository.PlaceRow, members []model.PlanMember, destinationID string) int {
	outside, left := map[string]bool{}, map[string]bool{}
	for _, row := range rows {
		outside[row.PlaceID] = inOtherDestination(row, destinationID)
	}
	here := func(ids []string) []string {
		return slices.DeleteFunc(slices.Clone(ids), func(id string) bool {
			if outside[id] {
				left[id] = true
			}
			return outside[id]
		})
	}
	for index := range members {
		members[index].MustVisit, members[index].Preferred = here(members[index].MustVisit), here(members[index].Preferred)
	}
	return len(left)
}

const noRoadReason = "không có đường đi từ khách sạn bằng cách di chuyển của chuyến đi"

// reachablePlaces leaves out every place without a road from the hotel and back; a required one ends the suggestion.
func reachablePlaces(places []repository.PlaceRow, roads RoadTable, baseID string, modes []string, required []string) ([]repository.PlaceRow, map[string]bool, error) {
	if !slices.ContainsFunc(places, func(place repository.PlaceRow) bool { return !place.IsBase }) {
		return nil, nil, noFeasible("không còn địa điểm nào để xếp vào những ngày này")
	}
	noRoad := map[string]bool{}
	reachable := make([]repository.PlaceRow, 0, len(places))
	for _, place := range places {
		switch {
		case place.IsBase || roads.thereAndBack(baseID, place.PlaceID, modes):
			reachable = append(reachable, place)
		case slices.Contains(required, place.PlaceID):
			return nil, nil, requiredPlaceInfeasible(place.Name, noRoadReason)
		default:
			noRoad[place.PlaceID] = true
		}
	}
	if len(noRoad) == len(places)-1 {
		return nil, nil, noFeasible("chưa có đường đi từ khách sạn đến địa điểm nào bằng cách di chuyển của chuyến đi")
	}
	return reachable, noRoad, nil
}

func unavailableReason(row repository.PlaceRow) string {
	switch {
	case row.OperatingStatus == model.PlaceOperatingClosed:
		return "đã ngừng hoạt động"
	case row.HeldBack:
		return "đang được giữ lại để xác minh"
	default:
		return "không còn hoạt động"
	}
}

func (s *planService) suggestionNotes(destination model.Destination, rows []repository.PlaceRow,
	activeByID, lookupByID map[string]repository.PlaceRow, preferredIDs []string, noRoad map[string]bool,
	instance []byte, startDate time.Time, request model.PlanRequest, kept *KeptDays) ([]string, error) {
	notes, days := []string{}, request.Days
	var built solverInstance
	if err := json.Unmarshal(instance, &built); err != nil {
		return nil, fmt.Errorf("decode built instance for notes: %w", err)
	}
	builtIDs := make(map[string]bool, len(built.Places))
	for _, place := range built.Places {
		builtIDs[place.ID] = true
	}
	for _, id := range preferredIDs {
		if builtIDs[id] {
			continue
		}
		name := "địa điểm không xác định"
		reason := "không còn trong danh bạ địa điểm"
		if row, active := activeByID[id]; active {
			name = row.Name
			switch {
			case noRoad[id]:
				reason = noRoadReason
			case row.VisitMinutes <= 0:
				reason = "chưa có thời lượng tham quan"
			case !rowHasOpenWindow(row, startDate, days, s.config.Defaults):
				reason = "đóng cửa vào các ngày của chuyến đi"
			default:
				reason = "bị loại theo điều kiện của chuyến đi"
			}
		} else if found, ok := lookupByID[id]; ok {
			name = found.Name
			reason = unavailableReason(found)
		}
		notes = append(notes, placeNotScheduledPrefix(name)+": "+reason+".")
	}
	threshold := s.config.Defaults.MinPlacesPerDay
	if most := request.Limits.MaxStopsPerDay; most > 0 {
		threshold = min(threshold, most)
	}
	if threshold > 0 {
		pool := 0
		for _, row := range rows {
			if !row.IsBase && row.DestinationID == destination.ID && row.VisitMinutes > 0 && !noRoad[row.PlaceID] &&
				rowHasOpenWindow(row, startDate, days, s.config.Defaults) {
				pool++
			}
		}
		// A ngày nghỉ is meant to be nearly empty.
		ordinary := days
		for day := 1; kept != nil && day <= days; day++ {
			if kept.Outline.RestDay(kept.From + day - 1) {
				ordinary--
			}
		}
		needed := ordinary * threshold
		if pool < needed {
			source := "Điểm đến " + destination.Name
			if len(request.PlaceIDs) > 0 {
				source = "Danh sách địa điểm đã chọn"
			}
			notes = append(notes, fmt.Sprintf("%s chỉ có %d địa điểm phù hợp, ít hơn %d chỗ cho %d ngày; một số ngày có thể trống.",
				source, pool, needed, ordinary))
		}
	}
	return notes, nil
}

func rowHasOpenWindow(row repository.PlaceRow, startDate time.Time, days int, defaults InstanceDefaults) bool {
	for day := 1; day <= days; day++ {
		weekday := tripWeekday(startDate, day)
		if row.HoursState == model.PlaceFactUnknown {
			if max(defaults.UnknownHoursOpenMinute, defaults.DayStartMinute) <
				min(defaults.UnknownHoursCloseMinute, defaults.DayEndMinute) {
				return true
			}
			continue
		}
		for _, window := range row.WeekdayWindows[weekday] {
			if max(window.OpenMinute, defaults.DayStartMinute) < min(window.CloseMinute, defaults.DayEndMinute) {
				return true
			}
		}
	}
	return false
}

// resolveBase picks the trip's điểm đến and its hotel: a member's chosen hotel wins, else
// the one closest to the places the nhóm wants, else the destination's hotel.
func (s *planService) resolveBase(ctx context.Context, trip model.Trip, rows []repository.PlaceRow, hotelPlaceID string, wanted []string) (model.Destination, string, error) {
	var destination model.Destination
	var err error
	switch {
	case hotelPlaceID != "":
		hotel, ok := findBase(rows, hotelPlaceID)
		if !ok {
			return model.Destination{}, "", model.InvalidFields{"hotel_place_id": model.RuleInvalid}
		}
		destination, err = s.places.DestinationByID(ctx, hotel.DestinationID)
		if err != nil {
			return model.Destination{}, "", err
		}
		if trip.DestinationID != "" && trip.DestinationID != destination.ID {
			return model.Destination{}, "", model.InvalidFields{"hotel_place_id": model.RuleInvalid}
		}
		return destination, hotel.PlaceID, nil
	case trip.DestinationID != "":
		destination, err = s.places.DestinationByID(ctx, trip.DestinationID)
	default:
		destination, err = s.places.DestinationByName(ctx, s.config.Defaults.DefaultDestination)
	}
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return model.Destination{}, "", noFeasible("chuyến đi chưa có điểm đến hợp lệ")
		}
		return model.Destination{}, "", err
	}
	if destination.HotelPlaceID == "" {
		return model.Destination{}, "", noFeasible("điểm đến %s chưa có khách sạn", destination.Name)
	}
	if _, ok := findBase(rows, destination.HotelPlaceID); !ok {
		return model.Destination{}, "", noFeasible("khách sạn của điểm đến %s chưa sẵn sàng", destination.Name)
	}
	hotelID, err := s.closestHotel(ctx, destination, rows, wanted)
	return destination, hotelID, err
}

// closestHotel compares the hotels of a điểm đến by the way there and back to every wanted place, the fastest way each.
// The usual hotel stays when no other one is closer.
func (s *planService) closestHotel(ctx context.Context, destination model.Destination, rows []repository.PlaceRow, wanted []string) (string, error) {
	hotels, visits := []string{destination.HotelPlaceID}, map[string]bool{}
	for _, row := range rows {
		switch {
		case row.DestinationID != destination.ID:
		case row.IsBase && row.PlaceID != destination.HotelPlaceID:
			hotels = append(hotels, row.PlaceID)
		case !row.IsBase && slices.Contains(wanted, row.PlaceID):
			visits[row.PlaceID] = true
		}
	}
	if len(hotels) == 1 || len(visits) == 0 {
		return destination.HotelPlaceID, nil
	}
	roads, err := s.roads.Around(ctx, hotels)
	if err != nil {
		return "", err
	}
	fastest := map[[2]string]float64{}
	for key, leg := range roads.Legs {
		way := [2]string{key.From, key.To}
		if known, ok := fastest[way]; !ok || leg.Minutes < known {
			fastest[way] = leg.Minutes
		}
	}
	best, bestMissing, bestMinutes := "", 0, 0.0
	for _, hotel := range hotels {
		missing, minutes := 0, 0.0
		for place := range visits {
			there, goes := fastest[[2]string{hotel, place}]
			back, returns := fastest[[2]string{place, hotel}]
			if !goes || !returns {
				missing++
				continue
			}
			minutes += there + back
		}
		if best == "" || missing < bestMissing || (missing == bestMissing && minutes < bestMinutes) {
			best, bestMissing, bestMinutes = hotel, missing, minutes
		}
	}
	return best, nil
}

func findBase(rows []repository.PlaceRow, placeID string) (repository.PlaceRow, bool) {
	for _, row := range rows {
		if row.PlaceID == placeID && row.IsBase {
			return row, true
		}
	}
	return repository.PlaceRow{}, false
}

// pickCandidatePlaces keeps the base, every required place and every shortlisted/preferred
// place, fills part of the cap by the nhóm's preference score, then spreads the rest
// across categories so one category cannot take the whole pool.
func pickCandidatePlaces(places []Place, keep map[string]bool, scores map[string]float64, limit int, varietyShare float64) []Place {
	var base []Place
	pois := make([]Place, 0, len(places))
	for _, place := range places {
		if place.Kind == "base" {
			base = append(base, place)
			continue
		}
		pois = append(pois, place)
	}
	if limit <= 0 || len(pois) <= limit {
		return places
	}
	selected := make([]Place, 0, limit+len(base))
	selectedIDs := map[string]bool{}
	for _, place := range pois {
		if keep[place.PlaceID] {
			selected = append(selected, place)
			selectedIDs[place.PlaceID] = true
		}
	}
	rest := make([]Place, 0, len(pois))
	for _, place := range pois {
		if !selectedIDs[place.PlaceID] {
			rest = append(rest, place)
		}
	}
	sort.SliceStable(rest, func(i, j int) bool {
		if scores[rest[i].PlaceID] != scores[rest[j].PlaceID] {
			return scores[rest[i].PlaceID] > scores[rest[j].PlaceID]
		}
		if rest[i].Name != rest[j].Name {
			return rest[i].Name < rest[j].Name
		}
		return rest[i].PlaceID < rest[j].PlaceID
	})
	slots := max(0, limit-len(selected))
	pure := int(float64(slots) * (1 - varietyShare))
	pure = min(pure, slots)
	for _, place := range rest[:min(pure, len(rest))] {
		selected = append(selected, place)
		selectedIDs[place.PlaceID] = true
	}
	byCategory := map[string][]Place{}
	categories := []string{}
	for _, place := range rest {
		if selectedIDs[place.PlaceID] {
			continue
		}
		if _, seen := byCategory[place.Category]; !seen {
			categories = append(categories, place.Category)
		}
		byCategory[place.Category] = append(byCategory[place.Category], place)
	}
	sort.SliceStable(categories, func(i, j int) bool {
		first, second := byCategory[categories[i]][0], byCategory[categories[j]][0]
		if scores[first.PlaceID] != scores[second.PlaceID] {
			return scores[first.PlaceID] > scores[second.PlaceID]
		}
		return categories[i] < categories[j]
	})
	for len(selected) < limit {
		added := false
		for _, category := range categories {
			if len(selected) >= limit {
				break
			}
			queue := byCategory[category]
			for len(queue) > 0 && selectedIDs[queue[0].PlaceID] {
				queue = queue[1:]
			}
			byCategory[category] = queue
			if len(queue) == 0 {
				continue
			}
			selected = append(selected, queue[0])
			selectedIDs[queue[0].PlaceID] = true
			byCategory[category] = queue[1:]
			added = true
		}
		if !added {
			break
		}
	}
	sort.SliceStable(selected, func(i, j int) bool {
		if selected[i].Name != selected[j].Name {
			return selected[i].Name < selected[j].Name
		}
		return selected[i].PlaceID < selected[j].PlaceID
	})
	return append(base, selected...)
}

// placesFromRows turns repository rows into builder places; with METs it works out each
// place's kcal from its activities now, never storing the value.
func placesFromRows(rows []repository.PlaceRow, mets map[string]float64) ([]Place, error) {
	places := make([]Place, 0, len(rows))
	for _, row := range rows {
		place := Place{
			PlaceID: row.PlaceID, DestinationID: row.DestinationID, RefID: row.RefID, Name: row.Name, Category: row.Category,
			Kind: "poi", PlaceKind: row.Kind,
			Lat: row.Lat, Lon: row.Lon, CostVND: row.CostVND,
			VisitMinutes: row.VisitMinutes, FeeKind: row.FeeKind, FeeState: row.FeeState,
			HoursState: row.HoursState, Capacity: row.Capacity, OSMTags: row.OSMTagMap,
			HoursFrom: model.NewPlaceFact(row.HoursState, row.HoursSource, row.HoursCheckedOn),
			FeeFrom:   model.NewPlaceFact(row.FeeState, row.FeeSource, row.FeeCheckedOn),
		}
		if row.IsBase {
			place.Kind = "base"
		}
		for weekday := 0; weekday < model.DaysPerWeek; weekday++ {
			for _, window := range row.WeekdayWindows[weekday] {
				place.WeekdayWindows[weekday] = append(place.WeekdayWindows[weekday],
					Window{Open: window.OpenMinute, Close: window.CloseMinute})
			}
		}
		if mets != nil {
			fatigue, err := placeEnergy(row.Activities, mets)
			if err != nil {
				return nil, fmt.Errorf("place %s: %w", row.Name, err)
			}
			place.Fatigue = fatigue
		}
		places = append(places, place)
	}
	return places, nil
}

func placeEnergy(activities []repository.PlaceActivity, mets map[string]float64) (float64, error) {
	total := 0.0
	for _, activity := range activities {
		met, ok := mets[activity.Code]
		if !ok {
			return 0, fmt.Errorf("activity code %q is not in the Compendium table", activity.Code)
		}
		total += (met - 1) * model.BodyMassKG / minutesPerHour * float64(activity.Minutes)
	}
	return total, nil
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
