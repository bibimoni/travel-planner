package service

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// AdjustmentService owns ĐỀ XUẤT ĐIỀU CHỈNH: the checked ways to change a lịch trình, and what members sent.
//
// Every way passes one check, also when it is sent and when it is applied. It judges only what the change touches: a
// place elsewhere in the lịch trình that closed must not stop the nhóm from repairing its day step by step.
type AdjustmentService interface {
	// Alternatives lists what can be done with one stop, or why nothing can.
	Alternatives(ctx context.Context, plan model.Plan, places []Place, day, seq int, now time.Time) (found []model.Alternative, conflicts []string, err error)
	// Ways lists the other ways to travel to one stop, or back to the hotel for one past the last stop.
	Ways(ctx context.Context, plan model.Plan, places []Place, day, seq int, now time.Time) (found []model.Alternative, conflicts []string, err error)
	// Alternative builds and checks one choice; model.ErrAdjustmentInvalid names what conflicts.
	Alternative(ctx context.Context, plan model.Plan, places []Place, choice model.AdjustmentChoice, now time.Time) (model.Alternative, error)
	// Retravel changes one chặng of a phương án nobody follows yet: what no longer fits becomes a warning, and only a
	// way that does not exist is refused.
	Retravel(ctx context.Context, plan model.Plan, places []Place, choice model.AdjustmentChoice) (model.Alternative, error)
	// Rest is what is still ahead of a running lịch trình at this moment; from and to narrow it, 0 leaves an end open.
	Rest(plan model.Plan, from, to int, now time.Time) (PlanPart, error)
	// Skip takes a điểm đến that is still ahead out of the lịch trình; options are the possible answers about its days.
	Skip(plan model.Plan, places []Place, destinationID, freeDays string, now time.Time) (part PlanPart, options []SkipOption, err error)
	// Replan builds and checks the đề xuất for a rest that was solved again.
	Replan(ctx context.Context, current, solved model.Plan, part PlanPart, limits model.PlanLimits, places []Place, now time.Time) (model.Alternative, error)
	// Refit drops the closed places, then the fewest stops that bring the cost per person under the budget;
	// conflicts say why there is nothing to drop or not enough.
	Refit(ctx context.Context, plan model.Plan, places []Place, needs RefitNeeds, now time.Time) (chosen model.Alternative, conflicts []string, err error)
	// Check judges changed against the lịch trình in force.
	Check(ctx context.Context, current, changed model.Plan, places []Place, now time.Time) error
	// NextLeg is the chặng of today that starts next, and whether it does within lead.
	NextLeg(ctx context.Context, plan model.Plan, places []Place, now time.Time, lead time.Duration) (LegAhead, bool, error)
	// Outlook is what may no longer work on one day of the lịch trình in force, when each chặng takes the stored road
	// time and leg, if any, takes its own. required are the places that must not be missed.
	Outlook(ctx context.Context, plan model.Plan, places []Place, required []string, day int, leg *LegAhead, now time.Time) ([]model.WarningProblem, error)
	// Create stores an alternative as pending while plan is still the lịch trình in force.
	Create(ctx context.Context, plan model.Plan, authorID, reason, note string, chosen model.Alternative) (model.Adjustment, error)
	Get(ctx context.Context, id, tripID string) (model.Adjustment, error)
	// List returns every pending proposal and the latest others, newest first, each with the day that changes.
	List(ctx context.Context, tripID string) ([]model.Adjustment, error)
	// Replaced lists the lịch trình that applied proposals took the place of, oldest first.
	Replaced(ctx context.Context, tripID string) ([]model.Plan, error)
	MarkPosted(ctx context.Context, id string) error
	Apply(ctx context.Context, id, tripID, userID string) (model.Adjustment, error)
}

// RefitNeeds is what the members there are now need of the lịch trình.
type RefitNeeds struct {
	// Budget is the lowest one declared, nil when nobody did. Required places are never dropped, Preferred ones only
	// when no other stop is enough.
	Budget    *int64
	Required  []string
	Preferred []string
	// Cost is what a lịch trình costs each of them.
	Cost func(plan model.Plan) int64
}

type AdjustmentConfig struct {
	// Travel holds the speeds the solver uses.
	Travel          InstanceDefaults
	LaterBy         time.Duration
	ReplaceRadiusM  int
	MaxAlternatives int
	// MaxPending bounds what one member has waiting, and Recent what List returns besides the pending ones.
	MaxPending int
	Recent     int
	// ReplanLead is how long after now a new rest of the trip changes nothing yet.
	ReplanLead time.Duration
	Outlook    OutlookRules
}

