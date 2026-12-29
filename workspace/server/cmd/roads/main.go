// Command roads fills the road times between the places of every điểm đến ahead of planning (docs/adr/0004).
//
//	/api-roads -config /config/api/config.yaml -map-version vietnam-20270101 compute
//	/api-roads -config /config/api/config.yaml export > seed/roads/roads.json
//
// compute asks the Valhalla server at roads.router_url and continues where a stopped run was; export writes the
// data file that the seed import loads on machines without a router. tools/road-matrix.sh runs the whole job.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func main() {
	configPath := flag.String("config", "/config/api/config.yaml", "Gin API config file")
	mapVersion := flag.String("map-version", "", "name of the map the router was built from; needed by compute")
	flag.Parse()
	action := flag.Arg(0)
	if action != "compute" && action != "export" {
		log.Fatal("usage: roads [-config file] -map-version name compute | roads [-config file] export")
	}
	if action == "compute" && *mapVersion == "" {
		log.Fatal("compute needs -map-version")
	}

	cfg, err := config.Load(*configPath, "missing.env")
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.NewPostgres(ctx, cfg.Database.URL, cfg.Database.SlowQueryThreshold, database.PoolConfig{
		MaxOpenConns: cfg.Database.MaxOpenConns, MaxIdleConns: cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	roads := app.NewRoads(cfg, db)

	if action == "export" {
		file, err := roads.Export(ctx)
		if err != nil {
			log.Fatalf("export roads, run compute first: %v", err)
		}
		if err := json.NewEncoder(os.Stdout).Encode(file); err != nil {
			log.Fatalf("write road file: %v", err)
		}
		return
	}
	started := time.Now()
	err = roads.Compute(ctx, *mapVersion, func(run service.RoadRun) {
		log.Printf("%s, %s: %d pairs computed, %d without a road, %d paths (%s since the start)",
			run.Destination, run.Mode, run.Computed, len(run.NoRoad), run.Paths, time.Since(started).Round(time.Second))
		for _, pair := range run.NoRoad {
			log.Printf("no road: %s", pair)
		}
	})
	if err != nil {
		log.Fatalf("compute roads: %v (what is stored stays; run again to continue)", err)
	}
}
