// Command seed loads the Hoàn Kiếm places into `places` (idempotent by OSM id).
//
//	go run ./cmd/seed -file /seed/hoankiem/pilot_hoankiem_n60_d2_p4.json
//
// Compose runs it as the one-shot `seed` job after `migrate`. The money unit comes from
// the worker's own config (`solver.money_unit_vnd`), so the seed and the solver cannot
// disagree about what a fee means. The data is OpenStreetMap (ODbL 1.0); provenance
// travels with the file in workspace/seed/hoankiem/.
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
	configPath := flag.String("config", "/config/api/config.yaml", "Gin API config file (for the database URL)")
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
	redisClient, err := database.NewRedis(ctx, cfg.Redis.URL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer redisClient.Close()
	_, embeddings := app.NewEmbeddingJobs(cfg, db, redisClient)
	state, err := seed.Read(*file, moneyUnitVND)
	if err != nil {
		log.Fatalf("read seed: %v", err)
	}
	afterCommit := func(hookCtx context.Context, placeID string) {
		if err := embeddings.EnqueuePlace(hookCtx, placeID); err != nil {
			log.Printf("enqueue place %s embedding: %v", placeID, err)
		}
	}
	changed, err := seed.NewImporter(db, afterCommit).Import(ctx, state)
	if err != nil {
		log.Fatalf("import: %v", err)
	}
	log.Printf("seed %s: %d places read, %d rows written, money unit %d VND",
		state.InstanceID, len(state.Places), changed, moneyUnitVND)
}
