// Command seed loads the Hoàn Kiếm places into `places` (idempotent by OSM id).
//
//	go run ./cmd/seed -file /seed/hoankiem/pilot_hoankiem_n60_d2_p4.json -money-unit-vnd 1000
//
// Compose runs it as the one-shot `seed` job after `migrate`. The data is OpenStreetMap
// (ODbL 1.0); provenance travels with the file in workspace/seed/hoankiem/.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/seed"
)

func main() {
	file := flag.String("file", "/seed/hoankiem/pilot_hoankiem_n60_d2_p4.json", "seed instance JSON")
	moneyUnitVND := flag.Int64("money-unit-vnd", 1000, "VND per instance money unit (config/worker config.yaml solver.money_unit_vnd)")
	configPath := flag.String("config", "/config/api/config.yaml", "Gin API config file (for the database URL)")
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
	state, err := seed.Read(*file, *moneyUnitVND)
	if err != nil {
		log.Fatalf("read seed: %v", err)
	}
	changed, err := seed.NewImporter(db).Import(ctx, state)
	if err != nil {
		log.Fatalf("import: %v", err)
	}
	log.Printf("seed %s: %d places read, %d rows written", state.InstanceID, len(state.Places), changed)
}
