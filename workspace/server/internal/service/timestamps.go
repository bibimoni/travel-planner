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

// tripLocation is that timezone; the server cannot run without it.
var tripLocation = func() *time.Location {
	location, err := time.LoadLocation(TripTimeZone)
	if err != nil {
		panic(err)
	}
	return location
}()

// tripDay is the date on the trip's clock at one instant, as YYYY-MM-DD.
func tripDay(now time.Time) (string, error) {
	location, err := time.LoadLocation(TripTimeZone)
	if err != nil {
		return "", fmt.Errorf("load %s: %w", TripTimeZone, err)
	}
	return now.In(location).Format(time.DateOnly), nil
}

// DayOfPlan is the number of the plan's day that is today on the trip's clock, or 0 before and after the plan.
func DayOfPlan(plan model.Plan, now time.Time) (int, error) {
	date, err := tripDay(now)
	if err != nil {
		return 0, err
	}
	today, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return 0, err
	}
	if today.Before(plan.StartDate) || today.After(plan.EndDate) {
		return 0, nil
	}
	return int(today.Sub(plan.StartDate).Hours()/24) + 1, nil
}

// errNoPlanDates is a stored instance that cannot place a plan's times on any date.
var errNoPlanDates = model.ErrPlanNotFound

// storedInstance is the part of the instance snapshot a plan's timestamps need: the trip's
// first day and the minute each solver day starts at.
type storedInstance struct {
	StartDate      time.Time
	DayStartMinute int64
}

// decodeInstance reads those two facts back out of a stored spip-instance/1.
func decodeInstance(raw []byte) (storedInstance, error) {
	var decoded struct {
		Config struct {
			DayStartAbs []float64 `json:"day_start_abs"`
		} `json:"config"`
		Provenance struct {
			StartDate string `json:"start_date"`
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
	return storedInstance{StartDate: start, DayStartMinute: int64(decoded.Config.DayStartAbs[0])}, nil
}

// timestamps turns the solver's absolute instance minutes into real times on the trip's
// dates: minute 480 on day 1 is 08:00 on the trip's first date, minute 1920 is 08:00 the
// next day.
func timestamps(startDate time.Time, plans []SolvedPlan) ([]model.PlanDay, error) {
	location, err := time.LoadLocation(TripTimeZone)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", TripTimeZone, err)
	}
	if len(plans) == 0 {
		return nil, model.ErrNoFeasiblePlan
	}
	// The solver's epoch is midnight of the trip's first date: its absolute minutes already
	// carry each day's own start (day_start_abs), so nothing is added to them here.
	epoch := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, location)
	days := make([]model.PlanDay, 0, len(plans[0].Days))
	for _, day := range plans[0].Days {
		presented := model.PlanDay{Day: int(day.Day), StartBase: day.StartBase, EndBase: day.EndBase}
		for index, visit := range day.Visits {
			presented.Items = append(presented.Items, model.ItineraryItem{
				DayNo: int(day.Day), SeqNo: index + 1, PlaceID: visit.PlaceID,
				ArriveAt: minutesToTime(epoch, visit.Arrive),
				DepartAt: minutesToTime(epoch, visit.Depart),
			})
		}
		days = append(days, presented)
	}
	return days, nil
}

func minutesToTime(epoch time.Time, minutes float64) time.Time {
	// The solver works in real-valued minutes; a timestamp is whole seconds.
	return epoch.Add(time.Duration(math.Round(minutes*60)) * time.Second)
}
