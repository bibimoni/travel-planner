package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLimitCandidatePlacesKeepsBaseAndRequiredBeyondCap(t *testing.T) {
	places := []Place{
		{PlaceID: "base", Kind: "base"},
		{PlaceID: "first", Kind: "poi"},
		{PlaceID: "omitted", Kind: "poi"},
		{PlaceID: "required", Kind: "poi"},
	}
	selected := limitCandidatePlaces(places, "base", 2, map[string]bool{"required": true})
	ids := make([]string, 0, len(selected))
	for _, place := range selected {
		ids = append(ids, place.PlaceID)
	}
	assert.Equal(t, []string{"base", "required", "first"}, ids)
	assert.Equal(t, places, limitCandidatePlaces(places, "base", 0, nil), "zero preserves service-test defaults")
}
