package service

import (
	"context"
	"strings"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// RequirementService owns one member's declaration for one chuyến đi.
type RequirementService interface {
	Get(ctx context.Context, userID, tripID string) (model.PersonalRequirement, error)
	Save(ctx context.Context, requirement model.PersonalRequirement) (model.PersonalRequirement, error)
}

type requirementService struct {
	requirements repository.RequirementRepository
	embeddings   EmbeddingQueue
}

func NewRequirementService(requirements repository.RequirementRepository, embeddings EmbeddingQueue) RequirementService {
	if embeddings == nil {
		embeddings = NoopEmbeddingQueue()
	}
	return &requirementService{requirements: requirements, embeddings: embeddings}
}

func (s *requirementService) Get(ctx context.Context, userID, tripID string) (model.PersonalRequirement, error) {
	return s.requirements.Get(ctx, userID, tripID)
}

func (s *requirementService) Save(ctx context.Context, requirement model.PersonalRequirement) (model.PersonalRequirement, error) {
	requirement.Constraints = strings.TrimSpace(requirement.Constraints)
	requirement.Condition = strings.TrimSpace(requirement.Condition)
	requirement.TravelPace = strings.TrimSpace(requirement.TravelPace)
	requirement.SharedFields = cleanWords(requirement.SharedFields)
	requirement.RequiredPlaceIDs = cleanWords(requirement.RequiredPlaceIDs)
	requirement.PreferredPlaceIDs = cleanWords(requirement.PreferredPlaceIDs)
	requirement.PlaceTypes = cleanWords(requirement.PlaceTypes)
	requirement.Activities = cleanWords(requirement.Activities)
	requirement.Avoid = cleanWords(requirement.Avoid)
	if err := requirement.Validate(); err != nil {
		return model.PersonalRequirement{}, err
	}
	saved, textChanged, err := s.requirements.Save(ctx, requirement)
	if err != nil {
		return model.PersonalRequirement{}, err
	}
	if textChanged {
		// Post-commit only: ticket 08 can retry its own job without replaying the declaration write.
		if err := s.embeddings.EnqueueRequirement(ctx, saved.UserID, saved.TripID); err != nil {
			logger.Get(ctx).Error().Err(err).Msg("enqueue requirement embedding")
		}
	}
	return saved, nil
}
