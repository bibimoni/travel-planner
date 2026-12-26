package service

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// The kinds of RideOption.
const (
	RideWait  = "wait"
	RideOther = "ride"
	RideWalk  = "walk"
)

// RideAdvice compares the price of a ride with the other ways to go the same distance, for the whole nhóm.
type RideAdvice struct {
	Stored  bool
	PaidVND int64
	// Vehicles is how many of the ride the nhóm needs.
	Vehicles                  int
	UsualLowVND, UsualHighVND int64
	// Better are the ways that cost less even at their high end, cheapest first.
	Better []RideOption
}

// RideOption is one other way. Its price is an estimate, as every fare here.
type RideOption struct {
	Kind            string
	Mode            string
	Hour            int
	Minutes         float64
	LowVND, HighVND int64
}

// compare looks at the same ride a little later, the other rides now, and walking when it is not too far.
func (s *fareService) compare(fares map[string]Fare, price RidePrice, today time.Time) RideAdvice {
	travel := s.config.Travel
	at := func(mode string, hour int) RideOption {
		day := today.In(tripLocation)
		leaves := time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, tripLocation)
		option := RideOption{Kind: RideOther, Mode: mode, Hour: hour,
			Minutes: travel.travelMinutes(mode, minutesPerHour*price.KM/travel.Modes[mode].SpeedKMH, clockMinute(leaves))}
		option.LowVND, option.HighVND = fares[mode].cost(price.KM, option.Minutes, leaves)
		return option
	}
	now := at(price.Mode, price.Hour)
	advice := RideAdvice{Vehicles: fares[price.Mode].Vehicles, UsualLowVND: now.LowVND, UsualHighVND: now.HighVND}
	advice.PaidVND = price.PriceVND * int64(advice.Vehicles)
	for hour := price.Hour + 1; hour <= min(price.Hour+s.config.WaitHours, minutesPerDay/minutesPerHour-1); hour++ {
		// Waiting longer has to save more than waiting less.
		if later := at(price.Mode, hour); later.HighVND < advice.PaidVND &&
			!slices.ContainsFunc(advice.Better, func(sooner RideOption) bool { return sooner.HighVND <= later.HighVND }) {
			later.Kind = RideWait
			advice.Better = append(advice.Better, later)
		}
	}
	for mode := range fares {
		if mode == price.Mode || model.OwnVehicle(mode) {
			continue
		}
		option := at(mode, price.Hour)
		if mode == model.TravelWalk {
			option.Kind = RideWalk
			if option.Minutes > travel.Modes[mode].MaxMinutes {
				continue
			}
		}
		if option.HighVND < advice.PaidVND {
			advice.Better = append(advice.Better, option)
		}
	}
	slices.SortFunc(advice.Better, func(a, b RideOption) int {
		return cmp.Or(cmp.Compare(a.HighVND, b.HighVND), cmp.Compare(a.Hour, b.Hour), cmp.Compare(a.Mode, b.Mode))
	})
	return advice
}

// Text says it in one sentence a member can act on.
func (a RideAdvice) Text() string {
	if len(a.Better) == 0 {
		return "Chưa thấy cách nào chắc chắn rẻ hơn giá này."
	}
	best := a.Better[0]
	switch best.Kind {
	case RideWalk:
		return fmt.Sprintf("Đi bộ khoảng %d phút thì không mất tiền xe.", int(math.Ceil(best.Minutes)))
	case RideWait:
		return fmt.Sprintf("Đợi đến khoảng %d giờ có thể rẻ hơn: ước tính %s–%s.", best.Hour, model.FormatVND(best.LowVND), model.FormatVND(best.HighVND))
	}
	return fmt.Sprintf("Đi %s có thể rẻ hơn: ước tính %s–%s.", model.TravelName(best.Mode), model.FormatVND(best.LowVND), model.FormatVND(best.HighVND))
}
