package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// PlanUsecase is the phương án family: Gợi ý phương án (UC-07-0001), Giữ phương án
// (UC-07-0002), Xem chi tiết phương án (UC-07-0004, the view part) and Chốt phương án (UC-07-0006).
type PlanUsecase interface {
	Suggest(ctx context.Context, in *SuggestPlanInput) (*PlanOutput, error)
	// MemberDeparted reacts to someone who has left or been removed; trip is as it was before.
	MemberDeparted(ctx context.Context, trip model.Trip, userID string)
	Parameters(ctx context.Context, in *PlanParametersInput) (*PlanParametersOutput, error)
	Keep(ctx context.Context, in *KeepPlanInput) (*PlanOutput, error)
	ListKept(ctx context.Context, in *ListPlansInput) (*ListPlansOutput, error)
	History(ctx context.Context, in *ListPlansInput) (*PlanHistoryOutput, error)
	Get(ctx context.Context, in *GetPlanInput) (*PlanOutput, error)
	Delete(ctx context.Context, in *GetPlanInput) error
	Finalize(ctx context.Context, in *GetPlanInput) (*TripOutput, error)
}

type PlanParameterMessage = service.PlanParameterMessage

type (
	// SuggestPlanInput is one Gợi ý phương án; the dates come from the trip or the body.
	SuggestPlanInput struct {
		UserID          string
		TripID          string
		RequestID       string
		Days            int
		PlanCount       *int
		BudgetVND       int64
		MaxLegMinutes   *float64
		StartDate       string
		MustVisit       []string
		Avoid           []string
		Inferred        *service.ConditionSet
		ExternalFactors map[string]any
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

	PlanParametersInput struct {
		UserID string
		TripID string
		Sender service.PlanParameterInput
	}

	PlanParametersOutput = service.PlanParameters

	PlanOutput struct {
		Plan               model.Plan
		Plans              []model.Plan
		Requested          int
		Found              int
		DiversitySatisfied bool
		// ClosedPlaces make the plan invalid for chốt; only Get fills it.
		ClosedPlaces []service.PlaceChoice
	}

	ListPlansOutput struct {
		Plans []model.Plan
	}

	PlanHistoryOutput struct {
		Runs []model.SuggestionRun
	}
)

type planUsecase struct {
	plans         service.PlanService
	parameters    service.PlanParameterService
	trips         service.TripService
	members       service.MemberService
	places        service.PlaceService
	notifications service.NotificationService
	matrix        service.MatrixService
	maxDays       int
	maxPlanCount  int
}

func NewPlanUsecase(plans service.PlanService, parameters service.PlanParameterService, trips service.TripService, members service.MemberService, places service.PlaceService, notifications service.NotificationService, matrix service.MatrixService, maxDays, maxPlanCount int) PlanUsecase {
	return &planUsecase{plans: plans, parameters: parameters, trips: trips, members: members, places: places, notifications: notifications,
		matrix: matrix, maxDays: maxDays, maxPlanCount: maxPlanCount}
}

// Parameters is UC-05-0010's declaration-status view and UC-07-0001's parameter review.
func (u *planUsecase) Parameters(ctx context.Context, in *PlanParametersInput) (*PlanParametersOutput, error) {
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	parameters, err := u.parameters.Build(ctx, trip, in.Sender)
	if err != nil {
		return nil, err
	}
	visible := parameters.VisibleTo(in.UserID)
	return &visible, nil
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
	planCount := service.DefaultPlanCount
	if in.PlanCount != nil {
		planCount = *in.PlanCount
	}
	request, err := model.NewPlanRequest(model.PlanRequest{
		Days: days, PlanCount: planCount, BudgetVND: in.BudgetVND, MaxLegMinutes: in.MaxLegMinutes,
		MustVisit: in.MustVisit, Avoid: in.Avoid, AskedBy: in.UserID,
	}, u.maxDays, u.maxPlanCount)
	if err != nil {
		return nil, err
	}
	plans, err := u.plans.Suggest(ctx, service.SuggestParams{
		TripID: trip.ID, RequestID: in.RequestID, Request: request, StartDate: startDate,
		Inferred: in.Inferred, ExternalFactors: in.ExternalFactors,
	})
	if err != nil {
		return nil, err
	}
	if len(plans) == 0 {
		return nil, model.ErrNoFeasiblePlan
	}
	// A gợi ý from the trợ lý already has its yêu cầu; one from the button gets one here (UC-07-0001 10.2).
	if in.RequestID == "" {
		logSideEffect(ctx, u.plans.RecordSuggestion(ctx, in.UserID, plans, false), "record the suggestion history of trip "+trip.ID)
	}
	found := len(plans)
	return &PlanOutput{Plan: plans[0], Plans: plans, Requested: request.PlanCount, Found: found,
		DiversitySatisfied: found == request.PlanCount}, nil
}

// resuggestLimit bounds a gợi ý made again after the request that caused it has been answered.
const resuggestLimit = 5 * time.Minute

// MemberDeparted is UC-07-0001 1.2: while the trip is đang lên kế hoạch, losing a member who had declared
// makes the earlier phương án mất hiệu lực, and new ones are suggested for those who remain.
// shortcut: the new gợi ý runs in this process and is not retried if the API stops before it ends.
func (u *planUsecase) MemberDeparted(ctx context.Context, trip model.Trip, userID string) {
	if trip.Status != model.TripPlanning {
		return
	}
	again, err := u.plans.Invalidate(ctx, trip.ID, userID)
	if err != nil || again == nil {
		logSideEffect(ctx, err, "invalidate the plans of trip "+trip.ID)
		return
	}
	run, cancel := settling(ctx, resuggestLimit)
	go func() {
		defer cancel()
		u.suggestAgain(run, trip, *again)
	}()
}

func (u *planUsecase) suggestAgain(ctx context.Context, trip model.Trip, again model.Resuggestion) {
	// The web app turns this ending into a button to the tab.
	where := " Xem ở tab Lịch trình: " + tripLink(trip.ID) + "/itinerary"
	plans, err := u.plans.Suggest(ctx, service.SuggestParams{TripID: trip.ID, Request: again.Request, StartDate: again.StartDate})
	if err != nil || len(plans) == 0 {
		logSideEffect(ctx, err, "suggest again for trip "+trip.ID)
		u.tellRoom(ctx, trip, uuid.NewString(), "Nhóm vừa thay đổi nên các phương án cũ đã mất hiệu lực, "+
			"nhưng hệ thống chưa lập được phương án mới. Bạn có thể gợi ý lại."+where)
		return
	}
	// The yêu cầu needs a sender, and every nhóm has a Trưởng nhóm.
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		logSideEffect(ctx, err, "list members of trip "+trip.ID)
		return
	}
	for _, member := range members {
		if member.Role == model.MemberLeader {
			logSideEffect(ctx, u.plans.RecordSuggestion(ctx, member.UserID, plans, true),
				"record the new suggestion of trip "+trip.ID)
		}
	}
	u.tellRoom(ctx, trip, plans[0].ID+":resuggested", "Nhóm vừa thay đổi nên các phương án cũ đã mất hiệu lực. "+
		"Hệ thống đã gợi ý lại phương án cho những người còn lại."+where)
}

