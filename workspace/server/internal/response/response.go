// Package response writes the JSON wrapper every endpoint and middleware answers with.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
)

type OKBody struct {
	Success bool `json:"success" example:"true"`
	Data    any  `json:"data,omitempty"`
}

type ErrorBody struct {
	Success bool                 `json:"success" example:"false"`
	Code    Code                 `json:"code" example:"INVALID_INPUT"`
	Message string               `json:"message" example:"Some fields are not valid."`
	Errors  map[string]FieldCode `json:"errors,omitempty"`
}

func OK(c *gin.Context, data any) { c.JSON(http.StatusOK, OKBody{Success: true, Data: data}) }

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, OKBody{Success: true, Data: data})
}

// Error aborts the chain with the catalog entry for err; the client never sees err.Error().
func Error(c *gin.Context, err error) {
	out := lookup(err)
	if out.status == http.StatusInternalServerError {
		logger.Get(c.Request.Context()).Error().Err(err).Str("path", c.FullPath()).Msg("request failed")
	}
	c.AbortWithStatusJSON(out.status, ErrorBody{Code: out.code, Message: out.message, Errors: fieldErrors(err)})
}
