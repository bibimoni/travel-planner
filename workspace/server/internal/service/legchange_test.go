package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type fixedRoads struct {
	RoadService
	table RoadTable
}

func (f fixedRoads) Around(context.Context, []string) (RoadTable, error) { return f.table, nil }

type fixedPrices struct {
	repository.PlaceRepository
	stored []RidePrice
}

func (f *fixedPrices) DestinationByID(_ context.Context, id string) (model.Destination, error) {
	if id == "" {
		return model.Destination{}, errors.New("invalid input syntax for type uuid")
	}
	return model.Destination{ID: "city", Name: "City"}, nil
}
func (f *fixedPrices) Prices(context.Context, string) ([]RidePrice, error) { return f.stored, nil }
func (f *fixedPrices) SavePrice(_ context.Context, price RidePrice) error {
	f.stored = append(f.stored, price)
	return nil
}

func at(hhmm string) time.Time {
	parsed, err := time.ParseInLocation("2006-01-02 15:04", "2026-12-20 "+hhmm, tripLocation)
	if err != nil {
		panic(err)
	}
	return parsed
}

func legTestDefaults() InstanceDefaults {
	flat := [][3]float64{{0, 1440, 1}}
	return InstanceDefaults{TravelMode: "walk", DayStartMinute: 480, DayEndMinute: 1260, Modes: map[string]TravelMode{
		"walk": {SpeedKMH: 4.5, HourlyFactors: flat}, "car": {SpeedKMH: 30, Seats: 4, HourlyFactors: flat},
		"motorbike": {SpeedKMH: 30, Seats: 1, HourlyFactors: flat}, "own_motorbike": {SpeedKMH: 30, Seats: 2, Roads: "motorbike"},
	}}
}

// legTestChanges is a street with the hotel, A, B and C, one after the other: 60 minutes on foot and 9 on wheels from
// each to the next, 4.5 km.
func legTestChanges(t *testing.T) (AdjustmentService, []Place, *fixedPrices) {
	t.Helper()
	table := RoadTable{Legs: map[RoadKey]RoadLeg{}}
	var party []Place
	ids := []string{"hotel", "A", "B", "C"}
	for i, id := range ids {
		place := Place{PlaceID: id, Name: id, DestinationID: "city", VisitMinutes: 60, Kind: "poi"}
		for day := range place.WeekdayWindows {
			place.WeekdayWindows[day] = []Window{{Open: 480, Close: 1000}}
		}
		party = append(party, place)
		for j, other := range ids {
			if i != j {
				far := float64(max(i-j, j-i))
				table.Legs[RoadKey{From: id, To: other, Mode: "walk"}] = RoadLeg{Minutes: 60 * far, KM: 4.5 * far}
				table.Legs[RoadKey{From: id, To: other, Mode: "car"}] = RoadLeg{Minutes: 9 * far, KM: 4.5 * far}
				table.Legs[RoadKey{From: id, To: other, Mode: "motorbike"}] = RoadLeg{Minutes: 9 * far, KM: 4.5 * far}
			}
		}
	}
	delete(table.Legs, RoadKey{From: "hotel", To: "A", Mode: "motorbike"})
	prices := &fixedPrices{}
	travel := legTestDefaults()
	fares := NewFareService(prices, prices, nil, FareConfig{
		Rides: map[string]map[string]Fare{"City": {"car": {BaseVND: 20000, BaseKM: 2, PerKMVND: 10000,
			Hourly: [][4]float64{{0, 1440, 1, 2}}}}},
		Everywhere: map[string]Fare{"walk": {}, "own_motorbike": {PerKMVND: 400}},
		Travel:     travel, MinPrices: 3, MinFactor: 0.5, MaxFactor: 3,
		RideSource: PriceSource{URL: "https://example.com/rides", PublishedOn: "2026-07-08"},
	})
	return NewAdjustmentService(nil, fixedRoads{table: table}, fares, fixedEnergy{}, AdjustmentConfig{Travel: travel, LaterBy: 30 * time.Minute}), party, prices
}

