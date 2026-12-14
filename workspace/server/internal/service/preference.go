package service

import (
	"context"
	"strings"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// PreferenceService owns the caller's global sở thích.
type PreferenceService interface {
	Get(ctx context.Context, userID string) (model.PreferenceProfile, error)
	Save(ctx context.Context, profile model.PreferenceProfile) (model.PreferenceProfile, error)
}

type preferenceService struct {
	profiles   repository.PreferenceProfileRepository
	embeddings EmbeddingQueue
}

func NewPreferenceService(profiles repository.PreferenceProfileRepository, embeddings EmbeddingQueue) PreferenceService {
	if embeddings == nil {
		embeddings = NoopEmbeddingQueue()
	}
	return &preferenceService{profiles: profiles, embeddings: embeddings}
}

func (s *preferenceService) Get(ctx context.Context, userID string) (model.PreferenceProfile, error) {
	return s.profiles.Get(ctx, userID)
}

func (s *preferenceService) Save(ctx context.Context, profile model.PreferenceProfile) (model.PreferenceProfile, error) {
	profile.FreeText = strings.TrimSpace(profile.FreeText)
	profile.TravelPace = strings.TrimSpace(profile.TravelPace)
	switch profile.TravelPace {
	case "", "relaxed", "normal", "fast":
	default:
		return model.PreferenceProfile{}, model.InvalidFields{"travel_pace": model.RuleNotAllowed}
	}
	profile.PlaceTypes = cleanWords(profile.PlaceTypes)
	profile.Activities = cleanWords(profile.Activities)
	profile.Avoid = cleanWords(profile.Avoid)
	saved, textChanged, err := s.profiles.Save(ctx, profile)
	if err != nil {
		return model.PreferenceProfile{}, err
	}
	if textChanged {
		// The write is committed; ticket 08's queue failure must not undo it or fail this request.
		if err := s.embeddings.EnqueuePreference(ctx, saved.UserID); err != nil {
			logger.Get(ctx).Error().Err(err).Msg("enqueue preference embedding")
		}
	}
	return saved, nil
}
