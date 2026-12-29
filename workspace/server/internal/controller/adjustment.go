package controller

import (
	"errors"
	"io"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// Alternatives supports UC-08-0003 steps 2 to 5; refit is 1.2.
//
//	@Summary		Preview what can be done with one stop
//	@Description	The wire method is QUERY (RFC 10008); GET is only a documentation stand-in because Swagger 2.0 has no QUERY method. Saves nothing and tells nobody. With a stop: the alternatives (kind travel: the other ways to get there), or conflicts saying why none fits. Without one, for a member who is unsure: a question and the stops that can still change. With refit, for the Trưởng nhóm after a member left: the one alternative that drops the fewest stops to fit the remaining members, or conflicts.
//	@Tags			adjustments
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string				true	"Trip id (UUID)"
//	@Param			body	body		alternativesRequest	false	"The stop, by the plan_id, day and seq that /live gave"
//	@Success		200		{object}	response.OKBody{data=alternativesResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"TRIP_NOT_RUNNING; TRIP_ENDED; NO_ITINERARY; ITINERARY_CHANGED"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT; errors.plan_id, errors.day, errors.seq: REQUIRED, INVALID_TYPE; errors.seq: INVALID"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/adjustments/alternatives [get]
func (tc *TripRunController) Alternatives() gin.HandlerFunc {
	return Invoke(toAlternativesInput, tc.uc.Alternatives, writeAlternatives)
}

// AgentAlternatives is UC-08-0003 1.1: the same preview, for the sender of a run. The assistant cannot send a proposal:
// step 5 is the sender's own, at send_link.
//
//	@Summary	Preview what can be done with one stop, for this run's sender (run token only)
//	@Tags		agent
//	@Accept		json
//	@Produce	json
//	@Param		body	body		alternativesRequest	false	"Empty for the stops that can still change; then plan_id, day and seq"
//	@Success	200		{object}	response.OKBody{data=alternativesResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_NOT_RUNNING; TRIP_ENDED; NO_ITINERARY; ITINERARY_CHANGED"
//	@Failure	410		{object}	response.ErrorBody	"RUN_GONE"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.plan_id, errors.day, errors.seq: REQUIRED, INVALID_TYPE; errors.seq: INVALID"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/agent/adjust-itinerary [post]
func (tc *TripRunController) AgentAlternatives() gin.HandlerFunc {
	return Invoke(toAgentAlternativesInput, tc.uc.Alternatives, writeAlternatives)
}

// Propose supports UC-08-0003 step 6.
//
//	@Summary		Send one alternative to the group as an adjustment proposal
//	@Description	Repeat what the preview gave: plan_id, kind, day, seq, place_id or travel_mode, and revision. posted is false when the chat did not get the message: post it again with /post. Only the author and the Trưởng nhóm read the note.
//	@Tags			adjustments
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string			true	"Trip id (UUID)"
//	@Param			body	body		proposeRequest	true	"The chosen alternative, the reason and a private note"
//	@Success		201		{object}	response.OKBody{data=adjustmentResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"TRIP_NOT_RUNNING; TRIP_ENDED; NO_ITINERARY; ITINERARY_CHANGED; ADJUSTMENT_INVALID; TOO_MANY_PENDING_ADJUSTMENTS"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT; errors.plan_id, errors.kind, errors.day, errors.seq, errors.revision, errors.reason: REQUIRED, INVALID_TYPE; errors.kind, errors.reason: NOT_ALLOWED; errors.seq: INVALID; errors.note: TOO_LONG"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/adjustments [post]
func (tc *TripRunController) Propose() gin.HandlerFunc {
	return Invoke(toProposeInput, tc.uc.Propose, writeProposed)
}

// PostAdjustment supports the last exception of UC-08-0003: posting again what the hội thoại did not get.
//
//	@Summary		Post a proposal to the chat again
//	@Description	For its author, while it is pending. A proposal already posted is answered as it is.
//	@Tags			adjustments
//	@Produce		json
//	@Param			trip_id			path		string	true	"Trip id (UUID)"
//	@Param			adjustment_id	path		string	true	"Adjustment id (UUID)"
//	@Success		200				{object}	response.OKBody{data=adjustmentResponse}
//	@Failure		401				{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403				{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure		404				{object}	response.ErrorBody	"TRIP_NOT_FOUND; ADJUSTMENT_NOT_FOUND"
//	@Failure		409				{object}	response.ErrorBody	"ADJUSTMENT_EXPIRED; ADJUSTMENT_APPLIED"
//	@Failure		422				{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id, errors.adjustment_id: INVALID_FORMAT"
//	@Failure		500				{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Failure		503				{object}	response.ErrorBody	"UNAVAILABLE"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/adjustments/{adjustment_id}/post [post]
func (tc *TripRunController) PostAdjustment() gin.HandlerFunc {
	return Invoke(toAdjustmentInput, tc.uc.PostAdjustment, writeAdjustment)
}

// ApplyAdjustment implements UC-08-0004.
//
//	@Summary		Apply a proposal, so that it becomes the itinerary the trip follows
//	@Description	The proposal is checked again at this moment. The other pending ones expire, and the trip's schedule_id changes.
//	@Tags			adjustments
//	@Produce		json
//	@Param			trip_id			path		string	true	"Trip id (UUID)"
//	@Param			adjustment_id	path		string	true	"Adjustment id (UUID)"
//	@Success		200				{object}	response.OKBody{data=adjustmentResponse}
//	@Failure		401				{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403				{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure		404				{object}	response.ErrorBody	"TRIP_NOT_FOUND; ADJUSTMENT_NOT_FOUND"
//	@Failure		409				{object}	response.ErrorBody	"ADJUSTMENT_EXPIRED; ADJUSTMENT_APPLIED; ADJUSTMENT_INVALID, whose message names the conflict"
//	@Failure		422				{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id, errors.adjustment_id: INVALID_FORMAT"
//	@Failure		500				{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/adjustments/{adjustment_id}/apply [post]
func (tc *TripRunController) ApplyAdjustment() gin.HandlerFunc {
	return Invoke(toAdjustmentInput, tc.uc.ApplyAdjustment, writeAdjustment)
}

type alternativesRequest struct {
	PlanID string `json:"plan_id"`
	Day    int    `json:"day"`
	Seq    int    `json:"seq"`
	// Kind "travel" asks for the other ways to get to the stop; seq one past the last stop is the way back to the hotel.
	Kind  string `json:"kind" binding:"omitempty,oneof=travel" enums:"travel"`
	Refit bool   `json:"refit"`
}

func toAlternativesInput(c *gin.Context) (*usecase.AlternativesInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return bindAlternatives(c, principal.UserID, c.Param(common.ParamTripID))
}

func toAgentAlternativesInput(c *gin.Context) (*usecase.AlternativesInput, error) {
	run, ok := model.RunPrincipalFrom(c.Request.Context())
	if !ok {
		return nil, model.ErrAgentRunTokenInvalid
	}
	return bindAlternatives(c, run.UserID, run.TripID)
}

func bindAlternatives(c *gin.Context, userID, tripID string) (*usecase.AlternativesInput, error) {
	var request alternativesRequest
	if err := c.ShouldBindJSON(&request); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if request.Day != 0 || request.Seq != 0 {
		missing := model.InvalidFields{}
		for field, absent := range map[string]bool{"plan_id": request.PlanID == "", "day": request.Day == 0, "seq": request.Seq == 0} {
			if absent {
				missing[field] = model.RuleRequired
			}
		}
		if len(missing) > 0 {
			return nil, missing
		}
	}
	return &usecase.AlternativesInput{UserID: userID, TripID: tripID, PlanID: request.PlanID, Day: request.Day, Seq: request.Seq,
		Travel: request.Kind == string(model.AdjustTravel), Refit: request.Refit}, nil
}

type proposeRequest struct {
	PlanID string `json:"plan_id" binding:"required"`
	Kind   string `json:"kind" binding:"required,oneof=later drop replace travel refit" enums:"later,drop,replace,travel,refit"`
	Day    int    `json:"day" binding:"required"`
	Seq    int    `json:"seq" binding:"required"`
	// PlaceID is the replacement, for kind replace only.
	PlaceID string `json:"place_id"`
	// TravelMode is the new way of travelling, for kind travel only.
	TravelMode string `json:"travel_mode" binding:"required_if=Kind travel" enums:"walk,motorbike,car,own_motorbike,own_car"`
	Revision   string `json:"revision" binding:"required"`
	Reason     string `json:"reason" binding:"required,oneof=late weather tired closed other" enums:"late,weather,tired,closed,other"`
	Note       string `json:"note"`
}

func toProposeInput(c *gin.Context) (*usecase.ProposeInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request proposeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.ProposeInput{
		UserID: principal.UserID, TripID: c.Param(common.ParamTripID), PlanID: request.PlanID,
		Choice:   model.AdjustmentChoice{Kind: model.AdjustmentKind(request.Kind), Day: request.Day, Seq: request.Seq, PlaceID: request.PlaceID, Mode: request.TravelMode},
		Revision: request.Revision, Reason: request.Reason, Note: request.Note,
	}, nil
}

func toAdjustmentInput(c *gin.Context) (*usecase.AdjustmentInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.AdjustmentInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		AdjustmentID: c.Param(common.ParamAdjustmentID)}, nil
}

