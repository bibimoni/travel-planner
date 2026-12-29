package controller

import (
	"fmt"
	"math"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// PlanController serves PHƯƠNG ÁN LỊCH TRÌNH: the Gợi ý phương án button (the Harness's
// tool route is AgentController's, on a run token), Giữ and the kept list.
type PlanController struct {
	uc usecase.PlanUsecase
}

func NewPlanController(uc usecase.PlanUsecase) *PlanController {
	return &PlanController{uc: uc}
}

// SuggestPlan implements UC-07-0001, the "Gợi ý phương án" button.
//
//	@Summary	Ask the solver for itinerary options for the trip
//	@Tags		plans
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string				true	"Trip id (UUID)"
//	@Param		body	body		suggestPlanRequest	true	"Days, budget and any places named for this suggestion"
//	@Success	200		{object}	response.OKBody{data=planResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; OUTLINE_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; NO_FEASIBLE_PLAN; NOT_FOUND_IN_TIME; OUTLINE_CHANGED; OUTLINE_NOT_CONFIRMED; OUTLINE_INVALID; GROUP_CHANGED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.days: REQUIRED, INVALID; errors.budget_vnd: REQUIRED; errors.start_date: INVALID_FORMAT; errors.plan_count: INVALID"
//	@Failure	503		{object}	response.ErrorBody	"ASSISTANT_UNAVAILABLE"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/plans/suggest [post]
func (pc *PlanController) SuggestPlan() gin.HandlerFunc {
	return Invoke(toSuggestPlanInput, pc.uc.Suggest, writePlan)
}

// PlanParameters implements UC-05-0010 and UC-07-0001 step 2: the group's current declaration
// status and merged suggestion parameters without starting a solve.
//
//	@Summary	Read the trip's current suggestion parameters
//	@Tags		plans
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Success	200		{object}	response.OKBody{data=planParametersResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/plan-parameters [get]
func (pc *PlanController) PlanParameters() gin.HandlerFunc {
	return Invoke(toPlanParametersInput, pc.uc.Parameters, writePlanParameters)
}

// KeepPlan implements UC-07-0002: the plan joins the chuyến đi's kept list.
//
//	@Summary	Keep a suggested itinerary option
//	@Tags		plans
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string			true	"Trip id (UUID)"
//	@Param		plan_id	path		string			true	"Plan id (UUID)"
//	@Param		body	body		keepPlanRequest	false	"Optional name; empty means \"Phương	án	N\""
//	@Success	200		{object}	response.OKBody{data=planResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; PLAN_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; PLAN_ALREADY_KEPT"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.name: TOO_LONG; errors.plan_id: INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/plans/{plan_id}/keep [post]
func (pc *PlanController) KeepPlan() gin.HandlerFunc {
	return Invoke(toKeepPlanInput, pc.uc.Keep, writePlan)
}

// ListKeptPlans implements UC-07-0002's list and UC-07-0004's starting point: every member
// sees the chuyến đi's kept options with who kept them.
//
//	@Summary	List the trip's kept itinerary options
//	@Tags		plans
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Param		kept	query		bool	false	"Only the kept options (this slice returns kept only)"
//	@Success	200		{object}	response.OKBody{data=planListResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/plans [get]
func (pc *PlanController) ListKeptPlans() gin.HandlerFunc {
	return Invoke(toListPlansInput, pc.uc.ListKept, writePlanList)
}

// ListSuggestionHistory implements UC-07-0001 10.2: the caller's own earlier suggestions of a trip.
//
//	@Summary		List the caller's earlier suggestions, newest first
//	@Description	Only the caller's own, the latest 20; deleted phương án are left out.
//	@Tags			plans
//	@Produce		json
//	@Param			trip_id	path		string	true	"Trip id (UUID)"
//	@Success		200		{object}	response.OKBody{data=planHistoryResponse}
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/plans/history [get]
func (pc *PlanController) ListSuggestionHistory() gin.HandlerFunc {
	return Invoke(toListPlansInput, pc.uc.History, writePlanHistory)
}

// GetPlan implements UC-07-0004: one option in full, day by day. UC-07-0005 reads two of them.
//
//	@Summary	Read one itinerary option, with its cost per person and how far it meets each member's declaration
//	@Tags		plans
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Param		plan_id	path		string	true	"Plan id (UUID)"
//	@Success	200		{object}	response.OKBody{data=planResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; PLAN_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.plan_id: INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/plans/{plan_id} [get]
func (pc *PlanController) GetPlan() gin.HandlerFunc {
	return Invoke(toGetPlanInput, pc.uc.Get, writePlan)
}

// GetPlanPaths implements the map of UC-07-0004: the chặng of one option along the streets.
//
//	@Summary		Read the points of every chặng of one itinerary option, for a map
//	@Description	path is a list of [lat, lon]; with straight it holds only the two ends, as no road path is known.
//	@Tags			plans
//	@Produce		json
//	@Param			trip_id	path		string	true	"Trip id (UUID)"
//	@Param			plan_id	path		string	true	"Plan id (UUID)"
//	@Success		200		{object}	response.OKBody{data=planPathsResponse}
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; PLAN_NOT_FOUND"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.plan_id: INVALID_FORMAT"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/plans/{plan_id}/paths [get]
func (pc *PlanController) GetPlanPaths() gin.HandlerFunc {
	return Invoke(toGetPlanInput, pc.uc.Paths, writePlanPaths)
}

type planPathsResponse struct {
	PlanID string             `json:"plan_id"`
	Days   []dayPathsResponse `json:"days"`
}

type dayPathsResponse struct {
	Day  int               `json:"day"`
	Legs []legPathResponse `json:"legs"`
}

// legPathResponse is one chặng; mode is left out for a lịch trình from before the ways were stored.
type legPathResponse struct {
	FromPlaceID string       `json:"from_place_id"`
	ToPlaceID   string       `json:"to_place_id"`
	Mode        string       `json:"mode,omitempty" enums:"walk,motorbike,car,own_motorbike,own_car"`
	Straight    bool         `json:"straight"`
	Path        [][2]float64 `json:"path"`
}

func writePlanPaths(c *gin.Context, out *usecase.PlanPathsOutput) {
	presented := planPathsResponse{PlanID: out.PlanID, Days: make([]dayPathsResponse, 0, len(out.Days))}
	for _, day := range out.Days {
		legs := make([]legPathResponse, 0, len(day.Legs))
		for _, leg := range day.Legs {
			legs = append(legs, legPathResponse(leg))
		}
		presented.Days = append(presented.Days, dayPathsResponse{Day: day.Day, Legs: legs})
	}
	response.OK(c, presented)
}

// FinalizePlan implements UC-07-0006: a kept plan becomes the lịch trình and the trip takes its dates.
//
//	@Summary		Choose the kept itinerary option the trip follows
//	@Description	On TRIP_ALREADY_FINALIZED, the trip's schedule_id names the option in force.
//	@Tags			plans
//	@Produce		json
//	@Param			trip_id	path		string	true	"Trip id (UUID)"
//	@Param			plan_id	path		string	true	"Plan id (UUID)"
//	@Success		200		{object}	response.OKBody{data=tripResponse}
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED; FORBIDDEN"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; PLAN_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"TRIP_ENDED; TRIP_ALREADY_FINALIZED; PLAN_INCOMPLETE; PLAN_INVALID; PLAN_PAST"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.plan_id: INVALID_FORMAT"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/plans/{plan_id}/finalize [post]
func (pc *PlanController) FinalizePlan() gin.HandlerFunc {
	return Invoke(toGetPlanInput, pc.uc.Finalize, writeTrip(response.OK))
}

// ChangeTravel supports UC-07-0004: another way to travel one chặng, before the plan is chosen.
//
//	@Summary		Copy an itinerary option with another way to travel one leg
//	@Description	The option itself stays. Later times and the cost are worked out again; notes say what no longer fits, and where an own vehicle stands. seq is the stop the leg ends at; one past the last stop is the way back to the hotel. After the trip has an itinerary, send an adjustment instead.
//	@Tags			plans
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string				true	"Trip id (UUID)"
//	@Param			plan_id	path		string				true	"Plan id (UUID)"
//	@Param			body	body		changeTravelRequest	true	"The leg and its new way"
//	@Success		201		{object}	response.OKBody{data=planResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; PLAN_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"TRIP_ENDED; TRIP_ALREADY_FINALIZED; ADJUSTMENT_INVALID, whose message says why the leg cannot be travelled so"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.plan_id: INVALID_FORMAT; errors.day, errors.seq, errors.travel_mode: REQUIRED, INVALID_TYPE; errors.travel_mode: NOT_ALLOWED; errors.seq: INVALID"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/plans/{plan_id}/travel [post]
func (pc *PlanController) ChangeTravel() gin.HandlerFunc {
	return Invoke(toChangeTravelInput, pc.uc.ChangeTravel, writeChangedPlan)
}

// ReportRidePrice supports UC-07-0004: real prices make the fares of later plans better.
//
//	@Summary		Tell the price of one ride and learn what may be better
//	@Description	The answer compares it, for the whole group, with waiting, the other ride and walking; every other price is an estimate. The price is stored with the destination, distance, hour, way and price only: neither the person nor the trip. stored is false when the account has sent its prices for the day. price_vnd is for one vehicle. A price far from the published one is refused with errors.price_vnd: INVALID.
//	@Tags			plans
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string				true	"Trip id (UUID)"
//	@Param			body	body		ridePriceRequest	true	"The ride"
//	@Success		200		{object}	response.OKBody{data=rideAdviceResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.travel_mode, errors.km, errors.hour, errors.price_vnd: REQUIRED, INVALID_TYPE, INVALID; errors.travel_mode: NOT_ALLOWED; errors.destination_id: REQUIRED"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/ride-prices [post]
func (pc *PlanController) ReportRidePrice() gin.HandlerFunc {
	return Invoke(toRidePriceInput, pc.uc.ReportRidePrice, writeRideAdvice)
}

// SearchPlaces supports UC-07-0001: a member finds places a plan can use, to require or to shortlist.
//
//	@Summary		Search the places of a destination that a plan can use, by meaning and by name
//	@Description	Hours and fees nobody knows read "chưa rõ"; the others carry their source and the day it was checked.
//	@Tags			plans
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string				true	"Trip id (UUID)"
//	@Param			body	body		searchPlacesRequest	true	"What to look for: q, category or both"
//	@Success		200		{object}	response.OKBody{data=placeSearchResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.q: REQUIRED, TOO_LONG; errors.destination_id: REQUIRED, INVALID"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/places [get]
func (pc *PlanController) SearchPlaces() gin.HandlerFunc {
	return Invoke(toSearchPlacesInput, pc.uc.SearchPlaces, writePlaceSearch)
}

// DeletePlan implements UC-07-0003: soft-delete one kept phương án without touching alternatives.
//
//	@Summary	Delete a kept itinerary option
//	@Tags		plans
//	@Produce	json
//	@Param		trip_id	path	string	true	"Trip id (UUID)"
//	@Param		plan_id	path	string	true	"Plan id (UUID)"
//	@Success	204
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED; FORBIDDEN"
//	@Failure	404	{object}	response.ErrorBody	"TRIP_NOT_FOUND; PLAN_NOT_FOUND"
//	@Failure	409	{object}	response.ErrorBody	"TRIP_ENDED; PLAN_SCHEDULED"
//	@Failure	422	{object}	response.ErrorBody	"INVALID_INPUT; errors.plan_id: INVALID_FORMAT"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/plans/{plan_id} [delete]
func (pc *PlanController) DeletePlan() gin.HandlerFunc {
	return InvokeNoContent(toGetPlanInput, pc.uc.Delete, response.NoContent)
}

// ── Input: request → use-case input.

type suggestPlanRequest struct {
	Days          int      `json:"days"`
	PlanCount     *int     `json:"plan_count"`
	BudgetVND     int64    `json:"budget_vnd"`
	MaxLegMinutes *float64 `json:"max_leg_minutes"`
	HotelPlaceID  string   `json:"hotel_place_id"`
	StartDate     string   `json:"start_date"`
	MustVisit     []string `json:"must_visit"`
	Avoid         []string `json:"avoid"`
	// TravelModes are the ways the solver may mix; without them it mixes the configured ones.
	TravelModes []string `json:"travel_modes" enums:"walk,motorbike,car"`
	// OwnVehicle is driven by the nhóm on OwnVehicleDays, or on every day when none is named.
	OwnVehicle     string `json:"own_vehicle" enums:"own_motorbike,own_car"`
	OwnVehicleDays []int  `json:"own_vehicle_days"`
	// OutlineVersion plans every điểm đến of the confirmed khung; days, start_date, hotel and budget then come from it.
	OutlineVersion int `json:"outline_version"`
}

type keepPlanRequest struct {
	Name string `json:"name"`
}

type changeTravelRequest struct {
	Day        int    `json:"day" binding:"required"`
	Seq        int    `json:"seq" binding:"required"`
	TravelMode string `json:"travel_mode" binding:"required,oneof=walk motorbike car own_motorbike own_car" enums:"walk,motorbike,car,own_motorbike,own_car"`
}

func toChangeTravelInput(c *gin.Context) (*usecase.ChangeTravelInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request changeTravelRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.ChangeTravelInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		PlanID: c.Param(common.ParamPlanID), Day: request.Day, Seq: request.Seq, Mode: request.TravelMode}, nil
}

type ridePriceRequest struct {
	TravelMode string  `json:"travel_mode" binding:"required,oneof=motorbike car" enums:"motorbike,car"`
	KM         float64 `json:"km" binding:"required"`
	// Hour is the hour of the day the ride began, 0 to 23.
	Hour     *int  `json:"hour" binding:"required"`
	PriceVND int64 `json:"price_vnd" binding:"required"`
}

func toRidePriceInput(c *gin.Context) (*usecase.RidePriceInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request ridePriceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	invalid := model.InvalidFields{}
	for field, wrong := range map[string]bool{
		"km": request.KM <= 0, "hour": *request.Hour < 0 || *request.Hour > 23, "price_vnd": request.PriceVND <= 0,
	} {
		if wrong {
			invalid[field] = model.RuleInvalid
		}
	}
	if len(invalid) > 0 {
		return nil, invalid
	}
	return &usecase.RidePriceInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		Mode: request.TravelMode, KM: request.KM, Hour: *request.Hour, PriceVND: request.PriceVND}, nil
}

