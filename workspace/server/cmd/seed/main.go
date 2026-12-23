// Command seed imports the place catalog: the Compendium activity table, the three-city
// OpenStreetMap place set with its destinations and hotels.
//
//	/api-seed -config /config/api/config.yaml -data /seed/places -activities /seed/compendium/activities.csv -apply
//
// Without -apply it only lists what it would add, change, remove, hold back or load.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/seed"
)

func main() {
	dataDir := flag.String("data", "/seed/places", "place data directory (places.json and ai-activities.json)")
	activitiesPath := flag.String("activities", "/seed/compendium/activities.csv", "2024 Adult Compendium CSV")
	configPath := flag.String("config", "/config/api/config.yaml", "Gin API config file (for the database URL)")
	apply := flag.Bool("apply", false, "write the changes; without it the import only previews")
	flag.Parse()

	cfg, err := config.Load(*configPath, "missing.env")
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	state, err := seed.Read(*dataDir)
	if err != nil {
		log.Fatalf("read place data: %v", err)
	}
	activities, err := seed.ReadActivities(*activitiesPath)
	if err != nil {
		log.Fatalf("read activity table: %v", err)
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, cfg.Database.URL, cfg.Database.SlowQueryThreshold, database.PoolConfig{
		MaxOpenConns: cfg.Database.MaxOpenConns, MaxIdleConns: cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	var afterCommit []func(context.Context, string)
	if *apply {
		redisClient, err := database.NewRedis(ctx, cfg.Redis.URL)
		if err != nil {
			log.Fatalf("redis: %v", err)
		}
		defer redisClient.Close()
		_, embeddings := app.NewEmbeddingJobs(cfg, db, redisClient)
		afterCommit = append(afterCommit, func(hookCtx context.Context, placeID string) {
			if err := embeddings.EnqueuePlace(hookCtx, placeID); err != nil {
				log.Printf("enqueue place %s embedding: %v", placeID, err)
			}
		})
	}
	report, err := seed.NewImporter(db, afterCommit...).Import(ctx, state, activities, seed.ImportOptions{
		Apply: *apply, ActivityRules: cfg.Places.ActivityRules,
		LegacyDestinationRadiusKM: cfg.Places.LegacyDestinationRadiusKM,
	})
	if err != nil {
		log.Fatalf("import: %v", err)
	}
	printReport(report)
}

func printReport(report seed.Report) {
	verb := map[bool]string{true: "done", false: "would"}[report.Applied]
	if report.ActivitiesLoaded > 0 {
		fmt.Printf("activities: %s load %d rows from the Compendium\n", verb, report.ActivitiesLoaded)
	}
	for _, line := range []struct {
		label string
		names []string
	}{
		{"add", report.Added}, {"change", report.Changed}, {"remove", report.Removed}, {"hold back", report.HeldBack},
		{"no destination", report.Unassigned}, {"no visit time", report.NoVisitTime},
		{"unreadable hours", report.UnreadableHours}, {"kept person value", report.KeptPersonValues},
	} {
		for _, name := range line.names {
			fmt.Printf("%s %s: %s\n", verb, line.label, name)
		}
	}
	for _, name := range report.MissingActivities {
		fmt.Printf("no activity: %s\n", name)
	}
	for _, failure := range report.Failed {
		fmt.Printf("failed: %s\n", failure)
	}
	if report.Applied {
		log.Printf("seed applied: %d added, %d changed, %d removed, %d held back, %d kept person values, %d failed, %d without activity",
			len(report.Added), len(report.Changed), len(report.Removed), len(report.HeldBack), len(report.KeptPersonValues), len(report.Failed), len(report.MissingActivities))
	} else {
		log.Printf("seed preview: %d would add, %d change, %d remove, %d hold back, %d kept person values, %d failed, %d without activity (pass -apply to write)",
			len(report.Added), len(report.Changed), len(report.Removed), len(report.HeldBack), len(report.KeptPersonValues), len(report.Failed), len(report.MissingActivities))
	}
}
