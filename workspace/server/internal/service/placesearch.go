package service

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// PlaceSearchConfig bounds one search; Travel tells which places a plan can use and what a visit costs in energy.
type PlaceSearchConfig struct {
	ResultLimit      int
	QueryMaxLength   int
	EmbeddingModel   string
	EmbeddingTimeout time.Duration
	Travel           InstanceDefaults
}

// PlaceQuery looks for places in one điểm đến; Category is a category or a kind, and either it or Text may be empty.
type PlaceQuery struct {
	Destination model.Destination
	Text        string
	Category    string
}

// PlaceSearch holds the best matches. ByMeaning tells that places near in meaning were looked for as well as names,
// and Kinds counts every usable place of the điểm đến, so that a kind it lacks shows.
type PlaceSearch struct {
	Places    []FoundPlace
	ByMeaning bool
	Kinds     map[string]int
}

// FoundPlace is one place the planning tool may put in its shortlist. CostVND is nil when nobody knows the fee.
type FoundPlace struct {
	ID         string
	Name       string
	Category   string
	Kind       string
	Area       string
	Hours      string
	CostVND    *int64
	EnergyKcal int
	Minutes    int
	NameMatch  bool
	HoursFrom  model.PlaceFact
	FeeFrom    model.PlaceFact
}

func (s *placeService) Search(ctx context.Context, query PlaceQuery) (PlaceSearch, error) {
	query.Text, query.Category = strings.TrimSpace(query.Text), strings.TrimSpace(query.Category)
	if query.Text == "" && query.Category == "" {
		return PlaceSearch{}, model.InvalidFields{"q": model.RuleRequired}
	}
	if utf8.RuneCountInString(query.Text) > s.config.QueryMaxLength {
		return PlaceSearch{}, model.InvalidFields{"q": model.RuleTooLong}
	}
	if query.Destination.HotelPlaceID == "" {
		// No plan can start there, so no place is usable.
		return PlaceSearch{Places: []FoundPlace{}, Kinds: map[string]int{}}, nil
	}
	rows, err := s.places.List(ctx)
	if err != nil {
		return PlaceSearch{}, err
	}
	roads, err := s.roads.Around(ctx, []string{query.Destination.HotelPlaceID})
	if err != nil {
		return PlaceSearch{}, err
	}
	if len(roads.Legs) == 0 {
		return PlaceSearch{}, noRoadData(query.Destination.Name)
	}
	modes := slices.Collect(maps.Keys(s.config.Travel.Modes))
	found := PlaceSearch{Places: []FoundPlace{}, Kinds: map[string]int{}}
	usable := []repository.PlaceRow{}
	for _, row := range rows {
		if row.IsBase || row.DestinationID != query.Destination.ID || row.VisitMinutes <= 0 ||
			!roads.thereAndBack(query.Destination.HotelPlaceID, row.PlaceID, modes) {
			continue
		}
		found.Kinds[row.Kind]++
		if query.Category == "" || query.Category == row.Category || query.Category == row.Kind {
			usable = append(usable, row)
		}
	}
	matches := usable
	named := map[string]bool{}
	if query.Text != "" && len(usable) > 0 {
		similarities := s.similarities(ctx, query.Text, usable)
		found.ByMeaning = len(similarities) > 0
		words := strings.Fields(FoldName(query.Text))
		matches = slices.DeleteFunc(usable, func(row repository.PlaceRow) bool {
			name := strings.Fields(FoldName(row.Name))
			named[row.PlaceID] = !slices.ContainsFunc(words, func(word string) bool { return !slices.Contains(name, word) })
			_, similar := similarities[row.PlaceID]
			return !named[row.PlaceID] && !similar
		})
		slices.SortStableFunc(matches, func(a, b repository.PlaceRow) int {
			if named[a.PlaceID] != named[b.PlaceID] {
				if named[a.PlaceID] {
					return -1
				}
				return 1
			}
			return cmp.Compare(similarities[b.PlaceID], similarities[a.PlaceID])
		})
	}
	matches = matches[:min(s.config.ResultLimit, len(matches))]
	mets, err := s.places.ActivityMETs(ctx)
	if err != nil {
		return PlaceSearch{}, err
	}
	places, err := placesFromRows(matches, mets)
	if err != nil {
		return PlaceSearch{}, err
	}
	for _, place := range places {
		energy, _ := s.config.Travel.visitEnergy(place)
		result := FoundPlace{ID: place.PlaceID, Name: place.Name, Category: place.Category, Kind: place.PlaceKind,
			Area: query.Destination.Name, Hours: hoursText(place), EnergyKcal: int(math.Round(energy)),
			Minutes: place.VisitMinutes, NameMatch: named[place.PlaceID],
			HoursFrom: place.HoursFrom, FeeFrom: place.FeeFrom}
		if place.FeeState != model.PlaceFactUnknown {
			result.CostVND = &place.CostVND
		}
		found.Places = append(found.Places, result)
	}
	return found, nil
}

// similarities is empty when the embedding service is off or slow; the search then goes by name only.
func (s *placeService) similarities(ctx context.Context, text string, rows []repository.PlaceRow) map[string]float64 {
	embedding, cancel := context.WithTimeout(ctx, s.config.EmbeddingTimeout)
	defer cancel()
	vector, err := s.embedder.Embed(embedding, text)
	if err != nil {
		logger.Get(ctx).Warn().Err(err).Msg("search places by name only")
		return nil
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.PlaceID)
	}
	similarities, err := s.places.Similarities(ctx, vector, s.config.EmbeddingModel, ids)
	if err != nil {
		logger.Get(ctx).Error().Err(err).Msg("compare places with the search text")
		return nil
	}
	return similarities
}

var weekdayNames = [model.DaysPerWeek]string{"T2", "T3", "T4", "T5", "T6", "T7", "CN"}

// hoursText writes the opening hours the way a member reads them, days with the same hours together.
func hoursText(place Place) string {
	if place.HoursState == model.PlaceFactUnknown {
		return model.HoursUnknownNote
	}
	parts := []string{}
	for first := 0; first < model.DaysPerWeek; {
		last := first
		for last+1 < model.DaysPerWeek && slices.Equal(place.WeekdayWindows[last+1], place.WeekdayWindows[first]) {
			last++
		}
		days := weekdayNames[first]
		if last > first {
			days += "–" + weekdayNames[last]
		}
		spans := []string{}
		for _, window := range place.WeekdayWindows[first] {
			spans = append(spans, fmt.Sprintf("%02d:%02d–%02d:%02d", window.Open/60, window.Open%60, window.Close/60, window.Close%60))
		}
		if len(spans) == 0 {
			spans = []string{"đóng cửa"}
		}
		parts = append(parts, days+" "+strings.Join(spans, ", "))
		first = last + 1
	}
	return strings.Join(parts, "; ")
}

// FoldName writes a name without capitals, tone marks or extra spaces, so that names typed by people compare.
func FoldName(raw string) string {
	decomposed := norm.NFD.String(strings.ToLower(strings.TrimSpace(raw)))
	var normalized strings.Builder
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch r {
		case 'đ':
			normalized.WriteRune('d')
		default:
			normalized.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(normalized.String()), " ")
}
