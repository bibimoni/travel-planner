package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type failingStarts struct {
	service.TripService
	runs int
	stop context.CancelFunc
}

func (f *failingStarts) StartDue(context.Context, time.Time) (int64, error) {
	if f.runs++; f.runs == 3 {
		f.stop()
	}
	return 0, errors.New("database down")
}

func TestTripStarter_KeepsRunningAfterAFailureAndStopsWithTheProcess(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	trips := &failingStarts{stop: stop}

	err := usecase.NewTripStarter(trips, time.Millisecond).Run(ctx)

	assert.NoError(t, err)
	assert.Equal(t, 3, trips.runs)
}
