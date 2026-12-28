package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type PlaceController struct{ uc usecase.PlaceUsecase }

func NewPlaceController(uc usecase.PlaceUsecase) *PlaceController {
	return &PlaceController{uc: uc}
}

// ListPlaces serves the map of UC-06-0001.
//
//	@Summary	List places with their coordinates
//	@Tags		places
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=[]placeResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/map/places [get]
func (pc *PlaceController) ListPlaces() gin.HandlerFunc {
	return Invoke(toListPlacesInput, pc.uc.ListPlaces, writePlaces)
}

type placeResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category,omitempty"`
	// Province is the tỉnh, thành phố the place is in.
	Province string  `json:"province,omitempty"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	// Base marks the lodging every plan day starts from and returns to.
	Base         bool `json:"base,omitempty"`
	VisitMinutes int  `json:"visit_minutes"`
	// Windows are today's opening hours; empty when they are unknown.
	Windows []placeWindow `json:"windows"`
}

type placeWindow struct {
	OpenMinute  int `json:"open_minute"`
	CloseMinute int `json:"close_minute"`
}

func toListPlacesInput(*gin.Context) (*usecase.ListPlacesInput, error) {
	return &usecase.ListPlacesInput{}, nil
}

func writePlaces(c *gin.Context, out *usecase.ListPlacesOutput) {
	places := make([]placeResponse, 0, len(out.Places))
	for _, p := range out.Places {
		windows := make([]placeWindow, 0, len(p.Windows))
		for _, w := range p.Windows {
			windows = append(windows, placeWindow{OpenMinute: w.OpenMinute, CloseMinute: w.CloseMinute})
		}
		places = append(places, placeResponse{ID: p.ID, Name: p.Name, Category: p.Category, Province: p.Province, Lat: p.Lat, Lon: p.Lon, Base: p.Base,
			VisitMinutes: p.VisitMinutes, Windows: windows})
	}
	response.OK(c, places)
}
