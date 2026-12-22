package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestMergeAdjacentDates(t *testing.T) {
	day := func(d int) model.DateRange {
		at := time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC)
		return model.DateRange{StartDate: at, EndDate: at}
	}
	merged := mergeAdjacentDates([]model.DateRange{day(22), day(21), day(25)})
	assert.Equal(t, []model.DateRange{{StartDate: day(21).StartDate, EndDate: day(22).EndDate}, day(25)}, merged)
}
