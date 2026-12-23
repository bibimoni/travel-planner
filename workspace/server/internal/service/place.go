package service

import (
	"context"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// PlaceChoice is one place name the planning tool may resolve to a stored id.
type PlaceChoice struct {
	ID              string
	Name            string
	DestinationID   string
	DestinationName string
	OperatingStatus string
	HeldBack        bool
}

// PlaceService is the read-only place catalog.
type PlaceService interface {
	Choices(ctx context.Context) ([]PlaceChoice, error)
	// AllChoices includes closed and held-back places so names can still be resolved with a reason.
	AllChoices(ctx context.Context) ([]PlaceChoice, error)
	// Operating lists the places a lịch trình may use, with their opening hours and position.
	Operating(ctx context.Context) ([]Place, error)
	// ClosedIn lists the places a phương án visits that have stopped operating.
	ClosedIn(ctx context.Context, plan model.Plan) ([]PlaceChoice, error)
	// Destination finds one điểm đến by id.
	Destination(ctx context.Context, id string) (model.Destination, error)
	// Destinations lists every điểm đến with its hotels.
	Destinations(ctx context.Context) ([]DestinationChoice, error)
}

// DestinationChoice is one điểm đến a member can pick, with its hotel choices.
type DestinationChoice struct {
	Destination model.Destination
	Hotels      []PlaceChoice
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
	destinations, err := s.places.Destinations(ctx)
	if err != nil {
		return nil, err
	}
	destinationNames := make(map[string]string, len(destinations))
	for _, destination := range destinations {
		destinationNames[destination.ID] = destination.Name
	}
	choices := make([]PlaceChoice, 0, len(rows))
	for _, row := range rows {
		if !row.IsBase {
			choices = append(choices, PlaceChoice{ID: row.PlaceID, Name: row.Name,
				DestinationID: row.DestinationID, DestinationName: destinationNames[row.DestinationID]})
		}
	}
	return choices, nil
}

func (s *placeService) AllChoices(ctx context.Context) ([]PlaceChoice, error) {
	rows, err := s.places.All(ctx)
	if err != nil {
		return nil, err
	}
	destinations, err := s.places.Destinations(ctx)
	if err != nil {
		return nil, err
	}
	destinationNames := make(map[string]string, len(destinations))
	for _, destination := range destinations {
		destinationNames[destination.ID] = destination.Name
	}
	choices := make([]PlaceChoice, 0, len(rows))
	for _, row := range rows {
		if !row.IsBase {
			choices = append(choices, PlaceChoice{ID: row.PlaceID, Name: row.Name,
				DestinationID: row.DestinationID, DestinationName: destinationNames[row.DestinationID],
				OperatingStatus: row.OperatingStatus, HeldBack: row.HeldBack})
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

func (s *placeService) Destinations(ctx context.Context) ([]DestinationChoice, error) {
	destinations, err := s.places.Destinations(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.places.List(ctx)
	if err != nil {
		return nil, err
	}
	hotels := map[string][]PlaceChoice{}
	for _, row := range rows {
		if row.IsBase {
			hotels[row.DestinationID] = append(hotels[row.DestinationID], PlaceChoice{ID: row.PlaceID, Name: row.Name})
		}
	}
	out := make([]DestinationChoice, 0, len(destinations))
	for _, destination := range destinations {
		choices := hotels[destination.ID]
		if choices == nil {
			choices = []PlaceChoice{}
		}
		out = append(out, DestinationChoice{Destination: destination, Hotels: choices})
	}
	return out, nil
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
