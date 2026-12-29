package e2e

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	migrate "github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// testClaimWait is the shortest claim long-poll a test may ask for: Redis refuses less.
const testClaimWait = time.Second

type testApp struct {
	Handler       http.Handler
	DB            *gorm.DB
	Redis         *redis.Client
	Mailer        *platform.MemoryMailer
	Objects       *platform.MemoryObjectStore
	Matrix        *service.MatrixStub
	EmailQueue    service.EmailQueue
	Notifications service.NotificationService
	Sessions      service.SessionService
	Auth          usecase.AuthUsecase
	Requests      service.SystemRequestService
	// SolveQueue is the worker's side of the solver queue, so a fake worker can consume the
	// real Redis lists; Plans and SolveCollector are Gin's side.
	SolveQueue       service.SolveQueue
	SolveQueueConfig platform.SolveQueueConfig
	SolveCollector   platform.SolveCollector
	Plans            service.PlanService
	PlanCollector    *usecase.PlanCollector
	TripStarter      *usecase.TripStarter
	TripWatcher      *usecase.TripWatcher
	Embeddings       *recordingEmbeddingQueue
	EmbeddingJobs    service.EmbeddingService
	EmbeddingRedis   service.EmbeddingJobQueue
	collectorCancel  context.CancelFunc
	collectorDone    chan struct{}
	// TokenSecret and TokenTTL sign run tokens exactly as the app does, so a test can
	// forge the tokens a run must refuse.
	TokenSecret string
	TokenTTL    time.Duration
	// ServiceToken is the secret the Harness claims runs with.
	ServiceToken string
	// dsn and redisURL let a second replica join this app's database and Redis.
	dsn      string
	redisURL string
	config   config.Config
	// ctx lives as long as the test: background work that polls Gin carries it, so it
	// stops before the database and Redis the test created are closed.
	ctx context.Context
	// lastSenderID is the person a forged token names as the run's sender.
	lastSenderID     string
	authWorkerCancel context.CancelFunc
	authWorkerDone   chan error
	// now is the time the use cases of a running chuyến đi see; zero means the real time.
	now time.Time
}

// stopPlanCollector stops the app's collector so a test can act as the only replica. The
// test must call resumePlanCollector itself; each test owns its own app, so a stopped
// collector is only a problem if that test needed it again.
func (a *testApp) stopPlanCollector(t *testing.T) {
	t.Helper()
	a.closePlanCollector()
}

// resumePlanCollector starts the app's collector again after stopPlanCollector.
func (a *testApp) resumePlanCollector(t *testing.T) {
	t.Helper()
	if a.collectorCancel != nil {
		return
	}
	a.startPlanCollector(t)
}

// startPlanCollector runs the result collector, which main starts for every replica.
func (a *testApp) startPlanCollector(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	a.collectorCancel, a.collectorDone = cancel, done
	go func() {
		defer close(done)
		// Most passes end with the error a closing app gets; only a real failure is logged.
		for ctx.Err() == nil {
			if err := a.PlanCollector.Step(ctx); err != nil && ctx.Err() == nil {
				logger.Get(ctx).Error().Err(err).Msg("plan collector step")
			} else {
				a.PlanCollector.Wait(ctx)
			}
		}
	}()
	// Stopped by the app's own close, not by a per-start cleanup: cleanups run last-in
	// first-out, and this one is registered after Redis, so leaving it here would stop the
	// collector only after its Redis connection was closed under a blocking take.
}

// closePlanCollector stops the collector before the test's Redis is closed.
func (a *testApp) closePlanCollector() {
	if a.collectorCancel == nil {
		return
	}
	a.collectorCancel()
	<-a.collectorDone
	a.collectorCancel = nil
}

func (a *testApp) startAuthWorker(t *testing.T) {
	t.Helper()
	if a.authWorkerCancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	a.authWorkerCancel, a.authWorkerDone = cancel, done
	go func() { done <- a.Auth.RunPasswordResetWorker(ctx) }()
}

func (a *testApp) stopAuthWorker(t *testing.T) {
	t.Helper()
	if a.authWorkerCancel == nil {
		return
	}
	a.authWorkerCancel()
	a.authWorkerCancel = nil
	select {
	case err := <-a.authWorkerDone:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("password reset worker did not stop")
	}
	a.authWorkerDone = nil
}

