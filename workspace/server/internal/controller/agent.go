package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// AgentController serves the Harness's tool calls. Every route sits behind
// middleware.RequireRunToken, so the caller is the run's sender in the run's chuyến đi.
type AgentController struct {
	uc usecase.AgentToolUsecase
}

func NewAgentController(uc usecase.AgentToolUsecase) *AgentController {
	return &AgentController{uc: uc}
}

// FAQ implements UC-05-0007 alternative 3.3: help and policy pages for the assistant to quote.
//
//	@Summary	Read the help and policy pages for a run (run token only)
//	@Tags		agent
//	@Produce	json
//	@Param		q	query		string	false	"Words to look for; empty returns every section"
//	@Success	200	{object}	response.OKBody{data=faqResponse}
//	@Failure	401	{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	403	{object}	response.ErrorBody	"FORBIDDEN"
//	@Failure	404	{object}	response.ErrorBody	"NOT_FOUND"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/agent/faq [get]
func (ac *AgentController) FAQ() gin.HandlerFunc {
	return Invoke(toAgentFAQInput, ac.uc.FAQ, writeAgentFAQ)
}

func toAgentFAQInput(c *gin.Context) (*usecase.AgentFAQInput, error) {
	run, ok := model.RunPrincipalFrom(c.Request.Context())
	if !ok {
		return nil, model.ErrAgentRunTokenInvalid
	}
	return &usecase.AgentFAQInput{Run: run, Query: c.Query("q")}, nil
}

type faqResponse struct {
	Sections []string `json:"sections"`
}

func writeAgentFAQ(c *gin.Context, out *usecase.AgentFAQOutput) {
	response.OK(c, faqResponse{Sections: out.Sections})
}

// SuggestItinerary implements UC-07-0001 alternative 1.1: the Harness's planning tool gets
// the solver's checked plan for the run's own chuyến đi.
//
//	@Summary	Ask the solver for an itinerary for this run's trip (run token only)
//	@Tags		agent
//	@Accept		json
//	@Produce	json
//	@Param		body	body		agentSuggestRequest	true	"Days, budget and any places named for this suggestion"
//	@Success	200		{object}	response.OKBody{data=agentSuggestResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; NO_FEASIBLE_PLAN"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.days: REQUIRED, INVALID; errors.budget_vnd: REQUIRED"
//	@Failure	503		{object}	response.ErrorBody	"ASSISTANT_UNAVAILABLE"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/agent/suggest-itinerary [post]
func (ac *AgentController) SuggestItinerary() gin.HandlerFunc {
	return Invoke(toAgentSuggestInput, ac.uc.SuggestItinerary, writeAgentSuggest)
}

type agentSuggestRequest struct {
	Days      int      `json:"days"`
	BudgetVND int64    `json:"budget_vnd"`
	StartDate string   `json:"start_date"`
	MustVisit []string `json:"must_visit"`
	Avoid     []string `json:"avoid"`
}

func toAgentSuggestInput(c *gin.Context) (*usecase.AgentSuggestInput, error) {
	run, ok := model.RunPrincipalFrom(c.Request.Context())
	if !ok {
		return nil, model.ErrAgentRunTokenInvalid
	}
	var req agentSuggestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.AgentSuggestInput{
		Run: run, Days: req.Days, BudgetVND: req.BudgetVND, StartDate: req.StartDate,
		MustVisit: req.MustVisit, Avoid: req.Avoid,
	}, nil
}

type agentSuggestResponse struct {
	PlanID       string            `json:"plan_id"`
	Title        string            `json:"title"`
	StartDate    string            `json:"start_date"`
	EndDate      string            `json:"end_date"`
	TotalCostVND int64             `json:"total_cost_vnd"`
	Days         []planDayResponse `json:"days"`
}

func writeAgentSuggest(c *gin.Context, out *usecase.AgentSuggestOutput) {
	plan := presentPlan(out.Plan)
	response.OK(c, agentSuggestResponse{
		PlanID: plan.ID, Title: plan.Title, StartDate: plan.StartDate, EndDate: plan.EndDate,
		TotalCostVND: plan.TotalCostVND, Days: plan.Days,
	})
}