type rideOptionResponse struct {
	Kind     string `json:"kind" enums:"wait,ride,walk"`
	Mode     string `json:"mode" enums:"walk,motorbike,car"`
	ModeName string `json:"mode_name"`
	// Hour is when the option starts.
	Hour    int   `json:"hour"`
	Minutes int   `json:"minutes"`
	LowVND  int64 `json:"low_vnd"`
	HighVND int64 `json:"high_vnd"`
}

type rideAdviceResponse struct {
	// Stored is false when the account has already sent its prices for the day.
	Stored bool `json:"stored"`
	// PaidVND is the typed price for every vehicle the group needs; UsualLowVND to UsualHighVND is our estimate of it.
	PaidVND      int64 `json:"paid_vnd"`
	Vehicles     int   `json:"vehicles"`
	UsualLowVND  int64 `json:"usual_low_vnd"`
	UsualHighVND int64 `json:"usual_high_vnd"`
	// Better are the ways estimated to cost less even at their high end, cheapest first.
	Better []rideOptionResponse `json:"better"`
	Advice string               `json:"advice"`
}

func writeRideAdvice(c *gin.Context, out *usecase.RideAdvice) {
	presented := rideAdviceResponse{Stored: out.Stored, PaidVND: out.PaidVND, Vehicles: out.Vehicles, UsualLowVND: out.UsualLowVND,
		UsualHighVND: out.UsualHighVND, Better: make([]rideOptionResponse, 0, len(out.Better)), Advice: out.Text()}
	for _, option := range out.Better {
		presented.Better = append(presented.Better, rideOptionResponse{Kind: option.Kind, Mode: option.Mode, ModeName: model.TravelName(option.Mode),
			Hour: option.Hour, Minutes: int(math.Ceil(option.Minutes)), LowVND: option.LowVND, HighVND: option.HighVND})
	}
	response.OK(c, presented)
}

