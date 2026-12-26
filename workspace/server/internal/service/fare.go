package service

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// Fare is what one vehicle costs on one chặng, and how many of them the nhóm needs. Walking has the zero fare.
// The worker works out the same high end from solverMode (leg_cost in its model.rs): keep the two the same.
type Fare struct {
	BaseVND      float64 `json:"base_vnd"`
	BaseKM       float64 `json:"base_km"`
	PerKMVND     float64 `json:"per_km_vnd"`
	PerMinuteVND float64 `json:"per_minute_vnd"`
	// FeeVND is added to every ride, from low to high.
	FeeVND [2]float64 `json:"fee_vnd"`
	// FeeShare is the share of the fare that takes the place of FeeVND on rides from the day FeeShareFrom (YYYY-MM-DD) on.
	FeeShare     float64 `json:"fee_share,omitempty"`
	FeeShareFrom string  `json:"fee_share_from,omitempty"`
	// Hourly are [from minute, to minute, low, high] over a day, multiples of the price; empty means always 1.
	Hourly   [][4]float64 `json:"hourly"`
	Vehicles int          `json:"vehicles"`
}

// published is the price of one vehicle before the hour and the fee.
func (f Fare) published(km, minutes float64) float64 {
	if km <= 0 {
		return 0
	}
	beyond := max(km-f.BaseKM, 0)
	return f.BaseVND + f.PerKMVND*beyond + f.PerMinuteVND*minutes*beyond/km
}

// shared tells whether the fee of a ride on that day is a share of its fare.
func (f Fare) shared(day time.Time) bool {
	return f.FeeShare > 0 && day.In(tripLocation).Format(time.DateOnly) >= f.FeeShareFrom
}

// cost is what the nhóm pays for a chặng that leaves at that time, from low to high.
func (f Fare) cost(km, minutes float64, leaves time.Time) (low, high int64) {
	price := f.published(km, minutes)
	if price == 0 {
		return 0, 0
	}
	factors := [2]float64{1, 1}
	clock := clockMinute(leaves)
	for _, row := range f.Hourly {
		if clock >= row[0] && clock < row[1] {
			factors = [2]float64{row[2], row[3]}
		}
	}
	total := func(end int) int64 {
		fare := price * factors[end]
		fee := f.FeeVND[end]
		if f.shared(leaves) {
			fee = fare * f.FeeShare
		}
		return int64(math.Round((fare + fee) * float64(f.Vehicles)))
	}
	return total(0), total(1)
}

// FareConfig holds the published prices; every điểm đến is named as in the catalog.
type FareConfig struct {
	Rides map[string]map[string]Fare
	// Everywhere are the ways that cost the same in every điểm đến: walking and the fuel of an own vehicle.
	Everywhere map[string]Fare
	// Travel holds the seats, speeds and hours of every mode.
	Travel InstanceDefaults
	// A real price replaces the assumed hourly factor from MinPrices on; one outside MinFactor to MaxFactor times the
	// published price is not kept.
	MinPrices int
	MinFactor float64
	MaxFactor float64
	// WaitHours is how many hours ahead a member is told that waiting would be cheaper.
	WaitHours int
	// RideSource and FuelSource are where the prices were published.
	RideSource PriceSource
	FuelSource PriceSource
	// ReportRate is how many prices one account may send.
	ReportRate RateRule
}

// PriceSource is a page with prices and the day they were published, as YYYY-MM-DD.
type PriceSource struct{ URL, PublishedOn string }

// FareService knows what every way of travelling costs.
type FareService interface {
	// For returns the fares of a nhóm of so many people in one điểm đến. A way without a known price is missing.
	For(ctx context.Context, destinationID string, people int) (map[string]Fare, error)
	// Notes tell the member where the prices of a plan are from.
	Notes(plan model.Plan) []string
	// Report compares what a member is asked to pay for one vehicle with the other ways, for so many people, and stores
	// it unless the account has sent its share of prices. A price too far from the published one to be true is refused.
	// The account is only counted, never stored with the price.
	Report(ctx context.Context, account string, people int, price RidePrice) (RideAdvice, error)
}

