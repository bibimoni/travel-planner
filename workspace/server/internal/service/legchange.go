package service

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

const (
	hotelName = "khách sạn"
	// noDestinationReason answers for a lịch trình none of whose places names its điểm đến.
	noDestinationReason = "Các địa điểm trong lịch trình chưa có điểm đến nên không biết giá đi lại"
	// warnedMinutes keeps the rounding of stored times out of the warnings about the hours of a day.
	warnedMinutes = 1.0
	// changeWarningPrefix starts every note about a change by hand, so that the next change can replace them.
	changeWarningPrefix = "Lưu ý sau khi đổi: "
)

func changeWarning(text string) string { return changeWarningPrefix + text + "." }

// warningDay reads a note about a change by hand: the day it is about, or 0 for one about the whole trip.
func warningDay(note string) (day int, ok bool) {
	rest, ok := strings.CutPrefix(note, changeWarningPrefix)
	if ok {
		_, _ = fmt.Sscanf(rest, "Ngày %d", &day)
	}
	return day, ok
}

// dayNotes are the notes about changes by hand of one day; they stay as long as that day does.
func dayNotes(notes []string, number int) []string {
	return slices.DeleteFunc(slices.Clone(notes), func(note string) bool {
		day, ok := warningDay(note)
		return !ok || day != number
	})
}

// legChange names the change of the chặng ending at a stop, or at the hotel after the last one; refused says why it cannot
// be travelled by this mode.
func (s *adjustmentService) legChange(day model.PlanDay, item int, mode string, ways tripWays, now time.Time) (summary, refused string) {
	from, to, current, fromKnown, toKnown := s.legEnds(day, item, ways)
	name := fmt.Sprintf("%s → %s", from.Name, to.Name)
	_, priced := ways.fares[mode]
	switch {
	case len(ways.fares) == 0:
		return "", noDestinationReason
	case !priced:
		return "", "Chưa có bảng giá " + cmp.Or(model.TravelName(mode), mode) + " ở điểm đến này"
	case current != nil && current.Mode == mode:
		return "", "Chặng " + name + " đã " + travelBy(mode)
	case item < len(day.Items) && day.Items[item].ArriveAt.Before(now), item == len(day.Items) && day.Items[item-1].DepartAt.Before(now):
		return "", "Chặng " + name + " đã qua"
	case !fromKnown || !toKnown:
		return "", "Lịch trình này chưa ghi khách sạn nên không tính lại được chặng " + name
	}
	road, ok := s.config.Travel.road(ways.roads, mode, from, to)
	if !ok {
		return "", "Chặng " + name + " không có đường để " + travelBy(mode)
	}
	if leave := s.legLeaves(day, item, mode, road.Minutes); leave.Before(now) {
		return "", "Chặng " + name + " " + travelBy(mode) + " phải đi từ " + clock(leave) + ", đã quá giờ"
	}
	return "Chặng " + name + " " + travelBy(mode), ""
}

func travelBy(mode string) string {
	if mode == model.TravelWalk {
		return model.TravelName(mode)
	}
	return "đi bằng " + model.TravelName(mode)
}

// legEnds are the two places of a chặng and how it is travelled now. A lịch trình from before the ways were stored
// does not know its hotel.
func (s *adjustmentService) legEnds(day model.PlanDay, item int, ways tripWays) (from, to Place, current *model.TravelLeg, fromKnown, toKnown bool) {
	hotel := func(id string) (Place, bool) {
		place, ok := ways.place(id)
		place.Name = hotelName
		return place, ok
	}
	if item == 0 {
		from, fromKnown = hotel(day.StartBase)
	} else {
		from, fromKnown = stopPlace(day.Items[item-1]), true
	}
	if item == len(day.Items) {
		to, toKnown = hotel(day.EndBase)
		return from, to, day.Return, fromKnown, toKnown
	}
	return from, stopPlace(day.Items[item]), day.Items[item].Travel, fromKnown, true
}

// legLeaves is when the nhóm starts a chặng: as they leave the stop before, or in time for the first stop of the day.
func (s *adjustmentService) legLeaves(day model.PlanDay, item int, mode string, roadMinutes float64) time.Time {
	if item > 0 {
		return day.Items[item-1].DepartAt
	}
	arrive := day.Items[0].ArriveAt
	early := clockMinute(arrive) - roadMinutes
	return arrive.Add(-minutesLong(s.config.Travel.travelMinutes(mode, roadMinutes, max(early, 0))))
}

func minutesLong(minutes float64) time.Duration { return time.Duration(minutes * float64(time.Minute)) }

// legsOf finds the chặng of a day by everything that decides its minutes and fare.
func (s *adjustmentService) legsOf(day model.PlanDay, ways tripWays) map[string]*model.TravelLeg {
	legs := map[string]*model.TravelLeg{}
	for item := range len(day.Items) + 1 {
		if _, _, leg, _, _ := s.legEnds(day, item, ways); leg != nil && len(day.Items) > 0 {
			legs[s.legKey(day, item, ways)] = leg
		}
	}
	return legs
}

func (s *adjustmentService) legKey(day model.PlanDay, item int, ways tripWays) string {
	from, to, leg, _, _ := s.legEnds(day, item, ways)
	at := day.Items[max(item-1, 0)].DepartAt
	if item == 0 {
		at = day.Items[0].ArriveAt
	}
	return fmt.Sprint(from.PlaceID, to.PlaceID, leg.Mode, at.Unix())
}