func newTestApp(t *testing.T, adjust ...func(*config.Config)) *testApp {
	t.Helper()
	return newTestAppWithMatrix(t, nil, adjust...)
}

func newTestAppWithMatrix(t *testing.T, matrix service.MatrixService, adjust ...func(*config.Config)) *testApp {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	redisURL := os.Getenv("TEST_REDIS_URL")
	if dsn == "" || redisURL == "" {
		t.Skip("TEST_DATABASE_URL and TEST_REDIS_URL must be set")
	}
	redisOptions, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	if redisOptions.DB != 15 {
		t.Fatalf("refusing to use Redis database %d for tests: TEST_REDIS_URL must use disposable database 15 exactly", redisOptions.DB)
	}
	ctx := context.Background()
	schema := "e2e_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	require.NoError(t, err)
	require.NoError(t, admin.Close(ctx))
	t.Cleanup(func() {
		admin, err := pgx.Connect(context.Background(), dsn)
		require.NoError(t, err)
		_, err = admin.Exec(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		require.NoError(t, err)
		require.NoError(t, admin.Close(context.Background()))
	})

	isolatedDSN := withSearchPath(t, dsn, schema+",public")
	t.Setenv("HARMOTREK_DATABASE__URL", isolatedDSN)
	t.Setenv("HARMOTREK_AUTH__ACCESS_TOKEN_SECRET", "e2e-access-token-secret")
	t.Setenv("HARMOTREK_AGENT__RUN_TOKEN_SECRET", "e2e-run-token-secret")
	t.Setenv("HARMOTREK_HARNESS__SERVICE_TOKEN", "e2e-harness-service-token")
	// The money unit is the worker's own, so the test app reads the shipped worker config.
	if workerConfig, err := filepath.Abs("../../../config/worker/config.yaml"); err == nil {
		t.Setenv("HARMOTREK_PLANS__WORKER_CONFIG_PATH", workerConfig)
	}
	configPath := "../../../config/api/config.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = "/config/api/config.yaml"
	}
	cfg, err := config.Load(configPath, "missing.env")
	require.NoError(t, err)
	cfg.Database.URL = isolatedDSN
	cfg.Redis.URL = redisURL
	// Production minimum for a blocking pop is one second; test timings must respect it.
	cfg.Harness.ClaimWait = testClaimWait
	cfg.Harness.ClaimTimeout = 3 * time.Second
	cfg.Harness.LivenessTTL = time.Minute
	cfg.Harness.QueueLease = time.Minute
	// Tests which intentionally leave a retry unanswered must not wait the production deadline.
	cfg.Harness.Timeout = 5 * time.Second
	// No test reaches a real source; one that needs an answer starts its own server.
	cfg.Live.Traffic.BaseURL, cfg.Live.Weather.BaseURL = "http://127.0.0.1:1", "http://127.0.0.1:1"
	cfg.Live.Traffic.APIKey = ""
	for _, change := range adjust {
		change(&cfg)
	}
	if harnessConfig, err := filepath.Abs("../../../config/harness"); err == nil {
		cfg.Agent.Context.SystemPromptPath = filepath.Join(harnessConfig, "SYSTEM.md")
		cfg.Agent.Context.ModelsPath = filepath.Join(harnessConfig, "models.json")
		cfg.Harness.ConfigPath = filepath.Join(harnessConfig, "config.yaml")
	}

	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	migration, err := migrate.New((&url.URL{Scheme: "file", Path: migrations}).String(), isolatedDSN)
	require.NoError(t, err)
	upErr := migration.Up()
	sourceErr, driverErr := migration.Close()
	if upErr != nil && !errors.Is(upErr, migrate.ErrNoChange) {
		require.NoError(t, upErr)
	}
	require.NoError(t, errors.Join(sourceErr, driverErr))

	db, err := database.NewPostgres(ctx, isolatedDSN, cfg.Database.SlowQueryThreshold, database.PoolConfig{
		MaxOpenConns: cfg.Database.MaxOpenConns, MaxIdleConns: cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})

	redisClient, err := database.NewRedis(ctx, redisURL)
	require.NoError(t, err)
	require.NoError(t, redisClient.FlushDB(ctx).Err())
	t.Cleanup(func() {
		require.NoError(t, redisClient.FlushDB(context.Background()).Err())
		require.NoError(t, redisClient.Close())
	})

	logger.Init(cfg.Log.Level, cfg.IsDevelopment())

	mailer := platform.NewMemoryMailer()
	objectStore := platform.NewMemoryObjectStore()
	stub := service.NewMatrixStub(cfg.Matrix.ServerName)
	if matrix == nil {
		matrix = stub
	}
	appCtx, closeApp := context.WithCancel(ctx)
	t.Cleanup(closeApp)
	_, embeddingRedis := app.NewEmbeddingJobs(cfg, db, redisClient)
	embeddings := &recordingEmbeddingQueue{delegate: embeddingRedis}
	composed := &testApp{}
	application, err := app.New(cfg, db, redisClient, app.Options{Mailer: mailer, ObjectStore: objectStore,
		EmbeddingQueue: embeddings, Lifetime: appCtx, Matrix: matrix, Clock: func() time.Time {
			if composed.now.IsZero() {
				return time.Now()
			}
			return composed.now
		}})
	require.NoError(t, err)
	t.Cleanup(application.Auth.Close)
	*composed = testApp{
		ctx:              appCtx,
		Handler:          application.Handler,
		DB:               db,
		Redis:            redisClient,
		Mailer:           mailer,
		Objects:          objectStore,
		Matrix:           stub,
		EmailQueue:       application.EmailQueue,
		Notifications:    application.Notifications,
		Sessions:         application.Sessions,
		Auth:             application.Auth,
		Requests:         application.Requests,
		SolveQueue:       application.SolveQueue,
		SolveQueueConfig: application.SolveQueueConfig,
		SolveCollector:   application.SolveCollector,
		Plans:            application.Plans,
		PlanCollector:    application.PlanCollector,
		TripStarter:      application.TripStarter,
		TripWatcher:      application.TripWatcher,
		Embeddings:       embeddings,
		EmbeddingJobs:    application.EmbeddingJobs,
		EmbeddingRedis:   application.EmbeddingQueue,
		TokenSecret:      cfg.Agent.RunTokenSecret,
		TokenTTL:         cfg.Agent.RunTokenTTL,
		ServiceToken:     cfg.Harness.ServiceToken,
		dsn:              isolatedDSN,
		redisURL:         redisURL,
		config:           cfg,
	}
	composed.startPlanCollector(t)
	// Registered after the collector started, so it runs before the app's Redis cleanup.
	t.Cleanup(composed.closePlanCollector)
	composed.startAuthWorker(t)
	t.Cleanup(func() { composed.stopAuthWorker(t) })
	return composed
}

