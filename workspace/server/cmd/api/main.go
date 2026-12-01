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
	"net/http"
	"os"
	"os/signal"
	"syscall"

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

// @title		HarmoTrek API
// @version	1.0
// @BasePath	/
func main() {
	configPath := flag.String("config", "/config/api/config.yaml", "path to the YAML config file")
	envPath := flag.String("env", ".env", "path to the .env file with secrets (optional)")
	flag.Parse()

	cfg, err := config.Load(*configPath, *envPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
	logger.Init(cfg.Log.Level, cfg.IsDevelopment())
	log := logger.Get(context.Background())
	if !cfg.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewPostgres(ctx, cfg.Database.URL, cfg.Database.SlowQueryThreshold)
	if err != nil {
		log.Fatal().Err(err).Msg("connect database")
	}
	redisClient, err := database.NewRedis(ctx, cfg.Redis.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("connect redis")
	}
	defer redisClient.Close()
	application, err := app.New(cfg, db, redisClient, app.Options{Docs: swaggerDocs(cfg)})
	if err != nil {
		log.Fatal().Err(err).Msg("compose application")
	}
	defer application.Auth.Close()
	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      application.Handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() { workerDone <- application.Notifications.RunEmailWorker(workerCtx) }()

	errc := make(chan error, 1)
	go func() {
		log.Info().Str("addr", cfg.Addr()).Str("env", cfg.Environment).Msg("HarmoTrek API listening")
		errc <- srv.ListenAndServe()
	}()

	workerRunning := true
	var runtimeErr error
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			runtimeErr = err
		}
	case <-ctx.Done():
		log.Info().Msg("shutting down")
	case err := <-workerDone:
		workerRunning = false
		if err == nil {
			err = errors.New("notification email worker stopped unexpectedly")
		}
		runtimeErr = err
	}
	stopWorker()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
	if workerRunning {
		select {
		case err := <-workerDone:
			if err != nil {
				log.Error().Err(err).Msg("notification email worker failed during shutdown")
			}
		case <-shutdownCtx.Done():
			log.Error().Msg("notification email worker did not stop before shutdown deadline")
		}
	}
	if runtimeErr != nil {
		log.Fatal().Err(runtimeErr).Msg("application runtime failure")
	}
}

func swaggerDocs(cfg config.Config) router.Docs {
	if !cfg.IsDevelopment() {
		return nil
	}
	return router.Docs(ginSwagger.WrapHandler(swaggerFiles.Handler))
}
