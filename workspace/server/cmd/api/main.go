// Command api runs the HarmoTrek Gin API.
//
// main owns process configuration, infrastructure and lifecycle. internal/app
// builds each dependency once and injects it through constructors, bottom-up.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/bibimoni/travel-planner/workspace/server/docs"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/router"
)

// @title						HarmoTrek API
// @version					1.0
// @BasePath					/
//
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Type "Bearer " then the token: access_token for /api/v1, the run token for /api/v1/agent, the Harness tokens for /internal.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "/config/api/config.yaml", "path to the YAML config file")
	envPath := flag.String("env", ".env", "path to the .env file with secrets (optional)")
	flag.Parse()

	cfg, err := config.Load(*configPath, *envPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logger.Init(cfg.Log.Level, cfg.IsDevelopment())
	log := logger.Get(context.Background())
	if !cfg.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	shutdownTracing, err := initTracing(ctx, cfg.Observability)
	if err != nil {
		return fmt.Errorf("init tracing: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = shutdownTracing(shutdownCtx)
	}()
	db, err := database.NewPostgres(ctx, cfg.Database.URL, cfg.Database.SlowQueryThreshold, database.PoolConfig{
		MaxOpenConns: cfg.Database.MaxOpenConns, MaxIdleConns: cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("access database connection pool: %w", err)
	}
	defer sqlDB.Close()
	redisClient, err := database.NewRedis(ctx, cfg.Redis.URL)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer redisClient.Close()
	application, err := app.New(cfg, db, redisClient, app.Options{Docs: swaggerDocs(cfg), Lifetime: ctx})
	if err != nil {
		return fmt.Errorf("compose application: %w", err)
	}
	defer application.Auth.Close()

	srv := newHTTPServer(cfg, application.Handler, ctx)
	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan error, 5)
	go func() { workerDone <- application.Notifications.RunEmailWorker(workerCtx) }()
	go func() { workerDone <- application.Sessions.RunCleanup(workerCtx) }()
	go func() { workerDone <- application.Auth.RunPasswordResetWorker(workerCtx) }()
	workersRunning := 3
	if cfg.Embedding.WorkerEnabled {
		go func() { workerDone <- application.EmbeddingJobs.Run(workerCtx) }()
		workersRunning++
	}
	// Every api replica collects solver results, starts due trips and watches the running ones; these loops log their own
	// failures and only end with the process, so they never count as a worker that stopped.
	go func() { _ = application.PlanCollector.Run(workerCtx) }()
	go func() { _ = application.TripStarter.Run(workerCtx) }()
	go func() { _ = application.TripWatcher.Run(workerCtx) }()
	errc := make(chan error, 1)
	go func() {
		log.Info().Str("addr", cfg.Addr()).Str("env", cfg.Environment).Msg("HarmoTrek API listening")
		errc <- srv.ListenAndServe()
	}()

	var runtimeErr error
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			runtimeErr = err
		}
	case <-ctx.Done():
		log.Info().Msg("shutting down")
	case err := <-workerDone:
		workersRunning--
		if err == nil {
			err = errors.New("background worker stopped unexpectedly")
		}
		runtimeErr = err
	}
	stop()
	stopWorker()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		runtimeErr = errors.Join(runtimeErr, fmt.Errorf("graceful shutdown: %w", err))
	}
	for workersRunning > 0 {
		select {
		case err := <-workerDone:
			workersRunning--
			if err != nil {
				runtimeErr = errors.Join(runtimeErr, fmt.Errorf("stop background worker: %w", err))
			}
		case <-shutdownCtx.Done():
			return errors.Join(runtimeErr, errors.New("background workers did not stop before shutdown deadline"))
		}
	}
	return runtimeErr
}

func newHTTPServer(cfg config.Config, handler http.Handler, base context.Context) *http.Server {
	return &http.Server{
		Addr: cfg.Addr(), Handler: handler, ReadTimeout: cfg.Server.ReadTimeout, WriteTimeout: cfg.Server.WriteTimeout,
		BaseContext: func(net.Listener) context.Context { return base },
	}
}

func swaggerDocs(cfg config.Config) router.Docs {
	if !cfg.IsDevelopment() {
		return nil
	}
	return router.Docs(ginSwagger.WrapHandler(swaggerFiles.Handler))
}
