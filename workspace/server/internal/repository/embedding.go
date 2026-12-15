package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// EmbeddingSource is the latest committed text and configured-tag input of one job.
type EmbeddingSource struct {
	Text     string
	Category string
	OSMTags  map[string]any
}

// EmbeddingRepository reads source rows and atomically stores their derived data.
type EmbeddingRepository interface {
	Source(ctx context.Context, job model.EmbeddingJob) (EmbeddingSource, bool, error)
	Save(ctx context.Context, job model.EmbeddingJob, placeTags []string, tagWeights map[string]float64,
		vector []float64, modelName string) error
	Stale(ctx context.Context, modelName string, limit int) ([]model.EmbeddingJob, error)
}

type embeddingRepository struct{ db *gorm.DB }

func NewEmbeddingRepository(db *gorm.DB) EmbeddingRepository {
	return &embeddingRepository{db: db}
}

func (r *embeddingRepository) Source(ctx context.Context, job model.EmbeddingJob) (EmbeddingSource, bool, error) {
	var err error
	switch job.Kind {
	case model.EmbeddingPlace:
		var row struct {
			Name        string
			Description *string
			Category    *string
			OSMTags     []byte
		}
		err = r.db.WithContext(ctx).Table("places").Select("name, description, category, osm_tags").
			Where("place_id = ?", job.PlaceID).Take(&row).Error
		if err == nil {
			parts := []string{row.Name}
			if row.Description != nil && strings.TrimSpace(*row.Description) != "" {
				parts = append(parts, *row.Description)
			}
			if row.Category != nil && strings.TrimSpace(*row.Category) != "" {
				parts = append(parts, *row.Category)
			}
			source := EmbeddingSource{Text: strings.Join(parts, "\n"), OSMTags: map[string]any{}}
			if row.Category != nil {
				source.Category = *row.Category
			}
			if len(row.OSMTags) > 0 {
				if err := json.Unmarshal(row.OSMTags, &source.OSMTags); err != nil {
					return EmbeddingSource{}, false, fmt.Errorf("read place embedding tags: %w", err)
				}
			}
			return source, true, nil
		}
	case model.EmbeddingPreference:
		var row struct {
			UserID string
			Text   *string `gorm:"column:preference_text"`
		}
		err = r.db.WithContext(ctx).Table("preference_profiles").Select("user_id, preference_text").
			Where("user_id = ?", job.UserID).Take(&row).Error
		if err == nil {
			source := EmbeddingSource{}
			if row.Text != nil {
				source.Text = *row.Text
			}
			return source, true, nil
		}
	case model.EmbeddingRequirement:
		var row struct {
			UserID      string
			Constraints *string
			Condition   *string
		}
		err = r.db.WithContext(ctx).Table("personal_requirements").Select("user_id, constraints, condition_text AS condition").
			Where("user_id = ? AND trip_id = ?", job.UserID, job.TripID).Take(&row).Error
		if err == nil {
			parts := []string{}
			for _, text := range []*string{row.Constraints, row.Condition} {
				if text != nil && strings.TrimSpace(*text) != "" {
					parts = append(parts, *text)
				}
			}
			return EmbeddingSource{Text: strings.Join(parts, "\n")}, true, nil
		}
	default:
		return EmbeddingSource{}, false, fmt.Errorf("unknown embedding source %q", job.Kind)
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return EmbeddingSource{}, false, fmt.Errorf("read %s embedding source: %w", job.Kind, err)
	}
	return EmbeddingSource{}, false, nil
}

