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
	// Markers lists the places a map can pin, marking the lodging base plans start from.
	Markers(ctx context.Context) ([]PlaceMarker, error)
}

type PlaceMarker struct {
	ID           string
	Name         string
	Category     string
	Lat          float64
	Lon          float64
	Base         bool
	VisitMinutes int
	Windows      []repository.PlaceWindow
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
	return placesFromRows(rows), err
}

func (s *placeService) ClosedIn(ctx context.Context, plan model.Plan) ([]PlaceChoice, error) {
	var visited []string
	for _, day := range plan.Days {
		for _, item := range day.Items {
			visited = append(visited, item.PlaceID)
		}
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

func (s *placeService) Markers(ctx context.Context) ([]PlaceMarker, error) {
	rows, err := s.places.List(ctx)
	if err != nil {
		return nil, err
	}
	markers := make([]PlaceMarker, 0, len(rows))
	for _, row := range rows {
		markers = append(markers, PlaceMarker{ID: row.PlaceID, Name: row.Name, Category: row.Category, Lat: row.Lat, Lon: row.Lon, Base: row.IsBase,
			VisitMinutes: row.VisitMinutes, Windows: row.Windows})
	}
	return markers, nil
}
