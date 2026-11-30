// Package controller is the HTTP transport layer (Gin).
//
// Every endpoint is three small functions joined by Invoke:
//
//	Input  — GetInput:    *gin.Context → *usecase.XInput   (bind + validate the request shape)
//	Logic  — usecase:     ctx, *XInput  → *XOutput          (business rules, no HTTP)
//	Output — WriteOutput: *gin.Context, *XOutput           (presenter: status + JSON body)
//
// Errors from either step go through response.Error, which maps domain errors to status codes.
package controller

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/response"
)

func Invoke[Input, Output any](
	getInput func(*gin.Context) (*Input, error),
	run func(context.Context, *Input) (*Output, error),
	writeOutput func(*gin.Context, *Output),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		in, err := getInput(c)
		if err != nil {
			response.Error(c, fmt.Errorf("%w: %v", model.ErrInvalidInput, err))
			return
		}
		out, err := run(c.Request.Context(), in)
		if err != nil {
			response.Error(c, err)
			return
		}
		writeOutput(c, out)
	}
}
