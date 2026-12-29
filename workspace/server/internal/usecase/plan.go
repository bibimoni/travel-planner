package usecase

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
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
	// MemberDeparted reacts to someone who has left or been removed.
	MemberDeparted(ctx context.Context, trip model.Trip, userID string)
	Parameters(ctx context.Context, in *PlanParametersInput) (*PlanParametersOutput, error)
	Keep(ctx context.Context, in *KeepPlanInput) (*PlanOutput, error)
	ListKept(ctx context.Context, in *ListPlansInput) (*ListPlansOutput, error)
	History(ctx context.Context, in *ListPlansInput) (*PlanHistoryOutput, error)
	Get(ctx context.Context, in *GetPlanInput) (*PlanOutput, error)
	Paths(ctx context.Context, in *GetPlanInput) (*PlanPathsOutput, error)
	Delete(ctx context.Context, in *GetPlanInput) error
	Finalize(ctx context.Context, in *GetPlanInput) (*TripOutput, error)
	ChangeTravel(ctx context.Context, in *ChangeTravelInput) (*PlanOutput, error)
	ReportRidePrice(ctx context.Context, in *RidePriceInput) (*RideAdvice, error)
	SearchPlaces(ctx context.Context, in *SearchPlacesInput) (*SearchPlacesOutput, error)
}

type (
	PlanParameterMessage = service.PlanParameterMessage
	RideAdvice           = service.RideAdvice
	PlaceSearch          = service.PlaceSearch
	FoundPlace           = service.FoundPlace
)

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
		HotelPlaceID    string
		StartDate       string
		MustVisit       []string
		Avoid           []string
		TravelModes     []string
		OwnVehicle      string
		OwnVehicleDays  []int
		Inferred        *service.ConditionSet
		ExternalFactors map[string]any
		// DestinationID is used by a chuyến đi without a điểm đến; PlaceIDs are the places the member left in the shortlist.
		DestinationID string
		PlaceIDs      []string
		Limits        model.PlanLimits
		// Part keeps the other days of a phương án; Days, dates and own-vehicle days still speak of the whole trip.
		Part *service.PlanPart
		// OutlineVersion plans the whole confirmed khung of this version; it decides the days, the dates and the budget.
		OutlineVersion int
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

	PlanPathsOutput struct {
		PlanID string
		Days   []model.DayPaths
	}

	// ChangeTravelInput names one chặng by the stop it ends at, or by one past the last stop for the way to the hotel.
	ChangeTravelInput struct {
		UserID string
		TripID string
		PlanID string
		Day    int
		Seq    int
		Mode   string
	}

	// RidePriceInput is what a member paid for one vehicle; only the điểm đến is taken from the chuyến đi.
	RidePriceInput struct {
		UserID   string
		TripID   string
		Mode     string
		KM       float64
		Hour     int
		PriceVND int64
	}

	// SearchPlacesInput is one search of a member; without DestinationID it looks in the điểm đến of the chuyến đi.
	SearchPlacesInput struct {
		UserID        string
		TripID        string
		DestinationID string
		Text          string
		Category      string
	}

	SearchPlacesOutput struct {
		Destination string
		Found       PlaceSearch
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
		// CostPerPerson and Fits are for the nhóm as it is now; only the plan detail has them (UC-07-0004, UC-07-0005).
		CostPerPerson int64
		Fits          []model.MemberFit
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
	changes       service.AdjustmentService
	fares         service.FareService
	outlines      service.OutlineService
	maxDays       int
	maxPlanCount  int
	// resuggestTimeout bounds a gợi ý made again after the request that caused it has been answered.
	resuggestTimeout time.Duration
}

func NewPlanUsecase(plans service.PlanService, parameters service.PlanParameterService, trips service.TripService, members service.MemberService, places service.PlaceService, notifications service.NotificationService, matrix service.MatrixService,
	changes service.AdjustmentService, fares service.FareService, outlines service.OutlineService, maxDays, maxPlanCount int, resuggestTimeout time.Duration) PlanUsecase {
	return &planUsecase{plans: plans, parameters: parameters, trips: trips, members: members, places: places, notifications: notifications,
		matrix: matrix, changes: changes, fares: fares, outlines: outlines, maxDays: maxDays, maxPlanCount: maxPlanCount,
		resuggestTimeout: resuggestTimeout}
}

