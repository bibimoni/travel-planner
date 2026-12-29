package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// ReplanController plans what is still ahead of a running chuyến đi again.
type ReplanController struct{ uc usecase.ReplanUsecase }

func NewReplanController(uc usecase.ReplanUsecase) *ReplanController {
	return &ReplanController{uc: uc}
}

// ProposeRest supports UC-08-0003: the rest of the chuyến đi is planned again and sent as one đề xuất điều chỉnh.
//
//	@Summary		Plan the rest of a running trip again, as an adjustment proposal
//	@Description	What already happened, booked transfers and required places stay. With skip_destination_id and no free_days nothing is planned: the answer is 200 with what can be done with the days of that destination. Send one of them as free_days. The itinerary changes only when the leader applies the proposal.
//	@Tags			adjustments
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string			true	"Trip id (UUID)"
//	@Param			body	body		replanRequest	true	"What to change"
//	@Success		200		{object}	response.OKBody{data=freeDaysResponse}
//	@Success		201		{object}	response.OKBody{data=adjustmentResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"TRIP_NOT_RUNNING; TRIP_ENDED; NO_ITINERARY; ITINERARY_CHANGED; NOTHING_AHEAD; STAY_NOT_AHEAD; ADJUSTMENT_INVALID; TOO_MANY_PENDING_ADJUSTMENTS; NO_FEASIBLE_PLAN"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.plan_id: REQUIRED; errors.skip_destination_id: INVALID_FORMAT; errors.free_days: NOT_ALLOWED; errors.max_stops_per_day, errors.day_start, errors.pace, errors.budget_vnd: INVALID"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Failure		503		{object}	response.ErrorBody	"UNAVAILABLE"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/adjustments/rest [post]
func (rc *ReplanController) ProposeRest() gin.HandlerFunc {
	return Invoke(toReplanInput, rc.uc.ProposeRest, writeReplan)
}

type replanRequest struct {
	PlanID string `json:"plan_id" binding:"required"`
	// FromDay and ToDay narrow the rest; without them it is everything still ahead.
	FromDay int `json:"from_day"`
	ToDay   int `json:"to_day"`
	// Lighter fills the limits below that are missing.
	Lighter           bool   `json:"lighter"`
	MaxStopsPerDay    int    `json:"max_stops_per_day"`
	DayStart          string `json:"day_start" example:"09:30"`
	Pace              string `json:"pace" enums:"relaxed,normal,fast"`
	SkipDestinationID string `json:"skip_destination_id"`
	FreeDays          string `json:"free_days" enums:"stay_longer,go_on_early,go_home"`
	// BudgetVND is for the whole trip; without it the one asked for before counts.
	BudgetVND int64 `json:"budget_vnd"`
}

func toReplanInput(c *gin.Context) (*usecase.ReplanInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request replanRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.ReplanInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID), PlanID: request.PlanID,
		FromDay: request.FromDay, ToDay: request.ToDay, SkipDestinationID: request.SkipDestinationID, FreeDays: request.FreeDays,
		Lighter: request.Lighter, BudgetVND: request.BudgetVND,
		Limits: model.PlanLimits{MaxStopsPerDay: request.MaxStopsPerDay, DayStart: request.DayStart, Pace: request.Pace}}, nil
}

type freeDayOptionResponse struct {
	Value string `json:"value" enums:"stay_longer,go_on_early,go_home"`
	Text  string `json:"text"`
}

type freeDaysResponse struct {
	FreeDays []freeDayOptionResponse `json:"free_days"`
}

func writeReplan(c *gin.Context, out *usecase.ReplanOutput) {
	if out.Adjustment != nil {
		response.Created(c, presentAdjustment(*out.Adjustment))
		return
	}
	options := make([]freeDayOptionResponse, 0, len(out.FreeDays))
	for _, option := range out.FreeDays {
		options = append(options, freeDayOptionResponse(option))
	}
	response.OK(c, freeDaysResponse{FreeDays: options})
}
