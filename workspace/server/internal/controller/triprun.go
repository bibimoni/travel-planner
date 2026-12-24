package controller

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// TripRunController serves the lịch trình in force and how each person follows it.
type TripRunController struct {
	uc usecase.TripRunUsecase
	// credits name the live sources, as their terms ask wherever their data is shown.
	credits []LiveCredit
}

func NewTripRunController(uc usecase.TripRunUsecase, credits ...LiveCredit) *TripRunController {
	return &TripRunController{uc: uc, credits: credits}
}

// Live supports UC-08-0001: the device works out the progress, so positions and "đã đến" never leave it.
//
//	@Summary		Read the itinerary the trip follows
//	@Description	Works in every state of the trip, before its first day and after its end. today is the number of the day that is now in Vietnam, null when none is. warnings never change the itinerary: a member sends one of their options as a proposal.
//	@Tags			trips
//	@Produce		json
//	@Param			trip_id	path		string	true	"Trip id (UUID)"
//	@Success		200		{object}	response.OKBody{data=liveResponse}
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"NO_ITINERARY"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/live [get]
func (tc *TripRunController) Live() gin.HandlerFunc {
	return Invoke(toTripRunInput, tc.uc.Live, tc.writeLive)
}

// ExportItinerary implements UC-08-0005; sharing the file is the device's part.
//
//	@Summary		Download the itinerary the trip follows as an iCalendar file
//	@Description	An event keeps its UID in every later file, so importing a newer one updates it. A stop no longer visited stays in the file as a cancelled event.
//	@Tags			trips
//	@Produce		text/calendar
//	@Param			trip_id	path		string	true	"Trip id (UUID)"
//	@Success		200		{file}		file
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"NO_ITINERARY"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/itinerary.ics [get]
func (tc *TripRunController) ExportItinerary() gin.HandlerFunc {
	return Invoke(toTripRunInput, tc.uc.Export, writeCalendar)
}

// GetTrackingSettings implements UC-08-0002 step 2.
//
//	@Summary		Read how the caller follows their trips
//	@Description	Someone who never saved gets the defaults: gps false, hints true, radius_m 100, remind_minutes 15.
//	@Tags			account
//	@Produce		json
//	@Success		200	{object}	response.OKBody{data=trackingSettingsResponse}
//	@Failure		401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/me/tracking-settings [get]
func (tc *TripRunController) GetTrackingSettings() gin.HandlerFunc {
	return Invoke(toTrackingSettingsInput, tc.uc.TrackingSettings, writeTrackingSettings)
}

// SaveTrackingSettings implements UC-08-0002 step 4.
//
//	@Summary		Replace how the caller follows their trips
//	@Description	Only the settings are stored: the device never sends its position or which stops were reached.
//	@Tags			account
//	@Accept			json
//	@Produce		json
//	@Param			body	body		trackingSettingsRequest	true	"All four settings"
//	@Success		200		{object}	response.OKBody{data=trackingSettingsResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.gps, errors.hints: REQUIRED, INVALID_TYPE; errors.radius_m, errors.remind_minutes: REQUIRED, INVALID_TYPE, NOT_ALLOWED"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/me/tracking-settings [put]
func (tc *TripRunController) SaveTrackingSettings() gin.HandlerFunc {
	return Invoke(toSaveTrackingSettingsInput, tc.uc.SaveTrackingSettings, writeTrackingSettings)
}

func toTripRunInput(c *gin.Context) (*usecase.TripRunInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.TripRunInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID)}, nil
}

type liveStopResponse struct {
	Seq       int       `json:"seq"`
	PlaceID   string    `json:"place_id"`
	PlaceName string    `json:"place_name"`
	Category  string    `json:"category,omitempty"`
	Lat       float64   `json:"lat"`
	Lon       float64   `json:"lon"`
	Phone     string    `json:"phone,omitempty"`
	ArriveAt  time.Time `json:"arrive_at"`
	DepartAt  time.Time `json:"depart_at"`
	// EstCostVND is the fee for one person.
	EstCostVND int64 `json:"est_cost_vnd"`
	placeFactsResponse
	// Travel is the chặng that ends at this stop.
	Travel *travelLegResponse `json:"travel,omitempty"`
}

