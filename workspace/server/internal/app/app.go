// Package app composes the API dependency graph for production and the e2e test app.
package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/controller"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/middleware"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/router"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// Options supplies platform fakes and the optional development documentation handler.
type Options struct {
	Mailer         service.Mailer
	ObjectStore    service.ObjectStore
	EmbeddingQueue service.EmbeddingQueue
	Matrix         service.MatrixService
	Docs           router.Docs
	// Lifetime bounds work that outlives one request (run deadlines); nil means the
	// background steps live as long as the process.
	Lifetime context.Context
	// Clock tells the use cases of a running chuyến đi what time it is; nil means the real time.
	Clock func() time.Time
}

// Application exposes only the composed handler and handles needed by its caller.
type Application struct {
	Handler       http.Handler
	Auth          usecase.AuthUsecase
	Notifications service.NotificationService
	Sessions      service.SessionService
	EmailQueue    service.EmailQueue
	Requests      service.SystemRequestService
	Plans         service.PlanService
	// SolveQueue and SolveCollector are the worker's side and Gin's collecting side of the
	// same Redis lists; the e2e fake worker uses them.
	SolveQueue       service.SolveQueue
	SolveQueueConfig platform.SolveQueueConfig
	SolveCollector   platform.SolveCollector
	PlanCollector    *usecase.PlanCollector
	TripStarter      *usecase.TripStarter
	TripWatcher      *usecase.TripWatcher
	EmbeddingJobs    service.EmbeddingService
	EmbeddingQueue   service.EmbeddingJobQueue
}

