package usecase

import (
	"context"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// OutlineUsecase lets the thành viên agree on the KHUNG CHUYẾN ĐI before anything is planned.
type OutlineUsecase interface {
	Get(ctx context.Context, in *OutlineInput) (*OutlineOutput, error)
	// Save writes a draft over the version the member saw; Confirm also makes it the khung to plan from.
	Save(ctx context.Context, in *SaveOutlineInput) (*OutlineOutput, error)
	Confirm(ctx context.Context, in *OutlineInput) (*OutlineOutput, error)
	// Check fills in and judges a khung without storing it.
	Check(ctx context.Context, in *SaveOutlineInput) (*OutlineOutput, error)
}

type OutlineInput struct {
	UserID, TripID string
	// Version is the one the member confirms; unused by Get.
	Version int
}

type SaveOutlineInput struct {
	UserID, TripID string
	// Outline.Version is the version the member saw, 0 for the first khung.
	Outline model.Outline
	Confirm bool
}

type OutlineOutput struct{ Outline model.TripOutline }

type outlineUsecase struct {
	outlines service.OutlineService
	trips    service.TripService
	members  service.MemberService
}

func NewOutlineUsecase(outlines service.OutlineService, trips service.TripService, members service.MemberService) OutlineUsecase {
	return &outlineUsecase{outlines: outlines, trips: trips, members: members}
}

func (u *outlineUsecase) Get(ctx context.Context, in *OutlineInput) (*OutlineOutput, error) {
	trip, _, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	return outlineOutput(u.outlines.Get(ctx, trip))
}

func (u *outlineUsecase) Save(ctx context.Context, in *SaveOutlineInput) (*OutlineOutput, error) {
	trip, _, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	return outlineOutput(u.outlines.Save(ctx, trip, in.Outline, in.UserID, in.Confirm))
}

func (u *outlineUsecase) Confirm(ctx context.Context, in *OutlineInput) (*OutlineOutput, error) {
	trip, _, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	stored, err := u.outlines.Get(ctx, trip)
	if err != nil {
		return nil, err
	}
	if stored.Version != in.Version {
		return nil, model.ErrOutlineChanged
	}
	// Asking twice for the same version is not a change.
	if stored.Status == model.OutlineConfirmed {
		return &OutlineOutput{Outline: stored}, nil
	}
	return outlineOutput(u.outlines.Save(ctx, trip, stored.Outline, in.UserID, true))
}

func (u *outlineUsecase) Check(ctx context.Context, in *SaveOutlineInput) (*OutlineOutput, error) {
	trip, _, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	switch {
	case err != nil:
		return nil, err
	case trip.Status == model.TripEnded:
		return nil, model.ErrTripEnded
	case trip.Status != model.TripPlanning:
		return nil, model.ErrTripFinalized
	}
	outline := in.Outline
	problems, err := u.outlines.Check(ctx, trip, &outline)
	return outlineOutput(model.TripOutline{Outline: outline, Status: model.OutlineDraft, Problems: problems}, err)
}

func outlineOutput(outline model.TripOutline, err error) (*OutlineOutput, error) {
	if err != nil {
		return nil, err
	}
	return &OutlineOutput{Outline: outline}, nil
}