// RidePrice is a real price of one vehicle in a điểm đến. It never carries the person or the chuyến đi.
type RidePrice = repository.RidePrice

type fareService struct {
	prices repository.FareRepository
	places repository.PlaceRepository
	limits RateLimiter
	config FareConfig
}

func NewFareService(prices repository.FareRepository, places repository.PlaceRepository,
	limits RateLimiter, config FareConfig) FareService {
	return &fareService{prices: prices, places: places, limits: limits, config: config}
}

func (s *fareService) For(ctx context.Context, destinationID string, people int) (map[string]Fare, error) {
	destination, err := s.places.DestinationByID(ctx, destinationID)
	if err != nil {
		return nil, fmt.Errorf("read the điểm đến of the fares: %w", err)
	}
	prices, err := s.prices.Prices(ctx, destinationID)
	if err != nil {
		return nil, err
	}
	fares := map[string]Fare{}
	for _, known := range []map[string]Fare{s.config.Everywhere, s.config.Rides[destination.Name]} {
		for mode, fare := range known {
			fare.Vehicles = vehiclesFor(people, s.config.Travel.Modes[mode].Seats)
			fare.Hourly = s.realFactors(mode, fare, prices)
			fares[mode] = fare
		}
	}
	return fares, nil
}

// vehiclesFor is how many vehicles so many people need; a way without seats counts as one.
func vehiclesFor(people, seats int) int {
	if seats <= 0 {
		return 1
	}
	return max((people+seats-1)/seats, 1)
}

// realFactors puts the middle real price in the place of the assumed range, for every hour with enough of them.
func (s *fareService) realFactors(mode string, fare Fare, prices []RidePrice) [][4]float64 {
	byHour := map[int][]float64{}
	for _, price := range prices {
		if price.Mode == mode {
			byHour[price.Hour] = append(byHour[price.Hour], s.factorOf(price, fare))
		}
	}
	rows := fare.Hourly
	for hour, factors := range byHour {
		if len(factors) >= s.config.MinPrices {
			slices.Sort(factors)
			middle := (factors[(len(factors)-1)/2] + factors[len(factors)/2]) / 2
			rows = withFactor(rows, float64(hour)*minutesPerHour, float64(hour+1)*minutesPerHour, middle)
		}
	}
	return rows
}

// factorOf is a real price as a multiple of the published one, without the platform fee.
//
// shortcut: prices are stored without a day, so all are read with today's fee rule; near the change the factor of an
// older one is off by the difference of the two fees (a few percent). Store the day if that matters.
func (s *fareService) factorOf(price RidePrice, fare Fare) float64 {
	travel := s.config.Travel
	minutes := travel.travelMinutes(price.Mode, minutesPerHour*price.KM/travel.Modes[price.Mode].SpeedKMH, float64(price.Hour)*minutesPerHour)
	paid := float64(price.PriceVND) - (fare.FeeVND[0]+fare.FeeVND[1])/2
	if fare.shared(time.Now()) {
		paid = float64(price.PriceVND) / (1 + fare.FeeShare)
	}
	return paid / fare.published(price.KM, minutes)
}

// withFactor cuts a span of the day out of the rows and gives it one factor.
func withFactor(rows [][4]float64, from, to, factor float64) [][4]float64 {
	cut := [][4]float64{{from, to, factor, factor}}
	for _, row := range rows {
		if row[0] < from {
			cut = append(cut, [4]float64{row[0], min(row[1], from), row[2], row[3]})
		}
		if row[1] > to {
			cut = append(cut, [4]float64{max(row[0], to), row[1], row[2], row[3]})
		}
	}
	slices.SortFunc(cut, func(a, b [4]float64) int { return cmp.Compare(a[0], b[0]) })
	return cut
}

