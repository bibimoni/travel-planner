// Package trip holds the trip use cases.
// It declares the Repository it needs (consumer-side interface); postgres implements it.
package trip

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/server/domain"
)

const maxNameLen = 200

// Repository persists trips. Create must also create the trip's group in the same transaction.
type Repository interface {
	Create(ctx context.Context, name, description string) (domain.Trip, error)
	GetByID(ctx context.Context, id string) (domain.Trip, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type CreateInput struct {
	Name        string
	Description string
}

func (s *Service) Create(ctx context.Context, in CreateInput) (domain.Trip, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return domain.Trip{}, fmt.Errorf("%w: name is required", domain.ErrInvalidInput)
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return domain.Trip{}, fmt.Errorf("%w: name is longer than %d characters", domain.ErrInvalidInput, maxNameLen)
	}
	return s.repo.Create(ctx, name, strings.TrimSpace(in.Description))
}

func (s *Service) Get(ctx context.Context, id string) (domain.Trip, error) {
	if _, err := uuid.Parse(id); err != nil {
		return domain.Trip{}, fmt.Errorf("%w: trip id must be a UUID", domain.ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}