// legTestPlan visits A 09:00-10:00, B 10:10-11:10 and C 11:20-12:20, every chặng by the same mode.
func legTestPlan(mode string) model.Plan {
	leg := func() *model.TravelLeg { return &model.TravelLeg{Mode: mode, Minutes: 9, KM: 4.5, FareHighVND: 100} }
	stop := func(seq int, id, from, to string) model.ItineraryItem {
		return model.ItineraryItem{DayNo: 1, SeqNo: seq, PlaceID: id, PlaceName: id, ArriveAt: at(from), DepartAt: at(to), EstCostVND: 1000, Travel: leg()}
	}
	return model.Plan{ID: "plan", People: 5, StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), Days: []model.PlanDay{{Day: 1, StartBase: "hotel", EndBase: "hotel",
		Items:  []model.ItineraryItem{stop(1, "A", "09:00", "10:00"), stop(2, "B", "10:10", "11:10"), stop(3, "C", "11:20", "12:20")},
		Return: leg()}}}
}

func times(plan model.Plan) (written []string) {
	for _, stop := range allStops(plan) {
		written = append(written, stop.PlaceName+" "+clock(stop.ArriveAt)+"-"+clock(stop.DepartAt))
	}
	return written
}

func TestAnotherWayMovesLaterStopsAndCosts(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	plan := legTestPlan("own_motorbike")
	walked, err := changes.Retravel(context.Background(), plan, party, model.AdjustmentChoice{Day: 1, Seq: 2, Mode: "walk"})
	require.NoError(t, err)
	assert.Equal(t, []string{"A 09:00-10:00", "B 11:00-12:00", "C 12:09-13:09"}, times(walked.Plan))
	legs := walked.Plan.Days[0].Items
	assert.Equal(t, model.TravelLeg{Mode: "walk", Minutes: 60, KM: 4.5}, *legs[1].Travel)
	assert.EqualValues(t, 100, legs[0].Travel.FareHighVND, "a chặng that did not change keeps its fare")
	assert.EqualValues(t, 5*3*1000+100+0+3*1800+3*3*1800, walked.Plan.TotalCostVND, "three motorbikes for five people")
	assert.Equal(t, "own_motorbike", plan.Days[0].Items[1].Travel.Mode, "the plan it came from stays")
	assert.Contains(t, strings.Join(walked.Plan.Notes, " "), "vì xe đang ở A")
}

func TestARideToAFasterStopKeepsTheTimes(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	plan := legTestPlan("walk")
	for _, seq := range []int{1, 2, 4} {
		ridden, err := changes.Retravel(context.Background(), plan, party, model.AdjustmentChoice{Day: 1, Seq: seq, Mode: "car"})
		require.NoError(t, err)
		assert.Equal(t, times(plan), times(ridden.Plan), "seq %d", seq)
		low, high := ridden.Plan.Fares()
		// Two cars: 2 x (20000 + 2.5 km x 10000), and three times the distance from C to the hotel.
		want := map[int]int64{1: 90000, 2: 90000, 4: 2 * (20000 + 115000)}[seq]
		assert.Equal(t, [2]int64{want, 2*want + 300}, [2]int64{low, high}, "seq %d", seq)
		assert.Contains(t, strings.Join(ridden.Plan.Notes, " "), "2026-07-08", "the note names the date of the prices")
	}
}

func TestAWayThatDoesNotExistIsRefused(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	old := legTestPlan("walk")
	old.Days[0].StartBase, old.Days[0].Items[0].Travel = "", nil
	for name, test := range map[string]struct {
		plan   model.Plan
		seq    int
		mode   string
		reason string
	}{
		"no fare":            {legTestPlan("walk"), 1, "motorbike", "Chưa có bảng giá"},
		"no road":            {legTestPlan("walk"), 1, "own_motorbike", "không có đường"},
		"the same way":       {legTestPlan("walk"), 1, "walk", "đã đi bộ"},
		"a plan of long ago": {old, 1, "car", "chưa ghi khách sạn"},
	} {
		_, err := changes.Retravel(context.Background(), test.plan, party, model.AdjustmentChoice{Day: 1, Seq: test.seq, Mode: test.mode})
		assert.ErrorContains(t, err, test.reason, name)
	}
	_, err := changes.Retravel(context.Background(), old, party, model.AdjustmentChoice{Day: 1, Seq: 5, Mode: "car"})
	assert.ErrorAs(t, err, &model.InvalidFields{})
}

