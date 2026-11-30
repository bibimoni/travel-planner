package controller

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/response"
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

func (hc *HealthController) Check() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := hc.db.Ping(c.Request.Context()); err != nil {
			response.Error(c, fmt.Errorf("%w: %s", model.ErrUnavailable, common.MsgDatabaseUnavailable))
			return
		}
		response.OK(c, nil)
	}
}