type liveDayResponse struct {
	Day   int                `json:"day"`
	Date  string             `json:"date"`
	Items []liveStopResponse `json:"items"`
	// ReturnTravel is the chặng from the last stop back to the hotel.
	ReturnTravel *travelLegResponse `json:"return_travel,omitempty"`
	// Rest marks a ngày nghỉ.
	Rest bool `json:"rest,omitempty"`
	// Sunrise and Sunset are at the first stop of the day; Holiday is the public holiday, when opening hours may differ.
	Sunrise *time.Time `json:"sunrise,omitempty"`
	Sunset  *time.Time `json:"sunset,omitempty"`
	Holiday string     `json:"holiday,omitempty"`
}

// LiveCredit names one live source next to its data.
type LiveCredit struct {
	Source string `json:"source" enums:"traffic,weather"`
	Text   string `json:"text"`
	URL    string `json:"url"`
}

// liveDataResponse tells what the cảnh báo rest on, so that nobody takes an estimate for a fact.
type liveDataResponse struct {
	// Traffic is "live" when the last chặng asked about had live traffic; every travel time shown stays an estimate.
	Traffic string `json:"traffic" enums:"live,estimate"`
	// Weather "unavailable" means that nobody knows the forecast, so there is no warning about it either.
	Weather string `json:"weather" enums:"available,unavailable,not_needed"`
	// CheckedAt is the last look at time and weather, null before the first one.
	CheckedAt *time.Time   `json:"checked_at" extensions:"x-nullable"`
	Credits   []LiveCredit `json:"credits"`
}

type warningResponse struct {
	ID string `json:"id"`
	// PlanID is the plan_id to send an option with.
	PlanID    string                   `json:"plan_id"`
	Urgent    bool                     `json:"urgent"`
	CreatedAt time.Time                `json:"created_at"`
	Problems  []warningProblemResponse `json:"problems"`
}

type warningProblemResponse struct {
	Kind   string `json:"kind" enums:"booking,unfit,late,storm,rain,holiday"`
	Text   string `json:"text"`
	Urgent bool   `json:"urgent"`
	// Source is what it comes from; "estimate" is a road time without live traffic.
	Source string `json:"source,omitempty" enums:"traffic,weather,estimate"`
	Day    int    `json:"day"`
	// Seq and PlaceID are missing for a holiday, which has no stop.
	Seq     int    `json:"seq,omitempty"`
	PlaceID string `json:"place_id,omitempty"`
	// Options were possible when the warning was made. Send one as a proposal with its kind, day, seq, place_id,
	// travel_mode and revision; ITINERARY_CHANGED means that the alternatives have to be asked again.
	Options []model.WarningOption `json:"options"`
}

type liveResponse struct {
	PlanID     string            `json:"plan_id"`
	Title      string            `json:"title"`
	Status     string            `json:"status" enums:"not_started,in_progress,ended"`
	ServerTime time.Time         `json:"server_time"`
	Today      *int              `json:"today" extensions:"x-nullable"`
	Days       []liveDayResponse `json:"days"`
	planOutlineResponse
	Settings trackingSettingsResponse `json:"settings"`
	// Adjustments are the pending đề xuất điều chỉnh and the latest applied or expired ones, newest first.
	Adjustments []adjustmentResponse `json:"adjustments"`
	// Warnings are the cảnh báo hành trình that still matter, newest first; only while the trip runs.
	Warnings []warningResponse `json:"warnings"`
	LiveData liveDataResponse  `json:"live_data"`
}

