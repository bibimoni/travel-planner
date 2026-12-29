// Command reconcile-rooms makes every hội thoại on Synapse match its nhóm. It is safe to run again.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
)

func main() {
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
	checked, err := app.NewRoomReconciler(db, app.NewMatrix(cfg)).ReconcileAll(ctx)
	if err != nil {
		log.Fatalf("%d trips checked, some rooms could not be repaired:\n%v", checked, err)
	}
	log.Printf("%d trips checked, every room matches its group", checked)
}
