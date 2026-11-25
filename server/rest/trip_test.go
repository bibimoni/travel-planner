package rest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/server/domain"
	"github.com/bibimoni/travel-planner/server/rest"
	"github.com/bibimoni/travel-planner/server/trip"
)

type fakeTrips struct{}

func (fakeTrips) Create(_ context.Context, in trip.CreateInput) (domain.Trip, error) {
	if in.Name == "bad" {
		return domain.Trip{}, domain.ErrInvalidInput
	}
	return domain.Trip{ID: "t1", Name: in.Name, Status: domain.TripPlanning}, nil
}

func (fakeTrips) Get(_ context.Context, id string) (domain.Trip, error) {
	switch id {
	case "t1":
		return domain.Trip{ID: "t1"}, nil
	case "boom":
		return domain.Trip{}, errors.New("db down")
	}
	return domain.Trip{}, domain.ErrNotFound
}

type okPinger struct{}

func (okPinger) Ping(context.Context) error { return nil }

func TestRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := rest.NewRouter(okPinger{}, fakeTrips{})

	cases := []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/healthz", "", http.StatusOK},
		{"POST", "/api/v1/trips", `{"name":"Đà Lạt"}`, http.StatusCreated},
		{"POST", "/api/v1/trips", `{}`, http.StatusBadRequest},
		{"POST", "/api/v1/trips", `{"name":"bad"}`, http.StatusBadRequest},
		{"GET", "/api/v1/trips/t1", "", http.StatusOK},
		{"GET", "/api/v1/trips/missing", "", http.StatusNotFound},
		{"GET", "/api/v1/trips/boom", "", http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path+" "+tc.body, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status %d, want %d (body %s)", rec.Code, tc.want, rec.Body)
			}
		})
	}
}