// tripWays is what one change is worked out from.
type tripWays struct {
	places []Place
	roads  RoadTable
	fares  map[string]Fare
	energy DayEnergy
}

// energyOf is the part of the plan service a change by hand needs.
type energyOf interface {
	DayEnergy(ctx context.Context, plan model.Plan) (DayEnergy, error)
}

type adjustmentService struct {
	adjustments repository.AdjustmentRepository
	roads       RoadService
	fares       FareService
	energy      energyOf
	config      AdjustmentConfig
}

func NewAdjustmentService(adjustments repository.AdjustmentRepository, roads RoadService, fares FareService, energy energyOf,
	config AdjustmentConfig) AdjustmentService {
	return &adjustmentService{adjustments: adjustments, roads: roads, fares: fares, energy: energy, config: config}
}

func revision(chosen model.Alternative) string {
	text := chosen.Plan.ID + "\x00" + chosen.Summary
	for _, stop := range allStops(chosen.Plan) {
		text += fmt.Sprintf("\x00%s %d %d", stop.PlaceID, stop.ArriveAt.Unix(), stop.DepartAt.Unix())
	}
	for _, leg := range allLegs(chosen.Plan) {
		text += fmt.Sprintf("\x00%s %d", leg.Mode, leg.FareHighVND)
	}
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:8])
}

// NewAdjustmentNote validates the private note of a proposal.
func NewAdjustmentNote(raw string) (string, error) {
	note := strings.TrimSpace(raw)
	if utf8.RuneCountInString(note) > model.MaxAdjustmentNoteLen {
		return "", model.InvalidFields{"note": model.RuleTooLong}
	}
	return note, nil
}

func (s *adjustmentService) Alternatives(ctx context.Context, plan model.Plan, places []Place, day, seq int, now time.Time) ([]model.Alternative, []string, error) {
	position, err := findStop(plan, model.AdjustmentChoice{Day: day, Seq: seq})
	if err != nil {
		return nil, nil, err
	}
	stop := plan.Days[position.day].Items[position.item]
	if !stop.DepartAt.After(now) {
		return nil, []string{stopLabel(stop) + " đã qua"}, nil
	}
	ways, err := s.waysOf(ctx, plan, places, day)
	if err != nil {
		return nil, nil, err
	}
	choices := []model.AdjustmentChoice{{Kind: model.AdjustLater, Day: day, Seq: seq}, {Kind: model.AdjustDrop, Day: day, Seq: seq}}
	near := slices.DeleteFunc(slices.Clone(places), func(place Place) bool { return !s.mayReplace(stop, plan, place) })
	slices.SortStableFunc(near, func(a, b Place) int {
		return cmp.Compare(model.DistanceKM(stop.Lat, stop.Lon, a.Lat, a.Lon), model.DistanceKM(stop.Lat, stop.Lon, b.Lat, b.Lon))
	})
	for _, place := range near {
		choices = append(choices, model.AdjustmentChoice{Kind: model.AdjustReplace, Day: day, Seq: seq, PlaceID: place.PlaceID})
	}
	var found []model.Alternative
	var conflicts []string
	for _, choice := range choices {
		if len(found) == s.config.MaxAlternatives {
			break
		}
		changed, conflict, err := s.judged(plan, ways, choice, now)
		if err != nil {
			return nil, nil, err
		}
		if conflict == "" {
			found = append(found, changed)
		} else if choice.Kind != model.AdjustReplace {
			conflicts = append(conflicts, conflict)
		}
	}
	if len(found) > 0 {
		return found, nil, nil
	}
	return nil, append(conflicts, fmt.Sprintf("Không có địa điểm nào trong vòng %d m thay được %s", s.config.ReplaceRadiusM, stop.PlaceName)), nil
}

func (s *adjustmentService) Ways(ctx context.Context, plan model.Plan, places []Place, day, seq int, now time.Time) (found []model.Alternative, conflicts []string, err error) {
	ways, err := s.waysOf(ctx, plan, places, day)
	if err != nil {
		return nil, nil, err
	}
	if len(ways.fares) == 0 {
		return nil, []string{noDestinationReason}, nil
	}
	used := map[string]bool{}
	for _, leg := range allLegs(plan) {
		used[leg.Mode] = true
	}
	for _, mode := range slices.Sorted(maps.Keys(ways.fares)) {
		// An own vehicle the nhóm did not bring is no way to travel.
		if model.OwnVehicle(mode) && !used[mode] {
			continue
		}
		changed, conflict, err := s.judged(plan, ways, model.AdjustmentChoice{Kind: model.AdjustTravel, Day: day, Seq: seq, Mode: mode}, now)
		switch {
		case err != nil:
			return nil, nil, err
		case conflict == "":
			found = append(found, changed)
		case !slices.Contains(conflicts, conflict):
			conflicts = append(conflicts, conflict)
		}
	}
	if len(found) > 0 {
		conflicts = nil
	}
	return found, conflicts, nil
}

