package service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// OutlineService owns KHUNG CHUYẾN ĐI: storing it, one version after the other, and saying what does not fit yet.
type OutlineService interface {
	// Get answers model.ErrOutlineNotFound for a chuyến đi without a khung.
	Get(ctx context.Context, trip model.Trip) (model.TripOutline, error)
	// Confirmed is the khung a phương án may be planned from; version must be the one the member saw.
	Confirmed(ctx context.Context, trip model.Trip, version int) (model.Outline, error)
	// Check fills in names, hotels and typical times, and lists what stops the khung from being confirmed.
	// A field nobody could store is refused with model.InvalidFields.
	Check(ctx context.Context, trip model.Trip, outline *model.Outline) ([]model.OutlineProblem, error)
	// Save writes the khung over outline.Version, or refuses with model.ErrOutlineChanged. Confirming one with problems
	// is refused with model.ErrOutlineInvalid.
	Save(ctx context.Context, trip model.Trip, outline model.Outline, userID string, confirm bool) (model.TripOutline, error)
}

// OutlineRules are the limits and times of a khung, from config.
type OutlineRules struct {
	// MaxDays bounds the whole chuyến đi; one stay is at most InstanceDefaults.Days long.
	MaxDays   int
	Transfers map[string]TransferTimes
	Typical   []TypicalTransfer
	RestDay   RestDayRules
}

// TransferTimes are the minutes between the hotel and the vehicle: the way to the airport or station with the time to
// be there early, and the way out of it to the next hotel.
type TransferTimes struct{ BeforeMinutes, AfterMinutes int }

// TypicalTransfer is how long one way to travel between two điểm đến usually takes, in either direction.
type TypicalTransfer struct {
	Between [2]string
	Mode    string
	Minutes int
	Source  string
}

// RestDayRules make a ngày nghỉ: a late start and a few easy places near the hotel.
type RestDayRules struct {
	StartMinute  int
	MaxStops     int
	RadiusM      int
	MaxVisitKcal float64
}

type outlineService struct {
	outlines repository.OutlineRepository
	places   repository.PlaceRepository
	defaults InstanceDefaults
}

func NewOutlineService(outlines repository.OutlineRepository, places repository.PlaceRepository, defaults InstanceDefaults) OutlineService {
	return &outlineService{outlines: outlines, places: places, defaults: defaults}
}

func (s *outlineService) Get(ctx context.Context, trip model.Trip) (model.TripOutline, error) {
	stored, err := s.outlines.Get(ctx, trip.ID)
	if err != nil {
		return model.TripOutline{}, err
	}
	stored.Problems, err = s.Check(ctx, trip, &stored.Outline)
	return stored, err
}

func (s *outlineService) Confirmed(ctx context.Context, trip model.Trip, version int) (model.Outline, error) {
	stored, err := s.Get(ctx, trip)
	switch {
	case err != nil:
		return model.Outline{}, err
	case stored.Version != version:
		return model.Outline{}, model.ErrOutlineChanged
	case stored.Status != model.OutlineConfirmed:
		return model.Outline{}, model.ErrOutlineNotConfirmed
	case len(stored.Problems) > 0:
		return model.Outline{}, model.OutlineInvalid(stored.Problems)
	}
	return stored.Outline, nil
}

func (s *outlineService) Save(ctx context.Context, trip model.Trip, outline model.Outline, userID string, confirm bool) (model.TripOutline, error) {
	problems, err := s.Check(ctx, trip, &outline)
	if err != nil {
		return model.TripOutline{}, err
	}
	stored := model.TripOutline{Outline: outline, Status: model.OutlineDraft, UpdatedBy: userID, Problems: problems}
	if confirm {
		if len(problems) > 0 {
			return model.TripOutline{}, model.OutlineInvalid(problems)
		}
		stored.Status = model.OutlineConfirmed
	}
	stored.Outline.Dropped, stored.Outline.Asked = nil, nil
	saved, err := s.outlines.Save(ctx, trip.ID, stored)
	saved.Problems = problems
	return saved, err
}

