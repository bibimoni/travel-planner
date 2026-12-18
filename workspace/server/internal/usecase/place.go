package usecase

import (
	"context"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type PlaceUsecase interface {
	ListPlaces(ctx context.Context, in *ListPlacesInput) (*ListPlacesOutput, error)
}

type (
	ListPlacesInput  struct{}
	ListPlacesOutput struct{ Places []service.PlaceMarker }
)

type placeUsecase struct{ places service.PlaceService }

func NewPlaceUsecase(places service.PlaceService) PlaceUsecase {
	return &placeUsecase{places: places}
}

// ListPlaces feeds the places a map shows beside a plan.
func (u *placeUsecase) ListPlaces(ctx context.Context, _ *ListPlacesInput) (*ListPlacesOutput, error) {
	places, err := u.places.Markers(ctx)
	if err != nil {
		return nil, err
	}
	return &ListPlacesOutput{Places: places}, nil
}
