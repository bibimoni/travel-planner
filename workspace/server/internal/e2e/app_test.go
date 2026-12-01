package e2e

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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

type testApp struct {
	Handler       http.Handler
	DB            *gorm.DB
	Redis         *redis.Client
	Mailer        *platform.MemoryMailer
	Objects       *platform.MemoryObjectStore
	EmailQueue    service.EmailQueue
	Notifications service.NotificationService
	Auth          usecase.AuthUsecase
}

func newTestApp(t *testing.T, adjust ...func(*config.Config)) *testApp {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	redisURL := os.Getenv("TEST_REDIS_URL")
	if dsn == "" || redisURL == "" {
		t.Skip("TEST_DATABASE_URL and TEST_REDIS_URL must be set")
	}
	redisOptions, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	if redisOptions.DB == 0 {
		t.Fatal("refusing to use Redis database 0 for tests: database 0 may contain development data; use database 15 in TEST_REDIS_URL")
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
	configPath := "../../../../config/api/config.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = "/config/api/config.yaml"
	}
	cfg, err := config.Load(configPath, "missing.env")
	require.NoError(t, err)
	cfg.Database.URL = isolatedDSN
	cfg.Redis.URL = redisURL
	for _, change := range adjust {
		change(&cfg)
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

	db, err := database.NewPostgres(ctx, isolatedDSN, cfg.Database.SlowQueryThreshold)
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
	application, err := app.New(cfg, db, redisClient, app.Options{Mailer: mailer, ObjectStore: objectStore})
	require.NoError(t, err)
	t.Cleanup(application.Auth.Close)
	return &testApp{
		Handler:       application.Handler,
		DB:            db,
		Redis:         redisClient,
		Mailer:        mailer,
		Objects:       objectStore,
		EmailQueue:    application.EmailQueue,
		Notifications: application.Notifications,
		Auth:          application.Auth,
	}
}

func TestAppRejectsRedisDatabaseZero(t *testing.T) {
	const helper = "HARMOTREK_E2E_REDIS_DB_ZERO_HELPER"
	if os.Getenv(helper) == "1" {
		t.Setenv("TEST_DATABASE_URL", "postgres://127.0.0.1:1/harmotrek")
		t.Setenv("TEST_REDIS_URL", "redis://127.0.0.1:1/0")
		newTestApp(t)
		return
	}
	command := exec.Command(os.Args[0], "-test.run=^TestAppRejectsRedisDatabaseZero$")
	command.Env = append(os.Environ(), helper+"=1")
	output, err := command.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(output), "refusing to use Redis database 0 for tests")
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
