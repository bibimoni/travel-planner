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
	userSvc := service.NewUserService(userRepo, objectStore, cfg.Storage.PublicBasePath)
	authSvc := service.NewAuthService(service.AuthConfig{
		RegistrationCodeTTL: cfg.Auth.RegistrationCodeTTL, ResetCodeTTL: cfg.Auth.ResetCodeTTL,
		AccessTokenTTL: cfg.Auth.AccessTokenTTL, AttemptLimit: cfg.Auth.AttemptLimit,
		AccessTokenSecret:  cfg.Auth.AccessTokenSecret,
		RegisterRate:       service.RateRule{Count: cfg.RateLimit.Register.Count, Window: cfg.RateLimit.Register.Window},
		RegisterVerifyRate: service.RateRule{Count: cfg.RateLimit.RegisterVerify.Count, Window: cfg.RateLimit.RegisterVerify.Window},
		LoginRate:          service.RateRule{Count: cfg.RateLimit.Login.Count, Window: cfg.RateLimit.Login.Window},
		ForgotRate:         service.RateRule{Count: cfg.RateLimit.Forgot.Count, Window: cfg.RateLimit.Forgot.Window},
		ResetRate:          service.RateRule{Count: cfg.RateLimit.Reset.Count, Window: cfg.RateLimit.Reset.Window},
	}, mailer, codeStore, rateLimiter)
	sessionSvc := service.NewSessionService(sessionRepo, service.SessionConfig{RefreshTokenTTL: cfg.Auth.RefreshTokenTTL})
	authUC := usecase.NewAuthUsecase(userSvc, authSvc, sessionSvc)
	defer authUC.Close()
	userUC := usecase.NewUserUsecase(userSvc)

	tripRepo := repository.NewTripRepository(db)
	tripSvc := service.NewTripService(tripRepo)
	chatSvc := service.NewMatrixStub(cfg.Matrix.ServerName)
	tripUC := usecase.NewTripUsecase(tripSvc, chatSvc)

	notificationRepo := repository.NewNotificationRepository(db)
	notificationSvc := service.NewNotificationService(notificationRepo,
		platform.NewRedisPublisher(redisClient), platform.NewRedisSubscriber(redisClient),
		platform.NewRedisEmailQueue(redisClient), mailer, service.NotificationConfig{
			BatchSize: cfg.Notifications.BatchSize, EmailBatchSize: cfg.Notifications.Email.BatchSize,
			EmailRatePerSec: cfg.Notifications.Email.RatePerSec,
		})
	notificationUC := usecase.NewNotificationUsecase(notificationSvc)
	friendRepo := repository.NewFriendRepository(db)
	friendSvc := service.NewFriendService(friendRepo)
	friendUC := usecase.NewFriendUsecase(friendSvc, userSvc, notificationSvc)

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
			Health:        controller.NewHealthController(database.Pinger{DB: db}),
			Auth:          controller.NewAuthController(authUC, !cfg.IsDevelopment()),
			User:          controller.NewUserController(userUC, cfg.Storage.AvatarMaxBytes),
			Friends:       controller.NewFriendController(friendUC),
			Trip:          controller.NewTripController(tripUC),
			Notifications: controller.NewNotificationController(notificationUC, sessionSvc, userSvc, cfg.Notifications.HeartbeatInterval),
		},
		swaggerDocs(cfg),
	)
	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() { workerDone <- notificationSvc.RunEmailWorker(workerCtx) }()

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
