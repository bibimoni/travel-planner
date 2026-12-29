package usecase

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// ReplanUsecase is UC-08-0003 for the rest of a running chuyến đi, without the assistant.
type ReplanUsecase interface {
	ProposeRest(ctx context.Context, in *ReplanInput) (*ReplanOutput, error)
}

type (
	// ReplanInput names what to change; PlanID is the lịch trình the member was shown. FromDay and ToDay narrow the rest,
	// 0 leaves an end open. BudgetVND is for the whole chuyến đi, 0 keeps the one asked for before.
	ReplanInput struct {
		UserID            string
		TripID            string
		PlanID            string
		FromDay           int
		ToDay             int
		SkipDestinationID string
		FreeDays          string
		Lighter           bool
		Limits            model.PlanLimits
		BudgetVND         int64
	}

	// ReplanOutput is the đề xuất, or, when a skipped điểm đến leaves days nobody decided about, what can be done with them.
	ReplanOutput struct {
		Adjustment *model.Adjustment
		FreeDays   []service.SkipOption
	}
)

// ReplanConfig bounds the limits for the rest of a running chuyến đi.
type ReplanConfig struct {
	// Lighter fills the limits of a member who only asks for lighter days.
	Lighter                      model.PlanLimits
	DayStartMinute, DayEndMinute int
}

// limits fills in what a member who asks for lighter days gave no number for.
func (c ReplanConfig) limits(asked model.PlanLimits, lighter bool) model.PlanLimits {
	if lighter {
		asked.MaxStopsPerDay = cmp.Or(asked.MaxStopsPerDay, c.Lighter.MaxStopsPerDay)
		asked.DayStart = cmp.Or(asked.DayStart, c.Lighter.DayStart)
		asked.Pace = cmp.Or(asked.Pace, c.Lighter.Pace)
	}
	return asked
}

// refused lists the limits no day can keep to.
func (c ReplanConfig) refused(limits model.PlanLimits) (fields []string) {
	if limits.MaxStopsPerDay < 0 {
		fields = append(fields, maxStopsField)
	}
	if limits.DayStart != "" {
		at, err := time.Parse(service.ClockLayout, limits.DayStart)
		if minute := at.Hour()*60 + at.Minute(); err != nil || minute < c.DayStartMinute || minute >= c.DayEndMinute {
			fields = append(fields, dayStartField)
		}
	}
	if limits.Pace != "" && !slices.Contains(paces, limits.Pace) {
		fields = append(fields, paceField)
	}
	return fields
}

type replanUsecase struct {
	plans  PlanUsecase
	runs   TripRunUsecase
	config ReplanConfig
}

func NewReplanUsecase(plans PlanUsecase, runs TripRunUsecase, config ReplanConfig) ReplanUsecase {
	return &replanUsecase{plans: plans, runs: runs, config: config}
}

func (u *replanUsecase) ProposeRest(ctx context.Context, in *ReplanInput) (*ReplanOutput, error) {
	limits := u.config.limits(in.Limits, in.Lighter)
	invalid := model.InvalidFields{}
	for _, field := range u.config.refused(limits) {
		invalid[field] = model.RuleInvalid
	}
	if in.BudgetVND < 0 {
		invalid["budget_vnd"] = model.RuleInvalid
	}
	if in.SkipDestinationID != "" {
		if _, err := uuid.Parse(in.SkipDestinationID); err != nil {
			invalid["skip_destination_id"] = model.RuleFormat
		}
	}
	if in.FreeDays != "" && !slices.Contains(service.FreeDayChoices(), in.FreeDays) {
		invalid[freeDaysField] = model.RuleNotAllowed
	}
	if len(invalid) > 0 {
		return nil, invalid
	}
	found, err := u.runs.Rest(ctx, &RestInput{UserID: in.UserID, TripID: in.TripID, PlanID: in.PlanID, FromDay: in.FromDay, ToDay: in.ToDay,
		SkipDestinationID: in.SkipDestinationID, FreeDays: in.FreeDays})
	if err != nil {
		return nil, err
	}
	if in.SkipDestinationID != "" && in.FreeDays == "" {
		return &ReplanOutput{FreeDays: found.Options}, nil
	}
	solved := found.Part.Plan
	if !found.Part.SkipNeedsNoPlanning() {
		asked, one := found.Asked, 1
		out, err := u.plans.Suggest(ctx, &SuggestPlanInput{UserID: in.UserID, TripID: in.TripID, PlanCount: &one,
			BudgetVND: cmp.Or(in.BudgetVND, asked.BudgetVND), MaxLegMinutes: asked.MaxLegMinutes, MustVisit: asked.MustVisit, Avoid: asked.Avoid,
			TravelModes: asked.TravelModes, OwnVehicle: asked.OwnVehicle, OwnVehicleDays: asked.OwnVehicleDays, Limits: limits, Part: &found.Part})
		if err != nil {
			return nil, err
		}
		solved = out.Plan
	}
	sent, err := u.runs.ProposeRest(ctx, &ProposeRestInput{UserID: in.UserID, TripID: in.TripID, Part: found.Part, Limits: limits, Solved: solved})
	if err != nil {
		return nil, err
	}
	return &ReplanOutput{Adjustment: &sent.Adjustment}, nil
}
