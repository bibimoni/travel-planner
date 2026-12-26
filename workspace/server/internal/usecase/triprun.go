package usecase

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// TripRunUsecase follows the lịch trình in force: Theo dõi tiến độ (UC-08-0001), Cấu hình theo dõi
// (UC-08-0002), Gửi đề xuất điều chỉnh (UC-08-0003), Áp dụng đề xuất điều chỉnh (UC-08-0004) and Xuất lịch trình
// (UC-08-0005).
type TripRunUsecase interface {
	Live(ctx context.Context, in *TripRunInput) (*LiveOutput, error)
	Export(ctx context.Context, in *TripRunInput) (*ExportOutput, error)
	TrackingSettings(ctx context.Context, in *TrackingSettingsInput) (*model.TrackingSettings, error)
	SaveTrackingSettings(ctx context.Context, in *SaveTrackingSettingsInput) (*model.TrackingSettings, error)
	Alternatives(ctx context.Context, in *AlternativesInput) (*AlternativesOutput, error)
	Propose(ctx context.Context, in *ProposeInput) (*AdjustmentOutput, error)
	// Rest and ProposeRest are UC-08-0003 for the rest of the chuyến đi: what is still ahead, and the đề xuất once it is solved.
	Rest(ctx context.Context, in *RestInput) (*RestOutput, error)
	ProposeRest(ctx context.Context, in *ProposeRestInput) (*AdjustmentOutput, error)
	PostAdjustment(ctx context.Context, in *AdjustmentInput) (*AdjustmentOutput, error)
	ApplyAdjustment(ctx context.Context, in *AdjustmentInput) (*AdjustmentOutput, error)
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
		// Adjustments are the pending proposals and the latest others, newest first; a note the reader may not see is
		// left out.
		Adjustments []model.Adjustment
		// Warnings are the cảnh báo that still matter, newest first, and Watch is the last look they come from.
		Warnings []model.Warning
		Watch    model.TripWatch
		// Facts are the sun and the holiday of each day with a stop.
		Facts map[int]model.DayFacts
	}

	ExportOutput struct {
		Trip model.Trip
		Plan model.Plan
		// Replaced are the earlier lịch trình, one for each applied đề xuất điều chỉnh, oldest first.
		Replaced []model.Plan
		Now      time.Time
	}

	TrackingSettingsInput struct{ UserID string }

	SaveTrackingSettingsInput struct {
		UserID   string
		Settings model.TrackingSettings
	}

	// AlternativesInput names a stop of the lịch trình the member was looking at, or nothing when they are unsure.
	AlternativesInput struct {
		UserID string
		TripID string
		PlanID string
		Day    int
		Seq    int
		// Travel asks for the other ways to get to the stop, or back to the hotel for one past the last stop.
		Travel bool
		// Refit asks instead for the smallest change that fits the members there are now, for the Trưởng nhóm.
		Refit bool
	}

	// AlternativesOutput holds one of three answers: the alternatives, the conflicts when none fits, or, for a member
	// who is unsure, the stops to choose from.
	AlternativesOutput struct {
		Plan model.Plan
		Now  time.Time
		// SendLink is where the member sends one; nothing is sent for them.
		SendLink     string
		Alternatives []model.Alternative
		Conflicts    []string
		Unsure       bool
		Stops        []model.ItineraryItem
	}

	ProposeInput struct {
		UserID   string
		TripID   string
		PlanID   string
		Choice   model.AdjustmentChoice
		Revision string
		Reason   string
		Note     string
	}

	// RestInput narrows the rest to some days; 0 leaves an end open. PlanID is the lịch trình the member was shown, if any.
	RestInput struct {
		UserID  string
		TripID  string
		PlanID  string
		FromDay int
		ToDay   int
		// SkipDestinationID takes that điểm đến out instead; FreeDays is the answer about its days, empty before one.
		SkipDestinationID string
		FreeDays          string
	}

	RestOutput struct {
		Part  service.PlanPart
		Asked service.AskedBefore
		// Options are the possible answers about the days of a skipped điểm đến.
		Options []service.SkipOption
	}

	ProposeRestInput struct {
		UserID string
		TripID string
		Part   service.PlanPart
		Limits model.PlanLimits
		Solved model.Plan
	}

	AdjustmentInput struct {
		UserID       string
		TripID       string
		AdjustmentID string
	}

	AdjustmentOutput struct{ Adjustment model.Adjustment }
)