func (u *planUsecase) tellRoom(ctx context.Context, trip model.Trip, eventID, text string) {
	logSideEffect(ctx, u.matrix.SendNotice(ctx, chatRoom(trip), eventID, text), "tell chat room about trip "+trip.ID)
}

// History is UC-07-0001 10.2: a member looks back at their own earlier gợi ý of this chuyến đi.
func (u *planUsecase) History(ctx context.Context, in *ListPlansInput) (*PlanHistoryOutput, error) {
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	runs, err := u.plans.History(ctx, trip.ID, in.UserID)
	if err != nil {
		return nil, err
	}
	return &PlanHistoryOutput{Runs: runs}, nil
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
	// The link is the reference to the phương án; the web app turns it into a button.
	logSideEffect(ctx, u.matrix.SendNotice(ctx, chatRoom(trip), plan.ID+":kept",
		plan.KeptByName+" đã lưu phương án “"+plan.Title+"”. Xem phương án tại "+tripLink(trip.ID)+"/plans/"+plan.ID),
		"tell chat room about kept plan "+plan.ID)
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
	closed, err := u.places.ClosedIn(ctx, plan)
	if err != nil {
		return nil, err
	}
	return &PlanOutput{Plan: plan, ClosedPlaces: closed}, nil
}

// Finalize is UC-07-0006: the Trưởng nhóm makes one kept phương án the lịch trình of the chuyến đi.
func (u *planUsecase) Finalize(ctx context.Context, in *GetPlanInput) (*TripOutput, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	switch {
	case err != nil:
		return nil, err
	case role != model.MemberLeader:
		return nil, model.ErrForbidden
	case trip.Status == model.TripEnded:
		return nil, model.ErrTripEnded
	case trip.Status != model.TripPlanning:
		return nil, model.ErrTripFinalized
	}
	planID, err := planIDOf(in.PlanID)
	if err != nil {
		return nil, err
	}
	plan, err := u.plans.Get(ctx, planID, trip.ID)
	if err != nil {
		return nil, err
	}
	closed, err := u.places.ClosedIn(ctx, plan)
	if err != nil {
		return nil, err
	}
	if plan.Invalidated {
		return nil, model.ErrPlanInvalid
	}
	if len(closed) > 0 {
		names := make([]string, 0, len(closed))
		for _, place := range closed {
			names = append(names, place.Name)
		}
		return nil, model.PlanInvalid(names)
	}
	trip, err = u.trips.SetSchedule(ctx, trip.ID, plan.ID, in.UserID, time.Now())
	if err != nil {
		return nil, err
	}
	logSideEffect(ctx, u.matrix.SendNotice(ctx, chatRoom(trip), plan.ID+":finalized",
		"Phương án “"+plan.Title+"” đã được chốt làm lịch trình của chuyến đi."), "tell chat room about finalized plan "+plan.ID)
	members, err := u.members.List(ctx, trip.GroupID)
	logSideEffect(ctx, err, "list members to notify about finalized plan "+plan.ID)
	notify(ctx, u.notifications, memberIDs(members), model.NotificationEventPlanFinalized, "Phương án đã được chốt",
		"Chuyến đi “"+trip.Name+"” sẽ theo phương án “"+plan.Title+"”.", tripLink(trip.ID))
	return &TripOutput{Trip: trip}, nil
}

