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
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
)

func Invoke[Input, Output any](
	getInput func(*gin.Context) (*Input, error),
	run func(context.Context, *Input) (*Output, error),
	writeOutput func(*gin.Context, *Output),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		in, err := getInput(c)
		if err != nil {
			response.Error(c, inputError(err))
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

func InvokeNoContent[Input any](
	getInput func(*gin.Context) (*Input, error),
	run func(context.Context, *Input) error,
	write func(*gin.Context),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		in, err := getInput(c)
		if err != nil {
			response.Error(c, inputError(err))
			return
		}
		if err := run(c.Request.Context(), in); err != nil {
			response.Error(c, err)
			return
		}
		write(c)
	}
}

type StreamOptions struct {
	HeartbeatInterval time.Duration
	StillAuthorized   func(context.Context) error
	// OnClientGone runs once when the browser leaves, before the stream gives up. A
	// producer that keeps working after that uses it to stop waiting for a reader.
	OnClientGone func()
}

// InvokeStream runs the Input → Logic → Output channel flow and owns its SSE response.
func InvokeStream[Input, Event any](
	getInput func(*gin.Context) (*Input, error),
	run func(context.Context, *Input) (<-chan Event, error),
	present func(Event) (name string, data any),
	options StreamOptions,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		in, err := getInput(c)
		if err != nil {
			response.Error(c, inputError(err))
			return
		}
		ctx := c.Request.Context()
		events, err := run(ctx, in)
		if err != nil {
			response.Error(c, err)
			return
		}

		heartbeat := time.NewTicker(options.HeartbeatInterval)
		defer heartbeat.Stop()
		c.Header(common.HeaderContentType, common.ContentTypeEventStream)
		c.Header(common.HeaderCacheControl, common.CacheControlNoCache)
		c.Header(common.HeaderAccelBuffering, common.AccelBufferingOff)
		c.Writer.WriteHeader(http.StatusOK)
		c.Writer.Flush()

		// leaving tells the producer the browser is gone, so it stops waiting for a reader.
		leaving := func() {
			if options.OnClientGone != nil {
				options.OnClientGone()
			}
		}

		for {
			select {
			case <-ctx.Done():
				leaving()
				return
			case <-heartbeat.C:
				if options.StillAuthorized != nil {
					if err := options.StillAuthorized(ctx); err != nil {
						leaving()
						return
					}
				}
				if !writeStream(c, ": heartbeat\n\n") {
					leaving()
					return
				}
			case event, ok := <-events:
				if !ok {
					return
				}
				name, data := present(event)
				encoded, err := json.Marshal(data)
				if err != nil {
					logger.Get(ctx).Error().Err(err).Msg("marshal event stream data")
					leaving()
					return
				}
				if !writeStream(c, fmt.Sprintf("event: %s\ndata: %s\n\n", name, encoded)) {
					leaving()
					return
				}
			}
		}
	}
}

func writeStream(c *gin.Context, text string) bool {
	if _, err := fmt.Fprint(c.Writer, text); err != nil {
		logger.Get(c.Request.Context()).Error().Err(err).Msg("write event stream")
		return false
	}
	c.Writer.Flush()
	return true
}
