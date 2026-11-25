package trip_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/bibimoni/travel-planner/server/domain"
	"github.com/bibimoni/travel-planner/server/trip"
)

type fakeRepo struct {
	created []string
	trips   map[string]domain.Trip
}

func (f *fakeRepo) Create(_ context.Context, name, description string) (domain.Trip, error) {
	f.created = append(f.created, name)
	return domain.Trip{ID: "t1", Name: name, Description: description, Status: domain.TripPlanning}, nil
}

func (f *fakeRepo) GetByID(_ context.Context, id string) (domain.Trip, error) {
	t, ok := f.trips[id]
	if !ok {
		return domain.Trip{}, domain.ErrNotFound
	}
	return t, nil
}

func TestCreateTrimsAndStores(t *testing.T) {
	repo := &fakeRepo{}
	got, err := trip.NewService(repo).Create(context.Background(), trip.CreateInput{Name: "  Đà Lạt  ", Description: " 3 ngày "})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Đà Lạt" || got.Description != "3 ngày" {
		t.Fatalf("not trimmed: %+v", got)
	}
}

func TestCreateRejectsBadNames(t *testing.T) {
	for name, in := range map[string]string{"empty": "   ", "too long": strings.Repeat("á", 201)} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepo{}
			_, err := trip.NewService(repo).Create(context.Background(), trip.CreateInput{Name: in})
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("want ErrInvalidInput, got %v", err)
			}
			if len(repo.created) != 0 {
				t.Fatal("repository must not be called")
			}
		})
	}
}

func TestGet(t *testing.T) {
	id := "70000000-0000-0000-0000-000000000000"
	svc := trip.NewService(&fakeRepo{trips: map[string]domain.Trip{id: {ID: id}}})

	if _, err := svc.Get(context.Background(), id); err != nil {
		t.Fatalf("existing trip: %v", err)
	}
	if _, err := svc.Get(context.Background(), "80000000-0000-0000-0000-000000000000"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing trip: want ErrNotFound, got %v", err)
	}
	if _, err := svc.Get(context.Background(), "not-a-uuid"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("bad id: want ErrInvalidInput, got %v", err)
	}
}
