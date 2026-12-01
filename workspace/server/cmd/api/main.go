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
	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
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
	redisClient, err := database.NewRedis(ctx, cfg.Redis.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("connect redis")
	}
	defer redisClient.Close()
	objectStore, err := platform.NewS3ObjectStore(cfg.Storage.Endpoint, cfg.Storage.AccessKey, cfg.Storage.SecretKey, cfg.Storage.Bucket)
	if err != nil {
		log.Fatal().Err(err).Msg("create object store")
	}
	mailer := platform.NewSMTPMailer(platform.SMTPConfig{
		Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, From: cfg.SMTP.From,
		Username: cfg.SMTP.Username, Password: cfg.SMTP.Password,
	})
	codeStore := platform.NewRedisCodeStore(redisClient)
	rateLimiter := platform.NewRedisRateLimiter(redisClient)

	// repository → service → usecase → controller
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewLoginSessionRepository(db)
	userSvc := service.NewUserService(userRepo, objectStore)
	authSvc := service.NewAuthService(service.AuthConfig{
		RegistrationCodeTTL: cfg.Auth.RegistrationCodeTTL, AccessTokenTTL: cfg.Auth.AccessTokenTTL,
		AttemptLimit: cfg.Auth.AttemptLimit, AccessTokenSecret: cfg.Auth.AccessTokenSecret,
		RegisterRate:       service.RateRule{Count: cfg.RateLimit.Register.Count, Window: cfg.RateLimit.Register.Window},
		RegisterVerifyRate: service.RateRule{Count: cfg.RateLimit.RegisterVerify.Count, Window: cfg.RateLimit.RegisterVerify.Window},
		LoginRate:          service.RateRule{Count: cfg.RateLimit.Login.Count, Window: cfg.RateLimit.Login.Window},
	}, mailer, codeStore, rateLimiter)
	sessionSvc := service.NewSessionService(sessionRepo, service.SessionConfig{RefreshTokenTTL: cfg.Auth.RefreshTokenTTL})
	authUC := usecase.NewAuthUsecase(userSvc, authSvc, sessionSvc)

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
			Authenticate: middleware.Authenticate(authSvc, sessionSvc, userSvc),
		},
		router.Controllers{
			Health: controller.NewHealthController(database.Pinger{DB: db}),
			Auth:   controller.NewAuthController(authUC, !cfg.IsDevelopment()),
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
