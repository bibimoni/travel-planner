package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appcompose "github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	seeddata "github.com/bibimoni/travel-planner/workspace/server/internal/seed"
)

type fakeEmbeddingServices struct {
	server          *httptest.Server
	failEmbeddings  atomic.Bool
	mu              sync.Mutex
	embeddingInputs []string
	models          []string
	interpreted     []string
}

func newFakeEmbeddingServices(t *testing.T) *fakeEmbeddingServices {
	t.Helper()
	fake := &fakeEmbeddingServices{}
	fake.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/embeddings":
			if fake.failEmbeddings.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":"embedding unavailable"}`))
				return
			}
			var request struct {
				Model string `json:"model"`
				Input string `json:"input"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
			vector := make([]float64, 1024)
			for index := range vector {
				vector[index] = float64(index%7) / 10
			}
			if len(request.Input) > 0 {
				vector[0] = float64(len(request.Input))
			}
			fake.mu.Lock()
			fake.embeddingInputs = append(fake.embeddingInputs, request.Input)
			fake.models = append(fake.models, request.Model)
			fake.mu.Unlock()
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"object": "list", "model": request.Model,
				"data": []map[string]any{{"object": "embedding", "index": 0, "embedding": vector}},
			}))
		case "/v1/chat/completions":
			var request struct {
				Messages []struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"messages"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
			require.NotEmpty(t, request.Messages)
			text := request.Messages[len(request.Messages)-1].Content
			fake.mu.Lock()
			fake.interpreted = append(fake.interpreted, text)
			fake.mu.Unlock()
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{"message": map[string]any{
					"role": "assistant", "content": `{"tags":[{"tag":"outdoor","weight":0.8},{"tag":"water","weight":0.35},{"tag":"invented","weight":1}]}`,
				}}},
			}))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fake.server.Close)
	return fake
}

func (f *fakeEmbeddingServices) counts() (embeddings, interpretations int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.embeddingInputs), len(f.interpreted)
}

func useFakeEmbeddingServices(fake *fakeEmbeddingServices) func(*config.Config) {
	return func(cfg *config.Config) {
		cfg.Embedding.BaseURL = fake.server.URL + "/v1"
		cfg.Embedding.Model = "test-bge-v1"
		cfg.Embedding.Interpreter.BaseURL = fake.server.URL + "/v1"
		cfg.Embedding.Interpreter.Model = "test-tag-interpreter"
		cfg.Embedding.Queue.MaxAttempts = 3
		cfg.Embedding.Queue.VisibilityTimeout = time.Second
		cfg.Embedding.Queue.BatchSize = 10
	}
}

func drainEmbeddings(t *testing.T, app *testApp) {
	t.Helper()
	for attempts := 0; attempts < 1000; attempts++ {
		pending, err := app.EmbeddingRedis.Pending(context.Background())
		require.NoError(t, err)
		if pending == 0 {
			return
		}
		require.NoError(t, app.EmbeddingJobs.Step(context.Background()))
	}
	t.Fatal("embedding queue did not drain")
}

func TestEmbeddingMigrationAddsPgvectorAndModelNames(t *testing.T) {
	app := newTestApp(t)
	var extension bool
	require.NoError(t, app.DB.Raw(`SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'vector')`).Scan(&extension).Error)
	assert.True(t, extension)

	for _, tc := range []struct{ table, tags string }{
		{table: "places", tags: "tags"},
		{table: "preference_profiles", tags: "embedding_tags"},
		{table: "personal_requirements", tags: "embedding_tags"},
	} {
		var count int64
		require.NoError(t, app.DB.Raw(`SELECT count(*) FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = ?
			AND column_name IN ('embedding', 'embedding_model', ?)`, tc.table, tc.tags).Scan(&count).Error)
		assert.Equal(t, int64(3), count, tc.table)
	}
}

func TestEmbeddingJobWritesEveryApplicableSourceAfterCommit(t *testing.T) {
	fake := newFakeEmbeddingServices(t)
	app := newTestApp(t, useFakeEmbeddingServices(fake))
	seedTerms(t, app, testTermsVersion)
	member := seedRequestUser(t, app, "embedding-sources", "Nguồn")

	putPreferences(t, app, member.token, map[string]any{"free_text": "Thích di sản ngoài trởi và ven hồ"})
	drainEmbeddings(t, app)
	var profile struct {
		Model string
		Tags  string
	}
	require.NoError(t, app.DB.Raw(`SELECT embedding_model AS model, embedding_tags::text AS tags
		FROM preference_profiles WHERE user_id = ?`, member.id).Scan(&profile).Error)
	assert.Equal(t, "test-bge-v1", profile.Model)
	assert.JSONEq(t, `{"outdoor":0.8,"water":0.35}`, profile.Tags, "unknown interpreter tags are discarded")
	assertEmbeddingDimension(t, app, "preference_profiles", "user_id = ?", member.id)

	putDeclaration(t, app, member, map[string]any{
		"constraints": "Muốn tham quan ngoài trởi", "condition": "Đi chậm", "status": "confirmed",
	})
	drainEmbeddings(t, app)
	var requirement struct {
		Model string
		Tags  string
	}
	require.NoError(t, app.DB.Raw(`SELECT embedding_model AS model, embedding_tags::text AS tags
		FROM personal_requirements WHERE user_id = ? AND trip_id = ?`, member.id, member.tripID).Scan(&requirement).Error)
	assert.Equal(t, "test-bge-v1", requirement.Model)
	assert.JSONEq(t, `{"outdoor":0.8,"water":0.35}`, requirement.Tags)
	assertEmbeddingDimension(t, app, "personal_requirements", "user_id = ? AND trip_id = ?", member.id, member.tripID)

	state, err := seeddata.Read("../../../seed/hoankiem/pilot_hoankiem_n60_d2_p4.json", 1000)
	require.NoError(t, err)
	one := seeddata.State{Places: state.Places[:1]}
	afterCommit := func(_ context.Context, placeID string) {
		require.NoError(t, app.Embeddings.EnqueuePlace(context.Background(), placeID))
	}
	changed, err := seeddata.NewImporter(app.DB, afterCommit).Import(context.Background(), one)
	require.NoError(t, err)
	assert.Equal(t, 1, changed)
	drainEmbeddings(t, app)
	var placeID string
	require.NoError(t, app.DB.Raw("SELECT place_id FROM places WHERE ref_id = ?", one.Places[0].RefID).Scan(&placeID).Error)
	assertEmbeddingDimension(t, app, "places", "place_id = ?", placeID)

	revised := one
	revised.Places = append([]seeddata.Place(nil), one.Places...)
	revised.Places[0].Name += " — bản sửa"
	revised.Places[0].Category = "leisure"
	revised.Places[0].OSMTags = map[string]string{"wheelchair": "no"}
	changed, err = seeddata.NewImporter(app.DB, afterCommit).Import(context.Background(), revised)
	require.NoError(t, err)
	assert.Equal(t, 1, changed)
	drainEmbeddings(t, app)
	var placeModel, placeTags string
	require.NoError(t, app.DB.Raw("SELECT embedding_model, tags::text FROM places WHERE place_id = ?", placeID).
		Row().Scan(&placeModel, &placeTags))
	assert.Equal(t, "test-bge-v1", placeModel)
	assert.JSONEq(t, `["no_wheelchair","outdoor"]`, placeTags)
	embeddings, interpretations := fake.counts()
	assert.Equal(t, 4, embeddings, "preference, requirement, place create and place revision")
	assert.Equal(t, 2, interpretations, "places derive configured tags without an LLM")

	assert.Equal(t, []embeddingEvent{
		{Kind: "preference", UserID: member.id},
		{Kind: "requirement", UserID: member.id, TripID: member.tripID},
		{Kind: "place", PlaceID: placeID},
		{Kind: "place", PlaceID: placeID},
	}, app.Embeddings.events())
}

func TestEmbeddingJobRetriesThenDeadLetters(t *testing.T) {
	fake := newFakeEmbeddingServices(t)
	app := newTestApp(t, useFakeEmbeddingServices(fake))
	state, err := seeddata.Read("../../../seed/hoankiem/pilot_hoankiem_n60_d2_p4.json", 1000)
	require.NoError(t, err)
	one := seeddata.State{Places: state.Places[:1]}
	afterCommit := func(_ context.Context, placeID string) {
		require.NoError(t, app.Embeddings.EnqueuePlace(context.Background(), placeID))
	}
	_, err = seeddata.NewImporter(app.DB, afterCommit).Import(context.Background(), one)
	require.NoError(t, err)
	fake.failEmbeddings.Store(true)

	for attempt := 1; attempt <= 3; attempt++ {
		err = app.EmbeddingJobs.Step(context.Background())
		require.Error(t, err, "attempt %d", attempt)
		assert.ErrorContains(t, err, "embeddings")
		pending, pendingErr := app.EmbeddingRedis.Pending(context.Background())
		require.NoError(t, pendingErr)
		if attempt < 3 {
			assert.Equal(t, int64(1), pending)
		} else {
			assert.Zero(t, pending)
		}
	}
	assert.Equal(t, int64(1), app.Redis.LLen(context.Background(), app.config.Embedding.Queue.DeadName).Val())
	dead := app.Redis.LIndex(context.Background(), app.config.Embedding.Queue.DeadName, 0).Val()
	assert.Contains(t, dead, `"attempts":3`)
	assert.Contains(t, dead, `"last_error"`)
	assert.Contains(t, dead, "embedding unavailable")
	assert.NotContains(t, dead, "password")
	assert.NotContains(t, dead, "secret")
}

func TestEmbeddingModelChangeReembedsStaleRows(t *testing.T) {
	fake := newFakeEmbeddingServices(t)
	app := newTestApp(t, useFakeEmbeddingServices(fake))
	seedTerms(t, app, testTermsVersion)
	member := seedRequestUser(t, app, "embedding-model", "Model")
	putPreferences(t, app, member.token, map[string]any{"free_text": "Sở thích cần tính lại"})
	drainEmbeddings(t, app)
	before, _ := fake.counts()

	changed := app.config
	changed.Embedding.Model = "test-bge-v2"
	jobs, _ := appcompose.NewEmbeddingJobs(changed, app.DB, app.Redis)
	require.NoError(t, jobs.Backfill(context.Background()))

	var model string
	require.NoError(t, app.DB.Raw("SELECT embedding_model FROM preference_profiles WHERE user_id = ?", member.id).Scan(&model).Error)
	assert.Equal(t, "test-bge-v2", model)
	after, _ := fake.counts()
	assert.Equal(t, before+1, after)
	fake.mu.Lock()
	assert.Equal(t, "test-bge-v2", fake.models[len(fake.models)-1])
	fake.mu.Unlock()
}

func TestBackfillEmbeddingsCoversEverySeedPlace(t *testing.T) {
	fake := newFakeEmbeddingServices(t)
	app := newTestApp(t, useFakeEmbeddingServices(fake))
	state, err := seeddata.Read("../../../seed/hoankiem/pilot_hoankiem_n60_d2_p4.json", 1000)
	require.NoError(t, err)
	require.Len(t, state.Places, 61)
	_, err = seeddata.NewImporter(app.DB).Import(context.Background(), state)
	require.NoError(t, err)

	require.NoError(t, app.EmbeddingJobs.Backfill(context.Background()))
	var total, embedded, currentModel int64
	require.NoError(t, app.DB.Raw(`SELECT count(*),
		count(*) FILTER (WHERE embedding IS NOT NULL),
		count(*) FILTER (WHERE embedding_model = 'test-bge-v1') FROM places`).
		Row().Scan(&total, &embedded, &currentModel))
	assert.Equal(t, int64(61), total)
	assert.Equal(t, total, embedded)
	assert.Equal(t, total, currentModel)
	pending, err := app.EmbeddingRedis.Pending(context.Background())
	require.NoError(t, err)
	assert.Zero(t, pending)
	calls, interpretations := fake.counts()
	assert.Equal(t, 61, calls)
	assert.Zero(t, interpretations)
}

func assertEmbeddingDimension(t *testing.T, app *testApp, table, where string, args ...any) {
	t.Helper()
	query := fmt.Sprintf("SELECT vector_dims(embedding) FROM %s WHERE %s", table, where)
	var dimensions int
	require.NoError(t, app.DB.Raw(query, args...).Scan(&dimensions).Error)
	assert.Equal(t, 1024, dimensions)
}
