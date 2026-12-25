package service

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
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
	Alternatives(plan model.Plan, places []Place, day, seq int, now time.Time) (found []model.Alternative, conflicts []string, err error)
	// Alternative builds and checks one choice; model.ErrAdjustmentInvalid names what conflicts.
	Alternative(plan model.Plan, places []Place, choice model.AdjustmentChoice, now time.Time) (model.Alternative, error)
	// Refit drops the closed places, then the fewest stops that bring the cost per person under the budget;
	// conflicts say why there is nothing to drop or not enough.
	Refit(plan model.Plan, places []Place, needs RefitNeeds, now time.Time) (chosen model.Alternative, conflicts []string, err error)
	// Check judges changed against the lịch trình in force.
	Check(current, changed model.Plan, places []Place, now time.Time) error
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
}

type adjustmentService struct {
	adjustments repository.AdjustmentRepository
	config      AdjustmentConfig
}

func NewAdjustmentService(adjustments repository.AdjustmentRepository, config AdjustmentConfig) AdjustmentService {
	return &adjustmentService{adjustments: adjustments, config: config}
}

func revision(chosen model.Alternative) string {
	text := chosen.Plan.ID + "\x00" + chosen.Summary
	for _, stop := range allStops(chosen.Plan) {
		text += fmt.Sprintf("\x00%s %d %d", stop.PlaceID, stop.ArriveAt.Unix(), stop.DepartAt.Unix())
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

func (s *adjustmentService) Alternatives(plan model.Plan, places []Place, day, seq int, now time.Time) ([]model.Alternative, []string, error) {
	position, err := findStop(plan, day, seq)
	if err != nil {
		return nil, nil, err
	}
	stop := plan.Days[position.day].Items[position.item]
	if !stop.DepartAt.After(now) {
		return nil, []string{stopLabel(stop) + " đã qua"}, nil
	}
	choices := []model.AdjustmentChoice{{Kind: model.AdjustLater, Day: day, Seq: seq}, {Kind: model.AdjustDrop, Day: day, Seq: seq}}
	near := slices.DeleteFunc(slices.Clone(places), func(place Place) bool { return !s.mayReplace(stop, plan, place) })
	slices.SortStableFunc(near, func(a, b Place) int {
		return cmp.Compare(distanceKM(stop.Lat, stop.Lon, a.Lat, a.Lon), distanceKM(stop.Lat, stop.Lon, b.Lat, b.Lon))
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
		changed, conflict, err := s.build(plan, places, choice, now)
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

func (s *adjustmentService) Alternative(plan model.Plan, places []Place, choice model.AdjustmentChoice, now time.Time) (model.Alternative, error) {
	changed, conflict, err := s.build(plan, places, choice, now)
	if err == nil && conflict != "" {
		err = model.AdjustmentInvalid(conflict)
	}
	return changed, err
}

func (s *adjustmentService) Check(current, changed model.Plan, places []Place, now time.Time) error {
	if conflict := s.conflict(current, changed, places, now); conflict != "" {
		return model.AdjustmentInvalid(conflict)
	}
	return nil
}

func (s *adjustmentService) Refit(plan model.Plan, places []Place, needs RefitNeeds, now time.Time) (model.Alternative, []string, error) {
	changed := plan
	var dropped []model.ItineraryItem
	drop := func(stop model.ItineraryItem) {
		changed = without(changed, stop)
		dropped = append(dropped, stop)
	}
	// ahead are the stops that have not begun; the others have been paid for.
	ahead := func() []model.ItineraryItem {
		return slices.DeleteFunc(allStops(changed), func(stop model.ItineraryItem) bool { return !stop.ArriveAt.After(now) })
	}
	for _, stop := range ahead() {
		if !slices.ContainsFunc(places, func(place Place) bool { return place.PlaceID == stop.PlaceID }) {
			drop(stop)
		}
	}
	costWithout := func(stop model.ItineraryItem) int64 { return needs.Cost(without(changed, stop)) }
	// Dropping the stop that saves the most each time needs the fewest of them. The last one saves only what is still
	// needed, and is one nobody prefers if there is such a stop.
	for needs.Budget != nil && needs.Cost(changed) > *needs.Budget {
		current := needs.Cost(changed)
		candidates := slices.DeleteFunc(ahead(), func(stop model.ItineraryItem) bool {
			return slices.Contains(needs.Required, stop.PlaceID) || costWithout(stop) >= current
		})
		slices.SortStableFunc(candidates, func(a, b model.ItineraryItem) int { return cmp.Compare(costWithout(a), costWithout(b)) })
		if len(candidates) == 0 {
			return model.Alternative{}, []string{"Chi phí mỗi người vẫn cao hơn ngân sách đã khai, dù đã bỏ mọi điểm có thể bỏ"}, nil
		}
		best := candidates[0]
		for _, stop := range candidates {
			if costWithout(stop) <= *needs.Budget && (!slices.Contains(needs.Preferred, stop.PlaceID) || slices.Contains(needs.Preferred, best.PlaceID)) {
				best = stop
			}
		}
		drop(best)
	}
	if len(dropped) == 0 {
		return model.Alternative{}, []string{"Không có điểm nào cần bỏ: chi phí mỗi người nằm trong ngân sách đã khai và các địa điểm vẫn hoạt động"}, nil
	}
	slices.SortFunc(dropped, func(a, b model.ItineraryItem) int { return a.ArriveAt.Compare(b.ArriveAt) })
	chosen := model.Alternative{AdjustmentChoice: model.AdjustmentChoice{Kind: model.AdjustRefit, Day: dropped[0].DayNo, Seq: dropped[0].SeqNo}, Plan: changed}
	labels := make([]string, 0, len(dropped))
	for _, stop := range dropped {
		labels = append(labels, stopLabel(stop))
		chosen.Changes = append(chosen.Changes, model.AdjustmentChange{Kind: model.AdjustDrop, Text: "Bỏ " + stopLabel(stop)})
	}
	chosen.Summary = "Bỏ " + strings.Join(labels, ", ")
	s.finish(&chosen)
	if conflict := s.conflict(plan, chosen.Plan, places, now); conflict != "" {
		return model.Alternative{}, []string{conflict}, nil
	}
	return chosen, nil, nil
}

// without is a copy of the lịch trình that skips one stop; the others keep their numbers until finish.
func without(plan model.Plan, dropped model.ItineraryItem) model.Plan {
	plan.Days = slices.Clone(plan.Days)
	for i, day := range plan.Days {
		plan.Days[i].Items = slices.DeleteFunc(slices.Clone(day.Items), func(stop model.ItineraryItem) bool {
			return stop.DayNo == dropped.DayNo && stop.SeqNo == dropped.SeqNo
		})
	}
	return plan
}

// finish numbers the stops of a changed lịch trình again and adds up its cost. Its days must be its own.
func (s *adjustmentService) finish(chosen *model.Alternative) {
	chosen.Plan.TotalCostVND = 0
	for _, day := range chosen.Plan.Days {
		for i := range day.Items {
			day.Items[i].SeqNo = i + 1
			chosen.Plan.TotalCostVND += day.Items[i].EstCostVND
		}
	}
	chosen.Revision = revision(*chosen)
}

// mayReplace tells whether a place is near enough to a stop and not yet in the lịch trình.
func (s *adjustmentService) mayReplace(stop model.ItineraryItem, plan model.Plan, place Place) bool {
	return place.Kind != "base" && distanceKM(stop.Lat, stop.Lon, place.Lat, place.Lon)*1000 <= float64(s.config.ReplaceRadiusM) &&
		!slices.ContainsFunc(allStops(plan), func(visited model.ItineraryItem) bool { return visited.PlaceID == place.PlaceID })
}

// build makes the changed lịch trình of one choice; conflict says why it cannot work.
func (s *adjustmentService) build(plan model.Plan, places []Place, choice model.AdjustmentChoice, now time.Time) (chosen model.Alternative, conflict string, err error) {
	position, err := findStop(plan, choice.Day, choice.Seq)
	if err != nil {
		return chosen, "", err
	}
	chosen = model.Alternative{AdjustmentChoice: choice, Plan: plan}
	chosen.Plan.Days = slices.Clone(plan.Days)
	before := plan.Days[position.day].Items
	stops, stop := slices.Clone(before), before[position.item]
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
			if i > position.item && s.tooLate(stops[i-1], stops[i], arrive) {
				arrive = s.reach(stops[i-1], stops[i])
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
		}
		if position.item > 0 {
			replaced.ArriveAt = latest(replaced.ArriveAt, s.reach(stops[position.item-1], replaced))
		}
		replaced.ArriveAt = whenOpen(place, replaced.ArriveAt.In(tripLocation))
		replaced.DepartAt = replaced.ArriveAt.Add(time.Duration(place.VisitMinutes) * time.Minute)
		stops[position.item] = replaced
		chosen.Summary = fmt.Sprintf("Thay %s bằng %s (%s)", stopLabel(stop), place.Name, clock(replaced.ArriveAt))
		change(choice.Kind, chosen.Summary)
		move(position.item+1, 0)
		if moved := len(chosen.Changes) - 1; moved > 0 {
			chosen.Summary += fmt.Sprintf(", lùi %d điểm sau đó", moved)
		}
	default:
		return chosen, "", model.InvalidFields{"kind": model.RuleNotAllowed}
	}
	chosen.Plan.Days[position.day].Items = stops
	s.finish(&chosen)
	return chosen, s.conflict(plan, chosen.Plan, places, now), nil
}

// conflict is the one check of UC-08-0003 and UC-08-0004: what makes changed impossible at this moment, or "".
func (s *adjustmentService) conflict(current, changed model.Plan, places []Place, now time.Time) string {
	before, after := allStops(current), allStops(changed)
	indexIn := func(stops []model.ItineraryItem, stop model.ItineraryItem) int {
		return slices.IndexFunc(stops, func(other model.ItineraryItem) bool {
			return other.PlaceID == stop.PlaceID && other.ArriveAt.Equal(stop.ArriveAt) && other.DepartAt.Equal(stop.DepartAt)
		})
	}
	for _, stop := range before {
		if !stop.DepartAt.After(now) && indexIn(after, stop) < 0 {
			return stopLabel(stop) + " đã qua"
		}
	}
	for i, stop := range after {
		kept := indexIn(before, stop)
		if kept < 0 {
			if conflict := visitConflict(changed, stop, places, now); conflict != "" {
				return conflict
			}
		}
		if i == 0 || (kept > 0 && indexIn(before, after[i-1]) == kept-1) {
			continue
		}
		previous := after[i-1]
		if stop.ArriveAt.Before(previous.DepartAt) {
			return fmt.Sprintf("%s trùng giờ với %s", stopLabel(stop), stopLabel(previous))
		}
		if previous.DayNo == stop.DayNo && s.tooLate(previous, stop, stop.ArriveAt) {
			return fmt.Sprintf("Không kịp đi từ %s đến %s", stopLabel(previous), stopLabel(stop))
		}
	}
	return ""
}

// visitConflict judges one new or moved stop by itself.
func visitConflict(plan model.Plan, stop model.ItineraryItem, places []Place, now time.Time) string {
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
	if slices.ContainsFunc(places[index].Windows, func(window Window) bool {
		begin := latest(arrive, midnight.Add(time.Duration(window.Open)*time.Minute))
		return !begin.Add(visit).After(stop.DepartAt) && !stop.DepartAt.After(midnight.Add(time.Duration(window.Close)*time.Minute))
	}) {
		return ""
	}
	return fmt.Sprintf("%s không mở cửa từ %s đến %s", stop.PlaceName, clock(arrive), clock(stop.DepartAt))
}

// whenOpen moves an arrival to the first opening that still leaves time for the whole visit.
func whenOpen(place Place, arrive time.Time) time.Time {
	from, best := minuteOfDay(arrive), math.Inf(1)
	for _, window := range place.Windows {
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

// reachExactly is when someone leaving one stop on time gets to the next.
func (s *adjustmentService) reachExactly(from, to model.ItineraryItem) time.Time {
	minutes := s.config.Travel.travelMinutes(distanceKM(from.Lat, from.Lon, to.Lat, to.Lon), minuteOfDay(from.DepartAt.In(tripLocation)))
	return from.DepartAt.Add(time.Duration(minutes * float64(time.Minute)))
}

// tooLate allows a second: stored times are whole ones, so a leg the solver planned exactly may look short.
func (s *adjustmentService) tooLate(from, to model.ItineraryItem, arrive time.Time) bool {
	return s.reachExactly(from, to).After(arrive.Add(time.Second))
}

// reach is reachExactly on the next whole minute, for a time people will read.
func (s *adjustmentService) reach(from, to model.ItineraryItem) time.Time {
	return s.reachExactly(from, to).Add(time.Minute - 1).Truncate(time.Minute)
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

func findStop(plan model.Plan, day, seq int) (stopPosition, error) {
	for d := range plan.Days {
		for i, stop := range plan.Days[d].Items {
			if stop.DayNo == day && stop.SeqNo == seq {
				return stopPosition{day: d, item: i}, nil
			}
		}
	}
	return stopPosition{}, model.InvalidFields{"seq": model.RuleInvalid}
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