// hotelConflicts names each changed chặng from or to the hotel that nobody can go or work out.
func (s *adjustmentService) hotelConflicts(current, changed model.Plan, ways tripWays) (found []string) {
	for _, day := range changed.Days {
		index := slices.IndexFunc(current.Days, func(before model.PlanDay) bool { return before.Day == day.Day })
		if index < 0 || len(day.Items) == 0 || len(current.Days[index].Items) == 0 {
			continue
		}
		before := current.Days[index]
		unchanged := s.legsOf(before, ways)
		for _, end := range []struct{ item, stop, stopBefore int }{{0, 0, 0}, {len(day.Items), len(day.Items) - 1, len(before.Items) - 1}} {
			from, to, leg, fromKnown, toKnown := s.legEnds(day, end.item, ways)
			if leg == nil || unchanged[s.legKey(day, end.item, ways)] != nil {
				continue
			}
			if !fromKnown || !toKnown {
				// The same way at another time is as long as it was.
				if day.Items[end.stop].PlaceID != before.Items[end.stopBefore].PlaceID {
					found = append(found, fmt.Sprintf("Không tính được chặng %s → %s vì không còn dữ liệu khách sạn", from.Name, to.Name))
				}
			} else if _, ok := s.config.Travel.road(ways.roads, leg.Mode, from, to); !ok {
				found = append(found, fmt.Sprintf("Không có đường đi từ %s đến %s", from.Name, to.Name))
			}
		}
	}
	return found
}

// travelAgain works out every chặng that changed with the day: its minutes at the hour it now leaves, and its fare.
func (s *adjustmentService) travelAgain(before model.PlanDay, day *model.PlanDay, ways tripWays) {
	unchanged := s.legsOf(before, ways)
	if len(day.Items) == 0 {
		day.Return = nil
		return
	}
	for item := range len(day.Items) + 1 {
		from, to, leg, fromKnown, toKnown := s.legEnds(*day, item, ways)
		// A lịch trình from before the ways were stored keeps having none.
		if leg == nil || !fromKnown || !toKnown {
			continue
		}
		worked := *leg
		if same, ok := unchanged[s.legKey(*day, item, ways)]; ok {
			worked = *same
		} else if road, ok := s.config.Travel.road(ways.roads, leg.Mode, from, to); ok {
			leaves := s.legLeaves(*day, item, leg.Mode, road.Minutes)
			worked.KM, worked.Minutes = road.KM, s.config.Travel.travelMinutes(leg.Mode, road.Minutes, clockMinute(leaves))
			if fare, ok := ways.fares[leg.Mode]; ok {
				worked.FareLowVND, worked.FareHighVND = fare.cost(worked.KM, worked.Minutes, leaves)
			}
		}
		if item == len(day.Items) {
			day.Return = &worked
		} else {
			day.Items[item].Travel = &worked
		}
	}
}

// dayWarnings tell when a day starts at the hotel earlier, or ends there later, than the days of a phương án do.
func (s *adjustmentService) dayWarnings(day model.PlanDay) (warnings []string) {
	if len(day.Items) == 0 {
		return nil
	}
	if first := day.Items[0]; first.Travel != nil {
		if leave := first.ArriveAt.Add(-minutesLong(first.Travel.Minutes)); clockMinute(leave) < float64(s.config.Travel.DayStartMinute)-warnedMinutes {
			warnings = append(warnings, fmt.Sprintf("Ngày %d phải rời khách sạn lúc %s", day.Day, clock(leave)))
		}
	}
	if day.Return != nil {
		last := day.Items[len(day.Items)-1].DepartAt
		if clockMinute(last)+day.Return.Minutes > float64(s.config.Travel.DayEndMinute)+warnedMinutes {
			warnings = append(warnings, fmt.Sprintf("Ngày %d về đến khách sạn lúc %s", day.Day, clock(last.Add(minutesLong(day.Return.Minutes)))))
		}
	}
	return warnings
}

// energyWarnings tell that a change makes a day too tiring. A day that was already so stays quiet, unless an earlier
// change warned about it: that note is replaced by this one.
func (s *adjustmentService) energyWarnings(plan model.Plan, before, after model.PlanDay, energy DayEnergy) []string {
	over := s.config.Travel.overLimit(after, energy)
	start := fmt.Sprintf("Ngày %d quá sức", after.Day)
	warned := slices.ContainsFunc(plan.Notes, func(note string) bool { return strings.HasPrefix(note, changeWarningPrefix+start) })
	if over == 0 || !warned && over <= s.config.Travel.overLimit(before, energy) {
		return nil
	}
	return []string{fmt.Sprintf("%s với %d người trong nhóm", start, over)}
}

// vehicleWarnings follow each own vehicle from the hotel and tell once where it stands when it is needed elsewhere, or
// when the last day ends.
func vehicleWarnings(days []model.PlanDay) (warnings []string) {
	at, warned := map[string]string{}, map[string]bool{}
	warn := func(mode, text string) {
		if !warned[mode] {
			warned[mode] = true
			warnings = append(warnings, text)
		}
	}
	drive := func(leg *model.TravelLeg, from, to string) {
		if leg == nil || !model.OwnVehicle(leg.Mode) {
			return
		}
		if place := cmp.Or(at[leg.Mode], hotelName); place != from {
			warn(leg.Mode, fmt.Sprintf("Không đi được chặng %s → %s bằng %s vì xe đang ở %s", from, to, model.TravelName(leg.Mode), place))
			return
		}
		at[leg.Mode] = to
	}
	for _, day := range days {
		from := hotelName
		for _, stop := range day.Items {
			drive(stop.Travel, from, stop.PlaceName)
			from = stop.PlaceName
		}
		drive(day.Return, from, hotelName)
	}
	for _, mode := range []string{model.TravelOwnMotorbike, model.TravelOwnCar} {
		if place := cmp.Or(at[mode], hotelName); place != hotelName {
			warn(mode, fmt.Sprintf("Cuối chuyến %s đang ở %s, chưa về khách sạn", model.TravelName(mode), place))
		}
	}
	return warnings
}
