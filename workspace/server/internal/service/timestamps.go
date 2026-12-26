package service

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// TripTimeZone is the timezone a chuyến đi's days live in (see common.TripTimeZone).
const TripTimeZone = common.TripTimeZone

// ClockLayout is how members read and write a time of the day.
const ClockLayout = "15:04"

// tripLocation is that timezone; the server cannot run without it.
var tripLocation = func() *time.Location {
	location, err := time.LoadLocation(TripTimeZone)
	if err != nil {
		panic(err)
	}
	return location
}()

// tripDay is the date on the trip's clock at one instant, as YYYY-MM-DD.
func tripDay(now time.Time) string { return now.In(tripLocation).Format(time.DateOnly) }

// DayOfPlan is the number of the plan's day that is today on the trip's clock, or 0 before and after the plan.
func DayOfPlan(plan model.Plan, now time.Time) int {
	year, month, day := now.In(tripLocation).Date()
	// The plan's dates are read as midnight UTC.
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if today.Before(plan.StartDate) || today.After(plan.EndDate) {
		return 0
	}
	return int(today.Sub(plan.StartDate).Hours()/24) + 1
}

// errNoPlanDates is a stored instance that cannot place a plan's times on any date.
var errNoPlanDates = model.ErrPlanNotFound

// storedInstance is the part of the instance snapshot a plan's days need: the trip's
// first day, the minute each solver day starts at, and the fares the solver had.
type storedInstance struct {
	StartDate      time.Time
	DayStartMinute float64
	Fares          map[string]Fare
	BudgetVND      int64
	People         int
	// NightVND is what one night costs the nhóm.
	NightVND  int64
	Shortlist []string
	Kept      *KeptDays
}

// decodeInstance reads those facts back out of a stored spip-instance/1.
func decodeInstance(raw []byte) (storedInstance, error) {
	var decoded struct {
		Config struct {
			DayStartAbs []float64 `json:"day_start_abs"`
			MoneyBudget float64   `json:"money_budget"`
		} `json:"config"`
		Party struct {
			Members []json.RawMessage `json:"members"`
		} `json:"party"`
		EndBase     string             `json:"end_base_fixed"`
		LodgingCost map[string]float64 `json:"lodging_cost"`
		Provenance  struct {
			StartDate string          `json:"start_date"`
			Fares     map[string]Fare `json:"fares"`
			UnitVND   float64         `json:"money_unit_vnd"`
			Shortlist []string        `json:"shortlist"`
			Kept      *KeptDays       `json:"kept"`
		} `json:"provenance"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return storedInstance{}, fmt.Errorf("read plan instance: %w", err)
	}
	if len(decoded.Config.DayStartAbs) == 0 || decoded.Provenance.StartDate == "" {
		return storedInstance{}, fmt.Errorf("%w: the stored instance has no dates", errNoPlanDates)
	}
	start, err := time.Parse(time.DateOnly, decoded.Provenance.StartDate)
	if err != nil {
		return storedInstance{}, fmt.Errorf("read plan start date: %w", err)
	}
	// Day 1 starts at day_start_abs[0]; the rest of the epoch is whole days after it.
	return storedInstance{StartDate: start, DayStartMinute: decoded.Config.DayStartAbs[0], Fares: decoded.Provenance.Fares,
		BudgetVND: int64(math.Round(decoded.Config.MoneyBudget * decoded.Provenance.UnitVND)),
		People:    max(len(decoded.Party.Members), 1),
		NightVND:  int64(math.Round(decoded.LodgingCost[decoded.EndBase] * decoded.Provenance.UnitVND)),
		Shortlist: decoded.Provenance.Shortlist, Kept: decoded.Provenance.Kept}, nil
}

// timestamps turns the solver's absolute instance minutes into real times on the trip's
// dates: minute 480 on day 1 is 08:00 on the trip's first date, minute 1920 is 08:00 the
// next day. dayStartMinute is when day 1 starts.
func timestamps(startDate time.Time, plans []SolvedPlan, fares map[string]Fare, dayStartMinute float64) ([]model.PlanDay, error) {
	if len(plans) == 0 {
		return nil, model.ErrNoFeasiblePlan
	}
	// The solver's epoch is midnight of the trip's first date: its absolute minutes already
	// carry each day's own start (day_start_abs), so nothing is added to them here.
	epoch := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, tripLocation)
	days := make([]model.PlanDay, 0, len(plans[0].Days))
	for _, day := range plans[0].Days {
		presented := model.PlanDay{Day: int(day.Day), StartBase: day.StartBase, EndBase: day.EndBase}
		leave := 0.0
		for index, visit := range day.Visits {
			if index == 0 {
				leave = visit.Arrive - visit.Travel.Minutes
			}
			presented.Items = append(presented.Items, model.ItineraryItem{
				DayNo: int(day.Day), SeqNo: index + 1, PlaceID: visit.PlaceID,
				ArriveAt: minutesToTime(epoch, visit.Arrive),
				DepartAt: minutesToTime(epoch, visit.Depart),
				Travel:   pricedLeg(visit.Travel, minutesToTime(epoch, leave), fares),
			})
			leave = visit.Depart
		}
		switch {
		case len(day.Visits) == 0 && day.StartBase != day.EndBase:
			// The rest of a day that had begun: straight back from its last stop. The part starts on that day.
			presented.Return = pricedLeg(day.ReturnTravel, minutesToTime(epoch, dayStartMinute), fares)
		case len(day.Visits) > 0:
			presented.Return = pricedLeg(day.ReturnTravel, minutesToTime(epoch, leave), fares)
		}
		days = append(days, presented)
	}
	return days, nil
}

// pricedLeg is nil when the solver named no mode, as a worker from before the ways did.
func pricedLeg(leg SolvedLeg, leaves time.Time, fares map[string]Fare) *model.TravelLeg {
	if leg.Mode == "" {
		return nil
	}
	low, high := fares[leg.Mode].cost(leg.KM, leg.Minutes, leaves)
	return &model.TravelLeg{Mode: leg.Mode, Minutes: leg.Minutes, KM: leg.KM, FareLowVND: low, FareHighVND: high}
}

func minutesToTime(epoch time.Time, minutes float64) time.Time {
	// The solver works in real-valued minutes; a timestamp is whole seconds.
	return epoch.Add(time.Duration(math.Round(minutes*60)) * time.Second)
}
