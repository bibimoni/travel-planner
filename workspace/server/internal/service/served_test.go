package service

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestServedPercentCountsTheWholeTrip(t *testing.T) {
	visit := func(day int, ids ...string) model.PlanDay {
		items := []model.ItineraryItem{}
		for _, id := range ids {
			items = append(items, model.ItineraryItem{DayNo: day, PlaceID: id})
		}
		return model.PlanDay{Day: day, Items: items}
	}
	plan := model.Plan{Outline: &model.Outline{Stays: []model.Stay{{DestinationID: "a", Days: 1}, {DestinationID: "b", Days: 1}}},
		Days: []model.PlanDay{visit(1, "a1", "a2"), visit(2, "b1")}}
	places := map[string][]string{"a": {"a1", "a2", "a3"}, "b": {"b1", "b2"}}
	worth := map[string]float64{"a1": 3, "a2": 1, "a3": 3, "b1": 1, "b2": 4}
	assert.Equal(t, 50, servedPercent(plan, places, func(id string) float64 { return worth[id] }), "3+1+1 of 3+3+4")
	assert.Equal(t, 100, servedPercent(plan, places, func(string) float64 { return 0.5 }))
	assert.Zero(t, servedPercent(model.Plan{Outline: plan.Outline}, places, func(string) float64 { return 1 }), "nothing planned serves nobody")
}