// Parameters is UC-05-0010's declaration-status view and UC-07-0001's parameter review.
func (u *planUsecase) Parameters(ctx context.Context, in *PlanParametersInput) (*PlanParametersOutput, error) {
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	sender := in.Sender
	sender.ViewerID = in.UserID
	parameters, err := u.parameters.Build(ctx, trip, sender)
	if err != nil {
		return nil, err
	}
	return &parameters, nil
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
	maxDays, budget := u.maxDays, in.BudgetVND
	if in.OutlineVersion > 0 {
		outline, err := u.outlines.Confirmed(ctx, trip, in.OutlineVersion)
		if err != nil {
			return nil, err
		}
		// The khung says where, when and for how much; a part of a phương án has the copy of its own.
		in.Part, in.StartDate, budget = service.WholeOutline(outline), outline.StartDate.Format(time.DateOnly), outline.BudgetVND
	}
	if in.Part != nil && in.Part.Plan.Outline != nil {
		maxDays = in.Part.Plan.Outline.DayCount()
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
	hotelID, ownVehicle, ownVehicleDays := in.HotelPlaceID, in.OwnVehicle, in.OwnVehicleDays
	if part := in.Part; part != nil {
		startDate, days = startDate.AddDate(0, 0, part.From-1), part.To-part.From+1
		hotelID = partHotel(part.Plan)
		ownVehicle, ownVehicleDays = service.VehicleWithin(part.From, part.To, ownVehicle, ownVehicleDays)
	}
	request, err := model.NewPlanRequest(model.PlanRequest{
		Days: days, PlanCount: planCount, BudgetVND: budget, MaxLegMinutes: in.MaxLegMinutes,
		HotelPlaceID: hotelID, MustVisit: in.MustVisit, Avoid: in.Avoid, PlaceIDs: in.PlaceIDs,
		TravelModes: in.TravelModes, OwnVehicle: ownVehicle, OwnVehicleDays: ownVehicleDays,
		Limits: in.Limits, AskedBy: in.UserID,
	}, maxDays, u.maxPlanCount)
	if err != nil {
		return nil, err
	}
	for _, ids := range []struct {
		field  string
		values []string
	}{{"must_visit", request.MustVisit}, {"avoid", request.Avoid}} {
		for _, id := range ids.values {
			if _, err := uuid.Parse(id); err != nil {
				return nil, model.InvalidFields{ids.field: model.RuleFormat}
			}
		}
	}
	declared, err := u.parameters.Declared(ctx, trip)
	if err != nil {
		return nil, err
	}
	plans, err := u.plans.Suggest(ctx, service.SuggestParams{
		TripID: trip.ID, RequestID: in.RequestID, Request: request, StartDate: startDate,
		Inferred: in.Inferred, ExternalFactors: in.ExternalFactors, HotelPlaceID: hotelID,
		DestinationID: in.DestinationID, Part: in.Part, Declared: declared,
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

// partHotel is the hotel the days of a phương án start from; empty for one from before the hotels were stored.
func partHotel(plan model.Plan) string {
	for _, day := range plan.Days {
		if day.EndBase != "" {
			return day.EndBase
		}
	}
	return ""
}

// MemberDeparted is what losing a member who had declared does. While the trip is đang lên kế hoạch the earlier
// phương án turn mất hiệu lực and new ones are suggested (UC-07-0001 1.2); a chốt lịch trình is reckoned again.
// shortcut: this runs in the API process and is not retried if the API stops before it ends.
func (u *planUsecase) MemberDeparted(ctx context.Context, trip model.Trip, userID string) {
	// The departure is already saved, so this goes on when the caller has gone.
	run, cancel := settling(ctx, u.resuggestTimeout)
	earlier, err := u.plans.Invalidate(run, trip.ID, userID)
	if err != nil {
		cancel()
		logSideEffect(ctx, err, "invalidate the plans of trip "+trip.ID)
		return
	}
	go func() {
		defer cancel()
		if earlier != nil {
			u.suggestAgain(run, trip, *earlier)
			return
		}
		logSideEffect(run, u.reckonAgain(run, trip.ID, userID), "reckon the itinerary of trip "+trip.ID+" again")
	}()
}

// reckonAgain is UC-03-0003 4.2 and UC-03-0004 3.2. The lịch trình itself stays: the Trưởng nhóm keeps it or
// sends a đề xuất điều chỉnh. Only the cost depends on who else goes, so a budget is all a declaration may have to change.
func (u *planUsecase) reckonAgain(ctx context.Context, tripID, departed string) error {
	// Read again: a chốt may have been saved just before the departure.
	trip, err := u.trips.Get(ctx, tripID)
	if err != nil || trip.ScheduleID == "" || trip.Status == model.TripEnded {
		return err
	}
	declared, err := u.parameters.DeclaredMemberLeft(ctx, trip, []model.Member{{UserID: departed}})
	if err != nil || !declared {
		return err
	}
	plan, err := u.plans.Get(ctx, trip.ScheduleID, trip.ID)
	if err != nil {
		return err
	}
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return err
	}
	before, cost := u.plans.CostPerPerson(plan, len(members)+1), u.plans.CostPerPerson(plan, len(members))
	below, err := u.parameters.BudgetsBelow(ctx, trip, members, cost)
	if err != nil {
		return err
	}
	change := "Chi phí dự kiến mỗi người thay đổi từ " + model.FormatVND(before) + " thành " + model.FormatVND(cost) + " đồng"
	for _, member := range members {
		if member.Role == model.MemberLeader {
			notify(ctx, u.notifications, []string{member.UserID}, model.NotificationEventPlanRecalculated,
				"Lịch trình “"+trip.Name+"” đã được tính lại", fmt.Sprintf("%s. Nếu giữ nguyên lịch trình, %d thành viên phải đổi khai báo. "+
					"Bạn có thể giữ nguyên hoặc gửi đề xuất điều chỉnh.", change, len(below)), tripLink(trip.ID)+"/itinerary")
		}
		if budget, ok := below[member.UserID]; ok {
			notify(ctx, u.notifications, []string{member.UserID}, model.NotificationEventBudgetTooLow,
				"Ngân sách của bạn thấp hơn chi phí của “"+trip.Name+"”", change+", cao hơn ngân sách "+model.FormatVND(budget)+
					" đồng bạn đã khai. Nếu nhóm giữ nguyên lịch trình, bạn cần nâng ngân sách.", tripLink(trip.ID))
		}
	}
	u.tellRoom(ctx, trip, uuid.NewString(), "Nhóm vừa thay đổi nên hệ thống đã tính lại chi phí của lịch trình đã chốt. "+
		"Lịch trình không thay đổi. Xem ở tab Lịch trình: "+tripLink(trip.ID)+"/itinerary")
	return nil
}

func (u *planUsecase) suggestAgain(ctx context.Context, trip model.Trip, earlier service.SuggestParams) {
	leader, plans, err := u.solveAgain(ctx, trip, earlier)
	if errors.Is(err, errReplaced) {
		return
	}
	// The web app turns this ending into a button to the tab.
	where := " Xem ở tab Lịch trình: " + tripLink(trip.ID) + "/itinerary"
	if err != nil {
		reason := "Hệ thống gặp lỗi khi lập phương án. Bạn có thể gợi ý lại."
		var refused *model.Error
		if errors.Is(err, model.ErrNoFeasiblePlan) || errors.As(err, &refused) && refused.Code == model.ErrNoFeasiblePlan.Code {
			reason = err.Error()
		} else {
			logSideEffect(ctx, err, "suggest again for trip "+trip.ID)
		}
		if leader != "" {
			// Which conditions conflict is for the Trưởng nhóm only (UC-07-0001, exception of 1.2).
			notify(ctx, u.notifications, []string{leader}, model.NotificationEventPlanResuggestFailed,
				"Chưa gợi ý lại được phương án cho “"+trip.Name+"”", reason, tripLink(trip.ID)+"/itinerary")
		}
		u.tellRoom(ctx, trip, uuid.NewString(), "Nhóm vừa thay đổi nên các phương án cũ đã mất hiệu lực, "+
			"nhưng hệ thống chưa lập được phương án mới. Bạn có thể gợi ý lại."+where)
		return
	}
	u.tellRoom(ctx, trip, plans[0].ID+":resuggested", "Nhóm vừa thay đổi nên các phương án cũ đã mất hiệu lực. "+
		"Hệ thống đã gợi ý lại phương án cho những người còn lại."+where)
}

// errReplaced ends a gợi ý quietly: another declared member left meanwhile, and that departure suggests again itself.
var errReplaced = errors.New("replaced by the suggestion of a later departure")

// solveAgain returns the Trưởng nhóm too: the yêu cầu needs a sender, and they are told when it fails.
func (u *planUsecase) solveAgain(ctx context.Context, trip model.Trip, earlier service.SuggestParams) (string, []model.Plan, error) {
	for {
		members, err := u.members.List(ctx, trip.GroupID)
		if err != nil {
			return "", nil, err
		}
		leader := ""
		for _, member := range members {
			if member.Role == model.MemberLeader {
				leader = member.UserID
			}
		}
		plans, err := u.solveFor(ctx, trip, earlier)
		replaced, checkErr := u.parameters.DeclaredMemberLeft(ctx, trip, members)
		switch {
		case replaced || err == nil && plans[0].Invalidated:
			return leader, nil, errReplaced
		case errors.Is(err, model.ErrGroupChanged) && checkErr == nil:
			// Whoever left had declared nothing, so no other gợi ý is coming: build this one again.
			continue
		case err != nil:
			return leader, nil, err
		}
		logSideEffect(ctx, checkErr, "check for a later departure from trip "+trip.ID)
		return leader, plans, u.plans.RecordSuggestion(ctx, leader, plans, true)
	}
}

func (u *planUsecase) solveFor(ctx context.Context, trip model.Trip, earlier service.SuggestParams) ([]model.Plan, error) {
	again, err := u.parameters.WithoutDeparted(ctx, trip, earlier)
	if err != nil {
		return nil, err
	}
	// Those who remain may be free for longer than one phương án can be.
	if again.Part == nil {
		again.Request.Days = min(again.Request.Days, u.maxDays)
	}
	plans, err := u.plans.Suggest(ctx, again)
	if err == nil && len(plans) == 0 {
		err = model.ErrNoFeasiblePlan
	}
	return plans, err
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

// ChangeTravel supports UC-07-0004: before chốt, another way to travel one chặng gives this member a new copy of the
// phương án. The one they opened stays as it is.
func (u *planUsecase) ChangeTravel(ctx context.Context, in *ChangeTravelInput) (*PlanOutput, error) {
	trip, err := u.writableMember(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	if trip.Status != model.TripPlanning {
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
	if plan.Invalidated {
		return nil, model.ErrPlanInvalid
	}
	places, err := u.places.Operating(ctx)
	if err != nil {
		return nil, err
	}
	changed, err := u.changes.Retravel(ctx, plan, places, model.AdjustmentChoice{Day: in.Day, Seq: in.Seq, Mode: in.Mode})
	if err != nil {
		return nil, err
	}
	copied, err := u.plans.SaveChanged(ctx, plan, changed.Plan)
	if err != nil {
		return nil, err
	}
	return &PlanOutput{Plan: copied}, nil
}

// ReportRidePrice tells the member what may be better than this ride, and keeps the price for the fares of later plans,
// without the person or the chuyến đi.
func (u *planUsecase) ReportRidePrice(ctx context.Context, in *RidePriceInput) (*RideAdvice, error) {
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	if trip.DestinationID == "" {
		return nil, model.InvalidFields{"destination_id": model.RuleRequired}
	}
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	advice, err := u.fares.Report(ctx, in.UserID, len(members), service.RidePrice{DestinationID: trip.DestinationID, Mode: in.Mode, KM: in.KM,
		Hour: in.Hour, PriceVND: in.PriceVND})
	if err != nil {
		return nil, err
	}
	return &advice, nil
}

// SearchPlaces supports UC-07-0001: a member looks for places a plan can use.
func (u *planUsecase) SearchPlaces(ctx context.Context, in *SearchPlacesInput) (*SearchPlacesOutput, error) {
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	wanted := cmp.Or(in.DestinationID, trip.DestinationID)
	if wanted == "" {
		return nil, model.InvalidFields{"destination_id": model.RuleRequired}
	}
	destinations, err := u.places.Destinations(ctx)
	if err != nil {
		return nil, err
	}
	index := slices.IndexFunc(destinations, func(choice service.DestinationChoice) bool { return choice.Destination.ID == wanted })
	if index < 0 {
		return nil, model.InvalidFields{"destination_id": model.RuleInvalid}
	}
	destination := destinations[index].Destination
	found, err := u.places.Search(ctx, service.PlaceQuery{Destination: destination, Text: in.Text, Category: in.Category})
	if err != nil {
		return nil, err
	}
	return &SearchPlacesOutput{Destination: destination.Name, Found: found}, nil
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
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	cost := u.plans.CostPerPerson(plan, len(members))
	fits, err := u.parameters.Fit(ctx, trip, members, plan, cost, in.UserID)
	if err != nil {
		return nil, err
	}
	return &PlanOutput{Plan: plan, ClosedPlaces: closed, CostPerPerson: cost, Fits: fits}, nil
}

// Paths is part of UC-07-0004: the chặng of one plan along the streets, for whoever may open it.
func (u *planUsecase) Paths(ctx context.Context, in *GetPlanInput) (*PlanPathsOutput, error) {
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
	days, err := u.plans.Paths(ctx, plan)
	if err != nil {
		return nil, err
	}
	return &PlanPathsOutput{PlanID: plan.ID, Days: days}, nil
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
	if plan.Outline != nil && slices.ContainsFunc(plan.Outline.Stays, func(stay model.Stay) bool { return stay.Failed != "" }) {
		return nil, model.ErrPlanIncomplete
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
