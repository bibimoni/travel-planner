package e2e

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type embeddingEvent struct {
	Kind    string
	UserID  string
	TripID  string
	PlaceID string
}

// recordingEmbeddingQueue observes ticket 05's seam while ticket 08 owns the real job.
type recordingEmbeddingQueue struct {
	mu       sync.Mutex
	called   []embeddingEvent
	delegate service.EmbeddingQueue
}

func (q *recordingEmbeddingQueue) EnqueuePreference(_ context.Context, userID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.called = append(q.called, embeddingEvent{Kind: "preference", UserID: userID})
	if q.delegate != nil {
		return q.delegate.EnqueuePreference(context.Background(), userID)
	}
	return nil
}

func (q *recordingEmbeddingQueue) EnqueueRequirement(_ context.Context, userID, tripID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.called = append(q.called, embeddingEvent{Kind: "requirement", UserID: userID, TripID: tripID})
	if q.delegate != nil {
		return q.delegate.EnqueueRequirement(context.Background(), userID, tripID)
	}
	return nil
}

func (q *recordingEmbeddingQueue) EnqueuePlace(_ context.Context, placeID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.called = append(q.called, embeddingEvent{Kind: "place", PlaceID: placeID})
	if q.delegate != nil {
		return q.delegate.EnqueuePlace(context.Background(), placeID)
	}
	return nil
}

func (q *recordingEmbeddingQueue) events() []embeddingEvent {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]embeddingEvent(nil), q.called...)
}

type requirementEnvelope struct {
	Success bool              `json:"success"`
	Code    string            `json:"code"`
	Errors  map[string]string `json:"errors"`
	Data    struct {
		UserID string `json:"user_id"`
		TripID string `json:"trip_id"`
		Dates  []struct {
			StartDate string `json:"start_date"`
			EndDate   string `json:"end_date"`
		} `json:"dates"`
		BudgetMax         *int64     `json:"budget_max"`
		Constraints       string     `json:"constraints"`
		Condition         string     `json:"condition"`
		RequiredPlaceIDs  []string   `json:"required_place_ids"`
		PreferredPlaceIDs []string   `json:"preferred_place_ids"`
		SharedFields      []string   `json:"shared_fields"`
		PlaceTypes        []string   `json:"place_types"`
		Activities        []string   `json:"activities"`
		Avoid             []string   `json:"avoid"`
		TravelPace        string     `json:"travel_pace"`
		Status            string     `json:"status"`
		ConfirmedAt       *time.Time `json:"confirmed_at"`
	} `json:"data"`
}

type preferenceEnvelope struct {
	Success bool              `json:"success"`
	Code    string            `json:"code"`
	Errors  map[string]string `json:"errors"`
	Data    struct {
		ConfirmPlanParameters *bool      `json:"confirm_plan_parameters"`
		FreeText              string     `json:"free_text"`
		PlaceTypes            []string   `json:"place_types"`
		Activities            []string   `json:"activities"`
		Avoid                 []string   `json:"avoid"`
		TravelPace            string     `json:"travel_pace"`
		RespondedAt           *time.Time `json:"responded_at"`
	} `json:"data"`
}

func newDeclarationApp(t *testing.T) *testApp {
	t.Helper()
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	return app
}

func declarationPath(user requestUser) string {
	return "/api/v1/trips/" + user.tripID + "/requirements/me"
}

func putDeclarationRaw(t *testing.T, app *testApp, user requestUser, body any) *httptest.ResponseRecorder {
	t.Helper()
	return authorizedJSON(t, app, user.token, http.MethodPut, declarationPath(user), body)
}

func putDeclaration(t *testing.T, app *testApp, user requestUser, body any) requirementEnvelope {
	t.Helper()
	recorder := putDeclarationRaw(t, app, user, body)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope requirementEnvelope
	decodeTestJSON(t, recorder, &envelope)
	require.True(t, envelope.Success)
	return envelope
}

func putPreferencesRaw(t *testing.T, app *testApp, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return authorizedJSON(t, app, token, http.MethodPut, "/api/v1/me/preferences", body)
}

func putPreferences(t *testing.T, app *testApp, token string, body any) preferenceEnvelope {
	t.Helper()
	recorder := putPreferencesRaw(t, app, token, body)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope preferenceEnvelope
	decodeTestJSON(t, recorder, &envelope)
	return envelope
}

