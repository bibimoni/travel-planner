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
//	@Param		q	query		string	false	"Words to look for"
//	@Success	200	{object}	response.OKBody{data=faqResponse}
//	@Failure	401	{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	403	{object}	response.ErrorBody	"FORBIDDEN"
//	@Failure	410	{object}	response.ErrorBody	"RUN_GONE"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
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

type agentMissingFieldResponse struct {
	Field    string   `json:"field"`
	Question string   `json:"question"`
	Type     string   `json:"type"`
	Min      any      `json:"min,omitempty"`
	Max      any      `json:"max,omitempty"`
	Options  []string `json:"options,omitempty"`
}

type faqResponse struct {
	Status  string                      `json:"status"`
	Missing []agentMissingFieldResponse `json:"missing,omitempty"`
	Entries []string                    `json:"entries"`
}

func writeAgentFAQ(c *gin.Context, out *usecase.AgentFAQOutput) {
	entries := out.Entries
	if entries == nil {
		entries = []string{}
	}
	response.OK(c, faqResponse{Status: out.Status, Missing: presentMissingFields(out.Missing), Entries: entries})
}

func presentMissingFields(fields []usecase.AgentMissingField) []agentMissingFieldResponse {
	presented := make([]agentMissingFieldResponse, 0, len(fields))
	for _, field := range fields {
		presented = append(presented, agentMissingFieldResponse{
			Field: field.Field, Question: field.Question, Type: field.Type,
			Min: field.Min, Max: field.Max, Options: field.Options,
		})
	}
	return presented
}

// SuggestItinerary implements UC-07-0001 alternative 1.1: the Harness's planning tool gets
// the solver's checked plan for the run's own chuyến đi.
//
//	@Summary	Ask the solver for an itinerary for this run's trip (run token only)
//	@Tags		agent
//	@Accept		json
//	@Produce	json
//	@Param		body	body		agentSuggestRequest	true	"Planning fields; check=true validates without queueing"
//	@Success	200		{object}	response.OKBody{data=agentSuggestResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED"
//	@Failure	410		{object}	response.ErrorBody	"RUN_GONE"
//	@Failure	503		{object}	response.ErrorBody	"ASSISTANT_UNAVAILABLE"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/agent/suggest-itinerary [post]
func (ac *AgentController) SuggestItinerary() gin.HandlerFunc {
	return Invoke(toAgentSuggestInput, ac.uc.SuggestItinerary, writeAgentSuggest)
}

type agentSuggestRequest struct {
	Days            *int                   `json:"days"`
	PlanCount       *int                   `json:"plan_count"`
	BudgetVND       *int64                 `json:"budget_vnd"`
	MaxLegMinutes   *float64               `json:"max_leg_minutes"`
	StartDate       string                 `json:"start_date"`
	MustVisit       []string               `json:"must_visit"`
	Avoid           []string               `json:"avoid"`
	TravelModes     []string               `json:"travel_modes"`
	OwnVehicle      string                 `json:"own_vehicle"`
	OwnVehicleDays  []int                  `json:"own_vehicle_days"`
	Inferred        *usecase.AgentInferred `json:"inferred"`
	ExternalFactors map[string]any         `json:"external_factors"`
	Check           bool                   `json:"check"`
	Confirmed       bool                   `json:"confirmed"`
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
		Run: run, Days: req.Days, PlanCount: req.PlanCount, BudgetVND: req.BudgetVND, MaxLegMinutes: req.MaxLegMinutes,
		StartDate: req.StartDate, MustVisit: req.MustVisit, Avoid: req.Avoid,
		TravelModes: req.TravelModes, OwnVehicle: req.OwnVehicle, OwnVehicleDays: req.OwnVehicleDays,
		Inferred: req.Inferred, ExternalFactors: req.ExternalFactors, Check: req.Check, Confirmed: req.Confirmed,
	}, nil
}

type agentFieldErrorResponse struct {
	Field       string   `json:"field"`
	Rule        string   `json:"rule"`
	Message     string   `json:"message"`
	Got         any      `json:"got"`
	Suggestions []string `json:"suggestions,omitempty"`
}

type agentReadyInputResponse struct {
	Days            int                    `json:"days"`
	PlanCount       int                    `json:"plan_count"`
	BudgetVND       int64                  `json:"budget_vnd"`
	MaxLegMinutes   *float64               `json:"max_leg_minutes,omitempty"`
	StartDate       string                 `json:"start_date"`
	MustVisit       []string               `json:"must_visit"`
	Avoid           []string               `json:"avoid"`
	TravelModes     []string               `json:"travel_modes,omitempty"`
	OwnVehicle      string                 `json:"own_vehicle,omitempty"`
	OwnVehicleDays  []int                  `json:"own_vehicle_days,omitempty"`
	Inferred        *usecase.AgentInferred `json:"inferred,omitempty"`
	ExternalFactors map[string]any         `json:"external_factors,omitempty"`
}