func New(cfg config.Config, db *gorm.DB, redisClient *redis.Client, options Options) (*Application, error) {
	if err := cfg.LoadAgentContext(); err != nil {
		return nil, err
	}
	mailer := options.Mailer
	if mailer == nil {
		mailer = platform.NewSMTPMailer(platform.SMTPConfig{
			Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, From: cfg.SMTP.From,
			DialTimeout: cfg.SMTP.DialTimeout, IOTimeout: cfg.SMTP.IOTimeout,
			Username: cfg.SMTP.Username, Password: cfg.SMTP.Password,
		})
	}
	objectStore := options.ObjectStore
	if objectStore == nil {
		var err error
		objectStore, err = platform.NewS3ObjectStore(platform.S3Config{
			Endpoint: cfg.Storage.Endpoint, AccessKey: cfg.Storage.AccessKey, SecretKey: cfg.Storage.SecretKey,
			Bucket: cfg.Storage.Bucket, StartupTimeout: cfg.Storage.StartupTimeout, RetryInterval: cfg.Storage.RetryInterval,
		})
		if err != nil {
			return nil, fmt.Errorf("create object store: %w", err)
		}
	}

	embeddingJobs, redisEmbeddingQueue := NewEmbeddingJobs(cfg, db, redisClient)
	embeddingQueue := options.EmbeddingQueue
	if embeddingQueue == nil {
		embeddingQueue = redisEmbeddingQueue
	}

	codeStore := platform.NewRedisCodeStore(redisClient)
	rateLimiter := platform.NewRedisRateLimiter(redisClient)
	userRepo := repository.NewUserRepository(db, cfg.Users.SearchResultLimit)
	sessionRepo := repository.NewLoginSessionRepository(db)
	userSvc := service.NewUserService(userRepo, objectStore, cfg.Storage.PublicBasePath, service.AvatarConfig{
		OutputSide: cfg.Storage.AvatarOutputSide, MaxAxis: cfg.Storage.AvatarMaxAxis, MaxPixels: cfg.Storage.AvatarMaxPixels,
		MaxConcurrentDecodes: cfg.Storage.AvatarMaxConcurrentDecodes,
	})
	rateRule := func(rule config.RateLimitRule) service.RateRule {
		return service.RateRule{Count: rule.Count, Window: rule.Window}
	}
	authSvc := service.NewAuthService(service.AuthConfig{
		RegistrationCodeTTL: cfg.Auth.RegistrationCodeTTL, ResetCodeTTL: cfg.Auth.ResetCodeTTL,
		AccessTokenTTL: cfg.Auth.AccessTokenTTL, AttemptLimit: cfg.Auth.AttemptLimit,
		AccessTokenSecret:  cfg.Auth.AccessTokenSecret,
		RegisterRate:       rateRule(cfg.RateLimit.Register),
		RegisterVerifyRate: rateRule(cfg.RateLimit.RegisterVerify),
		LoginRate: service.LoginRateRule{Count: cfg.RateLimit.Login.Count,
			EmailCount: cfg.RateLimit.Login.EmailCount, Window: cfg.RateLimit.Login.Window},
		ForgotRate: rateRule(cfg.RateLimit.Forgot),
		ResetRate:  rateRule(cfg.RateLimit.Reset),
	}, mailer, codeStore, rateLimiter)
	sessionSvc := service.NewSessionService(sessionRepo, service.SessionConfig{
		RefreshTokenTTL: cfg.Auth.RefreshTokenTTL, RefreshReuseGraceWindow: cfg.Auth.RefreshReuseGraceWindow,
		CleanupInterval: cfg.Auth.SessionCleanupInterval, HistoryRetention: cfg.Auth.SessionHistoryRetention,
	})
	passwordResetQueue := platform.NewRedisPasswordResetQueue(redisClient,
		cfg.Auth.PasswordResetQueue.Capacity, cfg.Auth.PasswordResetQueue.MaxAttempts, cfg.Auth.PasswordResetQueue.VisibilityTimeout)
	chatSvc := options.Matrix
	if chatSvc == nil {
		chatSvc = NewMatrix(cfg)
	}
	authUC := usecase.NewAuthUsecase(userSvc, authSvc, sessionSvc, passwordResetQueue, chatSvc, cfg.Auth.PasswordResetQueue.PollInterval)
	profileRepo := repository.NewPreferenceProfileRepository(db)
	preferenceSvc := service.NewPreferenceService(profileRepo, embeddingQueue)
	userUC := usecase.NewUserUsecase(userSvc, preferenceSvc, chatSvc)

	coverSvc := service.NewCoverService(objectStore, cfg.Storage.PublicBasePath, service.AvatarConfig{
		OutputSide: cfg.Storage.CoverOutputSide, MaxAxis: cfg.Storage.AvatarMaxAxis, MaxPixels: cfg.Storage.AvatarMaxPixels,
		MaxConcurrentDecodes: cfg.Storage.AvatarMaxConcurrentDecodes,
	})
	tripRepo := repository.NewTripRepository(db)
	tripSvc := service.NewTripService(tripRepo)
	memberRepo := repository.NewMemberRepository(db)
	memberSvc := service.NewMemberService(memberRepo, tripRepo)
	matrixUC := usecase.NewMatrixUsecase(chatSvc, tripSvc, userSvc, memberSvc, cfg.Matrix.RequestTimeout)
	inviteSvc := service.NewInviteService(repository.NewInviteRepository(db), service.InviteConfig{
		DirectTTL: cfg.Invites.DirectTTL, LinkTTL: cfg.Invites.LinkTTL, MaxTTL: cfg.Invites.MaxTTL,
		MaxMembers: cfg.Groups.MaxMembers,
	})

	requestRepo := repository.NewSystemRequestRepository(db)
	requestSvc := service.NewSystemRequestService(requestRepo)
	eventJournal := platform.NewRedisEventJournal(redisClient, cfg.Agent.RunTokenTTL)
	harnessSvc := service.NewHarnessService(
		platform.NewRedisRunQueue(redisClient, cfg.Harness.QueueLease),
		platform.NewRedisFanout(redisClient),
		service.HarnessConfig{
			ClaimWait: cfg.Harness.ClaimWait, ClaimTimeout: cfg.Harness.ClaimTimeout,
			LivenessTTL: cfg.Harness.LivenessTTL, PollInterval: cfg.Harness.PollInterval,
			Timeout: cfg.Harness.Timeout, StreamBuffer: cfg.Harness.StreamBuffer,
		})
	runTokenSvc := service.NewRunTokenService(service.RunTokenConfig{
		Secret: cfg.Agent.RunTokenSecret, TTL: cfg.Agent.RunTokenTTL,
	}, requestSvc)
	lifetime := options.Lifetime
	if lifetime == nil {
		lifetime = context.Background()
	}
	faqSvc := service.NewFAQService(cfg.Requests.FAQPath)

	planRepo := repository.NewPlanRepository(db)
	placeRepo := repository.NewPlaceRepository(db)
	roadSvc := NewRoads(cfg, db)
	builderDefaults := instanceDefaults(cfg)
	placeSvc := service.NewPlaceService(placeRepo, roadSvc, newEmbedder(cfg), service.PlaceSearchConfig{
		ResultLimit: cfg.Places.Search.ResultLimit, QueryMaxLength: cfg.Places.Search.QueryMaxLength, EmbeddingModel: cfg.Embedding.Model,
		EmbeddingTimeout: cfg.Places.Search.EmbeddingTimeout, Travel: builderDefaults,
	})
	preferenceRepo := repository.NewPreferenceRepository(db)
	preferenceScoreRepo := repository.NewPreferenceScoreRepository(db)
	requirementRepo := repository.NewRequirementRepository(db)
	planParameterSvc := service.NewPlanParameterService(memberRepo, requirementRepo, profileRepo, placeRepo,
		preferenceScoreRepo, cfg.Embedding.Model, builderDefaults.Conditions, builderDefaults.PlaceTagRules, builderDefaults.Ways)
	fareSvc := service.NewFareService(repository.NewFareRepository(db), placeRepo, rateLimiter, fareConfig(cfg, builderDefaults))
	solveQueue := platform.NewRedisSolveQueue(redisClient, solveQueueConfig(cfg))
	planSvc := service.NewPlanService(planRepo, requestRepo, placeRepo, preferenceRepo, preferenceScoreRepo, tripRepo, roadSvc, fareSvc, solveQueue,
		service.PlanConfig{
			Defaults: builderDefaults, EmbeddingModel: cfg.Embedding.Model, SuggestTimeout: cfg.Plans.SuggestTimeout,
			PollInterval: cfg.Plans.Queue.PollInterval, HistoryRuns: cfg.Plans.HistoryRuns,
		})
	outlineSvc := service.NewOutlineService(repository.NewOutlineRepository(db), placeRepo, builderDefaults)
	requestUC := usecase.NewSystemRequestUsecase(requestSvc, tripSvc, memberSvc, planSvc, placeSvc, outlineSvc, harnessSvc, eventJournal, runTokenSvc,
		usecase.SystemRequestConfig{
			ToolNames: cfg.Requests.Tools, DefaultPage: cfg.Requests.DefaultPageSize,
			MaxPageSize:  cfg.Requests.MaxPageSize,
			StreamBuffer: cfg.Harness.StreamBuffer, RunTimeout: cfg.Harness.Timeout,
			SystemPrompt: cfg.Agent.Context.SystemPrompt,
			Context: usecase.ContextConfig{
				MaxInputTokens: cfg.Agent.Context.MaxInputTokens, CompactAtTokens: cfg.Agent.Context.CompactAtTokens,
				KeepRecentTokens: cfg.Agent.Context.KeepRecentTokens, SummaryMaxTokens: cfg.Agent.Context.SummaryMaxTokens,
				RawToolResults: cfg.Agent.Context.RawToolResults,
			}, DefaultDestination: cfg.Plans.Defaults.DefaultDestination,
		}, lifetime)
	planCollector := usecase.NewPlanCollector(solveResults{platform.NewRedisSolveCollector(redisClient, solveQueueConfig(cfg))},
		planSvc, usecase.PlanCollectorConfig{
			Batch: cfg.Plans.Queue.CollectBatch, PollInterval: cfg.Plans.Queue.PollInterval,
		})
	requirementUC := usecase.NewRequirementUsecase(tripSvc,
		service.NewRequirementService(requirementRepo, embeddingQueue), preferenceSvc, placeSvc, memberSvc, chatSvc)

	notificationRepo := repository.NewNotificationRepository(db)
	emailQueue := platform.NewRedisEmailQueue(redisClient, cfg.Notifications.Email.MaxAttempts, cfg.Notifications.Email.VisibilityTimeout)
	notificationSvc := service.NewNotificationService(notificationRepo,
		platform.NewRedisPublisher(redisClient), platform.NewRedisSubscriber(redisClient),
		emailQueue, mailer, service.NotificationConfig{
			BatchSize: cfg.Notifications.BatchSize, StreamBufferSize: cfg.Notifications.StreamBufferSize,
			EmailBatchSize:    cfg.Notifications.Email.BatchSize,
			EmailRatePerSec:   cfg.Notifications.Email.RatePerSec,
			EmailPollInterval: cfg.Notifications.Email.PollInterval,
			SendAttempts:      cfg.Notifications.SendAttempts, RetryWait: cfg.Notifications.ResendWait,
		})
	adjustmentSvc := service.NewAdjustmentService(repository.NewAdjustmentRepository(db), roadSvc, fareSvc, planSvc, service.AdjustmentConfig{
		Travel: builderDefaults, LaterBy: cfg.Trips.Adjustments.LaterBy,
		ReplaceRadiusM: cfg.Trips.Adjustments.ReplaceRadiusM, MaxAlternatives: cfg.Trips.Adjustments.MaxAlternatives,
		MaxPending: cfg.Trips.Adjustments.MaxPending, Recent: cfg.Trips.Adjustments.Recent, ReplanLead: cfg.Trips.Adjustments.ReplanLead,
		Outlook: service.OutlookRules{LateAfter: cfg.Trips.Warnings.LateAfter, IgnoreDelay: cfg.Trips.Warnings.IgnoreDelay, OutdoorTag: cfg.Trips.Warnings.OutdoorTag},
	})
	outlineUC := usecase.NewOutlineUsecase(outlineSvc, tripSvc, memberSvc)
	planUC := usecase.NewPlanUsecase(planSvc, planParameterSvc, tripSvc, memberSvc, placeSvc, notificationSvc, chatSvc, adjustmentSvc, fareSvc, outlineSvc, cfg.Plans.MaxDays, cfg.Plans.MaxPlanCount, cfg.Plans.ResuggestTimeout)
	clock := options.Clock
	if clock == nil {
		clock = time.Now
	}
	warningSvc := service.NewWarningService(repository.NewWarningRepository(db),
		platform.NewTomTom(platform.TomTomConfig{LiveSource: liveSource(cfg.Live.Traffic.LiveSource),
			APIKey: cfg.Live.Traffic.APIKey, Modes: cfg.Live.Traffic.Modes}, rateLimiter),
		platform.NewOpenMeteo(platform.OpenMeteoConfig{LiveSource: liveSource(cfg.Live.Weather.LiveSource),
			CellDegrees: cfg.Live.Weather.CellDegrees, CacheTTL: cfg.Live.Weather.CacheTTL, RetryAfter: cfg.Live.Weather.RetryAfter}, redisClient, rateLimiter),
		rateLimiter, warningConfig(cfg, builderDefaults))
	tripRunUC := usecase.NewTripRunUsecase(tripSvc, memberSvc, planSvc, userSvc, placeSvc, adjustmentSvc, warningSvc, chatSvc, planParameterSvc, clock)
	replan := usecase.ReplanConfig{
		Lighter:        model.PlanLimits(cfg.Trips.Adjustments.Lighter),
		DayStartMinute: cfg.Plans.Defaults.DayStartMinute, DayEndMinute: cfg.Plans.Defaults.DayEndMinute,
	}
	agentUC := usecase.NewAgentToolUsecase(faqSvc, planUC, planParameterSvc, tripSvc, memberSvc, placeSvc, requestSvc, userSvc,
		cfg.Plans.MaxDays, cfg.Plans.MaxPlanCount, cfg.Plans.Defaults.DefaultDestination,
		tripRunUC, replan, outlineUC)
	notificationUC := usecase.NewNotificationUsecase(notificationSvc, usecase.NotificationConfig{
		DefaultPageSize: cfg.Notifications.DefaultPageSize, MaxPageSize: cfg.Notifications.MaxPageSize,
	})
	friendRepo := repository.NewFriendRepository(db)
	friendSvc := service.NewFriendService(friendRepo)
	friendUC := usecase.NewFriendUsecase(friendSvc, userSvc, notificationSvc, usecase.FriendConfig{
		SearchQueryMaxLength: cfg.Users.SearchQueryMaxLength,
	})

	tripUC := usecase.NewTripUsecase(tripSvc, memberSvc, chatSvc, inviteSvc, notificationSvc, coverSvc, placeSvc, cfg.Matrix.RequestTimeout)
	groupUC := usecase.NewGroupUsecase(tripSvc, memberSvc, chatSvc, notificationSvc, coverSvc, placeSvc, planUC)
	inviteUC := usecase.NewInviteUsecase(tripSvc, inviteSvc, memberSvc, friendSvc, userSvc, chatSvc, notificationSvc,
		usecase.InviteUsecaseConfig{SearchQueryMaxLength: cfg.Users.SearchQueryMaxLength, SettleTimeout: cfg.Matrix.RequestTimeout})

	handler := router.New(
		router.Middlewares{
			Tracer:        otelgin.Middleware("harmotrek-api"),
			ScenarioTag:   middleware.BenchmarkScenario(),
			RequestLogger: middleware.RequestLogger(),
			CORS: middleware.CORS(middleware.CORSPolicy{
				AllowAnyOrigin: cfg.IsDevelopment(),
				AllowedOrigins: cfg.CORS.AllowedOrigins,
				MaxAge:         cfg.CORS.MaxAge,
			}),
			Authenticate:    middleware.Authenticate(authSvc, sessionSvc, userSvc),
			RequireTripRole: middleware.RequireMember(memberSvc),
			RequireDeputy:   middleware.RequireTripRole(memberSvc, model.MemberDeputy),
			RequireLeader:   middleware.RequireTripRole(memberSvc, model.MemberLeader),
			RequireRunTool:  func(tool string) gin.HandlerFunc { return middleware.RequireRunTool(runTokenSvc, tool) },
			RequireHarness:  middleware.RequireServiceToken(cfg.Harness.ServiceToken),
			RequireRun:      middleware.RequireRunToken(runTokenSvc),
		},
		router.Controllers{
			Health: controller.NewHealthController(database.Pinger{DB: db}),
			Auth:   controller.NewAuthController(authUC, !cfg.IsDevelopment()),
			User: controller.NewUserController(controller.UserControllerOptions{
				Usecase: userUC, AvatarMaxSize: cfg.Storage.AvatarMaxBytes,
				AvatarMultipartOverhead: cfg.Storage.AvatarMultipartOverheadBytes,
			}),
			Uploads: controller.NewUploadController(usecase.NewUploadUsecase(coverSvc),
				cfg.Storage.AvatarMaxBytes, cfg.Storage.AvatarMultipartOverheadBytes),
			Friends:      controller.NewFriendController(friendUC),
			Trip:         controller.NewTripController(tripUC),
			Matrix:       controller.NewMatrixController(matrixUC),
			Group:        controller.NewGroupController(groupUC),
			Invites:      controller.NewInviteController(inviteUC),
			Requirements: controller.NewRequirementController(requirementUC),
			Requests: controller.NewSystemRequestController(controller.SystemRequestControllerOptions{
				Usecase: requestUC, HeartbeatInterval: cfg.Requests.HeartbeatInterval,
			}),
			Agent:   controller.NewAgentController(agentUC),
			Harness: controller.NewHarnessController(requestUC),
			Plans:   controller.NewPlanController(planUC),
			Replans: controller.NewReplanController(usecase.NewReplanUsecase(planUC, tripRunUC, replan)),
			TripRun: controller.NewTripRunController(tripRunUC,
				controller.LiveCredit{Source: string(model.FromTraffic), Text: cfg.Live.Traffic.Credit, URL: cfg.Live.Traffic.CreditURL},
				controller.LiveCredit{Source: string(model.FromWeather), Text: cfg.Live.Weather.Credit, URL: cfg.Live.Weather.CreditURL}),
			Outlines: controller.NewOutlineController(outlineUC),
			Places:   controller.NewPlaceController(usecase.NewPlaceUsecase(placeSvc)),
			Notifications: controller.NewNotificationController(controller.NotificationControllerOptions{
				Usecase: notificationUC, HeartbeatInterval: cfg.Notifications.HeartbeatInterval,
				StillAuthorized: middleware.StillAuthorized(sessionSvc, userSvc),
			}),
		},
		options.Docs,
	)
	return &Application{Handler: handler, Auth: authUC, Notifications: notificationSvc, Sessions: sessionSvc,
		EmailQueue: emailQueue, Requests: requestSvc, Plans: planSvc,
		SolveQueueConfig: solveQueueConfig(cfg),
		SolveCollector:   platform.NewRedisSolveCollector(redisClient, solveQueueConfig(cfg)),
		SolveQueue:       solveQueue, PlanCollector: planCollector,
		TripStarter:   usecase.NewTripStarter(tripSvc, cfg.Trips.StartInterval),
		TripWatcher:   usecase.NewTripWatcher(tripSvc, memberSvc, planSvc, placeSvc, adjustmentSvc, warningSvc, notificationSvc, chatSvc, watcherConfig(cfg)),
		EmbeddingJobs: embeddingJobs, EmbeddingQueue: redisEmbeddingQueue}, nil
}

