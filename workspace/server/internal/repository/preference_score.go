package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
)

// MemberPlaceScore is one member's preference score for one candidate place.
type MemberPlaceScore struct {
	UserID  string  `gorm:"column:user_id"`
	PlaceID string  `gorm:"column:place_id"`
	Score   float64 `gorm:"column:score"`
}

// PreferenceScoreRepository reads only stored embeddings and interpreted tag weights.
type PreferenceScoreRepository interface {
	// ScoreCandidates computes every active member × candidate pair in one query.
	ScoreCandidates(ctx context.Context, tripID string, placeIDs []string, modelName string, similarityWeight float64) ([]MemberPlaceScore, error)
	// VectorReadiness reports whether each active member has a current trip or profile vector.
	VectorReadiness(ctx context.Context, tripID, modelName string) (map[string]bool, error)
}

type preferenceScoreRepository struct{ db *gorm.DB }

func NewPreferenceScoreRepository(db *gorm.DB) PreferenceScoreRepository {
	return &preferenceScoreRepository{db: db}
}

func (r *preferenceScoreRepository) ScoreCandidates(ctx context.Context, tripID string, placeIDs []string,
	modelName string, similarityWeight float64) ([]MemberPlaceScore, error) {
	if len(placeIDs) == 0 {
		return []MemberPlaceScore{}, nil
	}
	encodedIDs, err := json.Marshal(placeIDs)
	if err != nil {
		return nil, fmt.Errorf("encode score candidate ids: %w", err)
	}
	var scores []MemberPlaceScore
	// One read joins every stored member vector to every current-model candidate vector;
	// only confirmed, current trip rows take precedence over the profile fallback.
	err = r.db.WithContext(ctx).Raw(`/* request-time-preference-scores */
		WITH active_members AS (
			SELECT group_members.user_id
			FROM group_members
			JOIN trips ON trips.group_id = group_members.group_id
			WHERE trips.trip_id = ? AND group_members.left_at IS NULL
		), ready_trip AS (
			SELECT personal_requirements.user_id, embedding, embedding_tags
			FROM personal_requirements
			JOIN active_members ON active_members.user_id = personal_requirements.user_id
			WHERE trip_id = ? AND status = 'confirmed'
			  AND embedding IS NOT NULL AND embedding_model = ?
		), ready_profile AS (
			SELECT preference_profiles.user_id, preference_profiles.embedding, preference_profiles.embedding_tags
			FROM preference_profiles
			JOIN active_members ON active_members.user_id = preference_profiles.user_id
			WHERE embedding IS NOT NULL AND embedding_model = ?
		), member_vectors AS (
			SELECT active_members.user_id,
				COALESCE(ready_trip.embedding, ready_profile.embedding) AS embedding,
				COALESCE(ready_trip.embedding_tags, ready_profile.embedding_tags, '{}'::jsonb) AS embedding_tags
			FROM active_members
			LEFT JOIN ready_trip ON ready_trip.user_id = active_members.user_id
			LEFT JOIN ready_profile ON ready_profile.user_id = active_members.user_id
		), requested_places AS (
			SELECT value::uuid AS place_id FROM jsonb_array_elements_text(?::jsonb)
		), candidates AS (
			SELECT places.place_id, places.tags, places.embedding
			FROM places
			JOIN requested_places USING (place_id)
			WHERE places.embedding IS NOT NULL AND places.embedding_model = ?
		)
		SELECT member_vectors.user_id, requested_places.place_id,
			CASE WHEN member_vectors.embedding IS NOT NULL AND candidates.embedding IS NOT NULL THEN
				COALESCE((
					SELECT SUM(weight.value::float8)
					FROM jsonb_each(member_vectors.embedding_tags) AS weight(key, value)
					WHERE candidates.tags @> jsonb_build_array(weight.key)
				), 0) + ? * (1 - (member_vectors.embedding <=> candidates.embedding))
			ELSE 1 END AS score
		FROM member_vectors
		CROSS JOIN requested_places
		LEFT JOIN candidates ON candidates.place_id = requested_places.place_id
		ORDER BY member_vectors.user_id, requested_places.place_id`,
		tripID, tripID, modelName, modelName, string(encodedIDs), modelName, similarityWeight).Scan(&scores).Error
	if err != nil {
		return nil, fmt.Errorf("score preference candidates: %w", err)
	}
	return scores, nil
}

func (r *preferenceScoreRepository) VectorReadiness(ctx context.Context, tripID, modelName string) (map[string]bool, error) {
	var rows []struct {
		UserID string `gorm:"column:user_id"`
		Ready  bool   `gorm:"column:ready"`
	}
	err := r.db.WithContext(ctx).Raw(`SELECT active_members.user_id,
		COALESCE(ready_trip.embedding, ready_profile.embedding) IS NOT NULL AS ready
		FROM (
			SELECT group_members.user_id
			FROM group_members
			JOIN trips ON trips.group_id = group_members.group_id
			WHERE trips.trip_id = ? AND group_members.left_at IS NULL
		) active_members
		LEFT JOIN personal_requirements ready_trip ON ready_trip.user_id = active_members.user_id
			AND ready_trip.trip_id = ? AND ready_trip.status = 'confirmed'
			AND ready_trip.embedding IS NOT NULL AND ready_trip.embedding_model = ?
		LEFT JOIN preference_profiles ready_profile ON ready_profile.user_id = active_members.user_id
			AND ready_profile.embedding IS NOT NULL AND ready_profile.embedding_model = ?`,
		tripID, tripID, modelName, modelName).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("read preference vector readiness: %w", err)
	}
	ready := make(map[string]bool, len(rows))
	for _, row := range rows {
		ready[row.UserID] = row.Ready
	}
	return ready, nil
}
