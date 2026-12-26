package controller

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type RequirementController struct{ uc usecase.RequirementUsecase }

func NewRequirementController(uc usecase.RequirementUsecase) *RequirementController {
	return &RequirementController{uc: uc}
}

// SaveDeclaration implements UC-05-0008 and UC-05-0009.
//
//	@Summary	Declare or update the caller's requirements for one chuyến đi
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string				true	"Trip id (UUID)"
//	@Param		body	body		declarationRequest	true	"Fields to save; omitted fields are preserved"
//	@Success	200		{object}	response.OKBody{data=declarationResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/requirements/me [put]
func (rc *RequirementController) SaveDeclaration() gin.HandlerFunc {
	return Invoke(rc.toDeclarationInput, rc.uc.SaveDeclaration, writeDeclaration)
}

type optionalInt64 struct {
	Set   bool
	Value *int64
}

func (o *optionalInt64) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Value = nil
		return nil
	}
	var value int64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}

type declarationDateRequest struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type declarationRequest struct {
	Dates             *[]declarationDateRequest `json:"dates"`
	BudgetMax         optionalInt64             `json:"budget_max" swaggertype:"integer"`
	Constraints       *string                   `json:"constraints"`
	Condition         *string                   `json:"condition"`
	RequiredPlaceIDs  *[]string                 `json:"required_place_ids"`
	PreferredPlaceIDs *[]string                 `json:"preferred_place_ids"`
	SharedFields      *[]string                 `json:"shared_fields"`
	Status            *string                   `json:"status" enums:"draft,confirmed"`
}

func (rc *RequirementController) toDeclarationInput(c *gin.Context) (*usecase.SaveDeclarationInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request declarationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	input := &usecase.SaveDeclarationInput{
		UserID: principal.UserID, TripID: c.Param(common.ParamTripID), BudgetMaxSet: request.BudgetMax.Set,
		BudgetMax: request.BudgetMax.Value, Constraints: request.Constraints, Condition: request.Condition,
		RequiredPlaceIDs: request.RequiredPlaceIDs, PreferredPlaceIDs: request.PreferredPlaceIDs,
		SharedFields: request.SharedFields, Status: request.Status,
	}
	if request.Dates != nil {
		dates := make([]usecase.DeclarationDateInput, 0, len(*request.Dates))
		for _, span := range *request.Dates {
			dates = append(dates, usecase.DeclarationDateInput{StartDate: span.StartDate, EndDate: span.EndDate})
		}
		input.Dates = &dates
	}
	return input, nil
}

type declarationDateResponse struct {
	StartDate string `json:"start_date" example:"2027-01-10"`
	EndDate   string `json:"end_date" example:"2027-01-15"`
}

type declarationResponse struct {
	UserID            string                    `json:"user_id"`
	TripID            string                    `json:"trip_id"`
	Dates             []declarationDateResponse `json:"dates"`
	BudgetMax         *int64                    `json:"budget_max"`
	Constraints       string                    `json:"constraints"`
	Condition         string                    `json:"condition"`
	RequiredPlaceIDs  []string                  `json:"required_place_ids"`
	PreferredPlaceIDs []string                  `json:"preferred_place_ids"`
	SharedFields      []string                  `json:"shared_fields"`
	PlaceTypes        []string                  `json:"place_types"`
	Activities        []string                  `json:"activities"`
	Avoid             []string                  `json:"avoid"`
	TravelPace        string                    `json:"travel_pace"`
	Status            model.RequirementStatus   `json:"status"`
	ConfirmedAt       *time.Time                `json:"confirmed_at"`
}

func writeDeclaration(c *gin.Context, out *usecase.DeclarationOutput) {
	response.OK(c, presentDeclaration(out.Requirement))
}

func presentDeclaration(requirement model.PersonalRequirement) declarationResponse {
	dates := make([]declarationDateResponse, 0, len(requirement.Dates))
	for _, span := range requirement.Dates {
		dates = append(dates, declarationDateResponse{
			StartDate: span.StartDate.Format(time.DateOnly), EndDate: span.EndDate.Format(time.DateOnly),
		})
	}
	return declarationResponse{
		UserID: requirement.UserID, TripID: requirement.TripID, Dates: dates, BudgetMax: requirement.BudgetMax,
		Constraints: requirement.Constraints, Condition: requirement.Condition,
		RequiredPlaceIDs: requirement.RequiredPlaceIDs, PreferredPlaceIDs: requirement.PreferredPlaceIDs,
		SharedFields: requirement.SharedFields, PlaceTypes: requirement.PlaceTypes, Activities: requirement.Activities,
		Avoid: requirement.Avoid, TravelPace: requirement.TravelPace, Status: requirement.Status,
		ConfirmedAt: requirement.ConfirmedAt,
	}
}

// GetDeclaration reads the caller's declaration of UC-05-0008.
//
//	@Summary	Get the caller's declaration for a trip
//	@Tags		requirements
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Success	200		{object}	response.OKBody{data=declarationResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/requirements/me [get]
func (rc *RequirementController) GetDeclaration() gin.HandlerFunc {
	return Invoke(toGetTripInput, rc.uc.GetDeclaration, writeDeclaration)
}

// DeclarationStatuses implements UC-05-0010.
//
//	@Summary	List the members' declaration statuses
//	@Tags		requirements
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Success	200		{object}	response.OKBody{data=declarationStatusesResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/requirements [get]
func (rc *RequirementController) DeclarationStatuses() gin.HandlerFunc {
	return Invoke(toGetTripInput, rc.uc.DeclarationStatuses, writeDeclarationStatuses)
}

type memberDeclarationResponse struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url,omitempty"`
	// Status is none, draft or confirmed.
	Status string `json:"status"`
	// Declaration carries only the fields the caller may read.
	Declaration *declarationResponse `json:"declaration,omitempty"`
}

type declarationStatusesResponse struct {
	MyStatus       string                      `json:"my_status"`
	ConfirmedCount int                         `json:"confirmed_count"`
	Members        []memberDeclarationResponse `json:"members"`
}

func writeDeclarationStatuses(c *gin.Context, out *usecase.DeclarationStatusOutput) {
	body := declarationStatusesResponse{MyStatus: "none", Members: make([]memberDeclarationResponse, 0, len(out.Members))}
	for _, m := range out.Members {
		status := string(m.Status)
		if status == "" {
			status = "none"
		}
		if m.Status == model.RequirementConfirmed {
			body.ConfirmedCount++
		}
		if m.Member.UserID == out.UserID {
			body.MyStatus = status
		}
		entry := memberDeclarationResponse{UserID: m.Member.UserID,
			DisplayName: m.Member.DisplayName, AvatarURL: m.Member.AvatarURL, Status: status}
		if m.Requirement != nil {
			declaration := presentDeclaration(*m.Requirement)
			entry.Declaration = &declaration
		}
		body.Members = append(body.Members, entry)
	}
	response.OK(c, body)
}
