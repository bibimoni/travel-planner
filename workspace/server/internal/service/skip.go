package service

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// What a nhóm can do with the days of a điểm đến it skips.
const (
	FreeDaysStay   = "stay_longer"
	FreeDaysGoOn   = "go_on_early"
	FreeDaysGoHome = "go_home"
)

// FreeDayChoices are every answer about the free days, in the order a form shows them.
func FreeDayChoices() []string { return []string{FreeDaysStay, FreeDaysGoOn, FreeDaysGoHome} }

// SkippedStay is the điểm đến a changed khung no longer has. Dates and transfers moved with it, so nothing that is
// planned again keeps its old time.
type SkippedStay struct {
	Destination string `json:"destination"`
	// Text says what happens with the free days.
	Text string `json:"text"`
	// MaxStops is the most stops of a day when places are scarce; 0 leaves it to the nhóm.
	MaxStops int `json:"max_stops,omitempty"`
}

// SkipOption is one answer that is possible for this khung, in words.
type SkipOption struct{ Value, Text string }

// Skip cuts a điểm đến out of a running lịch trình: the part it returns has the changed khung and the days to plan again,
// none when From is after To. Without freeDays the part covers every day an answer could touch.
func (s *adjustmentService) Skip(plan model.Plan, places []Place, destinationID, freeDays string, now time.Time) (PlanPart, []SkipOption, error) {
	stay := -1
	for index := 0; plan.Outline != nil && stay < 0 && index < len(plan.Outline.Stays); index++ {
		// The second half of a long stay is no arrival of its own.
		half := index > 0 && plan.Outline.Transfers[index-1].None()
		if plan.Outline.Stays[index].DestinationID == destinationID && !half && s.stayAhead(*plan.Outline, index, now) {
			stay = index
		}
	}
	if stay < 0 {
		return PlanPart{}, nil, model.ErrStayNotAhead
	}
	var options []SkipOption
	reasons := []string{}
	chosen, found := PlanPart{}, false
	for _, choice := range FreeDayChoices() {
		part, refused := s.config.Travel.withoutStay(plan, stay, choice)
		if choice == freeDays || (freeDays == "" && choice == FreeDaysGoHome) {
			chosen, found = part, refused == "" || freeDays == ""
		}
		if refused == "" {
			options = append(options, SkipOption{Value: choice, Text: part.Rest.Skip.Text})
		} else {
			reasons = append(reasons, refused)
		}
	}
	if len(options) == 0 || !found {
		return PlanPart{}, options, model.AdjustmentInvalid(strings.Join(slices.Compact(reasons), "; "))
	}
	if freeDays == FreeDaysStay || freeDays == FreeDaysGoOn {
		chosen = s.config.Travel.withEnoughPlaces(chosen, places, now)
	}
	return chosen, options, nil
}

// withEnoughPlaces plans the whole longer stay again, from tomorrow on, when the days that would keep their stops leave
// too few places for the free days. A limit of stops then spreads the places, so that no day ends up empty.
func (d InstanceDefaults) withEnoughPlaces(part PlanPart, places []Place, now time.Time) PlanPart {
	outline := part.Plan.Outline
	stay := outline.StayOn(part.From)
	left := func() (count int) {
		for _, place := range places {
			if place.Kind != "base" && place.VisitMinutes > 0 && place.DestinationID == outline.Stays[stay].DestinationID &&
				!slices.ContainsFunc(allStops(part.Plan), func(stop model.ItineraryItem) bool {
					return stop.PlaceID == place.PlaceID && (stop.DayNo < part.From || stop.DayNo > part.To)
				}) {
				count++
			}
		}
		return count
	}
	least := max(d.MinPlacesPerDay, 1)
	if left() >= least*(part.To-part.From+1) {
		return part
	}
	first, last := outline.Range(stay)
	part.From = min(part.From, max(first, outline.DayOn(now.In(tripLocation))+1))
	part.To = max(part.To, last)
	days := part.To - part.From + 1
	part.Rest.Skip.MaxStops = max((left()+days-1)/days, 1)
	return part
}