type searchPlacesRequest struct {
	Q string `json:"q"`
	// Category is an exact category or kind, such as history or restaurant.
	Category string `json:"category"`
	// DestinationID is the trip's own when missing.
	DestinationID string `json:"destination_id"`
}

func toSearchPlacesInput(c *gin.Context) (*usecase.SearchPlacesInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request searchPlacesRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.SearchPlacesInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		Text: request.Q, Category: request.Category, DestinationID: request.DestinationID}, nil
}

type placeSearchResponse struct {
	Destination string               `json:"destination"`
	Places      []foundPlaceResponse `json:"places"`
	// SearchedBy is name when the embedding service or the stored vectors are missing.
	SearchedBy string `json:"searched_by" enums:"meaning,name"`
	// KindCounts counts every usable place of the destination, so that a kind it does not have shows.
	KindCounts map[string]int `json:"kind_counts"`
}

func writePlaceSearch(c *gin.Context, out *usecase.SearchPlacesOutput) {
	response.OK(c, placeSearchResponse{Destination: out.Destination, Places: presentFoundPlaces(out.Found.Places),
		SearchedBy: searchedBy(out.Found), KindCounts: out.Found.Kinds})
}

func toPlanParametersInput(c *gin.Context) (*usecase.PlanParametersInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.PlanParametersInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID)}, nil
}