func (s *adjustmentService) Retravel(ctx context.Context, plan model.Plan, places []Place, choice model.AdjustmentChoice) (model.Alternative, error) {
	ways, err := s.waysOf(ctx, plan, places, choice.Day)
	if err != nil {
		return model.Alternative{}, err
	}
	// Nobody follows this phương án yet, so nothing in it is past.
	var never time.Time
	choice.Kind = model.AdjustTravel
	chosen, refused, err := s.build(plan, ways, choice, never)
	if err != nil {
		return model.Alternative{}, err
	}
	if refused != "" {
		return model.Alternative{}, model.AdjustmentInvalid(refused)
	}
	for _, conflict := range s.conflicts(plan, chosen.Plan, ways, never) {
		chosen.Plan.Notes = append(chosen.Plan.Notes, changeWarning(fmt.Sprintf("Ngày %d: %s", choice.Day, conflict)))
	}
	return chosen, nil
}

func (s *adjustmentService) Alternative(ctx context.Context, plan model.Plan, places []Place, choice model.AdjustmentChoice, now time.Time) (model.Alternative, error) {
	ways, err := s.waysOf(ctx, plan, places, choice.Day)
	if err != nil {
		return model.Alternative{}, err
	}
	changed, conflict, err := s.judged(plan, ways, choice, now)
	if err == nil && conflict != "" {
		err = model.AdjustmentInvalid(conflict)
	}
	return changed, err
}

func (s *adjustmentService) Check(ctx context.Context, current, changed model.Plan, places []Place, now time.Time) error {
	roads, err := s.roadsOf(ctx, changed)
	if err != nil {
		return err
	}
	if conflicts := s.conflicts(current, changed, tripWays{places: places, roads: roads}, now); len(conflicts) > 0 {
		return model.AdjustmentInvalid(conflicts[0])
	}
	if late := s.leavesTooLate(current, changed, now); late != "" {
		return model.AdjustmentInvalid(late)
	}
	return nil
}

func (s *adjustmentService) roadsOf(ctx context.Context, plan model.Plan) (RoadTable, error) {
	var visited []string
	for _, stop := range allStops(plan) {
		visited = append(visited, stop.PlaceID)
	}
	return s.roads.Around(ctx, visited)
}

// waysOf has the fares of the điểm đến the day is in.
func (s *adjustmentService) waysOf(ctx context.Context, plan model.Plan, places []Place, day int) (tripWays, error) {
	roads, err := s.roadsOf(ctx, plan)
	if err != nil {
		return tripWays{}, err
	}
	ways := tripWays{places: places, roads: roads}
	if ways.energy, err = s.energy.DayEnergy(ctx, plan); err != nil {
		return tripWays{}, err
	}
	for _, stop := range append(slices.Clone(dayNumber(plan, day).Items), allStops(plan)...) {
		if place, ok := ways.place(stop.PlaceID); ok && place.DestinationID != "" {
			ways.fares, err = s.fares.For(ctx, place.DestinationID, plan.People)
			return ways, err
		}
	}
	return ways, nil
}

func (w tripWays) place(id string) (Place, bool) {
	index := slices.IndexFunc(w.places, func(place Place) bool { return place.PlaceID == id })
	if index < 0 {
		return Place{}, false
	}
	return w.places[index], true
}