// NewMatrix builds the Synapse adapter for the API and the reconcile command.
func NewMatrix(cfg config.Config) service.MatrixService {
	return platform.NewMatrix(platform.MatrixConfig{
		BaseURL: cfg.Matrix.BaseURL, ServerName: cfg.Matrix.ServerName,
		JWTSecret: cfg.Matrix.JWTSecret, RegistrationSecret: cfg.Matrix.RegistrationSecret,
		LoginTokenTTL: cfg.Matrix.LoginTokenTTL, RequestTimeout: cfg.Matrix.RequestTimeout,
		MaxAttempts: cfg.Matrix.MaxAttempts, RetryWait: cfg.Matrix.RetryWait,
	})
}

// NewRoads is shared by the API, which only reads roads, the road job and the seed import.
func NewRoads(cfg config.Config, db *gorm.DB) service.RoadService {
	return service.NewRoadService(repository.NewRoadRepository(db), repository.NewPlaceRepository(db),
		platform.NewValhalla(platform.ValhallaConfig{
			BaseURL: cfg.Roads.RouterURL, Timeout: cfg.Roads.RequestTimeout, MaxResponseBytes: cfg.Roads.MaxResponseBytes,
			RadiusM: cfg.Roads.RadiusM, MinReachability: cfg.Roads.MinimumReachability,
		}), service.RoadConfig{Costings: cfg.Roads.Modes, BlockPairs: cfg.Roads.BlockPairs, PathWorkers: cfg.Roads.PathWorkers})
}

