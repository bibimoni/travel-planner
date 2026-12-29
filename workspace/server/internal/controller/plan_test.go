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

func TestPresentPlanTotalSaysWhenItLeavesOutUnknownFees(t *testing.T) {
	known := model.Plan{
		TotalCostVND: 120000,
		Days: []model.PlanDay{{Day: 1, Items: []model.ItineraryItem{
			{SeqNo: 1, EstCostVND: 120000, FeeUnknown: false},
		}}},
	}
	if note := presentPlan(known).TotalCostNote; note != "" {
		t.Fatalf("known fees total note = %q, want empty", note)
	}

	unknown := model.Plan{
		TotalCostVND: 120000,
		Days: []model.PlanDay{{Day: 1, Items: []model.ItineraryItem{
			{SeqNo: 1, EstCostVND: 120000},
			{SeqNo: 2, EstCostVND: 0, FeeUnknown: true},
		}}},
	}
	if note := presentPlan(unknown).TotalCostNote; note != model.PlanTotalUnknownFeeNote {
		t.Fatalf("unknown fee total note = %q, want %q", note, model.PlanTotalUnknownFeeNote)
	}
}