// Delete is UC-07-0003: only one kept phương án is soft-deleted; a moderator tells its owner afterwards.
func (u *planUsecase) Delete(ctx context.Context, in *GetPlanInput) error {
	trip, err := u.writableMember(ctx, in.TripID, in.UserID)
	if err != nil {
		return err
	}
	planID, err := planIDOf(in.PlanID)
	if err != nil {
		return err
	}
	role, err := u.members.TripRole(ctx, trip.ID, in.UserID)
	if err != nil {
		return err
	}
	deleted, err := u.plans.Delete(ctx, service.DeletePlanParams{
		PlanID: planID, TripID: trip.ID, UserID: in.UserID, CanModerate: role.AtLeast(model.MemberDeputy),
	})
	if err != nil || deleted.KeptBy == in.UserID {
		return err
	}
	actor := in.UserID
	members, listErr := u.members.List(ctx, trip.GroupID)
	if listErr == nil {
		for _, member := range members {
			if member.UserID == in.UserID {
				actor = member.DisplayName
			}
		}
	}
	if notifyErr := u.notifications.Notify(ctx, []string{deleted.KeptBy}, model.NotificationEventPlanDeleted,
		model.NotificationPayload{Title: "Phương án đã bị xóa", Body: actor + " đã xóa phương án " + deleted.Title + "."},
		[]model.NotificationChannel{model.NotifyChannelInApp}); notifyErr != nil {
		logger.Get(ctx).Error().Err(notifyErr).Msg("notify deleted plan owner")
	}
	return nil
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
