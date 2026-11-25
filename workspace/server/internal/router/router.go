// Package router is the route table: URL → controller handler. No logic lives here.
package router

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/bibimoni/travel-planner/workspace/server/internal/controller"
	"github.com/bibimoni/travel-planner/workspace/server/internal/middleware"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

// Controllers groups every controller the router needs; main fills it in.
type Controllers struct {
	Trip *controller.TripController
}

func New(log zerolog.Logger, db Pinger, c Controllers) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLogger(log))

	r.GET("/healthz", func(ctx *gin.Context) {
		if err := db.Ping(ctx.Request.Context()); err != nil {
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "database unavailable"})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"success": true})
	})

	v1 := r.Group("/api/v1")

	trips := v1.Group("/trips")
	trips.POST("", c.Trip.CreateTrip())
	trips.GET("/:trip_id", c.Trip.GetTrip())

	return r
}