func TestAppRejectsNonDisposableRedisDatabases(t *testing.T) {
	for _, database := range []int{0, 1, 14} {
		t.Run(fmt.Sprint(database), func(t *testing.T) {
			const helper = "HARMOTREK_E2E_REDIS_DB_GUARD_HELPER"
			if os.Getenv(helper) == "1" {
				t.Setenv("TEST_DATABASE_URL", "postgres://127.0.0.1:1/harmotrek")
				t.Setenv("TEST_REDIS_URL", fmt.Sprintf("redis://127.0.0.1:1/%d", database))
				newTestApp(t)
				return
			}
			command := exec.Command(os.Args[0], "-test.run=^TestAppRejectsNonDisposableRedisDatabases$/"+fmt.Sprint(database)+"$")
			command.Env = append(os.Environ(), helper+"=1")
			output, err := command.CombinedOutput()
			require.Error(t, err)
			require.Contains(t, string(output), fmt.Sprintf("refusing to use Redis database %d for tests", database))
		})
	}
}

func withSearchPath(t *testing.T, rawDSN, searchPath string) string {
	t.Helper()
	parsed, err := url.Parse(rawDSN)
	require.NoError(t, err)
	query := parsed.Query()
	query.Set("search_path", searchPath)
	parsed.RawQuery = query.Encode()
	require.NotEmpty(t, parsed.Host, "database URL must use postgres:// or postgresql://")
	return parsed.String()
}
