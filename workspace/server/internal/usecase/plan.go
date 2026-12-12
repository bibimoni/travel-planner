package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// PlanUsecase is the phương án family: Gợi ý phương án (UC-07-0001), Giữ phương án
// (UC-07-0002) and Xem chi tiết phương án (UC-07-0004, the view part).
type PlanUsecase interface {
	Suggest(ctx context.Context, in *SuggestPlanInput) (*PlanOutput, error)
	Keep(ctx context.Context, in *KeepPlanInput) (*PlanOutput, error)
	ListKept(ctx context.Context, in *ListPlansInput) (*ListPlansOutput, error)
	Get(ctx context.Context, in *GetPlanInput) (*PlanOutput, error)
}

type (
	// SuggestPlanInput is one Gợi ý phương án; the dates come from the trip or the body.
	SuggestPlanInput struct {
		UserID        string
		TripID        string
		RequestID     string
		Days          int
		BudgetVND     int64
		MaxLegMinutes *float64
		StartDate     string
		MustVisit     []string
		Avoid         []string
	}

	KeepPlanInput struct {
		UserID string
		TripID string
		PlanID string
		Name   string
	}

	ListPlansInput struct {
		UserID   string
		TripID   string
		OnlyKept bool
	}

	GetPlanInput struct {
		UserID string
		TripID string
		PlanID string
	}

	PlanOutput struct {
		Plan model.Plan
	}

	ListPlansOutput struct {
		Plans []model.Plan
	}
)

type planUsecase struct {
	plans   service.PlanService
	trips   service.TripService
	members service.MemberService
	// daySpan is the trip direction the plan must fit: how many days a suggestion may use.
	maxDays int
}

func NewPlanUsecase(plans service.PlanService, trips service.TripService, members service.MemberService, maxDays int) PlanUsecase {
	return &planUsecase{plans: plans, trips: trips, members: members, maxDays: maxDays}
}

// Suggest is UC-07-0001: the member is in an active chuyến đi, so the solver is asked for
// plans built from the whole nhóm's preferences.
func (u *planUsecase) Suggest(ctx context.Context, in *SuggestPlanInput) (*PlanOutput, error) {
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	if trip.Status == model.TripEnded {
		return nil, model.ErrTripEnded
	}
	startDate, err := planStartDate(trip, in.StartDate)
	if err != nil {
		return nil, err
	}
	days := in.Days
	if days <= 0 && !trip.EndDate.IsZero() {
		days = int(trip.EndDate.Sub(startDate).Hours()/24) + 1
	}
	request, err := model.NewPlanRequest(model.PlanRequest{
		Days: days, BudgetVND: in.BudgetVND, MaxLegMinutes: in.MaxLegMinutes,
		MustVisit: in.MustVisit, Avoid: in.Avoid,
	}, u.maxDays)
	if err != nil {
		return nil, err
	}
	plan, err := u.plans.Suggest(ctx, service.SuggestParams{
		TripID: trip.ID, RequestID: in.RequestID, Request: request, StartDate: startDate,
	})
	if err != nil {
		return nil, err
	}
	return &PlanOutput{Plan: plan}, nil
}

// Keep is UC-07-0002: a member of an active chuyến đi keeps a plan, optionally named.
func (u *planUsecase) Keep(ctx context.Context, in *KeepPlanInput) (*PlanOutput, error) {
	trip, err := u.writableMember(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	planID, err := planIDOf(in.PlanID)
	if err != nil {
		return nil, err
	}
	plan, err := u.plans.Keep(ctx, service.KeepParams{
		TripID: trip.ID, ConversationID: trip.ConversationID, PlanID: planID,
		UserID: in.UserID, Name: in.Name,
	})
	if err != nil {
		return nil, err
	}
	return &PlanOutput{Plan: plan}, nil
}

// ListKept is UC-07-0002's kept list: every member of the chuyến đi sees who kept what.
func (u *planUsecase) ListKept(ctx context.Context, in *ListPlansInput) (*ListPlansOutput, error) {
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	// This slice only shows kept phương án; a suggested one belongs to the request that
	// asked for it.
	plans, err := u.plans.ListKept(ctx, trip.ID)
	if err != nil {
		return nil, err
	}
	return &ListPlansOutput{Plans: plans}, nil
}

// Get is UC-07-0004: a member opens one plan in full.
func (u *planUsecase) Get(ctx context.Context, in *GetPlanInput) (*PlanOutput, error) {
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	planID, err := planIDOf(in.PlanID)
	if err != nil {
		return nil, err
	}
	plan, err := u.plans.Get(ctx, planID, trip.ID)
	if err != nil {
		return nil, err
	}
	return &PlanOutput{Plan: plan}, nil
}

// planStartDate prefers the day the member chose once, then the trip's own dates, then
// today: a suggestion always has dates to put its times on.
func planStartDate(trip model.Trip, asked string) (time.Time, error) {
	location, err := time.LoadLocation(service.TripTimeZone)
	if err != nil {
		return time.Time{}, err
	}
	if asked != "" {
		parsed, err := time.ParseInLocation(time.DateOnly, asked, location)
		if err != nil {
			return time.Time{}, model.InvalidFields{"start_date": model.RuleFormat}
		}
		return parsed, nil
	}
	if !trip.StartDate.IsZero() {
		return trip.StartDate, nil
	}
	now := time.Now().In(location)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location), nil
}

func planIDOf(planID string) (string, error) {
	if _, err := uuid.Parse(planID); err != nil {
		return "", model.InvalidFields{"plan_id": model.RuleFormat}
	}
	return planID, nil
}

func (u *planUsecase) member(ctx context.Context, tripID, userID string) (model.Trip, error) {
	trip, err := u.trips.Get(ctx, tripID)
	if err != nil {
		return model.Trip{}, err
	}
	_, err = u.members.TripRole(ctx, trip.ID, userID)
	if errors.Is(err, model.ErrNotFound) {
		// A non-member never learns that the chuyến đi exists.
		return model.Trip{}, model.ErrTripNotFound
	}
	if err != nil {
		return model.Trip{}, err
	}
	return trip, nil
}

func (u *planUsecase) writableMember(ctx context.Context, tripID, userID string) (model.Trip, error) {
	trip, err := u.member(ctx, tripID, userID)
	if err != nil {
		return model.Trip{}, err
	}
	if trip.Status == model.TripEnded {
		return model.Trip{}, model.ErrTripEnded
	}
	return trip, nil
}