func TestWhatNoLongerFitsIsAWarningBeforeTheTripAndARefusalDuringIt(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	for i := range party {
		for day := range party[i].WeekdayWindows {
			party[i].WeekdayWindows[day] = []Window{{Open: 480, Close: 750}} // 12:30
		}
	}
	plan := legTestPlan("car")
	choice := model.AdjustmentChoice{Kind: model.AdjustTravel, Day: 1, Seq: 2, Mode: "walk"}
	warned, err := changes.Retravel(context.Background(), plan, party, choice)
	require.NoError(t, err)
	assert.Contains(t, strings.Join(warned.Plan.Notes, " "), changeWarningPrefix+"Ngày 1: C không mở cửa từ 12:09 đến 13:09")
	again, err := changes.Retravel(context.Background(), warned.Plan, party, model.AdjustmentChoice{Day: 1, Seq: 4, Mode: "walk"})
	require.NoError(t, err)
	assert.NotContains(t, strings.Join(again.Plan.Notes, " "), "C không mở cửa", "warnings of the change before are gone")

	_, err = changes.Alternative(context.Background(), plan, party, choice, at("08:00"))
	assert.ErrorContains(t, err, "C không mở cửa")
	found, _, err := changes.Ways(context.Background(), plan, party, 1, 1, at("08:00"))
	require.NoError(t, err)
	require.Len(t, found, 1, "nobody brought a motorbike, and nobody knows what a taxi one costs")
	assert.Equal(t, "walk", found[0].Mode)
	_, conflicts, err := changes.Ways(context.Background(), plan, party, 1, 1, at("09:30"))
	require.NoError(t, err)
	assert.Contains(t, strings.Join(conflicts, " "), "đã qua")
}

func TestDroppingAStopWorksOutTheNextLegAgain(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	dropped, err := changes.Alternative(context.Background(), legTestPlan("car"), party, model.AdjustmentChoice{Kind: model.AdjustDrop, Day: 1, Seq: 2}, at("08:00"))
	require.NoError(t, err)
	assert.Equal(t, 9.0, dropped.Plan.Days[0].Items[1].Travel.KM, "from A straight to C")
	assert.EqualValues(t, 100, dropped.Plan.Days[0].Return.FareHighVND)
}

func TestAChangedLegOfTheHotelNeedsARoad(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	roads := changes.(*adjustmentService).roads.(fixedRoads).table.Legs
	delete(roads, RoadKey{From: "B", To: "hotel", Mode: "motorbike"})
	drop := func(plan model.Plan, seq int) error {
		_, err := changes.Alternative(context.Background(), plan, party, model.AdjustmentChoice{Kind: model.AdjustDrop, Day: 1, Seq: seq}, at("08:00"))
		return err
	}
	first := legTestPlan("own_motorbike")
	first.Days[0].Items[0].PlaceID, first.Days[0].Items[1].PlaceID = "B", "A"
	assert.ErrorContains(t, drop(first, 1), "Không có đường đi từ khách sạn đến", "A becomes the first stop")
	assert.ErrorContains(t, drop(legTestPlan("own_motorbike"), 3), "đến khách sạn", "B becomes the last stop")
	require.NoError(t, drop(legTestPlan("own_motorbike"), 2), "the chặng of the hotel are the same as before")

	// Without its hotel in the catalog a chặng from there cannot be worked out for another stop.
	party = party[1:]
	assert.ErrorContains(t, drop(legTestPlan("car"), 1), "khách sạn")
	require.NoError(t, drop(legTestPlan("car"), 2))
}

func TestALegThatHadToStartAlreadyIsRefused(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	change := func(seq int, mode, now string) error {
		_, err := changes.Alternative(context.Background(), legTestPlan("car"), party,
			model.AdjustmentChoice{Kind: model.AdjustTravel, Day: 1, Seq: seq, Mode: mode}, at(now))
		return err
	}
	require.NoError(t, change(1, "walk", "08:00"), "an hour on foot to be at A at 09:00")
	assert.ErrorContains(t, change(1, "walk", "08:01"), "phải đi từ 08:00")
	require.NoError(t, change(2, "walk", "10:00"))
	assert.ErrorContains(t, change(2, "walk", "10:05"), "phải đi từ 10:00", "they left A five minutes ago")
}

func TestAFirstStopThatNeedsAnEarlierStartThanNowIsRefused(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	other := party[1]
	other.PlaceID, other.Name = "D", "D"
	party = append(party, other)
	legs := changes.(*adjustmentService).roads.(fixedRoads).table.Legs
	legs[RoadKey{From: "hotel", To: "D", Mode: "car"}] = RoadLeg{Minutes: 45, KM: 20}
	legs[RoadKey{From: "D", To: "B", Mode: "car"}] = RoadLeg{Minutes: 9, KM: 4.5}
	replace := func(now string) error {
		_, err := changes.Alternative(context.Background(), legTestPlan("car"), party,
			model.AdjustmentChoice{Kind: model.AdjustReplace, Day: 1, Seq: 1, PlaceID: "D"}, at(now))
		return err
	}
	require.NoError(t, replace("08:15"), "45 minutes by car to be at D at 09:00")
	assert.ErrorContains(t, replace("08:16"), "từ 08:15, đã quá giờ")
}