func toSuggestPlanInput(c *gin.Context) (*usecase.SuggestPlanInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req suggestPlanRequest
	// The button may send no body at all; that is the trip's own parameters.
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			return nil, err
		}
	}
	return &usecase.SuggestPlanInput{
		UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		Days: req.Days, PlanCount: req.PlanCount, BudgetVND: req.BudgetVND, MaxLegMinutes: req.MaxLegMinutes,
		HotelPlaceID: req.HotelPlaceID, OutlineVersion: req.OutlineVersion,
		StartDate: req.StartDate, MustVisit: req.MustVisit, Avoid: req.Avoid,
		TravelModes: req.TravelModes, OwnVehicle: req.OwnVehicle, OwnVehicleDays: req.OwnVehicleDays,
	}, nil
}

func toKeepPlanInput(c *gin.Context) (*usecase.KeepPlanInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req keepPlanRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			return nil, err
		}
	}
	return &usecase.KeepPlanInput{
		UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		PlanID: c.Param(common.ParamPlanID), Name: req.Name,
	}, nil
}

func toListPlansInput(c *gin.Context) (*usecase.ListPlansInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.ListPlansInput{
		UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		OnlyKept: c.Query(common.QueryKept) != "false",
	}, nil
}

func toGetPlanInput(c *gin.Context) (*usecase.GetPlanInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.GetPlanInput{
		UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		PlanID: c.Param(common.ParamPlanID),
	}, nil
}