func (r *embeddingRepository) Save(ctx context.Context, job model.EmbeddingJob, placeTags []string,
	tagWeights map[string]float64, vector []float64, modelName string) error {
	encodedVector, encodedModel, err := embeddingVector(vector, modelName)
	if err != nil {
		return err
	}
	var result *gorm.DB
	switch job.Kind {
	case model.EmbeddingPlace:
		if placeTags == nil {
			placeTags = []string{}
		}
		tags, err := json.Marshal(placeTags)
		if err != nil {
			return fmt.Errorf("encode place tags: %w", err)
		}
		result = r.db.WithContext(ctx).Exec(`UPDATE places SET tags = ?::jsonb,
			embedding = ?::vector, embedding_model = ? WHERE place_id = ?`,
			tags, encodedVector, encodedModel, job.PlaceID)
	default:
		if tagWeights == nil {
			tagWeights = map[string]float64{}
		}
		tags, err := json.Marshal(tagWeights)
		if err != nil {
			return fmt.Errorf("encode interpreted tags: %w", err)
		}
		table, where, args := "", "", []any{}
		switch job.Kind {
		case model.EmbeddingPreference:
			table, where, args = "preference_profiles", "user_id = ?", []any{job.UserID}
		case model.EmbeddingRequirement:
			table, where, args = "personal_requirements", "user_id = ? AND trip_id = ?", []any{job.UserID, job.TripID}
		default:
			return fmt.Errorf("unknown embedding target %q", job.Kind)
		}
		query := fmt.Sprintf(`UPDATE %s SET embedding_tags = ?::jsonb,
			embedding = ?::vector, embedding_model = ? WHERE %s`, table, where)
		params := []any{tags, encodedVector, encodedModel}
		params = append(params, args...)
		result = r.db.WithContext(ctx).Exec(query, params...)
	}
	if result.Error != nil {
		return fmt.Errorf("save %s embedding: %w", job.Kind, result.Error)
	}
	return nil
}

func embeddingVector(vector []float64, modelName string) (any, any, error) {
	if len(vector) == 0 {
		return nil, nil, nil
	}
	parts := make([]string, len(vector))
	for index, value := range vector {
		parts[index] = strconv.FormatFloat(value, 'g', -1, 64)
	}
	if strings.TrimSpace(modelName) == "" {
		return nil, nil, errors.New("embedding model is empty")
	}
	return "[" + strings.Join(parts, ",") + "]", modelName, nil
}

func (r *embeddingRepository) Stale(ctx context.Context, modelName string, limit int) ([]model.EmbeddingJob, error) {
	if limit <= 0 {
		return nil, errors.New("embedding stale batch must be positive")
	}
	var rows []struct {
		Kind    model.EmbeddingKind `gorm:"column:kind"`
		PlaceID *string             `gorm:"column:place_id"`
		UserID  *string             `gorm:"column:user_id"`
		TripID  *string             `gorm:"column:trip_id"`
	}
	err := r.db.WithContext(ctx).Raw(`SELECT kind, place_id, user_id, trip_id FROM (
		SELECT 'place' AS kind, place_id, NULL::uuid AS user_id, NULL::uuid AS trip_id,
			place_id AS sort_id, 1 AS source_order FROM places
		WHERE embedding_model IS DISTINCT FROM ?
		UNION ALL
		SELECT 'preference', NULL::uuid, user_id, NULL::uuid, user_id, 2 FROM preference_profiles
		WHERE embedding_model IS DISTINCT FROM ?
		  AND (embedding_model IS NOT NULL OR btrim(preference_text) <> '')
		UNION ALL
		SELECT 'requirement', NULL::uuid, user_id, trip_id, user_id, 3 FROM personal_requirements
		WHERE embedding_model IS DISTINCT FROM ?
		  AND (embedding_model IS NOT NULL OR btrim(constraints) <> '' OR btrim(condition_text) <> '')
	) stale ORDER BY source_order, sort_id, trip_id LIMIT ?`, modelName, modelName, modelName, limit).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list stale embeddings: %w", err)
	}
	jobs := make([]model.EmbeddingJob, 0, len(rows))
	for _, row := range rows {
		job := model.EmbeddingJob{Kind: row.Kind}
		if row.PlaceID != nil {
			job.PlaceID = *row.PlaceID
		}
		if row.UserID != nil {
			job.UserID = *row.UserID
		}
		if row.TripID != nil {
			job.TripID = *row.TripID
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}