func TestAStopWithoutDestinationDoesNotBreakTheOthers(t *testing.T) {
	changes, party, _ := legTestChanges(t)
	party[1].DestinationID = ""
	_, err := changes.Retravel(context.Background(), legTestPlan("walk"), party, model.AdjustmentChoice{Day: 1, Seq: 2, Mode: "car"})
	require.NoError(t, err, "B still names the điểm đến")
	for i := range party {
		party[i].DestinationID = ""
	}
	_, err = changes.Retravel(context.Background(), legTestPlan("walk"), party, model.AdjustmentChoice{Day: 1, Seq: 2, Mode: "car"})
	assert.ErrorContains(t, err, "chưa có điểm đến")
	found, conflicts, err := changes.Ways(context.Background(), legTestPlan("walk"), party, 1, 2, at("08:00"))
	require.NoError(t, err)
	assert.Empty(t, found)
	assert.Contains(t, strings.Join(conflicts, " "), "chưa có điểm đến")
}

type alwaysAllowed struct{ RateLimiter }

func (alwaysAllowed) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return true, nil
}

func TestEnoughRealPricesReplaceTheAssumedFactor(t *testing.T) {
	_, _, prices := legTestChanges(t)
	travel := legTestDefaults()
	fares := NewFareService(prices, prices, alwaysAllowed{}, FareConfig{Travel: travel, ReportRate: RateRule{Count: 100}, MinPrices: 3, MinFactor: 0.5, MaxFactor: 3,
		Rides: map[string]map[string]Fare{"City": {"car": {BaseVND: 20000, BaseKM: 2, PerKMVND: 10000, FeeVND: [2]float64{1000, 3000},
			Hourly: [][4]float64{{0, 990, 1, 1.2}, {990, 1440, 1, 1.6}}}}}})
	ctx := context.Background()
	highAt := func(minute float64) int64 {
		found, err := fares.For(ctx, "city", 1)
		require.NoError(t, err)
		_, high := found["car"].cost(4.5, 9, rideAt(20, minute))
		return high
	}
	report := func(hour int, price int64) error {
		_, err := fares.Report(ctx, "u1", 1, RidePrice{DestinationID: "city", Mode: "car", KM: 4.5, Hour: hour, PriceVND: price})
		return err
	}
	// The published price of 4.5 km is 45000, the middle of the fee 2000.
	require.NoError(t, report(16, 47000))
	require.NoError(t, report(16, 65000))
	assert.EqualValues(t, 45000*1.2+3000, highAt(16*60), "two prices are not enough")
	require.NoError(t, report(16, 60500))
	assert.EqualValues(t, 45000*1.3+3000, highAt(16*60), "the middle one of the three")
	assert.EqualValues(t, 45000*1.3+3000, highAt(16*60+45), "the whole hour, across two assumed rows")
	assert.EqualValues(t, 45000*1.2+3000, highAt(15*60+59))
	assert.EqualValues(t, 45000*1.6+3000, highAt(17*60))

	kept := len(prices.stored)
	for _, price := range []int64{10000, 500000} {
		assert.ErrorAs(t, report(16, price), &model.InvalidFields{})
	}
	_, err := fares.Report(ctx, "u1", 1, RidePrice{DestinationID: "city", Mode: "motorbike", KM: 1, PriceVND: 10000})
	assert.ErrorAs(t, err, &model.InvalidFields{})
	assert.Len(t, prices.stored, kept, "a price far off is not kept")
}

func TestDayNotesTellDayOneFromDayTen(t *testing.T) {
	one, ten := changeWarning("Ngày 1 quá sức với 1 người trong nhóm"), changeWarning("Ngày 10: Chùa đã đóng cửa")
	notes := []string{one, ten, changeWarning("Cuối chuyến xe đang ở Chùa"), "Ngày 1 không có ghi chú này"}
	assert.Equal(t, []string{one}, dayNotes(notes, 1))
	assert.Equal(t, []string{ten}, dayNotes(notes, 10))
}
