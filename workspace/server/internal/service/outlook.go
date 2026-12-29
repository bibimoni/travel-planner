package service

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// OutlookRules say which delay of a chặng matters.
type OutlookRules struct {
	// LateAfter is the delay worth a cảnh báo by itself; one of at most IgnoreDelay changes nothing.
	LateAfter   time.Duration
	IgnoreDelay time.Duration
	// OutdoorTag is the instance tag of the places for which the weather and the dark matter.
	OutdoorTag string
}

// LegAhead is a chặng of today that the nhóm has not started yet.
type LegAhead struct {
	Day int
	// Item is the stop it leads to, one past the last for the way back to the hotel.
	Item      int
	From, To  RoadPoint
	ToPlaceID string
	Mode      string
	Leave     time.Time
	// Minutes are the stored road time at that hour, until a live source knows better.
	Minutes float64
	Live    bool
}

func (s *adjustmentService) NextLeg(ctx context.Context, plan model.Plan, places []Place, now time.Time, lead time.Duration) (LegAhead, bool, error) {
	day := dayNumber(plan, DayOfPlan(plan, now))
	if len(day.Items) == 0 || day.Day == 0 {
		return LegAhead{}, false, nil
	}
	roads, err := s.roadsOf(ctx, plan)
	if err != nil {
		return LegAhead{}, false, err
	}
	ways := tripWays{places: places, roads: roads}
	for item := range len(day.Items) + 1 {
		from, to, leg, fromKnown, toKnown := s.legEnds(day, item, ways)
		if leg == nil || !fromKnown || !toKnown {
			continue
		}
		road, ok := s.config.Travel.road(roads, leg.Mode, from, to)
		if !ok {
			continue
		}
		leave := s.legLeaves(day, item, leg.Mode, road.Minutes)
		if leave.Before(now) {
			continue
		}
		return LegAhead{Day: day.Day, Item: item, From: RoadPoint{Lat: from.Lat, Lon: from.Lon}, To: RoadPoint{Lat: to.Lat, Lon: to.Lon},
			ToPlaceID: to.PlaceID, Mode: leg.Mode, Leave: leave, Minutes: s.config.Travel.travelMinutes(leg.Mode, road.Minutes, clockMinute(leave)),
		}, !leave.After(now.Add(lead)), nil
	}
	return LegAhead{}, false, nil
}

func (s *adjustmentService) Outlook(ctx context.Context, plan model.Plan, places []Place, required []string, number int, leg *LegAhead, now time.Time) ([]model.WarningProblem, error) {
	roads, err := s.roadsOf(ctx, plan)
	if err != nil {
		return nil, err
	}
	ways := tripWays{places: places, roads: roads}
	planned := dayNumber(plan, number)
	leg = s.legIn(planned, ways, leg)
	expected := s.expectedDay(planned, roads, leg, now)
	cause, source := "Theo thời gian đi đường ước tính", model.FromEstimate
	var slow *model.WarningLeg
	if leg != nil && leg.Live {
		cause, source = "Đường đang đông", model.FromTraffic
		asked := planned.Leg(leg.Item)
		slow = &asked
	}
	var problems []model.WarningProblem
	late := false
	for index, stop := range planned.Items {
		arrives := expected.Items[index]
		delay := arrives.ArriveAt.Sub(stop.ArriveAt)
		problem := stopProblem(stop, slices.Contains(required, stop.PlaceID))
		if delay > 0 {
			problem.Source, problem.Leg = source, slow
		}
		if stop.ArriveAt.After(now) {
			// The texts name planned times only: what the traffic source answered is not stored.
			closed := s.visitConflict(plan, arrives, places, time.Time{})
			switch {
			case closed != "" && delay <= 0:
				problem.Kind, problem.Text = model.WarnUnfit, closed
			case closed != "":
				problem.Kind, problem.Text = model.WarnUnfit, fmt.Sprintf("%s: có thể không kịp giờ mở cửa của %s", cause, stopLabel(stop))
			case s.intoTheDark(ways, stop, arrives):
				problem.Kind, problem.Text = model.WarnUnfit, fmt.Sprintf("%s: có thể còn ở %s khi trời đã tối", cause, stopLabel(stop))
			case delay > s.config.Outlook.LateAfter && (!late || problem.Urgent):
				problem.Kind, problem.Text = model.WarnLate,
					fmt.Sprintf("%s: có thể đến %s trễ hơn %d phút", cause, stopLabel(stop), int(s.config.Outlook.LateAfter.Minutes()))
				late = true
			}
			if problem.Kind != "" {
				problem.Key = problemKey(problem.Kind, stop)
				problems = append(problems, problem)
			}
		}
		transfer, missed := s.config.Travel.missedTransfer(plan, expected, index)
		if !missed || index < len(planned.Items)-1 || !transfer.DepartAt.After(now) {
			continue
		}
		problem.Kind, problem.Urgent, problem.Until = model.WarnBooking, true, *transfer.DepartAt
		problem.Source, problem.Leg = source, slow
		problem.Key = fmt.Sprintf("%s:%s:%d", model.WarnBooking, transfer.Name(), transfer.DepartAt.Unix())
		// The stop itself is over soon, but the booking can still be saved.
		problem.Text = fmt.Sprintf("%s: sau %s có thể không kịp chặng %s lúc %s", cause, stopLabel(stop), transfer.Name(),
			transfer.DepartAt.In(tripLocation).Format("15:04 ngày 02/01"))
		problems = append(problems, problem)
	}
	return problems, nil
}

