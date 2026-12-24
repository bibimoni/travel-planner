package service

import (
	"context"
	"time"
)

// TrafficSource answers how long a chặng takes with the traffic of now. Every error means: use the estimate.
type TrafficSource interface {
	// Minutes takes a way of travelling as the road table names it.
	Minutes(ctx context.Context, mode string, from, to RoadPoint, leave time.Time) (float64, error)
	// Covers tells whether traffic matters for this way of travelling.
	Covers(mode string) bool
}

// WeatherSource answers the forecast around a position, hour by hour for today and tomorrow. Every error means that
// nobody knows the weather.
type WeatherSource interface {
	Hours(ctx context.Context, lat, lon float64) ([]WeatherHour, error)
}

// WeatherHour is the forecast for the hour that ends at Until.
type WeatherHour struct {
	Until           time.Time `json:"until"`
	RainMM          float64   `json:"rain_mm"`
	RainProbability float64   `json:"rain_probability"`
	GustKMH         float64   `json:"gust_kmh"`
	// Code is a WMO weather code.
	Code int `json:"code"`
}