// unsureQuestion is asked back, to that member only, when they do not know what to change (UC-08-0003 3.1).
const unsureQuestion = "Bạn muốn đổi điểm nào? Hãy chọn một điểm còn ở phía trước."

type alternativeResponse struct {
	Kind         string                   `json:"kind" enums:"later,drop,replace,travel,refit"`
	Day          int                      `json:"day"`
	Seq          int                      `json:"seq"`
	PlaceID      string                   `json:"place_id,omitempty"`
	TravelMode   string                   `json:"travel_mode,omitempty"`
	Revision     string                   `json:"revision"`
	Summary      string                   `json:"summary"`
	Changes      []model.AdjustmentChange `json:"changes"`
	Stops        []planItemResponse       `json:"stops"`
	ReturnTravel *travelLegResponse       `json:"return_travel,omitempty"`
	CostDeltaVND int64                    `json:"cost_delta_vnd"`
}

type alternativesResponse struct {
	PlanID     string    `json:"plan_id"`
	ServerTime time.Time `json:"server_time"`
	// SendLink is the screen where the member sends a proposal.
	SendLink string `json:"send_link"`
	// Question and Stops answer a member who named no stop.
	Question     string                `json:"question,omitempty"`
	Stops        []planItemResponse    `json:"stops,omitempty"`
	Alternatives []alternativeResponse `json:"alternatives"`
	// Conflicts say why nothing fits; only when Alternatives is empty.
	Conflicts []string `json:"conflicts,omitempty"`
}