// NewRoomReconciler needs neither Redis nor the object store, so the repair works while they are down.
func NewRoomReconciler(db *gorm.DB, chat service.ChatService) *usecase.RoomReconciler {
	trips := repository.NewTripRepository(db)
	return usecase.NewRoomReconciler(service.NewTripService(trips),
		service.NewMemberService(repository.NewMemberRepository(db), trips), chat)
}

func newEmbedder(cfg config.Config) service.Embedder {
	return platform.NewOpenAIEmbeddings(platform.OpenAIEmbeddingsConfig{
		BaseURL: cfg.Embedding.BaseURL, Model: cfg.Embedding.Model, APIKey: cfg.Embedding.APIKey,
		Dimensions: cfg.Embedding.Dimensions, Timeout: cfg.Embedding.RequestTimeout,
		MaxResponseBytes: cfg.Embedding.MaxResponseBytes,
	})
}

// NewEmbeddingJobs shares the production worker and queue between the API and backfill command.
func NewEmbeddingJobs(cfg config.Config, db *gorm.DB, redisClient *redis.Client) (service.EmbeddingService, service.EmbeddingJobQueue) {
	queue := platform.NewRedisEmbeddingQueue(redisClient, platform.EmbeddingQueueConfig{
		Name: cfg.Embedding.Queue.Name, ProcessingName: cfg.Embedding.Queue.ProcessingName,
		DeadName: cfg.Embedding.Queue.DeadName, Capacity: cfg.Embedding.Queue.Capacity,
		MaxAttempts: cfg.Embedding.Queue.MaxAttempts, VisibilityTimeout: cfg.Embedding.Queue.VisibilityTimeout,
	})
	interpreter := platform.NewOpenAITagInterpreter(platform.OpenAITagInterpreterConfig{
		BaseURL: cfg.Embedding.Interpreter.BaseURL, Model: cfg.Embedding.Interpreter.Model,
		APIKey: cfg.Embedding.Interpreter.APIKey, Timeout: cfg.Embedding.Interpreter.Timeout,
		MaxTokens: cfg.Embedding.Interpreter.MaxTokens, MaxResponseBytes: cfg.Embedding.Interpreter.MaxResponseBytes,
		MinTagWeight: cfg.Embedding.Interpreter.MinTagWeight, MaxTagWeight: cfg.Embedding.Interpreter.MaxTagWeight,
	})
	jobs := service.NewEmbeddingService(repository.NewEmbeddingRepository(db), queue, newEmbedder(cfg), interpreter,
		service.EmbeddingConfig{
			Model: cfg.Embedding.Model, PlaceTags: instanceDefaults(cfg).PlaceTagRules,
			BatchSize: cfg.Embedding.Queue.BatchSize, PollInterval: cfg.Embedding.Queue.PollInterval,
		})
	return jobs, queue
}

