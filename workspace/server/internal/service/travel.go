package service

import "math"

const (
	earthRadiusKM = 6371.0088
	minutesPerDay = 1440
)

// distanceKM is the solver's distance: a straight line over the ground (haversine_km in the worker's model.rs).
func distanceKM(latA, lonA, latB, lonB float64) float64 {
	const radian = math.Pi / 180
	dLat, dLon := (latB-latA)*radian, (lonB-lonA)*radian
	h := math.Pow(math.Sin(dLat/2), 2) + math.Cos(latA*radian)*math.Cos(latB*radian)*math.Pow(math.Sin(dLon/2), 2)
	return 2 * earthRadiusKM * math.Asin(math.Sqrt(h))
}

// travelMinutes is how long the solver would take for a distance when leaving at a minute of the day: travel_min in
// the worker's model.rs, so an adjusted lịch trình is judged like a suggested one. Keep the two the same.
func (d InstanceDefaults) travelMinutes(km, leaveMinute float64) float64 {
	remaining := 60 * km / d.Modes[d.TravelMode].SpeedKMH
	spent := 0.0
	// Speeds change with the time of day; one leg never needs more than a day of them.
	for range len(d.Buckets) + 1 {
		clock := math.Mod(leaveMinute+spent, minutesPerDay)
		for _, bucket := range d.Buckets {
			from, to, factor := bucket[0], bucket[1], bucket[2]
			if clock < from || clock >= to {
				continue
			}
			if remaining*factor <= to-clock {
				return spent + remaining*factor
			}
			remaining -= (to - clock) / factor
			spent += to - clock
			break
		}
	}
	// More than a day away: longer than any gap within one day.
	return spent + minutesPerDay
}