type tripRunUsecase struct {
	trips   service.TripService
	members service.MemberService
	plans   service.PlanService
	users   service.UserService
	places  service.PlaceService
	changes service.AdjustmentService
	alerts  service.WarningService
	chat    service.MatrixService
	// parameters knows what the members declared.
	parameters service.PlanParameterService
	now        func() time.Time
}

func NewTripRunUsecase(trips service.TripService, members service.MemberService, plans service.PlanService, users service.UserService,
	places service.PlaceService, changes service.AdjustmentService, alerts service.WarningService, chat service.MatrixService,
	parameters service.PlanParameterService, now func() time.Time) TripRunUsecase {
	return &tripRunUsecase{trips: trips, members: members, plans: plans, users: users, places: places, changes: changes, alerts: alerts,
		chat: chat, parameters: parameters, now: now}
}

// Live supports UC-08-0001: what the device needs to work out the progress by itself.
func (u *tripRunUsecase) Live(ctx context.Context, in *TripRunInput) (*LiveOutput, error) {
	trip, role, plan, err := u.itinerary(ctx, in)
	if err != nil {
		return nil, err
	}
	proposals, err := u.changes.List(ctx, trip.ID)
	if err != nil {
		return nil, err
	}
	for i := range proposals {
		hideNote(&proposals[i], in.UserID, role)
	}
	settings, err := u.users.TrackingSettings(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	now := u.now()
	out := &LiveOutput{Trip: trip, Today: service.DayOfPlan(plan, now), Now: now, Settings: settings, Adjustments: proposals, Facts: u.alerts.Facts(plan)}
	if out.Watch, err = u.alerts.Watch(ctx, trip.ID); err != nil {
		return nil, err
	}
	if trip.Status == model.TripInProgress {
		if out.Warnings, err = u.alerts.Open(ctx, plan, now); err != nil {
			return nil, err
		}
	}
	plan.Days = plan.EveryDay()
	out.Plan = plan
	return out, nil
}

// Export is UC-08-0005: the lịch trình in force, for the member's own calendar.
func (u *tripRunUsecase) Export(ctx context.Context, in *TripRunInput) (*ExportOutput, error) {
	trip, _, plan, err := u.itinerary(ctx, in)
	if err != nil {
		return nil, err
	}
	replaced, err := u.changes.Replaced(ctx, trip.ID)
	if err != nil {
		return nil, err
	}
	return &ExportOutput{Trip: trip, Plan: plan, Replaced: replaced, Now: u.now()}, nil
}

// itinerary is the lịch trình in force, for a member, whatever the state of the chuyến đi.
func (u *tripRunUsecase) itinerary(ctx context.Context, in *TripRunInput) (model.Trip, model.MemberRole, model.Plan, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return model.Trip{}, "", model.Plan{}, err
	}
	if trip.ScheduleID == "" {
		return model.Trip{}, "", model.Plan{}, model.ErrNoItinerary
	}
	plan, err := u.plans.Get(ctx, trip.ScheduleID, trip.ID)
	return trip, role, plan, err
}

// running is the lịch trình in force of a chuyến đi whose lịch trình this person may adjust now, still the one with this id. The places
// are the ones it may use.
func (u *tripRunUsecase) running(ctx context.Context, userID, tripID, planID string) (model.Trip, model.Plan, []service.Place, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, tripID, userID)
	// UC-08-0003 1.2: after a member left, the Trưởng nhóm may also adjust a lịch trình that has not started.
	adjustable := trip.Status == model.TripInProgress || trip.Status == model.TripNotStarted && role == model.MemberLeader
	switch {
	case err != nil:
	case trip.Status == model.TripEnded:
		err = model.ErrTripEnded
	case !adjustable:
		err = model.ErrTripNotRunning
	case trip.ScheduleID == "":
		err = model.ErrNoItinerary
	case planID != "" && planID != trip.ScheduleID:
		err = model.ErrItineraryChanged
	}
	if err != nil {
		return model.Trip{}, model.Plan{}, nil, err
	}
	plan, err := u.plans.Get(ctx, trip.ScheduleID, trip.ID)
	if err != nil {
		return model.Trip{}, model.Plan{}, nil, err
	}
	places, err := u.places.Operating(ctx)
	return trip, plan, places, err
}