// maxTransferCodeLen is more than any flight number or train name needs.
const maxTransferCodeLen = 40

// storable refuses what no khung can hold, whatever the nhóm still wants to change about it.
func (s *outlineService) storable(outline *model.Outline) error {
	fields := model.InvalidFields{}
	if len(outline.Stays) == 0 {
		fields["stays"] = model.RuleRequired
	}
	if len(outline.Stays) > s.defaults.Outline.MaxDays {
		fields["stays"] = model.RuleTooLong
	}
	if len(outline.Transfers) > max(len(outline.Stays)-1, 0) {
		fields["transfers"] = model.RuleTooLong
	}
	if outline.BudgetVND < 0 {
		fields["budget_vnd"] = model.RuleInvalid
	}
	for index, stay := range outline.Stays {
		name := fmt.Sprintf("stays.%d.", index)
		if stay.Days < 1 || stay.Days > s.defaults.Outline.MaxDays {
			fields[name+"days"] = model.RuleInvalid
		}
		if stay.BudgetVND < 0 {
			fields[name+"budget_vnd"] = model.RuleInvalid
		}
		for field, id := range map[string]string{"destination_id": stay.DestinationID, "hotel_place_id": stay.HotelPlaceID} {
			if _, err := uuid.Parse(id); err != nil && (id != "" || field == "destination_id") {
				fields[name+field] = model.RuleFormat
			}
		}
	}
	for index, transfer := range outline.Transfers {
		name := fmt.Sprintf("transfers.%d.", index)
		if transfer.Mode != "" && model.TransferName(transfer.Mode) == "" {
			fields[name+"mode"] = model.RuleNotAllowed
		}
		if utf8.RuneCountInString(transfer.Code) > maxTransferCodeLen {
			fields[name+"code"] = model.RuleTooLong
		}
		if transfer.PriceVND != nil && *transfer.PriceVND < 0 {
			fields[name+"price_vnd"] = model.RuleInvalid
		}
	}
	if len(fields) > 0 {
		return fields
	}
	return nil
}