func putSettingsRaw(t *testing.T, app *testApp, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return authorizedJSON(t, app, token, http.MethodPut, "/api/v1/me/settings", body)
}

func fullDeclaration(placeIDs ...string) map[string]any {
	body := map[string]any{
		"dates":               []map[string]any{{"start_date": "2027-01-10", "end_date": "2027-01-15"}},
		"budget_max":          int64(2_000_000),
		"constraints":         "Ít đi cầu thang",
		"condition":           "Đau gối, chịu nóng kém",
		"required_place_ids":  []string{},
		"preferred_place_ids": []string{},
		"shared_fields":       []string{"budget_max"},
		"status":              "confirmed",
	}
	if len(placeIDs) > 0 {
		body["required_place_ids"] = []string{placeIDs[0]}
	}
	if len(placeIDs) > 1 {
		body["preferred_place_ids"] = []string{placeIDs[1]}
	}
	return body
}

func seedDeclarationPlace(t *testing.T, app *testApp, name string) string {
	t.Helper()
	placeID, refID := uuid.NewString(), uuid.NewString()
	tx := app.DB.Begin()
	require.NoError(t, tx.Error)
	require.NoError(t, tx.Exec("INSERT INTO reference_objects (ref_id) VALUES (?)", refID).Error)
	require.NoError(t, tx.Exec(`INSERT INTO places
		(place_id, ref_id, name, category, location, verification_status, operating_status)
		VALUES (?, ?, ?, 'museum', ST_SetSRID(ST_MakePoint(105.85, 21.03), 4326)::geography, 'verified', 'active')`,
		placeID, refID, name).Error)
	require.NoError(t, tx.Commit().Error)
	return placeID
}

func storedDeclaration(t *testing.T, app *testApp, user requestUser) requirementEnvelope {
	t.Helper()
	var envelope requirementEnvelope
	row := app.DB.Raw(`SELECT budget_max, constraints, condition_text, travel_pace, status::text, confirmed_at
		FROM personal_requirements WHERE user_id = ? AND trip_id = ?`, user.id, user.tripID).Row()
	var budget *int64
	var constraints, condition, pace, status *string
	var confirmedAt *time.Time
	require.NoError(t, row.Scan(&budget, &constraints, &condition, &pace, &status, &confirmedAt))
	envelope.Data.BudgetMax = budget
	envelope.Data.ConfirmedAt = confirmedAt
	if constraints != nil {
		envelope.Data.Constraints = *constraints
	}
	if condition != nil {
		envelope.Data.Condition = *condition
	}
	if pace != nil {
		envelope.Data.TravelPace = *pace
	}
	if status != nil {
		envelope.Data.Status = *status
	}
	require.NoError(t, app.DB.Raw(`SELECT start_date, end_date FROM personal_requirement_date_ranges
		WHERE user_id = ? AND trip_id = ? ORDER BY start_date, end_date`, user.id, user.tripID).
		Scan(&envelope.Data.Dates).Error)
	require.NoError(t, app.DB.Raw(`SELECT place_id FROM personal_requirement_places
		WHERE user_id = ? AND trip_id = ? AND level = 'required' ORDER BY place_id`, user.id, user.tripID).
		Scan(&envelope.Data.RequiredPlaceIDs).Error)
	require.NoError(t, app.DB.Raw(`SELECT place_id FROM personal_requirement_places
		WHERE user_id = ? AND trip_id = ? AND level = 'preferred' ORDER BY place_id`, user.id, user.tripID).
		Scan(&envelope.Data.PreferredPlaceIDs).Error)
	require.NoError(t, app.DB.Raw(`SELECT field_name FROM personal_requirement_shared_fields
		WHERE user_id = ? AND trip_id = ? ORDER BY field_name`, user.id, user.tripID).
		Scan(&envelope.Data.SharedFields).Error)
	return envelope
}

func requireDeclarationCount(t *testing.T, app *testApp, user requestUser, want int64) {
	t.Helper()
	var count int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM personal_requirements WHERE user_id = ? AND trip_id = ?",
		user.id, user.tripID).Scan(&count).Error)
	require.Equal(t, want, count)
}
