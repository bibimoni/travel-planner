package service

import (
	"math"
	"time"
)

// sunTimes are sunrise and sunset on the local date of a moment, by the equations of NOAA's solar calculator, about a
// minute off at most outside the polar regions: https://gml.noaa.gov/grad/solcalc/solareqns.PDF
func sunTimes(at time.Time, lat, lon float64) (sunrise, sunset time.Time) {
	const (
		radian = math.Pi / 180
		// zenith is 90°50': the sun's own radius and the refraction of the air.
		zenith           = 90.833
		minutesPerDegree = 4.0
	)
	local := at.In(tripLocation)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	daysInYear := float64(time.Date(local.Year(), time.December, 31, 0, 0, 0, 0, time.UTC).YearDay())
	year := 2 * math.Pi / daysInYear * float64(local.YearDay()-1)
	equationOfTime := 229.18 * (0.000075 + 0.001868*math.Cos(year) - 0.032077*math.Sin(year) - 0.014615*math.Cos(2*year) - 0.040849*math.Sin(2*year))
	declination := 0.006918 - 0.399912*math.Cos(year) + 0.070257*math.Sin(year) - 0.006758*math.Cos(2*year) +
		0.000907*math.Sin(2*year) - 0.002697*math.Cos(3*year) + 0.00148*math.Sin(3*year)
	hourAngle := math.Acos(math.Cos(zenith*radian)/(math.Cos(lat*radian)*math.Cos(declination))-math.Tan(lat*radian)*math.Tan(declination)) / radian
	utc := func(angle float64) time.Time {
		return midnight.Add(minutesLong(minutesPerDay/2 - minutesPerDegree*(lon+angle) - equationOfTime)).In(tripLocation)
	}
	return utc(hourAngle), utc(-hourAngle)
}
