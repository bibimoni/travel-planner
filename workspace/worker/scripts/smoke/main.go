// Smoke driver for the Rust worker (ticket 04): pushes the seed instance as a job, runs
// one worker pass, and checks the published output. Not part of the API server.
//
//	cargo build --release
//	cd scripts/smoke && REDIS_URL=$TEST_REDIS_URL go run .
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/redis/go-redis/v9"
)

const (
	jobQueueName   = "plan:solve:queue"
	resultListName = "plan:solve:results"
)

func main() {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		log.Fatal("REDIS_URL is not set")
	}
	workerDir, err := filepath.Abs("../..")
	if err != nil {
		log.Fatalf("locate worker: %v", err)
	}
	instance, err := os.ReadFile(filepath.Join(workerDir, "tests/data/pilot_hoankiem_n60_d2_p4.json"))
	if err != nil {
		log.Fatalf("read instance: %v", err)
	}

	ctx := context.Background()
	options, err := redis.ParseURL(url)
	if err != nil {
		log.Fatalf("parse REDIS_URL: %v", err)
	}
	client := redis.NewClient(options)
	defer client.Close()
	if err := client.FlushDB(ctx).Err(); err != nil {
		log.Fatalf("flush disposable database: %v", err)
	}
	entry, err := json.Marshal(map[string]any{
		"job": map[string]any{
			"plan_id":  "smoke-plan",
			"trip_id":  "smoke-trip",
			"instance": json.RawMessage(instance),
		},
		"attempts": 0,
	})
	if err != nil {
		log.Fatalf("encode job: %v", err)
	}
	if err := client.RPush(ctx, jobQueueName, entry).Err(); err != nil {
		log.Fatalf("enqueue: %v", err)
	}

	command := exec.Command(filepath.Join(workerDir, "target/release/harmotrek-worker"),
		"--config", filepath.Join(workerDir, "../config/worker/config.yaml"), "--once")
	command.Env = append(os.Environ(), "RUST_WORKER_REDIS_URL="+url)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		log.Fatalf("worker: %v", err)
	}

	results, err := client.LRange(ctx, resultListName, 0, -1).Result()
	if err != nil {
		log.Fatalf("read results: %v", err)
	}
	if len(results) != 1 {
		log.Fatalf("expected one result, got %d", len(results))
	}
	var output struct {
		PlanID string  `json:"plan_id"`
		Status string  `json:"status"`
		Reason *string `json:"reason"`
		Plans  []struct {
			Days []struct {
				Visits []struct {
					PlaceID string `json:"place_id"`
				} `json:"visits"`
			} `json:"days"`
		} `json:"plans"`
		Metadata struct {
			WallTimeS          float64 `json:"wall_time_s"`
			FeasibilityChecked bool    `json:"feasibility_checked"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal([]byte(results[0]), &output); err != nil {
		log.Fatalf("decode output: %v", err)
	}
	visits := 0
	for _, plan := range output.Plans {
		for _, day := range plan.Days {
			visits += len(day.Visits)
		}
	}
	fmt.Printf("status=%s plan=%s visits=%d checked=%v wall=%.2fs\n",
		output.Status, output.PlanID, visits, output.Metadata.FeasibilityChecked, output.Metadata.WallTimeS)
	if output.Status != "feasible" || visits == 0 || !output.Metadata.FeasibilityChecked {
		log.Fatalf("smoke failed: %s", results[0])
	}
}
