package service

import "math"

const (
	earthRadiusKM = 6371.0088
	minutesPerDay = 1440
)

// RoadKey names a road by its two places and the way of travelling.
type RoadKey struct{ From, To, Mode string }

// RoadTable holds the roads of a điểm đến. When it is Known, a missing pair is a chặng nobody may take.
type RoadTable struct {
	Known bool
	Legs  map[RoadKey]RoadLeg
}

// Estimated tells that the điểm đến has no road data at all and is planned on straight lines.
//
// shortcut: straight lines for a điểm đến without any road rows, delete this and every caller's branch once
// workspace/seed/roads/roads.json is in the repo.
func (r RoadTable) Estimated() bool { return !r.Known }

// estimatedNote tells the member that a plan was made on straight lines.
func estimatedNote(destination string) string {
	return "Chưa có dữ liệu đường đi thật cho " + destination +
		"; quãng đường và thời gian di chuyển trong phương án này là ước tính theo đường thẳng, thực tế có thể lâu hơn."
}

// distanceKM is a straight line over the ground, as haversine_km in the worker's model.rs.
func distanceKM(latA, lonA, latB, lonB float64) float64 {
	const radian = math.Pi / 180
	dLat, dLon := (latB-latA)*radian, (lonB-lonA)*radian
	h := math.Pow(math.Sin(dLat/2), 2) + math.Cos(latA*radian)*math.Cos(latB*radian)*math.Pow(math.Sin(dLon/2), 2)
	return 2 * earthRadiusKM * math.Asin(math.Sqrt(h))
}

// straightMinutes is the time for a distance at the mode's own speed.
func (d InstanceDefaults) straightMinutes(km float64) float64 {
	return minutesPerHour * km / d.Modes[d.TravelMode].SpeedKMH
}

// travelMinutes is how long a road of so many minutes takes when leaving at a minute of the day: travel_min in
// the worker's model.rs, so an adjusted lịch trình is judged like a suggested one. Keep the two the same.
func (d InstanceDefaults) travelMinutes(roadMinutes, leaveMinute float64) float64 {
	factors := d.Modes[d.TravelMode].HourlyFactors
	remaining := roadMinutes
	spent := 0.0
	// Speeds change with the time of day; one leg never needs more than a day of them.
	for range len(factors) + 1 {
		clock := math.Mod(leaveMinute+spent, minutesPerDay)
		for _, bucket := range factors {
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