// Alternatives supports UC-08-0003 steps 4 and 5, and 3.1: nothing it answers is stored or told to anyone else.
func (u *tripRunUsecase) Alternatives(ctx context.Context, in *AlternativesInput) (*AlternativesOutput, error) {
	trip, plan, places, err := u.running(ctx, in.UserID, in.TripID, in.PlanID)
	if err != nil {
		return nil, err
	}
	out := &AlternativesOutput{Plan: plan, Now: u.now(), SendLink: tripLink(trip.ID) + "/live/report"}
	if in.Refit {
		var chosen model.Alternative
		if chosen, out.Conflicts, err = u.refit(ctx, trip, in.UserID, plan, places); err == nil && len(out.Conflicts) == 0 {
			out.Alternatives = []model.Alternative{chosen}
		}
		return out, err
	}
	if in.Day == 0 && in.Seq == 0 {
		out.Unsure, out.Stops = true, service.AheadStops(plan, u.now())
		return out, nil
	}
	list := u.changes.Alternatives
	if in.Travel {
		list = u.changes.Ways
	}
	out.Alternatives, out.Conflicts, err = list(ctx, plan, places, in.Day, in.Seq, u.now())
	return out, err
}

// refit is UC-08-0003 1.2, for the Trưởng nhóm who does not keep the lịch trình after a member left.
func (u *tripRunUsecase) refit(ctx context.Context, trip model.Trip, userID string, plan model.Plan, places []service.Place) (model.Alternative, []string, error) {
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return model.Alternative{}, nil, err
	}
	if !slices.ContainsFunc(members, func(member model.Member) bool { return member.UserID == userID && member.Role == model.MemberLeader }) {
		return model.Alternative{}, nil, model.ErrForbidden
	}
	needs, err := u.parameters.Needs(ctx, trip, members)
	if err != nil {
		return model.Alternative{}, nil, err
	}
	needs.Cost = func(changed model.Plan) int64 { return u.plans.CostPerPerson(changed, len(members)) }
	return u.changes.Refit(ctx, plan, places, needs, u.now())
}

// Propose supports UC-08-0003 step 6: the chosen alternative is worked out and checked again, then stored and posted.
func (u *tripRunUsecase) Propose(ctx context.Context, in *ProposeInput) (*AdjustmentOutput, error) {
	note, err := service.NewAdjustmentNote(in.Note)
	if err != nil {
		return nil, err
	}
	trip, plan, places, err := u.running(ctx, in.UserID, in.TripID, in.PlanID)
	if err != nil {
		return nil, err
	}
	var chosen model.Alternative
	if in.Choice.Kind == model.AdjustRefit {
		var conflicts []string
		if chosen, conflicts, err = u.refit(ctx, trip, in.UserID, plan, places); err == nil && len(conflicts) > 0 {
			err = model.AdjustmentInvalid(conflicts[0])
		}
	} else {
		chosen, err = u.changes.Alternative(ctx, plan, places, in.Choice, u.now())
	}
	if err != nil {
		return nil, err
	}
	if chosen.Revision != in.Revision {
		return nil, model.ErrItineraryChanged
	}
	return u.send(ctx, trip, plan, in.UserID, in.Reason, note, chosen)
}

// send stores a checked alternative as a đề xuất and tells the hội thoại.
func (u *tripRunUsecase) send(ctx context.Context, trip model.Trip, plan model.Plan, userID, reason, note string, chosen model.Alternative) (*AdjustmentOutput, error) {
	proposal, err := u.changes.Create(ctx, plan, userID, reason, note, chosen)
	if err != nil {
		return nil, err
	}
	// The sender learns of a failure from the proposal itself, which stays unposted until they post it again.
	proposal, err = u.post(ctx, trip, proposal)
	logSideEffect(ctx, err, "tell chat room about adjustment "+proposal.ID)
	return &AdjustmentOutput{Adjustment: proposal}, nil
}

func (u *tripRunUsecase) Rest(ctx context.Context, in *RestInput) (*RestOutput, error) {
	_, plan, places, err := u.running(ctx, in.UserID, in.TripID, in.PlanID)
	if err != nil {
		return nil, err
	}
	var part service.PlanPart
	var options []service.SkipOption
	if in.SkipDestinationID != "" {
		part, options, err = u.changes.Skip(plan, places, in.SkipDestinationID, in.FreeDays, u.now())
	} else {
		part, err = u.changes.Rest(plan, in.FromDay, in.ToDay, u.now())
	}
	if err != nil {
		return nil, err
	}
	asked, err := u.plans.Asked(ctx, part)
	if err != nil {
		return nil, err
	}
	return &RestOutput{Part: part, Asked: asked, Options: options}, nil
}