// SolveQueueConfig is the Redis key and bound set of the solver queue.
func solveQueueConfig(cfg config.Config) platform.SolveQueueConfig {
	return platform.SolveQueueConfig{
		Name: cfg.Plans.Queue.Name, ResultsName: cfg.Plans.Queue.ResultsName,
		ProcessingName: cfg.Plans.Queue.ProcessingName, DeadName: cfg.Plans.Queue.DeadName,
		VisibilityTimeout: cfg.Plans.Queue.VisibilityTimeout, MaxAttempts: cfg.Plans.Queue.MaxAttempts,
		BlockWait: cfg.Plans.Queue.BlockWait,
	}
}

// instanceDefaults is the solver's own research defaults, from config.
func instanceDefaults(cfg config.Config) service.InstanceDefaults {
	defaults := cfg.Plans.Defaults
	modes := make(map[string]service.TravelMode, len(defaults.TravelModes))
	for name, mode := range defaults.TravelModes {
		modes[name] = service.TravelMode{
			SpeedKMH: mode.SpeedKMH, MaxMinutes: mode.MaxMinutes, Seats: mode.Seats, Roads: mode.Roads,
			HourlyFactors: defaults.HourlyFactors[name],
		}
	}
	tagRules := make([]service.PlaceTagRule, 0, len(defaults.PlaceTags))
	for _, rule := range defaults.PlaceTags {
		tagRules = append(tagRules, service.PlaceTagRule{
			Tag: rule.Tag, Categories: rule.Categories, OSMTags: rule.OSMTags,
		})
	}
	effectBounds := make(map[string]service.ConditionEffectBounds, len(cfg.Plans.Conditions.Effects))
	for kind, bounds := range cfg.Plans.Conditions.Effects {
		effectBounds[kind] = service.ConditionEffectBounds{Absolute: bounds.Absolute, Levels: bounds.Levels}
	}
	return service.InstanceDefaults{
		CandidateSize: defaults.CandidateSize,
		Days:          cfg.Plans.MaxDays, DayStartMinute: defaults.DayStartMinute, DayEndMinute: defaults.DayEndMinute,
		MoneyUnitVND: cfg.Plans.WorkerMoneyUnitVND, MinDiversity: cfg.Plans.WorkerMinDiversity,
		LambdaDay: defaults.LambdaDay, LambdaMember: defaults.LambdaMember,
		CostWeightMoney: defaults.CostWeightMoney, CostWeightTime: defaults.CostWeightTime,
		TravelMode: defaults.TravelMode, Ways: defaults.DefaultWays, Modes: modes, ModeActivityCodes: defaults.TravelActivityCodes,
		PaceFatigueLimit:    defaults.PaceFatigueLimit,
		PaceMaxStops:        defaults.PaceMaxStops,
		NeutralFatigueLimit: defaults.NeutralFatigueLimit,
		ValueWeights: service.ValueWeights{
			Base: defaults.ValueWeights.Base, Similarity: defaults.ValueWeights.Similarity,
			PreferredFactor: defaults.ValueWeights.PreferredFactor,
		},
		PlaceTagRules: tagRules,
		Conditions: service.ConditionLimits{Effects: effectBounds, MinFatigueFactor: cfg.Plans.Conditions.MinFatigueFactor,
			MaxExcludedShare: cfg.Plans.Conditions.MaxExcludedShare},
		LodgingVND: defaults.LodgingVND, DefaultDestination: defaults.DefaultDestination,
		MealKinds: defaults.MealKinds, MealCreditKcal: defaults.MealCreditKcal,
		UnknownHoursOpenMinute: defaults.UnknownHoursOpenMinute, UnknownHoursCloseMinute: defaults.UnknownHoursClose,
		CategoryVarietyShare: defaults.CategoryVarietyShare,
		MinPlacesPerDay:      defaults.MinPlacesPerDay,
		Outline:              outlineRules(cfg.Trips.Outline),
	}
}

