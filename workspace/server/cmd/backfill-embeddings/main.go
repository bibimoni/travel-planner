// Command backfill-embeddings seeds places idempotently and settles all stale embedding jobs.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/seed"
)

func main() {
	dataDir := flag.String("data", "/seed/places", "place data directory (places.json and ai-activities.json)")
	activitiesPath := flag.String("activities", "/seed/compendium/activities.csv", "2024 Adult Compendium CSV")
	configPath := flag.String("config", "/config/api/config.yaml", "Gin API config file")
	flag.Parse()

	cfg, err := config.Load(*configPath, "missing.env")
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, cfg.Database.URL, cfg.Database.SlowQueryThreshold, database.PoolConfig{
		MaxOpenConns: cfg.Database.MaxOpenConns, MaxIdleConns: cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("database pool: %v", err)
	}
	defer sqlDB.Close()
	redisClient, err := database.NewRedis(ctx, cfg.Redis.URL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer redisClient.Close()

	state, err := seed.Read(*dataDir)
	if err != nil {
		log.Fatalf("read place data: %v", err)
	}
	activities, err := seed.ReadActivities(*activitiesPath)
	if err != nil {
		log.Fatalf("read activity table: %v", err)
	}
	report, err := seed.NewImporter(db).Import(ctx, state, activities, seed.ImportOptions{
		Apply: true, ActivityRules: cfg.Places.ActivityRules,
	})
	if err != nil {
		log.Fatalf("import seed: %v", err)
	}
	jobs, _ := app.NewEmbeddingJobs(cfg, db, redisClient)
	if err := jobs.Backfill(ctx); err != nil {
		log.Fatalf("backfill embeddings: %v", err)
	}
	log.Printf("embedding backfill complete: %d places added, %d changed", len(report.Added), len(report.Changed))
}
