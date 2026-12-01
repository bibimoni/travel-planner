// Command api runs the HarmoTrek Gin API.
//
// main is the composition root, the only place that knows every concrete type.
// It builds each dependency once and injects it through constructors, bottom-up:
//
//	config, logger, database
//	repository → service → usecase → controller → router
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

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/controller"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/middleware"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/router"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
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

	db, err := database.NewPostgres(ctx, cfg.Database.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("connect database")
	}

	// repository → service → usecase → controller
	tripRepo := repository.NewTripRepository(db)
	tripSvc := service.NewTripService(tripRepo)
	chatSvc := service.NewMatrixStub(cfg.Matrix.ServerName)
	tripUC := usecase.NewTripUsecase(tripSvc, chatSvc)

	handler := router.New(
		router.Middlewares{
			RequestLogger: middleware.RequestLogger(),
			CORS: middleware.CORS(middleware.CORSPolicy{
				AllowAnyOrigin: cfg.IsDevelopment(),
				AllowedOrigins: cfg.CORS.AllowedOrigins,
			}),
		},
		router.Controllers{
			Health: controller.NewHealthController(database.Pinger{DB: db}),
			Trip:   controller.NewTripController(tripUC),
		},
		swaggerDocs(cfg),
	)
	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	errc := make(chan error, 1)
	go func() {
		log.Info().Str("addr", cfg.Addr()).Str("env", cfg.Environment).Msg("HarmoTrek API listening")
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("server failed")
		}
	case <-ctx.Done():
		log.Info().Msg("shutting down")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
}

func swaggerDocs(cfg config.Config) router.Docs {
	if !cfg.IsDevelopment() {
		return nil
	}
	return router.Docs(ginSwagger.WrapHandler(swaggerFiles.Handler))
}