func outlineRules(cfg config.Outline) service.OutlineRules {
	start, _ := time.Parse("15:04", cfg.RestDay.DayStart) // checked when the config was loaded
	rules := service.OutlineRules{MaxDays: cfg.MaxDays, Transfers: map[string]service.TransferTimes{},
		RestDay: service.RestDayRules{StartMinute: start.Hour()*60 + start.Minute(), MaxStops: cfg.RestDay.MaxStops,
			RadiusM: cfg.RestDay.RadiusM, MaxVisitKcal: cfg.RestDay.MaxVisitKcal}}
	for mode, times := range cfg.Transfers {
		rules.Transfers[mode] = service.TransferTimes{BeforeMinutes: times.RideMinutes + times.EarlyMinutes, AfterMinutes: times.LeaveMinutes + times.RideMinutes}
	}
	for _, typical := range cfg.Typical {
		rules.Typical = append(rules.Typical, service.TypicalTransfer{Between: [2]string{typical.Between[0], typical.Between[1]},
			Mode: typical.Mode, Minutes: typical.Minutes, Source: typical.Source})
	}
	return rules
}

func liveSource(cfg config.LiveSource) platform.LiveSource {
	return platform.LiveSource{BaseURL: cfg.BaseURL, Timeout: cfg.Timeout, MaxResponseBytes: cfg.MaxResponseBytes,
		MaxCalls: cfg.MaxCalls, CallWindow: cfg.CallWindow}
}