func (s *outlineService) Check(ctx context.Context, trip model.Trip, outline *model.Outline) ([]model.OutlineProblem, error) {
	if err := s.storable(outline); err != nil {
		return nil, err
	}
	*outline = outline.Clone()
	destinations, err := s.places.Destinations(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.places.List(ctx)
	if err != nil {
		return nil, err
	}
	problems := []model.OutlineProblem{}
	add := func(field, format string, args ...any) {
		problems = append(problems, model.OutlineProblem{Field: field, Text: fmt.Sprintf(format, args...)})
	}
	for index := range outline.Stays {
		stay, field := &outline.Stays[index], fmt.Sprintf("stays.%d.", index)
		found := slices.IndexFunc(destinations, func(destination model.Destination) bool { return destination.ID == stay.DestinationID })
		if found < 0 {
			return nil, model.InvalidFields{field + "destination_id": model.RuleInvalid}
		}
		stay.Destination = destinations[found].Name
		again := index > 0 && outline.Stays[index-1].DestinationID == stay.DestinationID
		if stay.HotelPlaceID == "" && again {
			stay.HotelPlaceID = outline.Stays[index-1].HotelPlaceID
		}
		if stay.HotelPlaceID == "" {
			stay.HotelPlaceID = destinations[found].HotelPlaceID
		}
		if again && stay.HotelPlaceID != outline.Stays[index-1].HotelPlaceID {
			add(field+"hotel_place_id", "Hai lần ở liền nhau tại %s phải cùng một khách sạn", stay.Destination)
		}
		hotel, ok := findBase(rows, stay.HotelPlaceID)
		if stay.Hotel = hotel.Name; !ok || hotel.DestinationID != stay.DestinationID {
			add(field+"hotel_place_id", "%s chưa có khách sạn dùng được", stay.Destination)
		}
		if stay.Days > s.defaults.Days {
			add(field+"days", "%s có %d ngày; mỗi điểm đến tối đa %d ngày, hãy chia thành hai lần ở", stay.Destination, stay.Days, s.defaults.Days)
		}
		slices.Sort(stay.RestDays)
		stay.RestDays = slices.Compact(stay.RestDays)
		if slices.ContainsFunc(stay.RestDays, func(day int) bool { return day < 1 || day > stay.Days }) {
			add(field+"rest_days", "Ngày nghỉ ở %s phải từ ngày 1 đến ngày %d của điểm đến này", stay.Destination, stay.Days)
		}
	}
	if days := outline.DayCount(); days > s.defaults.Outline.MaxDays {
		add("stays", "Chuyến đi có %d ngày, tối đa là %d ngày", days, s.defaults.Outline.MaxDays)
	}
	switch {
	case outline.StartDate.IsZero():
		add("start_date", "Chưa có ngày bắt đầu")
	case !trip.StartDate.IsZero() && outline.StartDate.Before(trip.StartDate), !trip.EndDate.IsZero() && outline.EndDate().After(trip.EndDate):
		add("start_date", "Khung từ %s đến %s không nằm trong ngày của chuyến đi (%s đến %s)", outline.StartDate.Format(viDate), outline.EndDate().Format(viDate),
			trip.StartDate.Format(viDate), trip.EndDate.Format(viDate))
	}
	for len(outline.Transfers) < len(outline.Stays)-1 {
		outline.Transfers = append(outline.Transfers, model.Transfer{})
	}
	for index := range outline.Transfers {
		if problem := s.defaults.checkTransfer(outline, index); problem != "" {
			add(fmt.Sprintf("transfers.%d", index), "%s", problem)
		}
	}
	// Times and money only make sense once every part is known.
	if len(problems) > 0 {
		return append(problems, s.budgetProblems(*outline)...), nil
	}
	for index, stay := range outline.Stays {
		if s.defaults.freeMinutes(*outline, index) <= 0 {
			add(fmt.Sprintf("stays.%d.days", index), "Không còn thời gian ở %s sau khi trừ các chặng di chuyển", stay.Destination)
		}
	}
	return append(problems, s.budgetProblems(*outline)...), nil
}

const viDate = "02/01/2006"

func (s *outlineService) budgetProblems(outline model.Outline) []model.OutlineProblem {
	if outline.BudgetVND == 0 {
		return []model.OutlineProblem{{Field: "budget_vnd", Text: "Chưa có ngân sách"}}
	}
	known := outline.TransferCost() + int64(outline.DayCount())*s.defaults.LodgingVND
	left := outline.BudgetVND - known
	if left <= 0 {
		return []model.OutlineProblem{{Field: "budget_vnd", Text: fmt.Sprintf("Vé đã nhập và khách sạn khoảng %s đ, không còn tiền cho các ngày đi", model.FormatVND(known))}}
	}
	given, open := int64(0), false
	for _, stay := range outline.Stays {
		given += stay.BudgetVND
		open = open || stay.BudgetVND == 0
	}
	if available := outline.BudgetVND - outline.TransferCost(); given > available || (open && given == available) || (!open && given < available) {
		return []model.OutlineProblem{{Field: "budget_vnd", Text: fmt.Sprintf("Phần chia cho các điểm đến là %s đ, nhưng cả chuyến còn %s đ sau tiền vé", model.FormatVND(given), model.FormatVND(available))}}
	}
	return nil
}

// checkTransfer names the two ends, fills in the typical minutes of a transfer nobody booked, and says why it does not
// join its two stays.
func (d InstanceDefaults) checkTransfer(outline *model.Outline, index int) string {
	transfer, from, to := &outline.Transfers[index], outline.Stays[index], outline.Stays[index+1]
	transfer.FromID, transfer.From, transfer.ToID, transfer.To = from.DestinationID, from.Destination, to.DestinationID, to.Destination
	transfer.TypicalMinutes, transfer.Source, transfer.Code = 0, "", strings.TrimSpace(transfer.Code)
	way := from.Destination + " → " + to.Destination
	switch {
	case transfer.None():
		// Whatever was written for it before one of the two cities changed no longer means anything.
		*transfer = model.Transfer{FromID: from.DestinationID, From: from.Destination, ToID: to.DestinationID, To: to.Destination}
		return ""
	case transfer.Mode == "":
		return "Chưa chọn cách đi " + way
	case (transfer.DepartAt == nil) != (transfer.ArriveAt == nil):
		return "Chặng " + way + " cần cả giờ đi và giờ đến, hoặc để trống cả hai khi chưa đặt"
	case !transfer.Booked():
		if !d.typical(transfer) {
			return fmt.Sprintf("Chưa biết đi %s bằng %s mất bao lâu; hãy nhập giờ đi và giờ đến, hoặc chọn cách khác", way, model.TransferName(transfer.Mode))
		}
		return ""
	case !transfer.ArriveAt.After(*transfer.DepartAt):
		return "Giờ đến của chặng " + way + " phải sau giờ đi"
	case outline.StartDate.IsZero():
		return ""
	}
	_, last := outline.Range(index)
	_, end := outline.Range(index + 1)
	leaves, arrives := outline.DayOn(transfer.DepartAt.In(tripLocation)), outline.DayOn(transfer.ArriveAt.In(tripLocation))
	date := func(day int) string { return outline.StartDate.AddDate(0, 0, day-1).Format(viDate) }
	if leaves != last && leaves != last+1 {
		return fmt.Sprintf("Chặng %s phải đi vào ngày cuối ở %s (%s) hoặc ngày đầu ở %s (%s)", way, from.Destination, date(last), to.Destination, date(last+1))
	}
	if arrives > end {
		return fmt.Sprintf("Chặng %s đến nơi sau ngày cuối ở %s (%s)", way, to.Destination, date(end))
	}
	return ""
}

// typical fills in how long an unbooked transfer usually takes; false when config does not know.
func (d InstanceDefaults) typical(transfer *model.Transfer) bool {
	for _, known := range d.Outline.Typical {
		if known.Mode == transfer.Mode && (known.Between == [2]string{transfer.From, transfer.To} || known.Between == [2]string{transfer.To, transfer.From}) {
			transfer.TypicalMinutes, transfer.Source = known.Minutes, known.Source
			return true
		}
	}
	return false
}

// dayMidnight is when a day begins on the trip's clock, counted from 1.
func dayMidnight(start time.Time, day int) time.Time {
	return time.Date(start.Year(), start.Month(), start.Day()+day-1, 0, 0, 0, 0, tripLocation)
}

// stayWindow is when the nhóm is at the hotel of a stay for the first time and has to leave it for good; zero where no
// transfer says so. An unbooked transfer takes its typical time from the morning of the first day.
func (d InstanceDefaults) stayWindow(outline model.Outline, stay int) (from, until time.Time) {
	if stay > 0 && !outline.Transfers[stay-1].None() {
		into := outline.Transfers[stay-1]
		times := d.Outline.Transfers[into.Mode]
		if into.Booked() {
			from = into.ArriveAt.Add(time.Duration(times.AfterMinutes) * time.Minute)
		} else {
			first, _ := outline.Range(stay)
			from = dayMidnight(outline.StartDate, first).
				Add(time.Duration(d.DayStartMinute+times.BeforeMinutes+into.TypicalMinutes+times.AfterMinutes) * time.Minute)
		}
	}
	if stay < len(outline.Transfers) && outline.Transfers[stay].Booked() {
		out := outline.Transfers[stay]
		until = out.DepartAt.Add(-time.Duration(d.Outline.Transfers[out.Mode].BeforeMinutes) * time.Minute)
	}
	return from, until
}

// leftForNext tells whether the nhóm must be on its way to the next điểm đến by then.
func (d InstanceDefaults) leftForNext(plan model.Plan, day int, at time.Time) bool {
	if plan.Outline == nil {
		return false
	}
	_, until := d.stayWindow(*plan.Outline, plan.Outline.StayOn(day))
	return !until.IsZero() && !at.Before(until)
}

// dayWithin cuts the hours of one day, in minutes after its midnight, to what the transfers leave of it.
func (d InstanceDefaults) dayWithin(start time.Time, day int, from, until time.Time, open float64) (opens, ends float64) {
	midnight, end := dayMidnight(start, day), float64(d.DayEndMinute)
	if !from.IsZero() {
		open = max(open, from.Sub(midnight).Minutes())
	}
	if !until.IsZero() {
		end = min(end, until.Sub(midnight).Minutes())
	}
	open = min(open, float64(d.DayEndMinute))
	return open, max(end, open)
}

func (d InstanceDefaults) freeMinutes(outline model.Outline, stay int) (free float64) {
	from, until := d.stayWindow(outline, stay)
	first, last := outline.Range(stay)
	for day := first; day <= last; day++ {
		open, end := d.dayWithin(outline.StartDate, day, from, until, float64(d.DayStartMinute))
		free += end - open
	}
	return free
}

// easyNear tells whether a place fits a ngày nghỉ: little effort, a short straight line from the hotel.
func (d InstanceDefaults) easyNear(hotel, place Place) bool {
	rules := d.Outline.RestDay
	kcal, _ := d.visitEnergy(place)
	return kcal <= rules.MaxVisitKcal && model.DistanceKM(hotel.Lat, hotel.Lon, place.Lat, place.Lon)*1000 <= float64(rules.RadiusM)
}

// transferWindow names a stop that the transfers of the khung leave no time for; empty when it fits.
func (d InstanceDefaults) transferWindow(plan model.Plan, day model.PlanDay, index int) string {
	if plan.Outline == nil {
		return ""
	}
	stay := plan.Outline.StayOn(day.Day)
	if stay < 0 {
		return ""
	}
	stop := day.Items[index]
	if transfer, missed := d.missedTransfer(plan, day, index); missed {
		return fmt.Sprintf("Sau %s không kịp chặng %s", stopLabel(stop), transfer.Name())
	}
	from, _ := d.stayWindow(*plan.Outline, stay)
	leave := stop.ArriveAt
	if index == 0 && stop.Travel != nil {
		leave = leave.Add(-minutesLong(stop.Travel.Minutes))
	}
	if !from.IsZero() && leave.Before(from.Add(-roundedAway)) {
		return fmt.Sprintf("Chưa đến %s kịp để đi %s", plan.Outline.Stays[stay].Destination, stopLabel(stop))
	}
	return ""
}

// missedTransfer is the booked transfer out of the điểm đến for which the nhóm leaves this stop, or the hotel after the
// last one, too late.
func (d InstanceDefaults) missedTransfer(plan model.Plan, day model.PlanDay, index int) (model.Transfer, bool) {
	if plan.Outline == nil {
		return model.Transfer{}, false
	}
	stay := plan.Outline.StayOn(day.Day)
	if stay < 0 {
		return model.Transfer{}, false
	}
	_, until := d.stayWindow(*plan.Outline, stay)
	back := 0.0
	if index == len(day.Items)-1 && day.Return != nil {
		back = day.Return.Minutes
	}
	if until.IsZero() || !day.Items[index].DepartAt.Add(minutesLong(back)).After(until.Add(roundedAway)) {
		return model.Transfer{}, false
	}
	return plan.Outline.Transfers[stay], true
}

// VehicleWithin counts the own-vehicle days from the first day of a part; no vehicle when none of them is in it.
func VehicleWithin(from, to int, vehicle string, days []int) (string, []int) {
	if len(days) == 0 {
		return vehicle, nil
	}
	inside := []int{}
	for _, day := range days {
		if day >= from && day <= to {
			inside = append(inside, day-from+1)
		}
	}
	if len(inside) == 0 {
		return "", nil
	}
	return vehicle, inside
}