// stayAhead tells whether the nhóm has not left for a stay yet and there is still time to plan and to apply.
func (s *adjustmentService) stayAhead(outline model.Outline, stay int, now time.Time) bool {
	first, _ := outline.Range(stay)
	leaves := dayMidnight(outline.StartDate, first).Add(time.Duration(s.config.Travel.DayStartMinute) * time.Minute)
	if stay > 0 {
		if into := outline.Transfers[stay-1]; into.Booked() && into.DepartAt.Before(leaves) {
			leaves = *into.DepartAt
		}
	}
	return now.Add(s.config.ReplanLead).Before(leaves)
}

// withoutStay changes the khung for one answer; refused says why that answer is not possible.
func (d InstanceDefaults) withoutStay(plan model.Plan, stay int, freeDays string) (part PlanPart, refused string) {
	outline := plan.Outline.Clone()
	gone, free := outline.Stays[stay], outline.Stays[stay].Days
	first, _ := outline.Range(stay)
	last := stay
	for last < len(outline.Transfers) && outline.Transfers[last].None() {
		last++
		free += outline.Stays[last].Days
	}
	before, after, removed := stay-1, stay, last-stay+1
	outline.Stays = slices.Delete(outline.Stays, stay, last+1)
	shift, to := 0, first+free-1
	skip := &SkippedStay{Destination: gone.Destination}
	refuse := func(format string, args ...any) {
		if refused == "" {
			refused = fmt.Sprintf(format, args...)
		}
	}
	joins := before >= 0 && after < len(outline.Stays) && outline.Stays[before].DestinationID == outline.Stays[after].DestinationID
	switch {
	case freeDays == FreeDaysStay && before >= 0:
		outline.Stays[before].Days += free
		skip.Text = fmt.Sprintf("ở lại %s thêm %d ngày", outline.Stays[before].Destination, free)
		if after < len(outline.Stays) {
			// Its first day now begins with another transfer.
			to++
		}
	case freeDays == FreeDaysGoOn && after < len(outline.Stays) && !joins:
		next := &outline.Stays[after]
		next.Days, next.RestDays = next.Days+free, laterBy(next.RestDays, free)
		skip.Text = fmt.Sprintf("đến %s sớm hơn %d ngày", next.Destination, free)
	case freeDays == FreeDaysGoHome:
		shift, to = free, outline.DayCount()
		skip.Text = fmt.Sprintf("về sớm %d ngày", free)
		if len(outline.Stays) == 0 {
			refuse("chuyến đi không còn điểm đến nào")
		}
	default:
		refuse("không có điểm đến nào để dùng %d ngày trống", free)
	}

	var transfers []model.Transfer
	for index, transfer := range plan.Outline.Transfers {
		beside, later := index >= stay-1 && index <= last, index > last
		if beside || (later && shift > 0) {
			if transfer.Booked() || transfer.Code != "" || transfer.PriceVND != nil {
				outline.Dropped = append(outline.Dropped, transfer)
			}
		}
		switch {
		case index == last && before >= 0 && !joins:
			fresh, ok := d.unbooked(outline.Stays[before], outline.Stays[after], transfer.Mode, plan.Outline.Transfers[stay-1].Mode)
			if !ok {
				refuse("chưa biết đi %s → %s mất bao lâu", fresh.From, fresh.To)
			}
			transfers = append(transfers, fresh)
		case beside:
		case later && shift > 0 && !transfer.None():
			fresh, ok := d.unbooked(outline.Stays[index-removed], outline.Stays[index-removed+1], transfer.Mode)
			if !ok {
				refuse("chưa biết đi %s → %s mất bao lâu", fresh.From, fresh.To)
			}
			transfers = append(transfers, fresh)
		default:
			transfers = append(transfers, transfer)
		}
	}
	outline.Transfers = transfers
	if joins {
		// The nhóm comes back to where it already is, so both stays become one.
		if freeDays == FreeDaysStay {
			to = first + free + outline.Stays[after].Days - 1
		}
		joined := &outline.Stays[before]
		joined.RestDays = slices.Concat(joined.RestDays, laterBy(outline.Stays[after].RestDays, joined.Days))
		joined.Days += outline.Stays[after].Days
		outline.Stays = slices.Delete(outline.Stays, after, after+1)
	}
	for _, left := range outline.Stays {
		if left.Days > d.Days {
			refuse("%s sẽ có %d ngày, tối đa là %d", left.Destination, left.Days, d.Days)
		}
	}
	if refused == "" {
		for index, left := range outline.Stays {
			if d.freeMinutes(outline, index) <= 0 {
				refuse("không còn thời gian ở %s sau khi đi đến đó", left.Destination)
			}
		}
	}
	if arrives := before + 1; before >= 0 && !joins && arrives < len(outline.Stays) {
		// Until the nhóm is there, no day can stay as it was.
		from, _ := d.stayWindow(outline, arrives)
		to = max(to, min(outline.DayOn(from.In(tripLocation)), outline.DayCount()))
	}

	changed := plan
	changed.Outline, changed.EndDate, changed.Days = &outline, outline.EndDate(), nil
	changed.LodgingVND = d.LodgingVND * int64(outline.DayCount())
	for _, day := range plan.Days {
		switch {
		case day.Day < first:
		case day.Day < first+free:
			continue
		default:
			day = earlierBy(day, shift)
		}
		changed.Days = append(changed.Days, day)
	}
	return PlanPart{Plan: changed, From: first, To: to, Rest: &RestOfTrip{Skip: skip}}, refused
}

