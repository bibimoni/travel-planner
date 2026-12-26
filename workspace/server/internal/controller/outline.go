package controller

import (
	"fmt"
	"slices"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type OutlineController struct{ uc usecase.OutlineUsecase }

func NewOutlineController(uc usecase.OutlineUsecase) *OutlineController {
	return &OutlineController{uc: uc}
}

// GetOutline supports planning a chuyến đi over several điểm đến.
//
//	@Summary		Read the outline of a long trip
//	@Description	Where the group stays, how it travels in between and which days are rest days. problems says what stops it from being confirmed.
//	@Tags			outline
//	@Produce		json
//	@Param			trip_id	path		string	true	"Trip id (UUID)"
//	@Success		200		{object}	response.OKBody{data=outlineResponse}
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; OUTLINE_NOT_FOUND"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/outline [get]
func (oc *OutlineController) GetOutline() gin.HandlerFunc {
	return Invoke(toOutlineInput, oc.uc.Get, writeOutline)
}

// SaveOutline supports planning a chuyến đi over several điểm đến.
//
//	@Summary		Write the outline of a long trip
//	@Description	Any member may, while the trip is still being planned. version is the one the member saw, 0 for the first outline; when somebody else wrote meanwhile the answer is OUTLINE_CHANGED and nothing is stored. The result is a draft, also when the outline was confirmed before.
//	@Tags			outline
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string			true	"Trip id (UUID)"
//	@Param			body	body		outlineRequest	true	"The whole outline"
//	@Success		200		{object}	response.OKBody{data=outlineResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"OUTLINE_CHANGED; TRIP_ALREADY_FINALIZED; TRIP_ENDED"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT; errors.start_date, errors.transfers.N.depart_at, errors.transfers.N.arrive_at: INVALID_FORMAT; errors.stays: REQUIRED, TOO_LONG; errors.stays.N.destination_id: INVALID_FORMAT, INVALID; errors.stays.N.days: INVALID; errors.transfers.N.mode: NOT_ALLOWED"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/outline [put]
func (oc *OutlineController) SaveOutline() gin.HandlerFunc {
	return Invoke(toSaveOutlineInput, oc.uc.Save, writeOutline)
}

// ConfirmOutline supports planning a chuyến đi over several điểm đến.
//
//	@Summary		Confirm the outline of a long trip
//	@Description	Only a confirmed outline is planned. version is the one the member saw.
//	@Tags			outline
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string					true	"Trip id (UUID)"
//	@Param			body	body		confirmOutlineRequest	true	"The version to confirm"
//	@Success		200		{object}	response.OKBody{data=outlineResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; OUTLINE_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"OUTLINE_CHANGED; OUTLINE_INVALID; TRIP_ALREADY_FINALIZED; TRIP_ENDED"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT; errors.version: REQUIRED"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/outline/confirm [post]
func (oc *OutlineController) ConfirmOutline() gin.HandlerFunc {
	return Invoke(toConfirmOutlineInput, oc.uc.Confirm, writeOutline)
}

type stayRequest struct {
	DestinationID string `json:"destination_id"`
	// HotelPlaceID left out means the điểm đến's own hotel.
	HotelPlaceID string `json:"hotel_place_id"`
	Days         int    `json:"days"`
	RestDays     []int  `json:"rest_days"`
	BudgetVND    int64  `json:"budget_vnd"`
}

type transferRequest struct {
	Mode string `json:"mode" enums:"flight,train,coach"`
	Code string `json:"code"`
	// DepartAt and ArriveAt are RFC 3339; both empty while nothing is booked.
	DepartAt string `json:"depart_at"`
	ArriveAt string `json:"arrive_at"`
	// PriceVND is what the whole nhóm pays; null when unknown.
	PriceVND *int64 `json:"price_vnd"`
}

type outlineRequest struct {
	Version   int               `json:"version"`
	StartDate string            `json:"start_date" example:"2027-01-15"`
	BudgetVND int64             `json:"budget_vnd"`
	Stays     []stayRequest     `json:"stays"`
	Transfers []transferRequest `json:"transfers"`
}

type confirmOutlineRequest struct {
	Version int `json:"version" binding:"required"`
}

func toOutlineInput(c *gin.Context) (*usecase.OutlineInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.OutlineInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID)}, nil
}