func (s *adjustmentService) Refit(ctx context.Context, plan model.Plan, places []Place, needs RefitNeeds, now time.Time) (model.Alternative, []string, error) {
	ways := make(map[int]tripWays, len(plan.Days))
	for _, day := range plan.Days {
		found, err := s.waysOf(ctx, plan, places, day.Day)
		if err != nil {
			return model.Alternative{}, nil, err
		}
		ways[day.Day] = found
	}
	changed := plan
	var dropped []model.ItineraryItem
	without := func(stop model.ItineraryItem) (model.Plan, error) {
		built, _, err := s.build(changed, ways[stop.DayNo], model.AdjustmentChoice{Kind: model.AdjustDrop, Day: stop.DayNo, Seq: stop.SeqNo}, now)
		return built.Plan, err
	}
	// ahead are the stops that have not begun; the others have been paid for.
	ahead := func() []model.ItineraryItem {
		return slices.DeleteFunc(allStops(changed), func(stop model.ItineraryItem) bool { return !stop.ArriveAt.After(now) })
	}
	for {
		stops := ahead()
		closed := slices.IndexFunc(stops, func(stop model.ItineraryItem) bool {
			return !slices.ContainsFunc(places, func(place Place) bool { return place.PlaceID == stop.PlaceID })
		})
		if closed < 0 {
			break
		}
		next, err := without(stops[closed])
		if err != nil {
			return model.Alternative{}, nil, err
		}
		changed, dropped = next, append(dropped, stops[closed])
	}
	// Dropping the stop that saves the most each time needs the fewest of them. The last one saves only what is still
	// needed, and is one nobody prefers if there is such a stop.
	type candidate struct {
		stop model.ItineraryItem
		plan model.Plan
		cost int64
	}
	for needs.Budget != nil && needs.Cost(changed) > *needs.Budget {
		var candidates []candidate
		for _, stop := range ahead() {
			if slices.Contains(needs.Required, stop.PlaceID) {
				continue
			}
			next, err := without(stop)
			if err != nil {
				return model.Alternative{}, nil, err
			}
			if cost := needs.Cost(next); cost < needs.Cost(changed) {
				candidates = append(candidates, candidate{stop: stop, plan: next, cost: cost})
			}
		}
		if len(candidates) == 0 {
			return model.Alternative{}, []string{"Chi phí mỗi người vẫn cao hơn ngân sách đã khai, dù đã bỏ mọi điểm có thể bỏ"}, nil
		}
		slices.SortStableFunc(candidates, func(a, b candidate) int { return cmp.Compare(a.cost, b.cost) })
		best := candidates[0]
		for _, other := range candidates {
			if other.cost <= *needs.Budget && (!slices.Contains(needs.Preferred, other.stop.PlaceID) || slices.Contains(needs.Preferred, best.stop.PlaceID)) {
				best = other
			}
		}
		changed, dropped = best.plan, append(dropped, best.stop)
	}
	if len(dropped) == 0 {
		return model.Alternative{}, []string{"Không có điểm nào cần bỏ: chi phí mỗi người nằm trong ngân sách đã khai và các địa điểm vẫn hoạt động"}, nil
	}
	slices.SortFunc(dropped, func(a, b model.ItineraryItem) int { return a.ArriveAt.Compare(b.ArriveAt) })
	first := dropped[0]
	for _, stop := range dayNumber(plan, first.DayNo).Items {
		// Its number moved if a stop before it was dropped first.
		if stop.PlaceID == first.PlaceID && stop.ArriveAt.Equal(first.ArriveAt) {
			first.SeqNo = stop.SeqNo
		}
	}
	chosen := model.Alternative{AdjustmentChoice: model.AdjustmentChoice{Kind: model.AdjustRefit, Day: first.DayNo, Seq: first.SeqNo}, Plan: changed}
	var labels, warnings []string
	for index, stop := range dropped {
		labels = append(labels, stopLabel(stop))
		chosen.Changes = append(chosen.Changes, model.AdjustmentChange{Kind: model.AdjustDrop, Text: "Bỏ " + stopLabel(stop)})
		if index == 0 || dropped[index-1].DayNo != stop.DayNo {
			after := dayNumber(changed, stop.DayNo)
			warnings = append(warnings, s.dayWarnings(after)...)
			warnings = append(warnings, s.energyWarnings(plan, dayNumber(plan, stop.DayNo), after, ways[stop.DayNo].energy)...)
		}
	}
	for _, warning := range append(warnings, vehicleWarnings(changed.Days)...) {
		chosen.Changes = append(chosen.Changes, model.AdjustmentChange{Kind: model.AdjustWarning, Text: warning})
	}
	chosen.Summary = "Bỏ " + strings.Join(labels, ", ")
	chosen.Revision = revision(chosen)
	if conflicts := s.conflicts(plan, changed, ways[first.DayNo], now); len(conflicts) > 0 {
		return model.Alternative{}, conflicts[:1], nil
	}
	return chosen, nil, nil
}

// mayReplace tells whether a place is near enough to a stop and not yet in the lịch trình.
func (s *adjustmentService) mayReplace(stop model.ItineraryItem, plan model.Plan, place Place) bool {
	return place.Kind != "base" && place.VisitMinutes > 0 &&
		model.DistanceKM(stop.Lat, stop.Lon, place.Lat, place.Lon)*1000 <= float64(s.config.ReplaceRadiusM) &&
		!slices.ContainsFunc(allStops(plan), func(visited model.ItineraryItem) bool { return visited.PlaceID == place.PlaceID })
}