func warningConfig(cfg config.Config, travel service.InstanceDefaults) service.WarningConfig {
	rules := cfg.Trips.Warnings
	built := service.WarningConfig{Travel: travel, OutdoorTag: rules.OutdoorTag, MaxMinorPerDay: rules.MaxMinorPerDay,
		RetellAfter: rules.RetellAfter, LegWindow: 2 * rules.TrafficLead, DeliveryLease: rules.DeliveryLease,
		Rain:  service.RainRule{Probability: rules.Rain.Probability, MMPerHour: rules.Rain.MMPerHour},
		Storm: service.StormRule{Codes: rules.Storm.Codes, GustKMH: rules.Storm.GustKMH}}
	for _, holiday := range rules.Holidays {
		built.Holidays = append(built.Holidays, service.Holiday{Name: holiday.Name, From: holiday.From, To: holiday.To})
	}
	return built
}

func watcherConfig(cfg config.Config) usecase.TripWatcherConfig {
	rules := cfg.Trips.Warnings
	evening, _ := time.Parse("15:04", rules.EveningBefore) // checked when the config was loaded
	credit := func(source config.LiveSource) string { return source.Credit + " (" + source.CreditURL + ")" }
	return usecase.TripWatcherConfig{Interval: rules.TrafficInterval, CheckInterval: rules.CheckInterval, TrafficLead: rules.TrafficLead,
		EveningBefore: evening.Hour()*60 + evening.Minute(),
		Credits:       map[model.WarningSource]string{model.FromTraffic: credit(cfg.Live.Traffic.LiveSource), model.FromWeather: credit(cfg.Live.Weather.LiveSource)}}
}

