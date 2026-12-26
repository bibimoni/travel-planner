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

// SearchPlaces supports UC-07-0001 alternative 1.1: the assistant finds real places before it names any.
//
//	@Summary	Search the places a plan can use, by meaning and by name (run token only)
//	@Tags		agent
//	@Produce	json
//	@Param		q			query		string	false	"What to look for; required without category"
//	@Param		destination	query		string	false	"Destination by name; the trip's own when missing"
//	@Param		category	query		string	false	"Exact category or kind, such as history or restaurant"
//	@Success	200			{object}	response.OKBody{data=agentPlacesResponse}
//	@Failure	401			{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	403			{object}	response.ErrorBody	"FORBIDDEN"
//	@Failure	409			{object}	response.ErrorBody	"TRIP_ENDED"
//	@Failure	410			{object}	response.ErrorBody	"RUN_GONE"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT; errors.q: REQUIRED, TOO_LONG"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/agent/places [get]
func (ac *AgentController) SearchPlaces() gin.HandlerFunc {
	return Invoke(toAgentPlacesInput, ac.uc.SearchPlaces, writeAgentPlaces)
}

func toAgentPlacesInput(c *gin.Context) (*usecase.AgentPlacesInput, error) {
	run, ok := model.RunPrincipalFrom(c.Request.Context())
	if !ok {
		return nil, model.ErrAgentRunTokenInvalid
	}
	return &usecase.AgentPlacesInput{Run: run, Query: c.Query("q"), Destination: c.Query("destination"), Category: c.Query("category")}, nil
}

type agentPlacesResponse struct {
	Status      string                    `json:"status" enums:"ok,invalid"`
	Errors      []agentFieldErrorResponse `json:"errors,omitempty"`
	Destination string                    `json:"destination,omitempty"`
	Places      []foundPlaceResponse      `json:"places"`
	// SearchedBy is name when the embedding service or the stored vectors are missing.
	SearchedBy string `json:"searched_by,omitempty" enums:"meaning,name"`
	// KindCounts counts every usable place of the destination, so that a kind it does not have shows.
	KindCounts map[string]int `json:"kind_counts,omitempty"`
}

// foundPlaceResponse is one place a plan can use, for the assistant and for a member.
type foundPlaceResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Kind     string `json:"kind"`
	Area     string `json:"area"`
	Hours    string `json:"hours"`
	// HoursSource and FeeSource are missing for what nobody knows.
	HoursSource *placeFactResponse `json:"hours_source,omitempty"`
	FeeSource   *placeFactResponse `json:"fee_source,omitempty"`
	// CostVND is per person; null with a fee_note when nobody knows it.
	CostVND *int64 `json:"cost_vnd"`
	FeeNote string `json:"fee_note,omitempty"`
	// EnergyKcal is what a visit costs one person; a meal gives energy back and is negative.
	EnergyKcal   int `json:"energy_kcal"`
	VisitMinutes int `json:"visit_minutes"`
	// NameMatch tells that the name holds every word searched for; the others are only near in meaning.
	NameMatch bool `json:"name_match"`
}

func writeAgentPlaces(c *gin.Context, out *usecase.AgentPlacesOutput) {
	presented := agentPlacesResponse{Status: out.Status, Errors: presentAgentErrors(out.Errors), Destination: out.Destination,
		Places: presentFoundPlaces(out.Found.Places), KindCounts: out.Found.Kinds}
	if out.Status == "ok" {
		presented.SearchedBy = searchedBy(out.Found)
	}
	response.OK(c, presented)
}

func searchedBy(found usecase.PlaceSearch) string {
	if found.ByMeaning {
		return "meaning"
	}
	return "name"
}

