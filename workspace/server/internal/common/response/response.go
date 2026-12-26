// Package response writes the JSON wrapper every endpoint and middleware answers with.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type OKBody struct {
	Success bool `json:"success" example:"true"`
	Data    any  `json:"data,omitempty"`
}

type ErrorBody struct {
	Success bool                `json:"success" example:"false"`
	Code    string              `json:"code" example:"INVALID_INPUT"`
	Message string              `json:"message" example:"Một số thông tin chưa hợp lệ."`
	Errors  model.InvalidFields `json:"errors,omitempty"`
}

func OK(c *gin.Context, data any) { c.JSON(http.StatusOK, OKBody{Success: true, Data: data}) }

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, OKBody{Success: true, Data: data})
}

func Accepted(c *gin.Context, data any) {
	c.JSON(http.StatusAccepted, OKBody{Success: true, Data: data})
}

// File sends a finished file for the browser to save; the name must be plain ASCII without quotes.
func File(c *gin.Context, contentType, name string, body []byte) {
	c.Header(common.HeaderContentDisposition, `attachment; filename="`+name+`"`)
	c.Data(http.StatusOK, contentType, body)
}

// NoContent answers nothing to claim or nothing more to send, so the caller simply asks again.
func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }

// Error aborts the chain with the client code and message of err; err's own text only goes to the log, and only
// when the server is at fault.
func Error(c *gin.Context, err error) {
	e, fields := clientError(err)
	if statusOf[e.Kind] >= http.StatusInternalServerError {
		logger.Get(c.Request.Context()).Error().Err(err).Str("path", c.FullPath()).Msg("request failed")
	}
	c.AbortWithStatusJSON(statusOf[e.Kind], ErrorBody{Code: e.Code, Message: e.Message, Errors: fields})
}
