package usecase

import (
	"context"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// TripRunUsecase follows the lịch trình in force: Theo dõi tiến độ (UC-08-0001), Cấu hình theo dõi
// (UC-08-0002) and Xuất lịch trình (UC-08-0005).
type TripRunUsecase interface {
	Live(ctx context.Context, in *TripRunInput) (*LiveOutput, error)
	Export(ctx context.Context, in *TripRunInput) (*ExportOutput, error)
	TrackingSettings(ctx context.Context, in *TrackingSettingsInput) (*model.TrackingSettings, error)
	SaveTrackingSettings(ctx context.Context, in *SaveTrackingSettingsInput) (*model.TrackingSettings, error)
}

type (
	TripRunInput struct {
		UserID string
		TripID string
	}

	LiveOutput struct {
		Trip model.Trip
		// Plan is the lịch trình in force, with every day of the chuyến đi, those without a stop included.
		Plan model.Plan
		// Today is the number of the plan's day that is Now in Vietnam, 0 before and after the plan.
		Today    int
		Now      time.Time
		Settings model.TrackingSettings
	}

	ExportOutput struct {
		Trip model.Trip
		Plan model.Plan
		Now  time.Time
	}

	TrackingSettingsInput struct{ UserID string }

	SaveTrackingSettingsInput struct {
		UserID   string
		Settings model.TrackingSettings
	}
)

type tripRunUsecase struct {
	trips   service.TripService
	members service.MemberService
	plans   service.PlanService
	users   service.UserService
}

func NewTripRunUsecase(trips service.TripService, members service.MemberService, plans service.PlanService, users service.UserService) TripRunUsecase {
	return &tripRunUsecase{trips: trips, members: members, plans: plans, users: users}
}

// Live supports UC-08-0001: what the device needs to work out the progress by itself.
func (u *tripRunUsecase) Live(ctx context.Context, in *TripRunInput) (*LiveOutput, error) {
	trip, plan, err := u.itinerary(ctx, in)
	if err != nil {
		return nil, err
	}
	settings, err := u.users.TrackingSettings(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	today, err := service.DayOfPlan(plan, now)
	if err != nil {
		return nil, err
	}
	stops := map[int][]model.ItineraryItem{}
	for _, day := range plan.Days {
		stops[day.Day] = day.Items
	}
	plan.Days = nil
	for date := plan.StartDate; !date.After(plan.EndDate); date = date.AddDate(0, 0, 1) {
		number := len(plan.Days) + 1
		plan.Days = append(plan.Days, model.PlanDay{Day: number, Items: stops[number]})
	}
	return &LiveOutput{Trip: trip, Plan: plan, Today: today, Now: now, Settings: settings}, nil
}

// Export is UC-08-0005: the lịch trình in force, for the member's own calendar.
func (u *tripRunUsecase) Export(ctx context.Context, in *TripRunInput) (*ExportOutput, error) {
	trip, plan, err := u.itinerary(ctx, in)
	if err != nil {
		return nil, err
	}
	return &ExportOutput{Trip: trip, Plan: plan, Now: time.Now()}, nil
}

// itinerary is the lịch trình in force, for a member, whatever the state of the chuyến đi.
func (u *tripRunUsecase) itinerary(ctx context.Context, in *TripRunInput) (model.Trip, model.Plan, error) {
	trip, _, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return model.Trip{}, model.Plan{}, err
	}
	if trip.ScheduleID == "" {
		return model.Trip{}, model.Plan{}, model.ErrNoItinerary
	}
	plan, err := u.plans.Get(ctx, trip.ScheduleID, trip.ID)
	return trip, plan, err
}

func (u *tripRunUsecase) TrackingSettings(ctx context.Context, in *TrackingSettingsInput) (*model.TrackingSettings, error) {
	settings, err := u.users.TrackingSettings(ctx, in.UserID)
	return &settings, err
}

func (u *tripRunUsecase) SaveTrackingSettings(ctx context.Context, in *SaveTrackingSettingsInput) (*model.TrackingSettings, error) {
	if err := in.Settings.Validate(); err != nil {
		return nil, err
	}
	if err := u.users.SaveTrackingSettings(ctx, in.UserID, in.Settings); err != nil {
		return nil, err
	}
	return &in.Settings, nil
}