// unbooked is a transfer nobody has a ticket for, by the first of these ways, or any other, whose usual time is known.
func (d InstanceDefaults) unbooked(from, to model.Stay, modes ...string) (model.Transfer, bool) {
	transfer := model.Transfer{FromID: from.DestinationID, From: from.Destination, ToID: to.DestinationID, To: to.Destination}
	for _, mode := range append(modes, model.TransferModes()...) {
		transfer.Mode = mode
		if d.typical(&transfer) {
			return transfer, true
		}
	}
	return transfer, false
}

func laterBy(days []int, by int) (moved []int) {
	for _, day := range days {
		moved = append(moved, day+by)
	}
	return moved
}

func earlierBy(day model.PlanDay, days int) model.PlanDay {
	day.Day -= days
	day.Items = slices.Clone(day.Items)
	for index := range day.Items {
		stop := &day.Items[index]
		stop.DayNo, stop.ArriveAt, stop.DepartAt = day.Day, stop.ArriveAt.AddDate(0, 0, -days), stop.DepartAt.AddDate(0, 0, -days)
	}
	return day
}

// SkipNeedsNoPlanning tells that leaving the điểm đến out changes no other day.
func (p PlanPart) SkipNeedsNoPlanning() bool {
	return p.Rest != nil && p.Rest.Skip != nil && p.From > p.To
}

// newlyDropped are the tickets that only the changed khung no longer takes.
func newlyDropped(current, changed model.Plan) []model.Transfer {
	if current.Outline == nil || changed.Outline == nil {
		return nil
	}
	return changed.Outline.Dropped[min(len(current.Outline.Dropped), len(changed.Outline.Dropped)):]
}

// ticketChanges says which tickets the nhóm has to change itself, and which way it has not booked yet.
func ticketChanges(current, changed model.Plan) (dropped, missing []string) {
	for _, ticket := range newlyDropped(current, changed) {
		text := ticket.Name()
		if ticket.Booked() {
			text += " lúc " + ticket.DepartAt.In(tripLocation).Format("15:04 "+viDate)
		}
		dropped = append(dropped, text+" "+model.TransferChangeNote+"; chưa tính khoản hoàn tiền nào")
	}
	for index, transfer := range changed.Outline.Transfers {
		if !transfer.Booked() && !transfer.None() && !slices.Contains(current.Outline.Transfers, transfer) {
			_, last := changed.Outline.Range(index)
			missing = append(missing, fmt.Sprintf("Ngày %d: %s. %s, chưa có giá", last+1, transfer.Name(), transfer.TypicalText()))
		}
	}
	return dropped, missing
}

func skipSummary(skip SkippedStay) string {
	return "Bỏ " + strings.Join([]string{skip.Destination, skip.Text}, ", ")
}
