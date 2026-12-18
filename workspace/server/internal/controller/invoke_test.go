package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestInvokeNoContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Run("writes after a successful mutation", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		ginContext, _ := gin.CreateTestContext(recorder)
		ginContext.Request = httptest.NewRequest(http.MethodPost, "/", nil)
		handler := InvokeNoContent(
			func(*gin.Context) (*struct{}, error) { return &struct{}{}, nil },
			func(context.Context, *struct{}) error { return nil },
			func(c *gin.Context) { response.OK(c, nil) },
		)
		handler(ginContext)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.JSONEq(t, `{"success":true}`, recorder.Body.String())
	})

	t.Run("maps usecase errors without writing success", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		ginContext, _ := gin.CreateTestContext(recorder)
		ginContext.Request = httptest.NewRequest(http.MethodPost, "/", nil)
		handler := InvokeNoContent(
			func(*gin.Context) (*struct{}, error) { return &struct{}{}, nil },
			func(context.Context, *struct{}) error { return model.ErrInvalidCredentials },
			func(*gin.Context) { t.Fatal("writer must not run") },
		)
		handler(ginContext)
		assert.Equal(t, http.StatusUnauthorized, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "INVALID_CREDENTIALS")
	})
}
