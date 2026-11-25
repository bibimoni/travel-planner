package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// Response envelope, same shape for every endpoint:
//
//	{"success": true,  "data": {...}}
//	{"success": false, "message": "..."}
type envelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
}

func WriteOK(c *gin.Context, data any) { c.JSON(http.StatusOK, envelope{Success: true, Data: data}) }
func WriteCreated(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, envelope{Success: true, Data: data})
}

// WriteError is the only place that turns errors into HTTP status codes.
// Unknown errors become 500 and their details are logged, not returned.
func WriteError(c *gin.Context, err error) {
	status := statusOf(err)
	msg := err.Error()
	if status == http.StatusInternalServerError {
		zerolog.Ctx(c.Request.Context()).Error().Err(err).Str("path", c.FullPath()).Msg("request failed")
		msg = "internal error"
	}
	c.JSON(status, envelope{Success: false, Message: msg})
}

func statusOf(err error) int {
	switch {
	case errors.Is(err, model.ErrInvalidInput):
		return http.StatusBadRequest
	case errors.Is(err, model.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, model.ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