// ── Output: presenter.

type planParameterValueResponse struct {
	Value  any    `json:"value"`
	Source string `json:"source"`
}

type planParameterNoteResponse struct {
	Field  string `json:"field"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

type planParameterMemberResponse struct {
	UserID            string                                `json:"user_id"`
	Name              string                                `json:"name"`
	Role              string                                `json:"role"`
	DeclarationStatus string                                `json:"declaration_status"`
	Source            string                                `json:"source"`
	Fields            map[string]planParameterValueResponse `json:"fields"`
	Notes             []planParameterNoteResponse           `json:"notes"`
}

type planParameterPlaceResponse struct {
	PlaceID string `json:"place_id"`
	Name    string `json:"name"`
	Source  string `json:"source"`
}

type planConditionEffectResponse struct {
	Kind  string `json:"kind"`
	Level string `json:"level"`
	Text  string `json:"text"`
}

type planConditionResponse struct {
	MemberID   string                        `json:"member_id"`
	MemberName string                        `json:"member_name"`
	Quote      string                        `json:"quote"`
	Label      string                        `json:"label"`
	Source     string                        `json:"source"`
	Effects    []planConditionEffectResponse `json:"effects"`
}

type planParameterMessageResponse struct {
	Text     string `json:"text"`
	Quote    string `json:"quote,omitempty"`
	MemberID string `json:"member_id,omitempty"`
	PlaceID  string `json:"place_id,omitempty"`
}

type planParametersResponse struct {
	Status          string                                `json:"status"`
	Members         []planParameterMemberResponse         `json:"members"`
	Fields          map[string]planParameterValueResponse `json:"fields"`
	RequiredPlaces  []planParameterPlaceResponse          `json:"required_places"`
	PreferredPlaces []planParameterPlaceResponse          `json:"preferred_places"`
	Conditions      []planConditionResponse               `json:"conditions"`
	Warnings        []planParameterMessageResponse        `json:"warnings"`
	Unapplied       []planParameterMessageResponse        `json:"unapplied"`
	Conflicts       []planParameterMessageResponse        `json:"conflicts"`
	MissingFields   []string                              `json:"missing_fields"`
}

func presentPlanParameters(parameters *usecase.PlanParametersOutput) planParametersResponse {
	presented := planParametersResponse{
		Members: []planParameterMemberResponse{}, Fields: map[string]planParameterValueResponse{},
		RequiredPlaces: []planParameterPlaceResponse{}, PreferredPlaces: []planParameterPlaceResponse{},
		Conditions: []planConditionResponse{}, Warnings: []planParameterMessageResponse{},
		Unapplied: []planParameterMessageResponse{}, Conflicts: []planParameterMessageResponse{}, MissingFields: []string{},
	}
	if parameters == nil {
		return presented
	}
	presented.Status = parameters.Status
	presented.MissingFields = append(presented.MissingFields, parameters.MissingFields...)
	for name, field := range parameters.Fields {
		presented.Fields[name] = planParameterValueResponse{Value: field.Value, Source: field.Source}
	}
	for _, member := range parameters.Members {
		view := planParameterMemberResponse{
			UserID: member.UserID, Name: member.Name, Role: string(member.Role),
			DeclarationStatus: member.DeclarationStatus, Source: member.Source,
			Fields: map[string]planParameterValueResponse{}, Notes: []planParameterNoteResponse{},
		}
		for name, field := range member.Fields {
			view.Fields[name] = planParameterValueResponse{Value: field.Value, Source: field.Source}
		}
		for _, note := range member.Notes {
			view.Notes = append(view.Notes, planParameterNoteResponse{Field: note.Field, Value: note.Value, Source: note.Source})
		}
		presented.Members = append(presented.Members, view)
	}
	for _, condition := range parameters.Conditions {
		view := planConditionResponse{MemberID: condition.MemberID, MemberName: condition.MemberName,
			Quote: condition.Quote, Label: condition.Label, Source: condition.Source, Effects: []planConditionEffectResponse{}}
		for _, effect := range condition.Effects {
			view.Effects = append(view.Effects, planConditionEffectResponse{Kind: effect.Kind, Level: effect.Level, Text: effect.Text})
		}
		presented.Conditions = append(presented.Conditions, view)
	}
	presented.Warnings = presentParameterMessages(parameters.Warnings)
	presented.Unapplied = presentParameterMessages(parameters.Unapplied)
	presented.Conflicts = presentParameterMessages(parameters.Conflicts)
	for _, place := range parameters.RequiredPlaces {
		presented.RequiredPlaces = append(presented.RequiredPlaces, planParameterPlaceResponse{PlaceID: place.PlaceID, Name: place.Name, Source: place.Source})
	}
	for _, place := range parameters.PreferredPlaces {
		presented.PreferredPlaces = append(presented.PreferredPlaces, planParameterPlaceResponse{PlaceID: place.PlaceID, Name: place.Name, Source: place.Source})
	}
	return presented
}

func presentParameterMessages(messages []usecase.PlanParameterMessage) []planParameterMessageResponse {
	presented := make([]planParameterMessageResponse, 0, len(messages))
	for _, message := range messages {
		presented = append(presented, planParameterMessageResponse{Text: message.Text, Quote: message.Quote,
			MemberID: message.MemberID, PlaceID: message.PlaceID})
	}
	return presented
}

func writePlanParameters(c *gin.Context, out *usecase.PlanParametersOutput) {
	response.OK(c, presentPlanParameters(out))
}

// travelLegResponse is one chặng. The fare is for the whole nhóm; the budget counts its high end.
type travelLegResponse struct {
	Mode        string  `json:"mode" enums:"walk,motorbike,car,own_motorbike,own_car"`
	ModeName    string  `json:"mode_name"`
	Minutes     int     `json:"minutes"`
	KM          float64 `json:"km"`
	FareLowVND  int64   `json:"fare_low_vnd"`
	FareHighVND int64   `json:"fare_high_vnd"`
}

func presentLeg(leg *model.TravelLeg) *travelLegResponse {
	if leg == nil {
		return nil
	}
	return &travelLegResponse{Mode: leg.Mode, ModeName: model.TravelName(leg.Mode), Minutes: int(math.Ceil(leg.Minutes)),
		KM: math.Round(leg.KM*10) / 10, FareLowVND: leg.FareLowVND, FareHighVND: leg.FareHighVND}
}

// placeFactResponse tells where opening hours or a fee are from.
type placeFactResponse struct {
	// State is prepared for a value looked up but not confirmed by the team yet.
	State     string `json:"state" enums:"osm,prepared,confirmed"`
	Source    string `json:"source,omitempty"`
	CheckedOn string `json:"checked_on,omitempty"`
}

func presentFact(fact model.PlaceFact) *placeFactResponse {
	if fact == (model.PlaceFact{}) {
		return nil
	}
	presented := placeFactResponse(fact)
	return &presented
}

// placeFactsResponse is what is known about the hours and the fee of a stop; a source is missing for an unknown one.
type placeFactsResponse struct {
	HoursUnknown bool               `json:"hours_unknown,omitempty"`
	HoursNote    string             `json:"hours_note,omitempty"`
	HoursSource  *placeFactResponse `json:"hours_source,omitempty"`
	FeeUnknown   bool               `json:"fee_unknown,omitempty"`
	FeeNote      string             `json:"fee_note,omitempty"`
	FeeSource    *placeFactResponse `json:"fee_source,omitempty"`
}

// presentFacts keeps what the plan was made with: a value found out later says nothing about it.
func presentFacts(item model.ItineraryItem) placeFactsResponse {
	facts := placeFactsResponse{HoursUnknown: item.HoursUnknown, FeeUnknown: item.FeeUnknown}
	if item.HoursUnknown {
		facts.HoursNote = model.HoursUnknownNote
	} else {
		facts.HoursSource = presentFact(item.HoursFrom)
	}
	if item.FeeUnknown {
		facts.FeeNote = model.FeeUnknownNote
	} else {
		facts.FeeSource = presentFact(item.FeeFrom)
	}
	return facts
}

type planItemResponse struct {
	Day       int       `json:"day"`
	Seq       int       `json:"seq"`
	PlaceID   string    `json:"place_id"`
	PlaceName string    `json:"place_name"`
	Category  string    `json:"category,omitempty"`
	Lat       float64   `json:"lat"`
	Lon       float64   `json:"lon"`
	ArriveAt  time.Time `json:"arrive_at"`
	DepartAt  time.Time `json:"depart_at"`
	// EstCostVND is the fee for one person.
	EstCostVND int64 `json:"est_cost_vnd"`
	placeFactsResponse
	// Travel is the chặng that ends at this stop; absent in a lịch trình older than the ways of travelling.
	Travel *travelLegResponse `json:"travel,omitempty"`
}

type planDayResponse struct {
	Day       int                `json:"day"`
	StartBase string             `json:"start_base,omitempty"`
	EndBase   string             `json:"end_base,omitempty"`
	Items     []planItemResponse `json:"items"`
	// ReturnTravel is the chặng from the last stop back to the hotel.
	ReturnTravel *travelLegResponse `json:"return_travel,omitempty"`
	// Rest marks a ngày nghỉ.
	Rest bool `json:"rest,omitempty"`
}

type planResponse struct {
	ID         string     `json:"id"`
	TripID     string     `json:"trip_id"`
	RequestID  string     `json:"request_id,omitempty"`
	Title      string     `json:"title"`
	Status     string     `json:"status"`
	KeptBy     string     `json:"kept_by,omitempty"`
	KeptByName string     `json:"kept_by_name,omitempty"`
	KeptAt     *time.Time `json:"kept_at,omitempty"`
	StartDate  string     `json:"start_date"`
	EndDate    string     `json:"end_date"`
	// TotalCostVND is for the whole nhóm: the fees of People, the fares at FareHighVND and LodgingVND.
	TotalCostVND  int64             `json:"total_cost_vnd"`
	FareLowVND    int64             `json:"fare_low_vnd"`
	FareHighVND   int64             `json:"fare_high_vnd"`
	People        int               `json:"people"`
	LodgingVND    int64             `json:"lodging_vnd"`
	TotalCostNote string            `json:"total_cost_note,omitempty"`
	Notes         []string          `json:"notes,omitempty"`
	Days          []planDayResponse `json:"days"`
	planOutlineResponse
	// Served compares, for each member, the places of a plan over several điểm đến with their own favourites there.
	Served []memberServedResponse `json:"served,omitempty"`
	// Invalidated is mất hiệu lực: the nhóm lost a member who had declared after this was made.
	Invalidated bool `json:"invalidated,omitempty"`
	Requested   int  `json:"requested,omitempty"`
	Found       int  `json:"found,omitempty"`
	// A pointer keeps the shortfall's false visible while non-suggest responses omit it.
	DiversitySatisfied *bool `json:"diversity_satisfied,omitempty"`
	// FoundNote is the sentence a member reads when fewer plans than requested exist.
	FoundNote string         `json:"found_note,omitempty"`
	Plans     []planResponse `json:"plans,omitempty"`
	// InvalidPlaces stop this plan from being chốt; only the plan detail lists them.
	InvalidPlaces []planPlaceResponse `json:"invalid_places,omitempty"`
	// CostPerPersonVND and Fits are worked out for the group as it is now; only the plan detail has them.
	CostPerPersonVND int64               `json:"cost_per_person_vnd,omitempty"`
	Fits             []memberFitResponse `json:"fits,omitempty"`
}

// memberFitResponse counts the declared wishes the plan meets, of another member only the shared ones.
// total is 0 when there is nothing to compare.
type memberFitResponse struct {
	personResponse
	Met   int                 `json:"met"`
	Total int                 `json:"total"`
	Unmet []unmetWishResponse `json:"unmet"`
}

type unmetWishResponse struct {
	Field   string `json:"field" enums:"dates,budget_max,required_place_ids,preferred_place_ids"`
	PlaceID string `json:"place_id,omitempty"`
}

type memberServedResponse struct {
	UserID  string `json:"user_id"`
	Name    string `json:"name"`
	Percent int    `json:"percent"`
}

// planPlaceResponse is one place that stopped operating.
type planPlaceResponse struct {
	PlaceID string `json:"place_id"`
	Name    string `json:"name"`
}

type planListResponse struct {
	Plans []planResponse `json:"plans"`
}

type suggestionRunResponse struct {
	RequestID string         `json:"request_id"`
	CreatedAt time.Time      `json:"created_at"`
	Plans     []planResponse `json:"plans"`
	// ForGroup is a gợi ý the system made again for everyone, not one the reader asked for.
	ForGroup bool `json:"for_group,omitempty"`
}

type planHistoryResponse struct {
	Runs []suggestionRunResponse `json:"runs"`
}

// tripClock shows stored instants on the trip's clock: Postgres hands them back in UTC,
// and a member (or the assistant) reading "01:00Z" would misread an 08:00 visit.
var tripClock = func() *time.Location {
	location, err := time.LoadLocation(common.TripTimeZone)
	if err != nil {
		panic(err)
	}
	return location
}()

func presentPlan(plan model.Plan) planResponse {
	presented := planResponse{
		ID: plan.ID, TripID: plan.TripID, RequestID: plan.RequestID, Title: plan.Title,
		Status: string(plan.Status), KeptBy: plan.KeptBy, KeptByName: plan.KeptByName, KeptAt: plan.KeptAt,
		TotalCostVND: plan.TotalCostVND, TotalCostNote: planTotalCostNote(plan), Notes: plan.Notes,
		People: plan.People, LodgingVND: plan.LodgingVND, Invalidated: plan.Invalidated,
		Days: make([]planDayResponse, 0, len(plan.Days)),
	}
	presented.FareLowVND, presented.FareHighVND = plan.Fares()
	if !plan.StartDate.IsZero() {
		presented.StartDate = plan.StartDate.Format(time.DateOnly)
	}
	if !plan.EndDate.IsZero() {
		presented.EndDate = plan.EndDate.Format(time.DateOnly)
	}
	for _, member := range plan.Served {
		presented.Served = append(presented.Served, memberServedResponse(member))
	}
	days := plan.Days
	if plan.Outline != nil {
		presented.planOutlineResponse, days = presentPlanOutline(plan.Outline), plan.EveryDay()
	}
	for _, day := range days {
		shown := presentDay(day)
		shown.Rest = plan.Outline.RestDay(day.Day)
		presented.Days = append(presented.Days, shown)
	}
	return presented
}

func presentDay(day model.PlanDay) planDayResponse {
	return planDayResponse{
		Day: day.Day, StartBase: day.StartBase, EndBase: day.EndBase, Items: presentStops(day.Items),
		ReturnTravel: presentLeg(day.Return),
	}
}

// planTotalCostNote warns beside the total when any stop fee was unknown and counted as 0.
func planTotalCostNote(plan model.Plan) string {
	for _, day := range plan.Days {
		for _, item := range day.Items {
			if item.FeeUnknown {
				return model.PlanTotalUnknownFeeNote
			}
		}
	}
	return ""
}

func planFoundNote(requested, found int) string {
	if found >= requested {
		return ""
	}
	return fmt.Sprintf(model.PlanShortfallNote, found, requested)
}

func presentStops(stops []model.ItineraryItem) []planItemResponse {
	presented := make([]planItemResponse, 0, len(stops))
	for _, item := range stops {
		presented = append(presented, planItemResponse{
			Day: item.DayNo, Seq: item.SeqNo, PlaceID: item.PlaceID, PlaceName: item.PlaceName,
			Category: item.Category, Lat: item.Lat, Lon: item.Lon, ArriveAt: item.ArriveAt.In(tripClock), DepartAt: item.DepartAt.In(tripClock),
			EstCostVND: item.EstCostVND, placeFactsResponse: presentFacts(item), Travel: presentLeg(item.Travel),
		})
	}
	return presented
}

func writePlan(c *gin.Context, out *usecase.PlanOutput) {
	presented := presentPlan(out.Plan)
	for _, place := range out.ClosedPlaces {
		presented.InvalidPlaces = append(presented.InvalidPlaces, planPlaceResponse{PlaceID: place.ID, Name: place.Name})
	}
	presented.CostPerPersonVND = out.CostPerPerson
	for _, fit := range out.Fits {
		unmet := make([]unmetWishResponse, 0, len(fit.Unmet))
		for _, wish := range fit.Unmet {
			unmet = append(unmet, unmetWishResponse{Field: wish.Field, PlaceID: wish.PlaceID})
		}
		presented.Fits = append(presented.Fits, memberFitResponse{personResponse: presentPerson(fit.Person), Met: fit.Met, Total: fit.Total, Unmet: unmet})
	}
	if len(out.Plans) > 0 {
		presented.Requested, presented.Found = out.Requested, out.Found
		presented.DiversitySatisfied = &out.DiversitySatisfied
		presented.FoundNote = planFoundNote(out.Requested, out.Found)
		for _, plan := range out.Plans {
			presented.Plans = append(presented.Plans, presentPlan(plan))
		}
	}
	response.OK(c, presented)
}

func writeChangedPlan(c *gin.Context, out *usecase.PlanOutput) {
	response.Created(c, presentPlan(out.Plan))
}

func writePlanList(c *gin.Context, out *usecase.ListPlansOutput) {
	plans := make([]planResponse, 0, len(out.Plans))
	for _, plan := range out.Plans {
		plans = append(plans, presentPlan(plan))
	}
	response.OK(c, planListResponse{Plans: plans})
}

func writePlanHistory(c *gin.Context, out *usecase.PlanHistoryOutput) {
	runs := make([]suggestionRunResponse, 0, len(out.Runs))
	for _, run := range out.Runs {
		presented := suggestionRunResponse{RequestID: run.RequestID, CreatedAt: run.CreatedAt.In(tripClock),
			ForGroup: run.ForGroup,
			Plans:    make([]planResponse, 0, len(run.Plans))}
		for _, plan := range run.Plans {
			presented.Plans = append(presented.Plans, presentPlan(plan))
		}
		runs = append(runs, presented)
	}
	response.OK(c, planHistoryResponse{Runs: runs})
}