func (u *tripRunUsecase) ProposeRest(ctx context.Context, in *ProposeRestInput) (*AdjustmentOutput, error) {
	trip, plan, places, err := u.running(ctx, in.UserID, in.TripID, in.Part.Plan.ID)
	if err != nil {
		return nil, err
	}
	chosen, err := u.changes.Replan(ctx, plan, in.Solved, in.Part, in.Limits, places, u.now())
	if err != nil {
		return nil, err
	}
	reason := model.AdjustReasonOther
	if in.Limits != (model.PlanLimits{}) {
		reason = model.AdjustReasonTired
	}
	return u.send(ctx, trip, plan, in.UserID, reason, "", chosen)
}

// PostAdjustment is the retry of UC-08-0003 step 6: the author posts a stored proposal the hội thoại never got.
func (u *tripRunUsecase) PostAdjustment(ctx context.Context, in *AdjustmentInput) (*AdjustmentOutput, error) {
	trip, proposal, _, err := u.proposal(ctx, in)
	switch {
	case err != nil:
		return nil, err
	case proposal.Author.UserID != in.UserID:
		return nil, model.ErrForbidden
	case proposal.PostedAt != nil:
		return &AdjustmentOutput{Adjustment: proposal}, nil
	}
	if err := stillPending(proposal); err != nil {
		return nil, err
	}
	if proposal, err = u.post(ctx, trip, proposal); err != nil {
		return nil, fmt.Errorf("%w: post adjustment %s: %w", model.ErrUnavailable, proposal.ID, err)
	}
	return &AdjustmentOutput{Adjustment: proposal}, nil
}

// ApplyAdjustment is UC-08-0004: the Trưởng nhóm makes a pending proposal the lịch trình in force.
func (u *tripRunUsecase) ApplyAdjustment(ctx context.Context, in *AdjustmentInput) (*AdjustmentOutput, error) {
	trip, proposal, role, err := u.proposal(ctx, in)
	if err != nil {
		return nil, err
	}
	if role != model.MemberLeader {
		return nil, model.ErrForbidden
	}
	if err := stillPending(proposal); err != nil {
		return nil, err
	}
	current, err := u.plans.Get(ctx, proposal.BasePlanID, trip.ID)
	if err != nil {
		return nil, err
	}
	places, err := u.places.Operating(ctx)
	if err != nil {
		return nil, err
	}
	if err := u.changes.Check(ctx, current, proposal.Plan, places, u.now()); err != nil {
		return nil, err
	}
	proposal, err = u.changes.Apply(ctx, proposal.ID, trip.ID, in.UserID)
	if err != nil {
		return nil, err
	}
	logSideEffect(ctx, u.chat.SendNotice(ctx, chatRoom(trip), proposal.ID+":applied",
		"Lịch trình đã được điều chỉnh theo đề xuất của "+proposal.Author.DisplayName+": "+proposal.Summary+"."),
		"tell chat room about applied adjustment "+proposal.ID)
	return &AdjustmentOutput{Adjustment: proposal}, nil
}

// proposal loads one đề xuất điều chỉnh for a member.
func (u *tripRunUsecase) proposal(ctx context.Context, in *AdjustmentInput) (model.Trip, model.Adjustment, model.MemberRole, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return model.Trip{}, model.Adjustment{}, "", err
	}
	proposal, err := u.changes.Get(ctx, in.AdjustmentID, trip.ID)
	return trip, proposal, role, err
}

func stillPending(proposal model.Adjustment) error {
	switch proposal.Status {
	case model.AdjustmentPending:
		return nil
	case model.AdjustmentApplied:
		return model.ErrAdjustmentApplied
	}
	return model.ErrAdjustmentExpired
}

// post tells the hội thoại what would change, never the private note. The event id is the proposal's, so posting
// again after a lost answer shows one message.
func (u *tripRunUsecase) post(ctx context.Context, trip model.Trip, proposal model.Adjustment) (model.Adjustment, error) {
	err := u.chat.SendNotice(ctx, chatRoom(trip), proposal.ID+":proposed", proposal.Author.DisplayName+" đề xuất điều chỉnh lịch trình: "+
		proposal.Summary+". Trưởng nhóm xem và áp dụng tại "+tripLink(trip.ID)+"/live?adjustment="+proposal.ID)
	if err != nil {
		return proposal, err
	}
	posted := u.now()
	proposal.PostedAt = &posted
	// The room has it now, so record that even if the sender has left.
	return proposal, u.changes.MarkPosted(context.WithoutCancel(ctx), proposal.ID)
}

// hideNote leaves the private note to its author and to the Trưởng nhóm, who decides.
func hideNote(proposal *model.Adjustment, readerID string, role model.MemberRole) {
	if proposal.Author.UserID != readerID && role != model.MemberLeader {
		proposal.Note = ""
	}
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
