package service

import (
	"context"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// PlaceChoice is one place name the planning tool may resolve to a stored id.
type PlaceChoice struct {
	ID   string
	Name string
}

// PlaceService is the read-only place catalog.
type PlaceService interface {
	Choices(ctx context.Context) ([]PlaceChoice, error)
	// Operating lists the places a lịch trình may use, with their opening hours and position.
	Operating(ctx context.Context) ([]Place, error)
	// ClosedIn lists the places a phương án visits that have stopped operating.
	ClosedIn(ctx context.Context, plan model.Plan) ([]PlaceChoice, error)
	// Destination finds one điểm đến by id.
	Destination(ctx context.Context, id string) (model.Destination, error)
	// DestinationByName finds one điểm đến by display name.
	DestinationByName(ctx context.Context, name string) (model.Destination, error)
}

type placeService struct {
	places repository.PlaceRepository
}

func NewPlaceService(places repository.PlaceRepository) PlaceService {
	return &placeService{places: places}
}

func (s *placeService) Choices(ctx context.Context) ([]PlaceChoice, error) {
	rows, err := s.places.List(ctx)
	if err != nil {
		return nil, err
	}
	choices := make([]PlaceChoice, 0, len(rows))
	for _, row := range rows {
		if !row.IsBase {
			choices = append(choices, PlaceChoice{ID: row.PlaceID, Name: row.Name})
		}
	}
	return choices, nil
}

func (s *placeService) Operating(ctx context.Context) ([]Place, error) {
	rows, err := s.places.List(ctx)
	if err != nil {
		return nil, err
	}
	return placesFromRows(rows, nil)
}

func (s *placeService) Destination(ctx context.Context, id string) (model.Destination, error) {
	return s.places.DestinationByID(ctx, id)
}

func (s *placeService) DestinationByName(ctx context.Context, name string) (model.Destination, error) {
	return s.places.DestinationByName(ctx, name)
}

func (s *placeService) ClosedIn(ctx context.Context, plan model.Plan) ([]PlaceChoice, error) {
	var visited []string
	for _, stop := range allStops(plan) {
		visited = append(visited, stop.PlaceID)
	}
	rows, err := s.places.Closed(ctx, visited)
	if err != nil {
		return nil, err
	}
	closed := make([]PlaceChoice, 0, len(rows))
	for _, row := range rows {
		closed = append(closed, PlaceChoice{ID: row.PlaceID, Name: row.Name})
	}
	return closed, nil
}
