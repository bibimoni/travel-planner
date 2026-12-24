package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func twoStays() PlanPart {
	outline := model.Outline{StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Stays:     []model.Stay{{DestinationID: "hn", Destination: "Hà Nội", Days: 2}, {DestinationID: "dn", Destination: "Đà Nẵng", Days: 2, Failed: "hết giờ"}},
		Transfers: []model.Transfer{{FromID: "hn", ToID: "dn", Mode: "flight"}}}
	return PlanPart{Plan: model.Plan{ID: "plan", StartDate: outline.StartDate, EndDate: outline.EndDate(), Outline: &outline}, From: 2, To: 3}
}

func TestAStayStaysFailedUntilAllOfItsDaysArePlanned(t *testing.T) {
	s := &planService{config: PlanConfig{Defaults: InstanceDefaults{DayStartMinute: 480, DayEndMinute: 1200}}}
	for to, failed := range map[int]string{3: "hết giờ", 4: ""} {
		whole := twoStays()
		whole.To = to
		stays := staysOf(whole)
		for _, stay := range stays {
			stay.plans = []model.Plan{{Days: []model.PlanDay{{Day: stay.part.From}}}}
		}
		assert.Equal(t, failed, s.joined(whole, stays, 0, 2).Outline.Stays[1].Failed, to)
	}
}