// legIn finds the chặng of a day that takes the road of a delay, so that a change of the lịch trình is judged with it: the
// same way to the same place. Another destination or way of travelling has only its own road time.
//
// shortcut: another origin keeps the live minutes, ask the source again if the options offered turn out wrong.
func (s *adjustmentService) legIn(day model.PlanDay, ways tripWays, leg *LegAhead) *LegAhead {
	if leg == nil || leg.Day != day.Day {
		return nil
	}
	for item := range len(day.Items) + 1 {
		_, to, current, _, toKnown := s.legEnds(day, item, ways)
		if current == nil || !toKnown || to.PlaceID != leg.ToPlaceID ||
			s.config.Travel.roadMode(current.Mode) != s.config.Travel.roadMode(leg.Mode) {
			continue
		}
		carried := *leg
		carried.Item = item
		// Before the first stop the nhóm can still leave when they would have.
		if item > 0 {
			carried.Leave = day.Items[item-1].DepartAt
		}
		return &carried
	}
	return nil
}

// expectedDay moves the stops ahead that cannot be reached in time, each as long as planned.
func (s *adjustmentService) expectedDay(planned model.PlanDay, roads RoadTable, leg *LegAhead, now time.Time) model.PlanDay {
	expected := planned
	expected.Items = slices.Clone(planned.Items)
	for index := range expected.Items {
		stop := &expected.Items[index]
		if !stop.ArriveAt.After(now) {
			continue
		}
		var arrive time.Time
		switch {
		case leg != nil && leg.Item == index:
			arrive = leg.Leave.Add(minutesLong(leg.Minutes))
		case index > 0:
			arrive = s.reachExactly(roads, expected.Items[index-1], *stop)
		}
		if delay := arrive.Sub(stop.ArriveAt); delay > s.config.Outlook.IgnoreDelay {
			stop.ArriveAt, stop.DepartAt = arrive, stop.DepartAt.Add(delay)
		}
	}
	if leg != nil && leg.Item == len(planned.Items) && planned.Return != nil &&
		minutesLong(leg.Minutes-planned.Return.Minutes) > s.config.Outlook.IgnoreDelay {
		back := *planned.Return
		back.Minutes = leg.Minutes
		expected.Return = &back
	}
	return expected
}

// intoTheDark tells whether a visit outdoors that was planned by daylight now ends after sunset.
func (s *adjustmentService) intoTheDark(ways tripWays, planned, expected model.ItineraryItem) bool {
	place, ok := ways.place(planned.PlaceID)
	if !ok || !s.config.Travel.tagged(place, s.config.Outlook.OutdoorTag) {
		return false
	}
	_, sunset := sunTimes(planned.ArriveAt, planned.Lat, planned.Lon)
	return !planned.DepartAt.After(sunset) && expected.DepartAt.After(sunset)
}

// tagged tells whether the configured rules give a place this tag.
func (d InstanceDefaults) tagged(place Place, tag string) bool {
	return slices.Contains(derivePlaceTags(place, d.PlaceTagRules), tag)
}

func stopProblem(stop model.ItineraryItem, required bool) model.WarningProblem {
	return model.WarningProblem{Urgent: required, Day: stop.DayNo, Seq: stop.SeqNo, PlaceID: stop.PlaceID, ArriveAt: stop.ArriveAt, Until: stop.DepartAt}
}

func problemKey(kind model.WarningKind, stop model.ItineraryItem) string {
	return fmt.Sprintf("%s:%s:%s", kind, tripDay(stop.ArriveAt), stop.PlaceID)
}
