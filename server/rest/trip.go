package rest

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/server/domain"
	"github.com/bibimoni/travel-planner/server/trip"
)

// TripService is what the trip handler needs from the use-case layer.
type TripService interface {
	Create(ctx context.Context, in trip.CreateInput) (domain.Trip, error)
	Get(ctx context.Context, id string) (domain.Trip, error)
}

type TripHandler struct {
	svc TripService
}

func NewTripHandler(svc TripService) *TripHandler {
	return &TripHandler{svc: svc}
}

func (h *TripHandler) Register(g *gin.RouterGroup) {
	g.POST("/trips", h.create)
	g.GET("/trips/:id", h.get)
}

type createTripRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type tripResponse struct {
	ID          string    `json:"id"`
	GroupID     string    `json:"group_id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func toTripResponse(t domain.Trip) tripResponse {
	return tripResponse{
		ID: t.ID, GroupID: t.GroupID, Name: t.Name, Description: t.Description,
		Status: string(t.Status), CreatedAt: t.CreatedAt,
	}
}

func (h *TripHandler) create(c *gin.Context) {
	var req createTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := h.svc.Create(c.Request.Context(), trip.CreateInput{Name: req.Name, Description: req.Description})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toTripResponse(t))
}

func (h *TripHandler) get(c *gin.Context) {
	t, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTripResponse(t))
}