func toConfirmOutlineInput(c *gin.Context) (*usecase.OutlineInput, error) {
	in, err := toOutlineInput(c)
	if err != nil {
		return nil, err
	}
	var request confirmOutlineRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	in.Version = request.Version
	return in, nil
}

func toSaveOutlineInput(c *gin.Context) (*usecase.SaveOutlineInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request outlineRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	outline := model.Outline{Version: request.Version, BudgetVND: request.BudgetVND}
	fields := model.InvalidFields{}
	if request.StartDate != "" {
		if outline.StartDate, err = time.Parse(time.DateOnly, request.StartDate); err != nil {
			fields["start_date"] = model.RuleFormat
		}
	}
	for _, stay := range request.Stays {
		outline.Stays = append(outline.Stays, model.Stay{DestinationID: stay.DestinationID, HotelPlaceID: stay.HotelPlaceID,
			Days: stay.Days, RestDays: stay.RestDays, BudgetVND: stay.BudgetVND})
	}
	for index, asked := range request.Transfers {
		transfer := model.Transfer{Mode: asked.Mode, Code: asked.Code, PriceVND: asked.PriceVND}
		for field, value := range map[string]struct {
			text string
			at   **time.Time
		}{"depart_at": {asked.DepartAt, &transfer.DepartAt}, "arrive_at": {asked.ArriveAt, &transfer.ArriveAt}} {
			if value.text == "" {
				continue
			}
			at, err := time.Parse(time.RFC3339, value.text)
			if err != nil {
				fields[fmt.Sprintf("transfers.%d.%s", index, field)] = model.RuleFormat
				continue
			}
			*value.at = &at
		}
		outline.Transfers = append(outline.Transfers, transfer)
	}
	if len(fields) > 0 {
		return nil, fields
	}
	return &usecase.SaveOutlineInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID), Outline: outline}, nil
}

type stayResponse struct {
	DestinationID string `json:"destination_id"`
	Destination   string `json:"destination"`
	HotelPlaceID  string `json:"hotel_place_id"`
	Hotel         string `json:"hotel"`
	Days          int    `json:"days"`
	// FromDay and ToDay count over the whole chuyến đi.
	FromDay  int   `json:"from_day"`
	ToDay    int   `json:"to_day"`
	RestDays []int `json:"rest_days"`
	// BudgetVND is 0 when the split is left to the number of days.
	BudgetVND int64 `json:"budget_vnd"`
	// Failed says why nothing was planned here; only in a phương án.
	Failed string `json:"failed,omitempty"`
}

type transferResponse struct {
	// Day is the day of the chuyến đi it leaves on; without times, the first day in the next điểm đến.
	Day      int    `json:"day,omitempty"`
	From     string `json:"from"`
	To       string `json:"to"`
	Mode     string `json:"mode"`
	ModeName string `json:"mode_name"`
	Code     string `json:"code"`
	// DepartAt and ArriveAt are null while the nhóm has booked nothing.
	DepartAt *string `json:"depart_at"`
	ArriveAt *string `json:"arrive_at"`
	PriceVND *int64  `json:"price_vnd"`
	// TypicalMinutes and Source are given when there are no times.
	TypicalMinutes int    `json:"typical_minutes,omitempty"`
	Source         string `json:"source,omitempty"`
	// Note says what the nhóm still has to do about a transfer the chuyến đi no longer takes.
	Note string `json:"note,omitempty"`
}

type outlineProblemResponse struct {
	Field string `json:"field"`
	Text  string `json:"text"`
}

type outlineResponse struct {
	Version   int                      `json:"version"`
	Status    string                   `json:"status" enums:"draft,confirmed"`
	StartDate string                   `json:"start_date"`
	EndDate   string                   `json:"end_date"`
	BudgetVND int64                    `json:"budget_vnd"`
	Stays     []stayResponse           `json:"stays"`
	Transfers []transferResponse       `json:"transfers"`
	Problems  []outlineProblemResponse `json:"problems"`
	UpdatedBy string                   `json:"updated_by"`
	UpdatedAt string                   `json:"updated_at"`
}