func (s *fareService) Report(ctx context.Context, account string, people int, price RidePrice) (RideAdvice, error) {
	destination, err := s.places.DestinationByID(ctx, price.DestinationID)
	if err != nil {
		return RideAdvice{}, fmt.Errorf("read the điểm đến of a ride price: %w", err)
	}
	fare, ok := s.config.Rides[destination.Name][price.Mode]
	if !ok {
		return RideAdvice{}, model.InvalidFields{"travel_mode": model.RuleNotAllowed}
	}
	if factor := s.factorOf(price, fare); factor < s.config.MinFactor || factor > s.config.MaxFactor {
		return RideAdvice{}, model.InvalidFields{"price_vnd": model.RuleInvalid}
	}
	fares, err := s.For(ctx, price.DestinationID, people)
	if err != nil {
		return RideAdvice{}, err
	}
	advice := s.compare(fares, price, time.Now())
	// Last, so that a refused price does not count.
	allowed, err := s.limits.Allow(ctx, "ride-price:"+account, s.config.ReportRate.Count, s.config.ReportRate.Window)
	if err != nil || !allowed {
		return advice, err
	}
	advice.Stored = true
	return advice, s.prices.SavePrice(ctx, price)
}

func (s *fareService) Notes(plan model.Plan) []string {
	var ride, fuel bool
	legs := allLegs(plan)
	for _, leg := range legs {
		ride = ride || (leg.FareHighVND > 0 && !model.OwnVehicle(leg.Mode))
		fuel = fuel || (leg.FareHighVND > 0 && model.OwnVehicle(leg.Mode))
	}
	var notes []string
	if len(legs) > 0 {
		notes = append(notes, travelTimeNote)
	}
	if ride {
		notes = append(notes, fmt.Sprintf("Giá xe công nghệ là khoảng ước tính từ bảng giá công bố ngày %s (%s) và mức tăng theo giờ do hệ thống giả định; "+
			"chưa gồm phí cầu đường, bến bãi. Tổng chi phí tính theo mức cao.", s.config.RideSource.PublishedOn, s.config.RideSource.URL))
		if note := s.shareNote(plan); note != "" {
			notes = append(notes, note)
		}
	}
	if fuel {
		notes = append(notes, fmt.Sprintf("Chi phí xe của nhóm chỉ gồm xăng, theo giá ngày %s (%s) và mức tiêu thụ giả định; chưa gồm phí gửi xe.",
			s.config.FuelSource.PublishedOn, s.config.FuelSource.URL))
	}
	return notes
}

// shareNote tells the member that rides from a day on carry the fee as a share of the fare.
func (s *fareService) shareNote(plan model.Plan) string {
	for _, rides := range s.config.Rides {
		for _, fare := range rides {
			for _, day := range plan.Days {
				if len(day.Items) == 0 || !fare.shared(day.Items[0].ArriveAt) {
					continue
				}
				from, _ := time.Parse(time.DateOnly, fare.FeeShareFrom) // checked when the config was loaded
				return fmt.Sprintf("Từ ngày %s, phí nền tảng của xe công nghệ là %.4g%% giá cước.", from.Format("02/01/2006"), fare.FeeShare*100)
			}
		}
	}
	return ""
}

func allLegs(plan model.Plan) (legs []model.TravelLeg) {
	for _, day := range plan.Days {
		for _, stop := range day.Items {
			if stop.Travel != nil {
				legs = append(legs, *stop.Travel)
			}
		}
		if day.Return != nil {
			legs = append(legs, *day.Return)
		}
	}
	return legs
}

const travelTimeNote = "Thời gian đi đường là ước tính theo bản đồ đường và khung giờ trong ngày; hãy chừa thêm thời gian."

const longWalkNote = "Một số chặng đi bộ dài hơn thường lệ vì ngân sách không đủ cho xe công nghệ."

// longWalkNotes tells the member that the solver had to go above the usual walking limit.
func longWalkNotes(solved SolvedPlan) []string {
	for _, day := range solved.Days {
		if day.ReturnTravel.Long || slices.ContainsFunc(day.Visits, func(visit SolvedVisit) bool { return visit.Travel.Long }) {
			return []string{longWalkNote}
		}
	}
	return nil
}

// noFareNote tells the member why a way of travelling is not used.
func noFareNote(mode, destination string) string {
	return "Chưa có bảng giá " + model.TravelName(mode) + " ở " + destination + " nên phương án không dùng cách đi này."
}