// judged builds one choice and checks it; conflict says why it cannot work.
func (s *adjustmentService) judged(plan model.Plan, ways tripWays, choice model.AdjustmentChoice, now time.Time) (chosen model.Alternative, conflict string, err error) {
	chosen, conflict, err = s.build(plan, ways, choice, now)
	if err == nil && conflict == "" {
		if found := s.conflicts(plan, chosen.Plan, ways, now); len(found) > 0 {
			conflict = found[0]
		}
	}
	return chosen, conflict, err
}

// build makes the changed lịch trình of one choice; refused says why there is none.
func (s *adjustmentService) build(plan model.Plan, ways tripWays, choice model.AdjustmentChoice, now time.Time) (chosen model.Alternative, refused string, err error) {
	places, roads := ways.places, ways.roads
	position, err := findStop(plan, choice)
	if err != nil {
		return chosen, "", err
	}
	chosen = model.Alternative{AdjustmentChoice: choice, Plan: plan}
	chosen.Plan.Days = slices.Clone(plan.Days)
	before := plan.Days[position.day].Items
	stops := slices.Clone(before)
	var stop model.ItineraryItem
	if position.item < len(before) {
		stop = before[position.item]
	}
	back := plan.Days[position.day].Return
	// settled is the last stop whose time the change itself decides; those after it wait for the one before.
	settled := position.item
	// ahead is the first multiple of the configured delay that is not yet past.
	ahead := func(from time.Time) time.Time {
		for from.Before(now) {
			from = from.Add(s.config.LaterBy)
		}
		return from
	}
	change := func(kind model.AdjustmentKind, text string) {
		chosen.Changes = append(chosen.Changes, model.AdjustmentChange{Kind: kind, Text: text})
	}
	// move shifts the stops from one position on, and further where the stop before leaves too late to walk there.
	move := func(from int, shift time.Duration) {
		for i := from; i < len(stops); i++ {
			arrive := before[i].ArriveAt.Add(shift)
			if i > settled && i > 0 && s.tooLate(roads, stops[i-1], stops[i], arrive) {
				arrive = s.reach(roads, stops[i-1], stops[i])
			}
			if arrive.Equal(before[i].ArriveAt) {
				return
			}
			stops[i].ArriveAt, stops[i].DepartAt = arrive, arrive.Add(before[i].DepartAt.Sub(before[i].ArriveAt))
			change(model.AdjustLater, fmt.Sprintf("%s: %s → %s", stops[i].PlaceName, clock(before[i].ArriveAt), clock(arrive)))
		}
	}
	switch choice.Kind {
	case model.AdjustLater:
		shift := ahead(stop.ArriveAt.Add(s.config.LaterBy)).Sub(stop.ArriveAt)
		move(position.item, shift)
		chosen.Summary = fmt.Sprintf("Lùi %d điểm từ %s thêm %d phút", len(stops)-position.item, stopLabel(stop), int(shift.Minutes()))
	case model.AdjustDrop:
		stops = slices.Delete(stops, position.item, position.item+1)
		chosen.Summary = "Bỏ " + stopLabel(stop)
		change(choice.Kind, chosen.Summary)
	case model.AdjustReplace:
		index := slices.IndexFunc(places, func(place Place) bool { return place.PlaceID == choice.PlaceID })
		if index < 0 || !s.mayReplace(stop, plan, places[index]) {
			return chosen, "địa điểm thay thế không còn phù hợp", nil
		}
		place := places[index]
		replaced := model.ItineraryItem{
			DayNo: stop.DayNo, PlaceID: place.PlaceID, PlaceName: place.Name, Category: place.Category,
			Lat: place.Lat, Lon: place.Lon, EstCostVND: place.CostVND, ArriveAt: ahead(stop.ArriveAt),
			HoursUnknown: place.HoursState == model.PlaceFactUnknown,
			FeeUnknown:   place.FeeState == model.PlaceFactUnknown,
			HoursFrom:    place.HoursFrom,
			FeeFrom:      place.FeeFrom,
			Travel:       stop.Travel,
		}
		if position.item > 0 {
			replaced.ArriveAt = latest(replaced.ArriveAt, s.reach(roads, stops[position.item-1], replaced))
		}
		replaced.ArriveAt = whenOpen(place, replaced.ArriveAt.In(tripLocation), s.config.Travel)
		replaced.DepartAt = replaced.ArriveAt.Add(time.Duration(place.VisitMinutes) * time.Minute)
		stops[position.item] = replaced
		chosen.Plan.Notes = withoutPlaceNote(chosen.Plan.Notes, place.Name)
		chosen.Summary = fmt.Sprintf("Thay %s bằng %s (%s)", stopLabel(stop), place.Name, clock(replaced.ArriveAt))
		change(choice.Kind, chosen.Summary)
		move(position.item+1, 0)
		if moved := len(chosen.Changes) - 1; moved > 0 {
			chosen.Summary += fmt.Sprintf(", lùi %d điểm sau đó", moved)
		}
	case model.AdjustTravel:
		chosen.Summary, refused = s.legChange(plan.Days[position.day], position.item, choice.Mode, ways, now)
		if refused != "" {
			return chosen, refused, nil
		}
		if position.item == len(stops) {
			back = &model.TravelLeg{Mode: choice.Mode}
		} else {
			stops[position.item].Travel = &model.TravelLeg{Mode: choice.Mode}
			settled--
			move(position.item, 0)
		}
	default:
		return chosen, "", model.InvalidFields{"kind": model.RuleNotAllowed}
	}
	for i := range stops {
		stops[i].SeqNo = i + 1
	}
	changed := &chosen.Plan.Days[position.day]
	changed.Items, changed.Return = stops, back
	s.travelAgain(plan.Days[position.day], changed, ways)
	// Another first stop may be farther from the hotel than the nhóm still has time for.
	if choice.Kind == model.AdjustReplace && position.item == 0 {
		if late := hadToLeave(stops[0], now); late != "" {
			return chosen, late, nil
		}
	}
	if choice.Kind == model.AdjustTravel {
		leg := changed.Return
		if position.item < len(stops) {
			leg = stops[position.item].Travel
		}
		chosen.Changes = slices.Insert(chosen.Changes, 0, model.AdjustmentChange{Kind: choice.Kind, Text: chosen.Summary + ": " + leg.Text()})
	}
	// The changed day is judged again, and so is what is about the whole trip; the other days are as they were.
	chosen.Plan.Notes = slices.DeleteFunc(slices.Clone(chosen.Plan.Notes), func(note string) bool {
		day, ok := warningDay(note)
		return ok && (day == 0 || day == changed.Day)
	})
	warnings := append(s.dayWarnings(*changed), s.energyWarnings(plan, plan.Days[position.day], *changed, ways.energy)...)
	for _, warning := range append(warnings, vehicleWarnings(chosen.Plan.Days)...) {
		change(model.AdjustWarning, warning)
		chosen.Plan.Notes = append(chosen.Plan.Notes, changeWarning(warning))
	}
	for _, note := range s.fares.Notes(chosen.Plan) {
		if !slices.Contains(chosen.Plan.Notes, note) {
			chosen.Plan.Notes = append(chosen.Plan.Notes, note)
		}
	}
	chosen.Plan.TotalCostVND = chosen.Plan.Cost()
	chosen.Revision = revision(chosen)
	return chosen, "", nil
}