func writeOutline(c *gin.Context, out *usecase.OutlineOutput) {
	response.OK(c, presentOutline(out.Outline))
}

func presentOutline(outline model.TripOutline) outlineResponse {
	body := outlineResponse{Version: outline.Version, Status: string(outline.Status), BudgetVND: outline.BudgetVND,
		Stays: presentStays(outline.Outline), Transfers: presentTransfers(outline.Outline), Problems: []outlineProblemResponse{},
		UpdatedBy: outline.UpdatedBy, UpdatedAt: outline.UpdatedAt.Format(time.RFC3339)}
	if !outline.StartDate.IsZero() {
		body.StartDate, body.EndDate = outline.StartDate.Format(time.DateOnly), outline.EndDate().Format(time.DateOnly)
	}
	for _, problem := range outline.Problems {
		body.Problems = append(body.Problems, outlineProblemResponse(problem))
	}
	return body
}

func presentStays(outline model.Outline) []stayResponse {
	stays := make([]stayResponse, 0, len(outline.Stays))
	for index, stay := range outline.Stays {
		first, last := outline.Range(index)
		stays = append(stays, stayResponse{DestinationID: stay.DestinationID, Destination: stay.Destination, HotelPlaceID: stay.HotelPlaceID,
			Hotel: stay.Hotel, Days: stay.Days, FromDay: first, ToDay: last, RestDays: append([]int{}, stay.RestDays...),
			BudgetVND: stay.BudgetVND, Failed: stay.Failed})
	}
	return stays
}

// planOutlineResponse is what a phương án or lịch trình over several điểm đến has beside its stops; absent for any other.
type planOutlineResponse struct {
	// OutlineVersion is the version of the khung the plan was made from.
	OutlineVersion int                `json:"outline_version,omitempty"`
	Stays          []stayResponse     `json:"stays,omitempty"`
	Transfers      []transferResponse `json:"transfers,omitempty"`
	// DroppedTransfers are not taken any more; the nhóm still has to change or cancel what it booked.
	DroppedTransfers []transferResponse `json:"dropped_transfers,omitempty"`
}

func presentPlanOutline(outline *model.Outline) planOutlineResponse {
	presented := planOutlineResponse{OutlineVersion: outline.Version, Stays: presentStays(*outline),
		Transfers: slices.DeleteFunc(presentTransfers(*outline), func(entry transferResponse) bool { return entry.Mode == "" })}
	for _, transfer := range outline.Dropped {
		entry := presentTransfer(transfer)
		entry.Note = model.TransferChangeNote
		presented.DroppedTransfers = append(presented.DroppedTransfers, entry)
	}
	return presented
}

func presentTransfers(outline model.Outline) []transferResponse {
	shown := make([]transferResponse, 0, len(outline.Transfers))
	for index, transfer := range outline.Transfers {
		entry := presentTransfer(transfer)
		if index+1 < len(outline.Stays) {
			first, _ := outline.Range(index + 1)
			if entry.Day = first; transfer.Booked() && !outline.StartDate.IsZero() {
				entry.Day = outline.DayOn(transfer.DepartAt.In(tripClock))
			}
		}
		shown = append(shown, entry)
	}
	return shown
}

func presentTransfer(transfer model.Transfer) transferResponse {
	entry := transferResponse{From: transfer.From, To: transfer.To, Mode: transfer.Mode, ModeName: model.TransferName(transfer.Mode),
		Code: transfer.Code, PriceVND: transfer.PriceVND, TypicalMinutes: transfer.TypicalMinutes, Source: transfer.Source}
	if transfer.Booked() {
		depart, arrive := transfer.DepartAt.In(tripClock).Format(time.RFC3339), transfer.ArriveAt.In(tripClock).Format(time.RFC3339)
		entry.DepartAt, entry.ArriveAt = &depart, &arrive
	}
	return entry
}
