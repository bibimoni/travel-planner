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
	file := flag.String("file", "/seed/hoankiem/pilot_hoankiem_n60_d2_p4.json", "seed instance JSON")
	workerConfig := flag.String("worker-config", "/config/worker/config.yaml", "worker config holding solver.money_unit_vnd")
	configPath := flag.String("config", "/config/api/config.yaml", "Gin API config file")
	flag.Parse()

	cfg, err := config.Load(*configPath, "missing.env")
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	moneyUnitVND, err := seed.MoneyUnitVND(*workerConfig)
	if err != nil {
		log.Fatalf("money unit: %v", err)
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

	state, err := seed.Read(*file, moneyUnitVND)
	if err != nil {
		log.Fatalf("read seed: %v", err)
	}
	changed, err := seed.NewImporter(db).Import(ctx, state)
	if err != nil {
		log.Fatalf("import seed: %v", err)
	}
	jobs, _ := app.NewEmbeddingJobs(cfg, db, redisClient)
	if err := jobs.Backfill(ctx); err != nil {
		log.Fatalf("backfill embeddings: %v", err)
	}
	log.Printf("embedding backfill complete: %d seed places read, %d rows changed", len(state.Places), changed)
}
