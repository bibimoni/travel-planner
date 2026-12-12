package controller

import (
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
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; NO_FEASIBLE_PLAN"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.days: REQUIRED, INVALID; errors.budget_vnd: REQUIRED; errors.start_date: INVALID_FORMAT; errors.plan_count: INVALID"
//	@Failure	503		{object}	response.ErrorBody	"ASSISTANT_UNAVAILABLE"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/plans/suggest [post]
func (pc *PlanController) SuggestPlan() gin.HandlerFunc {
	return Invoke(toSuggestPlanInput, pc.uc.Suggest, writePlan)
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

// GetPlan implements UC-07-0004: one option in full, day by day.
//
//	@Summary	Read one itinerary option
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
	StartDate     string   `json:"start_date"`
	MustVisit     []string `json:"must_visit"`
	Avoid         []string `json:"avoid"`
}

type keepPlanRequest struct {
	Name string `json:"name"`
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
		StartDate: req.StartDate, MustVisit: req.MustVisit, Avoid: req.Avoid,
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

type planItemResponse struct {
	Day        int       `json:"day"`
	Seq        int       `json:"seq"`
	PlaceID    string    `json:"place_id"`
	PlaceName  string    `json:"place_name"`
	Category   string    `json:"category,omitempty"`
	ArriveAt   time.Time `json:"arrive_at"`
	DepartAt   time.Time `json:"depart_at"`
	EstCostVND int64     `json:"est_cost_vnd"`
}

type planDayResponse struct {
	Day       int                `json:"day"`
	StartBase string             `json:"start_base,omitempty"`
	EndBase   string             `json:"end_base,omitempty"`
	Items     []planItemResponse `json:"items"`
}

type planResponse struct {
	ID           string            `json:"id"`
	TripID       string            `json:"trip_id"`
	RequestID    string            `json:"request_id,omitempty"`
	Title        string            `json:"title"`
	Status       string            `json:"status"`
	KeptBy       string            `json:"kept_by,omitempty"`
	KeptByName   string            `json:"kept_by_name,omitempty"`
	KeptAt       *time.Time        `json:"kept_at,omitempty"`
	StartDate    string            `json:"start_date"`
	EndDate      string            `json:"end_date"`
	TotalCostVND int64             `json:"total_cost_vnd"`
	Days         []planDayResponse `json:"days"`
	Requested    int               `json:"requested,omitempty"`
	Found        int               `json:"found,omitempty"`
	// A pointer keeps the shortfall's false visible while non-suggest responses omit it.
	DiversitySatisfied *bool          `json:"diversity_satisfied,omitempty"`
	Plans              []planResponse `json:"plans,omitempty"`
}

type planListResponse struct {
	Plans []planResponse `json:"plans"`
}

func presentPlan(plan model.Plan) planResponse {
	presented := planResponse{
		ID: plan.ID, TripID: plan.TripID, RequestID: plan.RequestID, Title: plan.Title,
		Status: string(plan.Status), KeptBy: plan.KeptBy, KeptByName: plan.KeptByName, KeptAt: plan.KeptAt,
		TotalCostVND: plan.TotalCostVND, Days: make([]planDayResponse, 0, len(plan.Days)),
	}
	if !plan.StartDate.IsZero() {
		presented.StartDate = plan.StartDate.Format(time.DateOnly)
	}
	if !plan.EndDate.IsZero() {
		presented.EndDate = plan.EndDate.Format(time.DateOnly)
	}
	for _, day := range plan.Days {
		presentedDay := planDayResponse{Day: day.Day, StartBase: day.StartBase, EndBase: day.EndBase,
			Items: make([]planItemResponse, 0, len(day.Items))}
		for _, item := range day.Items {
			presentedDay.Items = append(presentedDay.Items, planItemResponse{
				Day: day.Day, Seq: item.SeqNo, PlaceID: item.PlaceID, PlaceName: item.PlaceName,
				Category: item.Category, ArriveAt: item.ArriveAt, DepartAt: item.DepartAt,
				EstCostVND: item.EstCostVND,
			})
		}
		presented.Days = append(presented.Days, presentedDay)
	}
	return presented
}

func writePlan(c *gin.Context, out *usecase.PlanOutput) {
	presented := presentPlan(out.Plan)
	if len(out.Plans) > 0 {
		presented.Requested, presented.Found = out.Requested, out.Found
		presented.DiversitySatisfied = &out.DiversitySatisfied
		for _, plan := range out.Plans {
			presented.Plans = append(presented.Plans, presentPlan(plan))
		}
	}
	response.OK(c, presented)
}

func writePlanList(c *gin.Context, out *usecase.ListPlansOutput) {
	plans := make([]planResponse, 0, len(out.Plans))
	for _, plan := range out.Plans {
		plans = append(plans, presentPlan(plan))
	}
	response.OK(c, planListResponse{Plans: plans})
}