// fareConfig gives every way of travelling its price: rides per điểm đến, walking and own vehicles everywhere.
func fareConfig(cfg config.Config, travel service.InstanceDefaults) service.FareConfig {
	const litresPerKM = 0.01 // from litres per 100 km
	fares := cfg.Plans.Fares
	built := service.FareConfig{Rides: map[string]map[string]service.Fare{}, Everywhere: map[string]service.Fare{},
		Travel: travel, MinPrices: fares.Reports.MinPrices, MinFactor: fares.Reports.MinFactor, MaxFactor: fares.Reports.MaxFactor, WaitHours: fares.Reports.WaitHours,
		RideSource: service.PriceSource{URL: fares.Source, PublishedOn: fares.PublishedOn},
		FuelSource: service.PriceSource{URL: fares.Fuel.Source, PublishedOn: fares.Fuel.PublishedOn},
		ReportRate: service.RateRule{Count: cfg.RateLimit.RidePrice.Count, Window: cfg.RateLimit.RidePrice.Window}}
	for name, mode := range cfg.Plans.Defaults.TravelModes {
		if name == model.TravelWalk || mode.LitresPer100KM > 0 {
			built.Everywhere[name] = service.Fare{PerKMVND: mode.LitresPer100KM * litresPerKM * fares.Fuel.VNDPerLitre}
		}
	}
	for _, destination := range fares.Destinations {
		rides := map[string]service.Fare{}
		for mode, fare := range destination.Rides {
			rides[mode] = service.Fare{BaseVND: fare.BaseVND, BaseKM: fares.BaseKM, PerKMVND: fare.PerKMVND,
				PerMinuteVND: fare.PerMinuteVND, FeeVND: fares.PlatformFeeVND[mode], Hourly: fares.HourlyFactors[mode],
				FeeShare: fares.PlatformFeeShare.Share, FeeShareFrom: fares.PlatformFeeShare.From}
		}
		built.Rides[destination.Name] = rides
	}
	return built
}

// solveResults adapts the platform's Redis collector to the use case's own view of it, so
// the use case never imports the platform layer.
type solveResults struct{ collector platform.SolveCollector }

func (a solveResults) CollectAll(ctx context.Context, max int) ([]usecase.CollectedResult, error) {
	results, err := a.collector.CollectAll(ctx, max)
	if err != nil {
		return nil, err
	}
	adapted := make([]usecase.CollectedResult, 0, len(results))
	for _, result := range results {
		adapted = append(adapted, usecase.CollectedResult{
			Output: result.Output, Handle: result.Handle, Attempts: result.Attempts,
		})
	}
	return adapted, nil
}

func (a solveResults) Acknowledge(ctx context.Context, result usecase.CollectedResult) error {
	return a.collector.Acknowledge(ctx, platform.CollectedResult{
		Output: result.Output, Handle: result.Handle, Attempts: result.Attempts,
	})
}

func (a solveResults) Release(ctx context.Context, result usecase.CollectedResult, reason string) error {
	return a.collector.Release(ctx, platform.CollectedResult{
		Output: result.Output, Handle: result.Handle, Attempts: result.Attempts,
	}, reason)
}
