package controller

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type HealthController struct {
	db Pinger
}

func NewHealthController(db Pinger) *HealthController {
	return &HealthController{db: db}
}

// Check reports whether the API and its database answer.
//
//	@Summary	Health check
//	@Tags		health
//	@Produce	json
//	@Success	200	{object}	response.OKBody
//	@Failure	503	{object}	response.ErrorBody	"UNAVAILABLE"
//	@Router		/healthz [get]
func (hc *HealthController) Check() gin.HandlerFunc {
	return InvokeNoContent(toHealthInput, hc.runCheck, writeHealth)
}

type healthInput struct{}

func toHealthInput(*gin.Context) (*healthInput, error) { return &healthInput{}, nil }

func writeHealth(c *gin.Context) { response.OK(c, nil) }

func (hc *HealthController) runCheck(ctx context.Context, _ *healthInput) error {
	if err := hc.db.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w: %w", err, model.ErrUnavailable)
	}
	return nil
}