type agentSuggestResponse struct {
	*planParametersResponse
	Status        string                      `json:"status"`
	Form          *model.AskUserCall          `json:"form,omitempty"`
	Missing       []agentMissingFieldResponse `json:"missing,omitempty"`
	Known         map[string]any              `json:"known,omitempty"`
	Errors        []agentFieldErrorResponse   `json:"errors,omitempty"`
	Input         *agentReadyInputResponse    `json:"input,omitempty"`
	Reason        string                      `json:"reason,omitempty"`
	Detail        string                      `json:"detail,omitempty"`
	Relax         []model.PlanRelaxation      `json:"relax,omitempty"`
	PlanID        string                      `json:"plan_id,omitempty"`
	Title         string                      `json:"title,omitempty"`
	StartDate     string                      `json:"start_date,omitempty"`
	EndDate       string                      `json:"end_date,omitempty"`
	TotalCostVND  int64                       `json:"total_cost_vnd,omitempty"`
	FareLowVND    int64                       `json:"fare_low_vnd,omitempty"`
	FareHighVND   int64                       `json:"fare_high_vnd,omitempty"`
	TotalCostNote string                      `json:"total_cost_note,omitempty"`
	Notes         []string                    `json:"notes,omitempty"`
	Days          []planDayResponse           `json:"days,omitempty"`
	Requested     int                         `json:"requested,omitempty"`
	Found         int                         `json:"found,omitempty"`
	// A pointer keeps the shortfall's false visible while other outcomes omit it.
	DiversitySatisfied *bool `json:"diversity_satisfied,omitempty"`
	// FoundNote is the sentence a member reads when fewer plans than requested exist.
	FoundNote string              `json:"found_note,omitempty"`
	Plans     []agentPlanResponse `json:"plans,omitempty"`
}

type agentPlanResponse struct {
	PlanID        string            `json:"plan_id"`
	Title         string            `json:"title"`
	StartDate     string            `json:"start_date"`
	EndDate       string            `json:"end_date"`
	TotalCostVND  int64             `json:"total_cost_vnd"`
	FareLowVND    int64             `json:"fare_low_vnd"`
	FareHighVND   int64             `json:"fare_high_vnd"`
	TotalCostNote string            `json:"total_cost_note,omitempty"`
	Notes         []string          `json:"notes,omitempty"`
	Days          []planDayResponse `json:"days"`
}

func writeAgentSuggest(c *gin.Context, out *usecase.AgentSuggestOutput) {
	presented := agentSuggestResponse{
		Status: out.Status, Form: out.Form, Missing: presentMissingFields(out.Missing), Known: out.Known,
		Reason: out.Reason, Detail: out.Detail, Relax: out.Relax,
	}
	if out.Parameters != nil {
		parameters := presentPlanParameters(out.Parameters)
		presented.planParametersResponse = &parameters
	}
	for _, issue := range out.Errors {
		presented.Errors = append(presented.Errors, agentFieldErrorResponse{
			Field: issue.Field, Rule: issue.Rule, Message: issue.Message, Got: issue.Got,
			Suggestions: issue.Suggestions,
		})
	}
	if out.Input != nil {
		presented.Input = &agentReadyInputResponse{
			Days: out.Input.Days, PlanCount: out.Input.PlanCount, BudgetVND: out.Input.BudgetVND, MaxLegMinutes: out.Input.MaxLegMinutes,
			StartDate: out.Input.StartDate, MustVisit: out.Input.MustVisit, Avoid: out.Input.Avoid,
			TravelModes: out.Input.TravelModes, OwnVehicle: out.Input.OwnVehicle, OwnVehicleDays: out.Input.OwnVehicleDays,
			Inferred: out.Input.Inferred, ExternalFactors: out.Input.ExternalFactors,
		}
	}
	if out.Status == "ok" {
		plan := presentPlan(out.Plan)
		presented.PlanID = plan.ID
		presented.Title = plan.Title
		presented.StartDate = plan.StartDate
		presented.EndDate = plan.EndDate
		presented.TotalCostVND = plan.TotalCostVND
		presented.FareLowVND, presented.FareHighVND = plan.FareLowVND, plan.FareHighVND
		presented.TotalCostNote = plan.TotalCostNote
		presented.Notes = plan.Notes
		presented.Days = plan.Days
		presented.Requested, presented.Found = out.Requested, out.Found
		presented.DiversitySatisfied = &out.DiversitySatisfied
		presented.FoundNote = planFoundNote(out.Requested, out.Found)
		for _, alternative := range out.Plans {
			plan := presentPlan(alternative)
			presented.Plans = append(presented.Plans, agentPlanResponse{
				PlanID: plan.ID, Title: plan.Title, StartDate: plan.StartDate, EndDate: plan.EndDate,
				FareLowVND: plan.FareLowVND, FareHighVND: plan.FareHighVND,
				TotalCostVND: plan.TotalCostVND, TotalCostNote: plan.TotalCostNote, Notes: plan.Notes, Days: plan.Days,
			})
		}
	}
	response.OK(c, presented)
}
