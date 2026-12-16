package controller

import (
	"testing"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestPresentPlanShowsVisitTimesOnTheTripClock(t *testing.T) {
	stored := time.Date(2026, 12, 20, 1, 0, 0, 0, time.UTC) // 08:00 in Việt Nam
	plan := model.Plan{Days: []model.PlanDay{{Day: 1, Items: []model.ItineraryItem{
		{SeqNo: 1, ArriveAt: stored, DepartAt: stored.Add(time.Hour)},
	}}}}

	item := presentPlan(plan).Days[0].Items[0]

	if got := item.ArriveAt.Format(time.RFC3339); got != "2026-12-20T08:00:00+07:00" {
		t.Fatalf("arrive_at = %s, want 2026-12-20T08:00:00+07:00", got)
	}
	if got := item.DepartAt.Format(time.RFC3339); got != "2026-12-20T09:00:00+07:00" {
		t.Fatalf("depart_at = %s, want 2026-12-20T09:00:00+07:00", got)
	}
}