func (tc *TripRunController) writeLive(c *gin.Context, out *usecase.LiveOutput) {
	live := liveResponse{
		PlanID: out.Plan.ID, Title: out.Plan.Title, Status: string(out.Trip.Status), ServerTime: out.Now.In(tripClock),
		Days: make([]liveDayResponse, 0, len(out.Plan.Days)), Settings: trackingSettingsResponse(out.Settings),
		Adjustments: make([]adjustmentResponse, 0, len(out.Adjustments)), Warnings: make([]warningResponse, 0, len(out.Warnings)),
		LiveData: liveDataResponse{Traffic: out.Watch.Traffic, Weather: out.Watch.Weather, CheckedAt: out.Watch.CheckedAt, Credits: tc.credits},
	}
	for _, warning := range out.Warnings {
		live.Warnings = append(live.Warnings, presentWarning(warning))
	}
	if out.Plan.Outline != nil {
		live.planOutlineResponse = presentPlanOutline(out.Plan.Outline)
	}
	for _, proposal := range out.Adjustments {
		live.Adjustments = append(live.Adjustments, presentAdjustment(proposal))
	}
	if out.Today > 0 {
		live.Today = &out.Today
	}
	for _, day := range out.Plan.Days {
		presented := liveDayResponse{Day: day.Day, Date: out.Plan.StartDate.AddDate(0, 0, day.Day-1).Format(time.DateOnly),
			Items: make([]liveStopResponse, 0, len(day.Items)), ReturnTravel: presentLeg(day.Return), Rest: out.Plan.Outline.RestDay(day.Day)}
		if facts, ok := out.Facts[day.Day]; ok {
			presented.Sunrise, presented.Sunset, presented.Holiday = &facts.Sunrise, &facts.Sunset, facts.Holiday
		}
		for _, item := range day.Items {
			presented.Items = append(presented.Items, liveStopResponse{
				Seq: item.SeqNo, PlaceID: item.PlaceID, PlaceName: item.PlaceName, Category: item.Category,
				Lat: item.Lat, Lon: item.Lon, Phone: item.Phone,
				ArriveAt: item.ArriveAt.In(tripClock), DepartAt: item.DepartAt.In(tripClock), EstCostVND: item.EstCostVND,
				placeFactsResponse: presentFacts(item), Travel: presentLeg(item.Travel),
			})
		}
		live.Days = append(live.Days, presented)
	}
	response.OK(c, live)
}

func presentWarning(warning model.Warning) warningResponse {
	presented := warningResponse{ID: warning.ID, PlanID: warning.PlanID, Urgent: warning.Urgent(), CreatedAt: warning.CreatedAt.In(tripClock),
		Problems: make([]warningProblemResponse, 0, len(warning.Problems))}
	for _, problem := range warning.Problems {
		options := problem.Options
		if options == nil {
			options = []model.WarningOption{}
		}
		presented.Problems = append(presented.Problems, warningProblemResponse{Kind: string(problem.Kind), Text: problem.Text, Urgent: problem.Urgent,
			Source: string(problem.Source), Day: problem.Day, Seq: problem.Seq, PlaceID: problem.PlaceID, Options: options})
	}
	return presented
}

func writeCalendar(c *gin.Context, out *usecase.ExportOutput) {
	response.File(c, common.ContentTypeCalendar, "itinerary.ics", iCalendar(out))
}

type trackingSettingsRequest struct {
	GPS           *bool `json:"gps" binding:"required"`
	Hints         *bool `json:"hints" binding:"required"`
	RadiusM       *int  `json:"radius_m" binding:"required" enums:"50,100,300"`
	RemindMinutes *int  `json:"remind_minutes" binding:"required" enums:"10,15,30"`
}

func toTrackingSettingsInput(c *gin.Context) (*usecase.TrackingSettingsInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.TrackingSettingsInput{UserID: principal.UserID}, nil
}

func toSaveTrackingSettingsInput(c *gin.Context) (*usecase.SaveTrackingSettingsInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request trackingSettingsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.SaveTrackingSettingsInput{UserID: principal.UserID, Settings: model.TrackingSettings{
		GPS: *request.GPS, Hints: *request.Hints, RadiusM: *request.RadiusM, RemindMinutes: *request.RemindMinutes,
	}}, nil
}

type trackingSettingsResponse struct {
	GPS           bool `json:"gps"`
	Hints         bool `json:"hints"`
	RadiusM       int  `json:"radius_m" enums:"50,100,300"`
	RemindMinutes int  `json:"remind_minutes" enums:"10,15,30"`
}

func writeTrackingSettings(c *gin.Context, settings *model.TrackingSettings) {
	response.OK(c, trackingSettingsResponse(*settings))
}