// conflicts is the one check of UC-08-0003 and UC-08-0004: what makes changed impossible at this moment.
func (s *adjustmentService) conflicts(current, changed model.Plan, ways tripWays, now time.Time) (found []string) {
	before, after := allStops(current), allStops(changed)
	indexIn := func(stops []model.ItineraryItem, stop model.ItineraryItem) int {
		return slices.IndexFunc(stops, func(other model.ItineraryItem) bool {
			return other.PlaceID == stop.PlaceID && other.ArriveAt.Equal(stop.ArriveAt) && other.DepartAt.Equal(stop.DepartAt)
		})
	}
	for _, stop := range before {
		if !stop.DepartAt.After(now) && indexIn(after, stop) < 0 {
			found = append(found, stopLabel(stop)+" đã qua")
		}
	}
	for i, stop := range after {
		kept := indexIn(before, stop)
		if kept < 0 {
			if conflict := s.visitConflict(changed, stop, ways.places, now); conflict != "" {
				found = append(found, conflict)
			}
		}
		if i == 0 || (kept > 0 && indexIn(before, after[i-1]) == kept-1) {
			continue
		}
		previous := after[i-1]
		_, road := s.config.Travel.road(ways.roads, s.modeTo(stop), stopPlace(previous), stopPlace(stop))
		switch {
		case stop.ArriveAt.Before(previous.DepartAt):
			found = append(found, fmt.Sprintf("%s trùng giờ với %s", stopLabel(stop), stopLabel(previous)))
		case previous.DayNo != stop.DayNo:
		case !road:
			found = append(found, fmt.Sprintf("Không có đường đi từ %s đến %s", stopLabel(previous), stopLabel(stop)))
		case s.tooLate(ways.roads, previous, stop, stop.ArriveAt):
			found = append(found, fmt.Sprintf("Không kịp đi từ %s đến %s", stopLabel(previous), stopLabel(stop)))
		}
	}
	for _, day := range changed.Days {
		same := reflect.DeepEqual(day, dayNumber(current, day.Day))
		for index := range day.Items {
			missed := s.config.Travel.transferWindow(changed, day, index)
			// A day that stays the same may still not fit the transfers of a changed khung.
			if missed != "" && (!same || s.config.Travel.transferWindow(current, day, index) == "") {
				found = append(found, missed)
			}
		}
	}
	for _, ticket := range newlyDropped(current, changed) {
		if ticket.Booked() && !ticket.DepartAt.After(now) {
			found = append(found, ticket.Name()+" đã khởi hành")
		}
	}
	return append(found, s.hotelConflicts(current, changed, ways)...)
}

