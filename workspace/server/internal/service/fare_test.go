package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func carFare(vehicles int) Fare {
	return Fare{BaseVND: 28000, BaseKM: 2, PerKMVND: 10000, PerMinuteVND: 400, FeeVND: [2]float64{3000, 9000},
		Hourly: [][4]float64{{0, 990, 1, 1.2}, {990, 1140, 1, 1.5}, {1140, 1440, 1, 1.2}}, Vehicles: vehicles}
}

// rideAt is a minute of the clock on a day of December 2026; minutes past midnight run into the next day.
func rideAt(day int, minute float64) time.Time {
	return time.Date(2026, 12, day, 0, 0, 0, 0, tripLocation).Add(time.Duration(minute) * time.Minute)
}

func TestFromItsDayTheFeeIsAShareOfTheFare(t *testing.T) {
	fare := carFare(1)
	fare.FeeShare, fare.FeeShareFrom = 0.07, "2026-12-21"
	low, high := fare.cost(5, 10, rideAt(20, 600))
	assert.Equal(t, [2]int64{63400, 81480}, [2]int64{low, high}, "the day before")
	// 60400 and 72480, plus 7%.
	low, high = fare.cost(5, 10, rideAt(21, 600))
	assert.Equal(t, [2]int64{64628, 77554}, [2]int64{low, high})

	fares := &fareService{config: FareConfig{Rides: map[string]map[string]Fare{"X": {"car": fare}}, RideSource: PriceSource{PublishedOn: "2026-07-08"}}}
	plan := func(day int) model.Plan {
		return model.Plan{Days: []model.PlanDay{{Items: []model.ItineraryItem{{ArriveAt: rideAt(day, 600),
			Travel: &model.TravelLeg{Mode: "car", FareHighVND: 1}}}}}}
	}
	assert.Len(t, fares.Notes(plan(20)), 2, "travel times and prices are estimates")
	assert.Contains(t, fares.Notes(plan(21)), "Từ ngày 21/12/2026, phí nền tảng của xe công nghệ là 7% giá cước.")
}

func TestFareIsARangeThatFollowsTheHourAndTheVehicles(t *testing.T) {
	for name, test := range map[string]struct {
		vehicles           int
		km, minutes, leave float64
		low, high          int64
	}{
		// 28000 + 3 km x 10000 + 3/5 of 10 minutes x 400 = 60400.
		"midday":               {1, 5, 10, 600, 63400, 81480},
		"evening rush":         {1, 5, 10, 1000, 63400, 99600},
		"the rush of day two":  {1, 5, 10, 1440 + 1000, 63400, 99600},
		"two cars":             {2, 5, 10, 600, 126800, 162960},
		"inside the first km":  {1, 1.5, 4, 600, 31000, 42600},
		"nowhere to go at all": {1, 0, 0, 600, 0, 0},
	} {
		low, high := carFare(test.vehicles).cost(test.km, test.minutes, rideAt(20, test.leave))
		assert.Equal(t, [2]int64{test.low, test.high}, [2]int64{low, high}, name)
	}
	low, high := Fare{Vehicles: 1}.cost(3, 40, rideAt(20, 600))
	assert.Zero(t, low+high, "walking is free")
}

func TestSolvedLegsCarryTheirFaresAndTheWayBack(t *testing.T) {
	plan := SolvedPlan{Days: []SolvedDay{
		{Day: 1, StartBase: "base", EndBase: "base", Visits: []SolvedVisit{
			{PlaceID: "a", Arrive: 490, Depart: 1000, Travel: SolvedLeg{Mode: "walk", Minutes: 10, KM: 0.7}},
			{PlaceID: "b", Arrive: 1010, Depart: 1100, Travel: SolvedLeg{Mode: "car", Minutes: 10, KM: 5}},
		}, ReturnTravel: SolvedLeg{Mode: "car", Minutes: 10, KM: 5}},
		{Day: 2, StartBase: "base", EndBase: "base"},
	}}
	days, err := timestamps(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), []SolvedPlan{plan},
		map[string]Fare{"walk": {Vehicles: 1}, "car": carFare(1)}, 480)
	require.NoError(t, err)
	assert.Equal(t, &model.TravelLeg{Mode: "walk", Minutes: 10, KM: 0.7}, days[0].Items[0].Travel)
	assert.EqualValues(t, 99600, days[0].Items[1].Travel.FareHighVND, "it leaves at 16:40, in the rush")
	assert.EqualValues(t, 99600, days[0].Return.FareHighVND)
	assert.Nil(t, days[1].Return, "a day without a stop has no way back")
	low, high := model.Plan{Days: days}.Fares()
	assert.Equal(t, [2]int64{126800, 199200}, [2]int64{low, high})
}

func TestAMemberReadsThatSomeWalksAreLong(t *testing.T) {
	usual, long := SolvedLeg{Mode: "walk", Minutes: 20}, SolvedLeg{Mode: "walk", Minutes: 50, Long: true}
	plan := func(there, back SolvedLeg) SolvedPlan {
		return SolvedPlan{Days: []SolvedDay{{Day: 1, Visits: []SolvedVisit{{Travel: there}}, ReturnTravel: back}}}
	}
	assert.Empty(t, longWalkNotes(plan(usual, usual)))
	for _, solved := range []SolvedPlan{plan(long, usual), plan(usual, long)} {
		assert.Equal(t, []string{longWalkNote}, longWalkNotes(solved))
	}
}
