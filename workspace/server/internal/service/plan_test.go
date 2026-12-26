package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

func candidatePlacesForTest() []Place {
	return []Place{
		{PlaceID: "base", Name: "Hotel", Kind: "base"},
		{PlaceID: "z-best", Name: "Zebra", Kind: "poi", Category: "culture"},
		{PlaceID: "a-second", Name: "Alpha", Kind: "poi", Category: "culture"},
		{PlaceID: "m-museum", Name: "Museum", Kind: "poi", Category: "history"},
		{PlaceID: "p-park", Name: "Park", Kind: "poi", Category: "leisure"},
		{PlaceID: "required", Name: "Required", Kind: "poi", Category: "culture"},
	}
}

func TestPickCandidatePlacesKeepsBestByNameAndSpreadsCategories(t *testing.T) {
	places := candidatePlacesForTest()
	scores := map[string]float64{"z-best": 10, "a-second": 9, "m-museum": 8, "p-park": 7}
	selected := pickCandidatePlaces(places, map[string]bool{"required": true}, scores, 4, 0.5)
	ids := map[string]bool{}
	for _, place := range selected {
		ids[place.PlaceID] = true
	}
	assert.True(t, ids["base"])
	assert.True(t, ids["required"], "required always stays")
	assert.True(t, ids["z-best"], "the best-matching place is in the pool whatever its name")
	assert.Contains(t, []string{"m-museum", "p-park"}, findSelectedOther(ids, "z-best"),
		"the remaining slot spreads across categories")
	assert.LessOrEqual(t, countPois(selected), 4)
}

func findSelectedOther(ids map[string]bool, except string) string {
	for _, id := range []string{"m-museum", "p-park", "a-second"} {
		if id != except && ids[id] {
			return id
		}
	}
	return ""
}

func countPois(places []Place) int {
	count := 0
	for _, place := range places {
		if place.Kind != "base" {
			count++
		}
	}
	return count
}

func TestPickCandidatePlacesNeverDropsRequiredBeyondCap(t *testing.T) {
	places := candidatePlacesForTest()
	required := map[string]bool{"required": true, "p-park": true}
	selected := pickCandidatePlaces(places, required, map[string]float64{"z-best": 10}, 2, 0.25)
	ids := map[string]bool{}
	for _, place := range selected {
		ids[place.PlaceID] = true
	}
	assert.True(t, ids["required"], "required stays even above the cap")
	assert.True(t, ids["p-park"], "every required place stays")
}

func TestPlaceEnergyComesFromTheCompendiumTable(t *testing.T) {
	mets := map[string]float64{"09106": 3.5, "17151": 2.3, "17190": 3.8}
	activities := []repository.PlaceActivity{
		{Code: "09106", Minutes: 60, Origin: "rule"},
		{Code: "17151", Minutes: 30, Origin: "rule"},
	}
	first, err := placeEnergy(activities, mets)
	require.NoError(t, err)
	wantFirst := (mets["09106"]-1)*model.BodyMassKG/minutesPerHour*float64(activities[0].Minutes) +
		(mets["17151"]-1)*model.BodyMassKG/minutesPerHour*float64(activities[1].Minutes)
	assert.InDelta(t, wantFirst, first, 1e-9)

	changed := []repository.PlaceActivity{{Code: "17190", Minutes: 60, Origin: "rule"}}
	second, err := placeEnergy(changed, mets)
	require.NoError(t, err)
	assert.InDelta(t, (mets["17190"]-1)*model.BodyMassKG/minutesPerHour*float64(changed[0].Minutes), second, 1e-9)
	assert.NotEqual(t, first, second, "changing the activity changes the visit's kcal")

	_, err = placeEnergy([]repository.PlaceActivity{{Code: "99999", Minutes: 30}}, mets)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "99999")
}

func TestPickCandidatePlacesSpreadsAcrossCategoriesRatherThanScoreOnly(t *testing.T) {
	places := []Place{{PlaceID: "base", Kind: "base"}}
	for _, id := range []string{"a1", "a2", "a3", "a4"} {
		places = append(places, Place{PlaceID: id, Name: id, Kind: "poi", Category: "culture"})
	}
	places = append(places, Place{PlaceID: "b1", Name: "b1", Kind: "poi", Category: "history"})
	scores := map[string]float64{"a1": 10, "a2": 9, "a3": 8, "a4": 7, "b1": 1}
	selected := pickCandidatePlaces(places, map[string]bool{}, scores, 4, 0.5)
	ids := map[string]bool{}
	for _, place := range selected {
		ids[place.PlaceID] = true
	}
	assert.True(t, ids["b1"], "variety takes the lower-scored other category over a fourth culture stop")
	assert.False(t, ids["a4"], "the pool takes the other category instead of a fourth culture stop")
}
