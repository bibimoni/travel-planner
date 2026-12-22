package controller_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/controller"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type mockTripUsecase struct {
	mock.Mock
	usecase.TripUsecase
}

func (m *mockTripUsecase) CreateTrip(ctx context.Context, in *usecase.CreateTripInput) (*usecase.TripOutput, error) {
	args := m.Called(ctx, in)
	out, _ := args.Get(0).(*usecase.TripOutput)
	return out, args.Error(1)
}

func (m *mockTripUsecase) GetTrip(ctx context.Context, in *usecase.GetTripInput) (*usecase.TripDetailOutput, error) {
	args := m.Called(ctx, in)
	if out, ok := args.Get(0).(*usecase.TripDetailOutput); ok {
		return out, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockTripUsecase) AddMember(ctx context.Context, in *usecase.AddMemberInput) (*usecase.AddMemberOutput, error) {
	args := m.Called(ctx, in)
	out, _ := args.Get(0).(*usecase.AddMemberOutput)
	return out, args.Error(1)
}

type envelope struct {
	Success bool              `json:"success"`
	Data    json.RawMessage   `json:"data"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors"`
}

func serve(t *testing.T, uc usecase.TripUsecase, method, path, body string) (int, envelope) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tc := controller.NewTripController(uc)
	r := gin.New()
	r.POST("/trips", tc.CreateTrip())
	r.GET("/trips/:trip_id", tc.GetTrip())
	r.POST("/trips/:trip_id/members", tc.AddMember())

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	req = req.WithContext(model.WithPrincipal(req.Context(), model.Principal{UserID: "u1"}))
	r.ServeHTTP(rec, req)

	var env envelope
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env), "body must be the envelope: %s", rec.Body)
	return rec.Code, env
}

func TestCreateTrip_Created(t *testing.T) {
	uc := new(mockTripUsecase)
	uc.On("CreateTrip", mock.Anything, &usecase.CreateTripInput{CreatorID: "u1", Name: "Đà Lạt"}).
		Return(&usecase.TripOutput{Trip: model.Trip{ID: "t1", Name: "Đà Lạt", ConversationID: "!r:x", Status: model.TripPlanning}}, nil)

	status, env := serve(t, uc, http.MethodPost, "/trips", `{"name":"Đà Lạt"}`)

	assert.Equal(t, http.StatusCreated, status)
	assert.True(t, env.Success)
	assert.JSONEq(t, `{"id":"t1","group_id":"","conversation_id":"!r:x","name":"Đà Lạt","status":"planning","created_at":"0001-01-01T00:00:00Z","archived":false,"revision":"`+model.Trip{Name: "Đà Lạt"}.Revision()+`"}`, string(env.Data))
	uc.AssertExpectations(t)
}

func TestCreateTrip_InputStepRejectsBadBody(t *testing.T) {
	tests := []struct {
		body   string
		status int
		code   string
		errors map[string]string
	}{
		{`not json`, http.StatusBadRequest, "MALFORMED_REQUEST", nil},
		{``, http.StatusBadRequest, "MALFORMED_REQUEST", nil},
		{`{}`, http.StatusUnprocessableEntity, "INVALID_INPUT", map[string]string{"name": "REQUIRED"}},
		{`{"name": 5}`, http.StatusUnprocessableEntity, "INVALID_INPUT", map[string]string{"name": "INVALID_TYPE"}},
	}
	for _, tt := range tests {
		uc := new(mockTripUsecase)

		status, env := serve(t, uc, http.MethodPost, "/trips", tt.body)

		assert.Equal(t, tt.status, status, tt.body)
		assert.Equal(t, tt.code, env.Code, tt.body)
		assert.Equal(t, tt.errors, env.Errors, tt.body)
		uc.AssertNotCalled(t, "CreateTrip", mock.Anything, mock.Anything)
	}
}

func TestErrorMapping(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"invalid input", model.ErrInvalidInput, http.StatusUnprocessableEntity, "INVALID_INPUT"},
		{"bad trip id", model.InvalidFields{"trip_id": model.RuleFormat}, http.StatusUnprocessableEntity, "INVALID_INPUT"},
		{"trip not found", fmt.Errorf("trip x: %w", model.ErrTripNotFound), http.StatusNotFound, "TRIP_NOT_FOUND"},
		{"conflict", model.ErrConflict, http.StatusConflict, "CONFLICT"},
		{"unknown", errors.New("db down: secret detail"), http.StatusInternalServerError, "INTERNAL_ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := new(mockTripUsecase)
			uc.On("GetTrip", mock.Anything, &usecase.GetTripInput{UserID: "u1", TripID: "x"}).Return(nil, tt.err)

			status, env := serve(t, uc, http.MethodGet, "/trips/x", "")

			assert.Equal(t, tt.status, status)
			assert.Equal(t, tt.code, env.Code)
			assert.False(t, env.Success)
			assert.NotContains(t, env.Message, "secret", "500 must not leak internal details")
		})
	}
}