// visitConflict judges one new or moved stop by itself.
func (s *adjustmentService) visitConflict(plan model.Plan, stop model.ItineraryItem, places []Place, now time.Time) string {
	index := slices.IndexFunc(places, func(place Place) bool { return place.PlaceID == stop.PlaceID })
	arrive := stop.ArriveAt.In(tripLocation)
	switch {
	case index < 0:
		return stop.PlaceName + " đã ngừng hoạt động"
	case arrive.Before(now):
		return stopLabel(stop) + " đã quá giờ"
	case arrive.Format(time.DateOnly) != plan.StartDate.AddDate(0, 0, stop.DayNo-1).Format(time.DateOnly):
		return stop.PlaceName + " bị đẩy sang ngày khác"
	}
	midnight := time.Date(arrive.Year(), arrive.Month(), arrive.Day(), 0, 0, 0, 0, tripLocation)
	visit := min(time.Duration(places[index].VisitMinutes)*time.Minute, stop.DepartAt.Sub(arrive))
	// As for the solver, one may arrive early and wait, but the whole visit is between opening and closing.
	if slices.ContainsFunc(placeWindowsOn(places[index], model.WeekdayIndex(int(arrive.Weekday())), s.config.Travel), func(window Window) bool {
		begin := latest(arrive, midnight.Add(time.Duration(window.Open)*time.Minute))
		return !begin.Add(visit).After(stop.DepartAt) && !stop.DepartAt.After(midnight.Add(time.Duration(window.Close)*time.Minute))
	}) {
		return ""
	}
	return fmt.Sprintf("%s không mở cửa từ %s đến %s", stop.PlaceName, clock(arrive), clock(stop.DepartAt))
}

// placeWindowsOn is the place's opening windows on one weekday; unknown hours use the
// configured daytime window, as the solver does.
func placeWindowsOn(place Place, weekday int, defaults InstanceDefaults) []Window {
	if place.HoursState == model.PlaceFactUnknown {
		return []Window{{Open: defaults.UnknownHoursOpenMinute, Close: defaults.UnknownHoursCloseMinute}}
	}
	if weekday < 0 || weekday >= model.DaysPerWeek {
		return nil
	}
	return place.WeekdayWindows[weekday]
}

// whenOpen moves an arrival to the first opening that still leaves time for the whole visit.
func whenOpen(place Place, arrive time.Time, defaults InstanceDefaults) time.Time {
	from, best := minuteOfDay(arrive), math.Inf(1)
	for _, window := range placeWindowsOn(place, model.WeekdayIndex(int(arrive.Weekday())), defaults) {
		start := max(from, float64(window.Open))
		if start+float64(place.VisitMinutes) <= float64(window.Close) {
			best = min(best, start)
		}
	}
	if math.IsInf(best, 1) {
		return arrive
	}
	return arrive.Add(time.Duration((best - from) * float64(time.Minute)))
}

// modeTo is how the nhóm gets to a stop; a lịch trình from before the ways were stored is walked.
func (s *adjustmentService) modeTo(stop model.ItineraryItem) string {
	if stop.Travel == nil {
		return s.config.Travel.TravelMode
	}
	return stop.Travel.Mode
}

func stopPlace(stop model.ItineraryItem) Place {
	return Place{PlaceID: stop.PlaceID, Name: stop.PlaceName, Lat: stop.Lat, Lon: stop.Lon}
}

// reachExactly is when someone leaving one stop on time gets to the next; conflict refuses a chặng without a road.
func (s *adjustmentService) reachExactly(roads RoadTable, from, to model.ItineraryItem) time.Time {
	mode := s.modeTo(to)
	road, _ := s.config.Travel.road(roads, mode, stopPlace(from), stopPlace(to))
	minutes := s.config.Travel.travelMinutes(mode, road.Minutes, clockMinute(from.DepartAt))
	return from.DepartAt.Add(time.Duration(minutes * float64(time.Minute)))
}

