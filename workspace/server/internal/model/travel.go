package model

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The ways of travelling a member can choose, as config, the road table and the worker name them.
const (
	TravelWalk         = "walk"
	TravelMotorbike    = "motorbike"
	TravelCar          = "car"
	TravelOwnMotorbike = "own_motorbike"
	TravelOwnCar       = "own_car"
)

var travelNames = map[string]string{
	TravelWalk: "đi bộ", TravelMotorbike: "xe máy công nghệ", TravelCar: "ô tô công nghệ",
	TravelOwnMotorbike: "xe máy của nhóm", TravelOwnCar: "ô tô của nhóm",
}

// TravelName is what a member reads for a way of travelling.
func TravelName(mode string) string { return travelNames[mode] }

// OwnVehicle tells whether the nhóm brings this vehicle itself, so that it stays where they leave it.
func OwnVehicle(mode string) bool { return mode == TravelOwnMotorbike || mode == TravelOwnCar }

// TravelLeg is one chặng: how the nhóm goes, and what it costs all of them together, from low to high.
type TravelLeg struct {
	Mode        string
	Minutes     float64
	KM          float64
	FareLowVND  int64
	FareHighVND int64
}

// Text is one chặng in words, with its fare when it has one.
func (l TravelLeg) Text() string {
	text := fmt.Sprintf("%s, khoảng %.0f phút (%.1f km)", TravelName(l.Mode), math.Ceil(l.Minutes), l.KM)
	if l.FareHighVND > 0 {
		text += fmt.Sprintf(", %s–%s đ cho cả nhóm", FormatVND(l.FareLowVND), FormatVND(l.FareHighVND))
	}
	return text
}

// FormatVND writes an amount the way members read it: 1.250.000.
func FormatVND(amount int64) string {
	digits := strconv.FormatInt(amount, 10)
	groups := make([]string, 0, (len(digits)+2)/3)
	for len(digits) > 3 {
		groups = append([]string{digits[len(digits)-3:]}, groups...)
		digits = digits[:len(digits)-3]
	}
	groups = append([]string{digits}, groups...)
	return strings.Join(groups, ".")
}

// DistanceKM is a straight line over the ground, as haversine_km in the worker's model.rs.
func DistanceKM(latA, lonA, latB, lonB float64) float64 {
	const earthRadiusKM, radian = 6371.0088, math.Pi / 180
	dLat, dLon := (latB-latA)*radian, (lonB-lonA)*radian
	h := math.Pow(math.Sin(dLat/2), 2) + math.Cos(latA*radian)*math.Cos(latB*radian)*math.Pow(math.Sin(dLon/2), 2)
	return 2 * earthRadiusKM * math.Asin(math.Sqrt(h))
}
