package service

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestBadWeatherLooksAtTheHoursOfTheVisitOnly(t *testing.T) {
	warnings := &warningService{config: WarningConfig{Rain: RainRule{Probability: 60, MMPerHour: 2.5}, Storm: StormRule{Codes: []int{95}, GustKMH: 62}}}
	stop := model.ItineraryItem{ArriveAt: at("09:30"), DepartAt: at("10:30")}
	wet := func(until string) WeatherHour {
		return WeatherHour{Until: at(until), RainMM: 3, RainProbability: 80}
	}
	for name, tc := range map[string]struct {
		hour WeatherHour
		now  string
		want model.WarningKind
	}{
		"rain while there":     {wet("11:00"), "08:00", model.WarnRain},
		"rain before":          {wet("09:00"), "08:00", ""},
		"rain after":           {wet("12:00"), "08:00", ""},
		"rain already over":    {wet("10:00"), "10:05", ""},
		"likely but light":     {WeatherHour{Until: at("10:00"), RainMM: 1, RainProbability: 90}, "08:00", ""},
		"heavy but unlikely":   {WeatherHour{Until: at("10:00"), RainMM: 9, RainProbability: 30}, "08:00", ""},
		"gusts without a code": {WeatherHour{Until: at("10:00"), GustKMH: 62}, "08:00", model.WarnStorm},
	} {
		assert.Equal(t, tc.want, warnings.badWeather([]WeatherHour{tc.hour}, stop, at(tc.now)), name)
	}
}
