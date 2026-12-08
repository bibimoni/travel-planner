package service

import (
	"context"

	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// PlaceChoice is one place name the planning tool may resolve to a stored id.
type PlaceChoice struct {
	ID   string
	Name string
}

// PlaceService is the read-only place catalog used by agent tools.
type PlaceService interface {
	Choices(ctx context.Context) ([]PlaceChoice, error)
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