func presentFoundPlaces(places []usecase.FoundPlace) []foundPlaceResponse {
	presented := make([]foundPlaceResponse, 0, len(places))
	for _, place := range places {
		view := foundPlaceResponse{ID: place.ID, Name: place.Name, Category: place.Category, Kind: place.Kind, Area: place.Area,
			Hours: place.Hours, CostVND: place.CostVND, EnergyKcal: place.EnergyKcal, VisitMinutes: place.Minutes, NameMatch: place.NameMatch,
			HoursSource: presentFact(place.HoursFrom), FeeSource: presentFact(place.FeeFrom)}
		if place.CostVND == nil {
			view.FeeNote = model.FeeUnknownNote
		}
		presented = append(presented, view)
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
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; GROUP_CHANGED; with rest: TRIP_NOT_RUNNING, NO_ITINERARY, ITINERARY_CHANGED, NOTHING_AHEAD, ADJUSTMENT_INVALID, TOO_MANY_PENDING_ADJUSTMENTS"
//	@Failure	410		{object}	response.ErrorBody	"RUN_GONE"
//	@Failure	503		{object}	response.ErrorBody	"ASSISTANT_UNAVAILABLE"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/agent/suggest-itinerary [post]
func (ac *AgentController) SuggestItinerary() gin.HandlerFunc {
	return Invoke(toAgentSuggestInput, ac.uc.SuggestItinerary, writeAgentSuggest)
}

type agentSuggestRequest struct {
	Days           *int     `json:"days"`
	PlanCount      *int     `json:"plan_count"`
	BudgetVND      *int64   `json:"budget_vnd"`
	MaxLegMinutes  *float64 `json:"max_leg_minutes"`
	StartDate      string   `json:"start_date"`
	MustVisit      []string `json:"must_visit"`
	Avoid          []string `json:"avoid"`
	TravelModes    []string `json:"travel_modes"`
	OwnVehicle     string   `json:"own_vehicle"`
	OwnVehicleDays []int    `json:"own_vehicle_days"`
	// Destination is a điểm đến by name, for a chuyến đi that has none.
	Destination string `json:"destination"`
	// PlaceIDs is the shortlist, ids from search_places only; the sender sees it in the review form first.
	PlaceIDs []string `json:"place_ids"`
	// PlanID, FromDay and ToDay plan those days of a phương án again and keep the others; ToDay defaults to FromDay.
	PlanID  string `json:"plan_id"`
	FromDay *int   `json:"from_day"`
	ToDay   *int   `json:"to_day"`
	// Rest plans what is still ahead of a running trip again, today only from now on, and sends it as an adjustment
	// proposal. FromDay and ToDay may narrow it. Lighter fills the limits below that the sender gave no value for.
	Rest           bool   `json:"rest"`
	Lighter        bool   `json:"lighter"`
	MaxStopsPerDay int    `json:"max_stops_per_day"`
	DayStart       string `json:"day_start" example:"09:30"`
	Pace           string `json:"pace" enums:"relaxed,normal,fast"`
	// Outline plans every điểm đến of the confirmed khung; days, start_date and budget_vnd then come from it.
	Outline bool `json:"outline"`
	// SkipDestination leaves a destination out of a running trip; the sender says in the form what to do with its days.
	SkipDestination string                 `json:"skip_destination"`
	FreeDays        string                 `json:"free_days" enums:"stay_longer,go_on_early,go_home"`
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
		Destination: req.Destination, PlaceIDs: req.PlaceIDs, PlanID: req.PlanID, FromDay: req.FromDay, ToDay: req.ToDay,
		Rest: req.Rest, Lighter: req.Lighter, Outline: req.Outline, SkipDestination: req.SkipDestination, FreeDays: req.FreeDays, Limits: model.PlanLimits{MaxStopsPerDay: req.MaxStopsPerDay, DayStart: req.DayStart, Pace: req.Pace},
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

func presentAgentErrors(issues []usecase.AgentFieldError) []agentFieldErrorResponse {
	var presented []agentFieldErrorResponse
	for _, issue := range issues {
		presented = append(presented, agentFieldErrorResponse{
			Field: issue.Field, Rule: issue.Rule, Message: issue.Message, Got: issue.Got,
			Suggestions: issue.Suggestions,
		})
	}
	return presented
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
	Destination     string                 `json:"destination,omitempty"`
	PlaceIDs        []string               `json:"place_ids,omitempty"`
	PlanID          string                 `json:"plan_id,omitempty"`
	FromDay         int                    `json:"from_day,omitempty"`
	ToDay           int                    `json:"to_day,omitempty"`
	Rest            bool                   `json:"rest,omitempty"`
	MaxStopsPerDay  int                    `json:"max_stops_per_day,omitempty"`
	DayStart        string                 `json:"day_start,omitempty"`
	Pace            string                 `json:"pace,omitempty"`
	Inferred        *usecase.AgentInferred `json:"inferred,omitempty"`
	ExternalFactors map[string]any         `json:"external_factors,omitempty"`
	Outline         bool                   `json:"outline,omitempty"`
	SkipDestination string                 `json:"skip_destination,omitempty"`
	FreeDays        string                 `json:"free_days,omitempty"`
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
	People        int                         `json:"people,omitempty"`
	LodgingVND    int64                       `json:"lodging_vnd,omitempty"`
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
	// Adjustment is the proposal that a new rest of the trip was sent as, with status proposed.
	Adjustment *adjustmentResponse `json:"adjustment,omitempty"`
	planOutlineResponse
	Served []memberServedResponse `json:"served,omitempty"`
}

type agentPlanResponse struct {
	PlanID        string            `json:"plan_id"`
	Title         string            `json:"title"`
	StartDate     string            `json:"start_date"`
	EndDate       string            `json:"end_date"`
	TotalCostVND  int64             `json:"total_cost_vnd"`
	FareLowVND    int64             `json:"fare_low_vnd"`
	FareHighVND   int64             `json:"fare_high_vnd"`
	People        int               `json:"people"`
	LodgingVND    int64             `json:"lodging_vnd"`
	TotalCostNote string            `json:"total_cost_note,omitempty"`
	Notes         []string          `json:"notes,omitempty"`
	Days          []planDayResponse `json:"days"`
	planOutlineResponse
	Served []memberServedResponse `json:"served,omitempty"`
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
	presented.Errors = presentAgentErrors(out.Errors)
	if out.Input != nil {
		presented.Input = &agentReadyInputResponse{
			Days: out.Input.Days, PlanCount: out.Input.PlanCount, BudgetVND: out.Input.BudgetVND, MaxLegMinutes: out.Input.MaxLegMinutes,
			StartDate: out.Input.StartDate, MustVisit: out.Input.MustVisit, Avoid: out.Input.Avoid,
			TravelModes: out.Input.TravelModes, OwnVehicle: out.Input.OwnVehicle, OwnVehicleDays: out.Input.OwnVehicleDays,
			Destination: out.Input.Destination, PlaceIDs: out.Input.PlaceIDs, PlanID: out.Input.PlanID, FromDay: out.Input.FromDay, ToDay: out.Input.ToDay,
			Rest: out.Input.Rest, Outline: out.Input.Outline, SkipDestination: out.Input.SkipDestination, FreeDays: out.Input.FreeDays, MaxStopsPerDay: out.Input.MaxStopsPerDay, DayStart: out.Input.DayStart, Pace: out.Input.Pace,
			Inferred: out.Input.Inferred, ExternalFactors: out.Input.ExternalFactors,
		}
	}
	if out.Adjustment != nil {
		proposal := presentAdjustment(*out.Adjustment)
		presented.Adjustment = &proposal
	}
	if out.Status == "ok" {
		plan := presentPlan(out.Plan)
		presented.PlanID = plan.ID
		presented.Title = plan.Title
		presented.StartDate = plan.StartDate
		presented.EndDate = plan.EndDate
		presented.TotalCostVND = plan.TotalCostVND
		presented.FareLowVND, presented.FareHighVND = plan.FareLowVND, plan.FareHighVND
		presented.People, presented.LodgingVND = plan.People, plan.LodgingVND
		presented.TotalCostNote = plan.TotalCostNote
		presented.Notes = plan.Notes
		presented.Days = plan.Days
		presented.planOutlineResponse, presented.Served = plan.planOutlineResponse, plan.Served
		presented.Requested, presented.Found = out.Requested, out.Found
		presented.DiversitySatisfied = &out.DiversitySatisfied
		presented.FoundNote = planFoundNote(out.Requested, out.Found)
		for _, alternative := range out.Plans {
			plan := presentPlan(alternative)
			presented.Plans = append(presented.Plans, agentPlanResponse{
				PlanID: plan.ID, Title: plan.Title, StartDate: plan.StartDate, EndDate: plan.EndDate,
				FareLowVND: plan.FareLowVND, FareHighVND: plan.FareHighVND, People: plan.People, LodgingVND: plan.LodgingVND,
				TotalCostVND: plan.TotalCostVND, TotalCostNote: plan.TotalCostNote, Notes: plan.Notes, Days: plan.Days,
				planOutlineResponse: plan.planOutlineResponse, Served: plan.Served,
			})
		}
	}
	response.OK(c, presented)
}

// DraftTrip supports UC-07-0001 alternative 1.1 for a trip over several destinations.
//
//	@Summary		Draft the outline of a long trip for the sender to correct and confirm (run token only)
//	@Description	Stores nothing by itself: the answer carries Gin's form, prefilled. In the run that answers the form, the sender's own answers are stored and confirmed, whatever the body says.
//	@Tags			agent
//	@Accept			json
//	@Produce		json
//	@Param			body	body		agentDraftRequest	true	"Destinations by name, days, rest days and ways to travel between them"
//	@Success		200		{object}	response.OKBody{data=agentDraftResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure		403		{object}	response.ErrorBody	"FORBIDDEN"
//	@Failure		409		{object}	response.ErrorBody	"OUTLINE_CHANGED; TRIP_ALREADY_FINALIZED; TRIP_ENDED"
//	@Failure		410		{object}	response.ErrorBody	"RUN_GONE"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.stays.N.days: INVALID"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/agent/draft-trip [post]
func (ac *AgentController) DraftTrip() gin.HandlerFunc {
	return Invoke(toAgentDraftInput, ac.uc.DraftTrip, writeAgentDraft)
}

type agentDraftRequest struct {
	StartDate string               `json:"start_date" example:"2027-01-15"`
	BudgetVND int64                `json:"budget_vnd"`
	Stays     []agentDraftStay     `json:"stays"`
	Transfers []agentDraftTransfer `json:"transfers"`
}

type agentDraftStay struct {
	Destination string `json:"destination"`
	Days        int    `json:"days"`
	RestDays    []int  `json:"rest_days"`
}

type agentDraftTransfer struct {
	Mode string `json:"mode" enums:"flight,train,coach"`
	Code string `json:"code"`
	// DepartAt and ArriveAt are Vietnam time without a zone, only when the sender told them.
	DepartAt string `json:"depart_at" example:"2027-01-17T18:00"`
	ArriveAt string `json:"arrive_at" example:"2027-01-17T19:30"`
	PriceVND *int64 `json:"price_vnd"`
}

func toAgentDraftInput(c *gin.Context) (*usecase.AgentDraftInput, error) {
	run, ok := model.RunPrincipalFrom(c.Request.Context())
	if !ok {
		return nil, model.ErrAgentRunTokenInvalid
	}
	var request agentDraftRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	in := &usecase.AgentDraftInput{Run: run, StartDate: request.StartDate, BudgetVND: request.BudgetVND}
	for _, stay := range request.Stays {
		in.Stays = append(in.Stays, usecase.AgentDraftStay(stay))
	}
	for _, transfer := range request.Transfers {
		in.Transfers = append(in.Transfers, usecase.AgentDraftTransfer(transfer))
	}
	return in, nil
}

type agentDraftResponse struct {
	Status string `json:"status" enums:"needs_review,confirmed,invalid"`
	// Form is Gin's own form with kind trip_outline; the run pauses for the sender's answer.
	Form    *model.AskUserCall        `json:"form,omitempty"`
	Errors  []agentFieldErrorResponse `json:"errors,omitempty"`
	Outline *outlineResponse          `json:"outline,omitempty"`
	Detail  string                    `json:"detail,omitempty"`
}

func writeAgentDraft(c *gin.Context, out *usecase.AgentDraftOutput) {
	presented := agentDraftResponse{Status: out.Status, Form: out.Form, Errors: presentAgentErrors(out.Errors), Detail: out.Detail}
	if out.Outline != nil {
		outline := presentOutline(*out.Outline)
		presented.Outline = &outline
	}
	response.OK(c, presented)
}