// roundedAway is how much too short a leg the solver planned exactly may look: a second because stored times are whole
// ones, and the second a required stop of a new rest is shorter for the solver.
const roundedAway = 2 * time.Second

func (s *adjustmentService) tooLate(roads RoadTable, from, to model.ItineraryItem, arrive time.Time) bool {
	return s.reachExactly(roads, from, to).After(arrive.Add(roundedAway))
}

// reach is reachExactly on the next whole minute, for a time people will read.
func (s *adjustmentService) reach(roads RoadTable, from, to model.ItineraryItem) time.Time {
	return s.reachExactly(roads, from, to).Add(time.Minute - 1).Truncate(time.Minute)
}

func latest(a, b time.Time) time.Time {
	if a.Before(b) {
		return b
	}
	return a
}

func minuteOfDay(at time.Time) float64 {
	return float64(at.Hour()*60+at.Minute()) + float64(at.Second())/60
}

type stopPosition struct{ day, item int }

// findStop finds the stop of a choice; the chặng back to the hotel is one past the last stop.
func findStop(plan model.Plan, choice model.AdjustmentChoice) (stopPosition, error) {
	for d, day := range plan.Days {
		for i, stop := range day.Items {
			if stop.DayNo == choice.Day && stop.SeqNo == choice.Seq {
				return stopPosition{day: d, item: i}, nil
			}
		}
		if last := len(day.Items); choice.Kind == model.AdjustTravel && last > 0 && day.Day == choice.Day && choice.Seq == last+1 {
			return stopPosition{day: d, item: last}, nil
		}
	}
	return stopPosition{}, model.InvalidFields{"seq": model.RuleInvalid}
}

func withoutPlaceNote(notes []string, name string) []string {
	prefix := placeNotScheduledPrefix(name)
	kept := make([]string, 0, len(notes))
	for _, note := range notes {
		if strings.HasPrefix(note, prefix) {
			continue
		}
		kept = append(kept, note)
	}
	return kept
}

func allStops(plan model.Plan) (stops []model.ItineraryItem) {
	for _, day := range plan.Days {
		stops = append(stops, day.Items...)
	}
	return stops
}

// AheadStops are the stops an adjustment may still change: not left yet at this moment.
func AheadStops(plan model.Plan, now time.Time) []model.ItineraryItem {
	return slices.DeleteFunc(allStops(plan), func(stop model.ItineraryItem) bool { return !stop.DepartAt.After(now) })
}

// clock and stopLabel write times the way members read them, on the trip's clock.
func clock(at time.Time) string { return at.In(tripLocation).Format("15:04") }

func stopLabel(stop model.ItineraryItem) string {
	return stop.PlaceName + " (" + stop.ArriveAt.In(tripLocation).Format("15:04 ngày 02/01") + ")"
}

func (s *adjustmentService) Create(ctx context.Context, plan model.Plan, authorID, reason, note string, chosen model.Alternative) (model.Adjustment, error) {
	chosen.Plan.ID = uuid.NewString()
	return s.adjustments.Create(ctx, repository.CreateAdjustmentParams{
		TripID: plan.TripID, AuthorID: authorID, BasePlanID: plan.ID, Reason: reason, Note: note,
		Summary: chosen.Summary, Changes: chosen.Changes, Day: chosen.Day, Plan: chosen.Plan,
		MaxPending: s.config.MaxPending,
	})
}

func (s *adjustmentService) Get(ctx context.Context, id, tripID string) (model.Adjustment, error) {
	if _, err := uuid.Parse(id); err != nil {
		return model.Adjustment{}, model.InvalidFields{"adjustment_id": model.RuleFormat}
	}
	return s.adjustments.Get(ctx, id, tripID)
}

func (s *adjustmentService) List(ctx context.Context, tripID string) ([]model.Adjustment, error) {
	return s.adjustments.List(ctx, tripID, s.config.Recent)
}

func (s *adjustmentService) Replaced(ctx context.Context, tripID string) ([]model.Plan, error) {
	return s.adjustments.Replaced(ctx, tripID)
}

func (s *adjustmentService) MarkPosted(ctx context.Context, id string) error {
	return s.adjustments.MarkPosted(ctx, id)
}

func (s *adjustmentService) Apply(ctx context.Context, id, tripID, userID string) (model.Adjustment, error) {
	return s.adjustments.Apply(ctx, id, tripID, userID)
}
