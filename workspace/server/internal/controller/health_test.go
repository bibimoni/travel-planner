package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/controller"
)

type pinger struct{ err error }

func (p pinger) Ping(context.Context) error { return p.err }

func TestHealthCheck(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want int
		body string
	}{
		{nil, http.StatusOK, `{"success":true}`},
		{errors.New("down"), http.StatusServiceUnavailable, `{"success":false,"code":"UNAVAILABLE","message":"Dịch vụ tạm thời gián đoạn. Bạn thử lại sau nhé."}`},
	} {
		gin.SetMode(gin.TestMode)
		r := gin.New()
		r.GET("/healthz", controller.NewHealthController(pinger{tt.err}).Check())
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		assert.Equal(t, tt.want, rec.Code)
		assert.JSONEq(t, tt.body, rec.Body.String())
	}
}
