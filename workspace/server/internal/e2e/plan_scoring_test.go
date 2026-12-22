package e2e

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

const testSimilarityWeight = 0.5

func storedVector(first, second float64) string {
	values := make([]string, 1024)
	for index := range values {
		values[index] = "0"
	}
	values[0] = strconv.FormatFloat(first, 'g', -1, 64)
	values[1] = strconv.FormatFloat(second, 'g', -1, 64)
	return "[" + strings.Join(values, ",") + "]"
}

func storeProfileVector(t *testing.T, app *testApp, userID string, modelName any, tags string, vector any) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`INSERT INTO preference_profiles
		(user_id, responded_at, preference_text, embedding_tags, embedding, embedding_model)
		VALUES (?, now(), 'sở thích đã lưu', ?::jsonb, ?::vector, ?)
		ON CONFLICT (user_id) DO UPDATE SET responded_at = now(), preference_text = EXCLUDED.preference_text,
			embedding_tags = EXCLUDED.embedding_tags, embedding = EXCLUDED.embedding,
			embedding_model = EXCLUDED.embedding_model`, userID, tags, vector, modelName).Error)
}

func storeRequirementVector(t *testing.T, app *testApp, userID, tripID, status, modelName string, tags string, vector any) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements
		(user_id, trip_id, constraints, status, confirmed_at, embedding_tags, embedding, embedding_model)
		VALUES (?, ?, 'yêu cầu đã lưu', ?, now(), ?::jsonb, ?::vector, ?)
		ON CONFLICT (user_id, trip_id) DO UPDATE SET constraints = EXCLUDED.constraints,
			status = EXCLUDED.status, confirmed_at = EXCLUDED.confirmed_at,
			embedding_tags = EXCLUDED.embedding_tags, embedding = EXCLUDED.embedding,
			embedding_model = EXCLUDED.embedding_model`, userID, tripID, status, tags, vector, modelName).Error)
}

func storedScorePlaces(t *testing.T, app *testApp) (museumID, barID string) {
	t.Helper()
	museumID = placeIDNamed(t, app, "Bảo tàng Phụ nữ Việt Nam")
	barID = placeIDNamed(t, app, "Beer Street")
	modelName := app.config.Embedding.Model
	require.NoError(t, app.DB.Exec(`UPDATE places SET tags = '["museum"]'::jsonb,
		embedding = ?::vector, embedding_model = ? WHERE place_id = ?`, storedVector(1, 0), modelName, museumID).Error)
	require.NoError(t, app.DB.Exec(`UPDATE places SET tags = '["bar"]'::jsonb,
		embedding = ?::vector, embedding_model = ? WHERE place_id = ?`, storedVector(0, 1), modelName, barID).Error)
	return museumID, barID
}

func countRequestScoreQueries(t *testing.T, app *testApp) *int {
	t.Helper()
	count := new(int)
	const callback = "e2e:count_request_score_queries"
	require.NoError(t, app.DB.Callback().Row().Before("gorm:row").Register(callback, func(tx *gorm.DB) {
		if strings.Contains(tx.Statement.SQL.String(), "request-time-preference-scores") {
			(*count)++
		}
	}))
	t.Cleanup(func() { require.NoError(t, app.DB.Callback().Row().Remove(callback)) })
	return count
}

func storedInstanceValue(t *testing.T, instance map[string]any, placeID, memberID string) float64 {
	t.Helper()
	place := conditionInstancePlace(t, instance, placeID)
	value, ok := place["values"].(map[string]any)[memberID].(float64)
	require.True(t, ok, "member %s has no numeric value for %s", memberID, placeID)
	return value
}

// TestPreferenceScoreQueryTiming is an opt-in local measurement, never a timing assertion.
func TestPreferenceScoreQueryTiming(t *testing.T) {
	if os.Getenv("MEASURE_PREFERENCE_SCORE") != "1" {
		t.Skip("set MEASURE_PREFERENCE_SCORE=1 to measure stored-vector scoring")
	}
	app, _, _ := newPlanApp(t)
	member := seedRequestUser(t, app, "score-timing", "Đo")
	storedScorePlaces(t, app)
	require.NoError(t, app.DB.Exec(`UPDATE places SET embedding = ?::vector, embedding_model = ?
		WHERE embedding IS NULL`, storedVector(1, 0), app.config.Embedding.Model).Error)
	storeProfileVector(t, app, member.id, app.config.Embedding.Model, `{"museum":0.75}`, storedVector(1, 0))
	candidateSize := app.config.Plans.Defaults.CandidateSize
	var placeIDs []string
	require.NoError(t, app.DB.Raw(`SELECT place_id FROM places
		WHERE operating_status = 'active' AND COALESCE((osm_tags->>'is_base')::boolean, false) = false
		ORDER BY name LIMIT ?`, candidateSize).Scan(&placeIDs).Error)
	require.Len(t, placeIDs, candidateSize, "the seed must fill the configured candidate cap")
	scores := repository.NewPreferenceScoreRepository(app.DB)
	const runs = 20
	durations := make([]time.Duration, 0, runs)
	for run := 0; run <= runs; run++ {
		started := time.Now()
		rows, err := scores.ScoreCandidates(context.Background(), member.tripID, placeIDs,
			app.config.Embedding.Model, app.config.Plans.Defaults.ValueWeights.Similarity)
		require.NoError(t, err)
		require.Len(t, rows, candidateSize)
		if run > 0 {
			durations = append(durations, time.Since(started))
		}
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	p95 := durations[(len(durations)*95+99)/100-1]
	t.Logf("stored-vector scoring: seed_pois=%d members=1 pairs=%d runs=%d min=%s median=%s p95=%s max=%s",
		candidateSize, candidateSize, runs, durations[0], durations[len(durations)/2], p95, durations[len(durations)-1])
}

// Stored rows are the request-time boundary: the profile contributes its matching tag weight
// and current-model cosine similarity, then a ready confirmed trip declaration replaces it.
func TestUC_07_0001_Extra_StoredVectorScoresAndTripOverride(t *testing.T) {
	fake := newFakeEmbeddingServices(t)
	app, _, worker := newPlanApp(t, useFakeEmbeddingServices(fake))
	member := seedRequestUser(t, app, "stored-score", "Ngân")
	museumID, barID := storedScorePlaces(t, app)
	modelName := app.config.Embedding.Model
	storeProfileVector(t, app, member.id, modelName, `{"museum":0.75}`, storedVector(1, 0))
	// A stale trip vector cannot shadow the ready profile vector.
	storeRequirementVector(t, app, member.id, member.tripID, "confirmed", "old-bge", `{"bar":0.8}`, storedVector(0, 1))
	worker.answerFeasible()
	scoreQueries := countRequestScoreQueries(t, app)

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1200000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	profileInstance := enqueuedInstance(t, worker)
	assert.InDelta(t, 0.75+testSimilarityWeight, storedInstanceValue(t, profileInstance, museumID, member.id), 1e-9)
	assert.Zero(t, storedInstanceValue(t, profileInstance, barID, member.id))
	assert.Equal(t, 1, *scoreQueries, "one set-based score query for every member and candidate")

	storeRequirementVector(t, app, member.id, member.tripID, "confirmed", modelName, `{"bar":0.8}`, storedVector(0, 1))
	suggested = suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1200000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	tripInstance := enqueuedInstance(t, worker)
	assert.Zero(t, storedInstanceValue(t, tripInstance, museumID, member.id))
	assert.InDelta(t, 0.8+testSimilarityWeight, storedInstanceValue(t, tripInstance, barID, member.id), 1e-9)
	assert.Equal(t, 2, *scoreQueries, "the next suggestion scores in one query too")

	review := getPlanParameters(t, app, member).Data
	assert.NotContains(t, noteFields(memberParameters(t, review, member.id)), "preference_processing")
	embeddings, interpretations := fake.counts()
	assert.Zero(t, embeddings, "suggestions never call the embeddings endpoint")
	assert.Zero(t, interpretations, "suggestions never call the tag-interpreting LLM")
}

// Every not-ready member is fully neutral, even when stale tag JSON is still present, and
// the shared read model explains the fallback with the member's display name.
func TestUC_07_0001_Extra_NotReadyVectorsAreNeutralAndNoted(t *testing.T) {
	fake := newFakeEmbeddingServices(t)
	app, _, worker := newPlanApp(t, useFakeEmbeddingServices(fake))
	pending := seedRequestUser(t, app, "score-pending", "Chờ")
	stale := addTripMember(t, app, pending, "score-stale", "Cũ")
	missing := addTripMember(t, app, pending, "score-missing", "Trống")
	draft := addTripMember(t, app, pending, "score-draft", "Nháp")
	staleTrip := addTripMember(t, app, pending, "score-stale-trip", "Chuyến cũ")
	storedScorePlaces(t, app)
	modelName := app.config.Embedding.Model
	storeProfileVector(t, app, pending.id, nil, `{"museum":1}`, nil)
	storeProfileVector(t, app, stale.id, "old-bge", `{"museum":1}`, storedVector(1, 0))
	storeRequirementVector(t, app, draft.id, pending.tripID, "draft", modelName, `{"bar":1}`, storedVector(0, 1))
	storeRequirementVector(t, app, staleTrip.id, pending.tripID, "confirmed", "old-bge", `{"bar":1}`, storedVector(0, 1))
	worker.answerFeasible()
	scoreQueries := countRequestScoreQueries(t, app)

	suggested := suggestByButton(t, app, pending, map[string]any{
		"days": 2, "budget_vnd": 1200000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	review := getPlanParameters(t, app, pending).Data
	members := []struct {
		user requestUser
		name string
	}{
		{pending, "Chờ"}, {stale, "Cũ"}, {missing, "Trống"}, {draft, "Nháp"}, {staleTrip, "Chuyến cũ"},
	}
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["kind"] == "base" {
			continue
		}
		values := place["values"].(map[string]any)
		for _, member := range members {
			assert.InDelta(t, 1, values[member.user.id], 1e-9,
				"%s must not use stale tags or vectors for %s", member.user.id, place["id"])
		}
	}
	for _, member := range members {
		notes := noteFields(memberParameters(t, review, member.user.id))
		if member.user.id == missing.id {
			assert.NotContains(t, notes, "preference_processing", "a member who saved nothing has nothing processing")
			continue
		}
		require.Contains(t, notes, "preference_processing", "member %s has no processing note", member.user.id)
		assert.Equal(t, fmt.Sprintf("sở thích của @%s đang được xử lý", member.name), notes["preference_processing"].Value)
	}
	assert.Equal(t, 1, *scoreQueries)
	embeddings, interpretations := fake.counts()
	assert.Zero(t, embeddings)
	assert.Zero(t, interpretations)
}