func writeAlternatives(c *gin.Context, out *usecase.AlternativesOutput) {
	body := alternativesResponse{PlanID: out.Plan.ID, ServerTime: out.Now.In(tripClock), SendLink: out.SendLink, Conflicts: out.Conflicts, Alternatives: make([]alternativeResponse, 0, len(out.Alternatives))}
	if out.Unsure {
		body.Question, body.Stops = unsureQuestion, presentStops(out.Stops)
	}
	for _, option := range out.Alternatives {
		body.Alternatives = append(body.Alternatives, alternativeResponse{
			Kind: string(option.Kind), Day: option.Day, Seq: option.Seq, PlaceID: option.PlaceID, TravelMode: option.Mode, Revision: option.Revision,
			Summary: option.Summary, Changes: option.Changes, Stops: presentStops(dayOf(option.Plan, option.Day).Items),
			ReturnTravel: presentLeg(dayOf(option.Plan, option.Day).Return),
			CostDeltaVND: option.Plan.TotalCostVND - out.Plan.TotalCostVND,
		})
	}
	response.OK(c, body)
}

type adjustmentResponse struct {
	ID     string         `json:"id"`
	Status string         `json:"status" enums:"pending,applied,expired"`
	Author personResponse `json:"author"`
	Reason string         `json:"reason" enums:"late,weather,tired,closed,other"`
	// Note is there only for its author and the Trưởng nhóm.
	Note    string                   `json:"note,omitempty"`
	Summary string                   `json:"summary"`
	Changes []model.AdjustmentChange `json:"changes"`
	// Day is the one that changes, and Stops is that whole day after the change.
	Day   int                `json:"day"`
	Date  string             `json:"date"`
	Stops []planItemResponse `json:"stops"`
	// ReturnTravel is that day's chặng from the last stop back to the hotel.
	ReturnTravel *travelLegResponse `json:"return_travel,omitempty"`
	// Days are all days from Day on after the change, only for a proposal that plans the rest of the trip again.
	Days []planDayResponse `json:"days,omitempty"`
	// Posted is false while the hội thoại has not got the message.
	Posted    bool            `json:"posted"`
	CreatedAt time.Time       `json:"created_at"`
	AppliedBy *personResponse `json:"applied_by,omitempty"`
	AppliedAt *time.Time      `json:"applied_at,omitempty"`
}

func presentAdjustment(proposal model.Adjustment) adjustmentResponse {
	presented := adjustmentResponse{
		ID: proposal.ID, Status: string(proposal.Status), Reason: proposal.Reason, Note: proposal.Note,
		Author:  presentPerson(proposal.Author),
		Summary: proposal.Summary, Changes: proposal.Changes, Day: proposal.Day,
		Date:  proposal.Plan.StartDate.AddDate(0, 0, proposal.Day-1).Format(time.DateOnly),
		Stops: presentStops(dayOf(proposal.Plan, proposal.Day).Items), ReturnTravel: presentLeg(dayOf(proposal.Plan, proposal.Day).Return),
		Posted: proposal.PostedAt != nil, CreatedAt: proposal.CreatedAt, AppliedAt: proposal.AppliedAt,
	}
	if model.Replans(proposal.Changes) {
		for _, day := range proposal.Plan.Days {
			if day.Day >= proposal.Day {
				presented.Days = append(presented.Days, presentDay(day))
			}
		}
	}
	if proposal.AppliedBy != nil {
		applier := presentPerson(*proposal.AppliedBy)
		presented.AppliedBy = &applier
	}
	return presented
}

func dayOf(plan model.Plan, number int) model.PlanDay {
	for _, day := range plan.Days {
		if day.Day == number {
			return day
		}
	}
	return model.PlanDay{}
}

func writeAdjustment(c *gin.Context, out *usecase.AdjustmentOutput) {
	response.OK(c, presentAdjustment(out.Adjustment))
}

func writeProposed(c *gin.Context, out *usecase.AdjustmentOutput) {
	response.Created(c, presentAdjustment(out.Adjustment))
}
