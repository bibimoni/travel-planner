package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/bibimoni/travel-planner/server/domain"
	"github.com/bibimoni/travel-planner/server/postgres"
)

// Integration test. Needs a database with migrations/000001_init_schema.up.sql applied:
//
//	TEST_DATABASE_URL=postgres://... go test ./postgres
func TestTripRepository(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	repo := postgres.NewTripRepository(pool)

	created, err := repo.Create(ctx, "Đà Lạt", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, `DELETE FROM trips WHERE trip_id = $1`, created.ID)
		pool.Exec(ctx, `DELETE FROM groups WHERE group_id = $1`, created.GroupID)
	})
	if created.GroupID == "" || created.Status != domain.TripPlanning {
		t.Fatalf("unexpected trip: %+v", created)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got != created {
		t.Fatalf("round trip mismatch:\n got  %+v\n want %+v", got, created)
	}

	if _, err := repo.GetByID(ctx, "80000000-0000-0000-0000-000000000000"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
