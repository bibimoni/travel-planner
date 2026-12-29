package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// askedSuggestion is what a gợi ý asked for, without the members' own choices, which are read again.
type askedSuggestion struct {
	// Request is nil in an instance from before it was stored.
	Request       *model.PlanRequest `json:"asked"`
	StartDate     string             `json:"start_date"`
	DestinationID string             `json:"destination_id"`
	Conditions    *ConditionSet      `json:"conditions"`
	Declared      DeclaredValues     `json:"declared"`
}

func (a askedSuggestion) params(tripID string) (*SuggestParams, error) {
	startDate, err := time.Parse(time.DateOnly, a.StartDate)
	if err != nil {
		return nil, fmt.Errorf("read plan start date: %w", err)
	}
	return &SuggestParams{TripID: tripID, Request: *a.Request, StartDate: startDate, Inferred: a.Conditions, Declared: a.Declared,
		HotelPlaceID: a.Request.HotelPlaceID, DestinationID: a.DestinationID}, nil
}

// askedFor reads what the latest gợi ý for the whole chuyến đi asked for: from its khung, or from its instance.
func askedFor(tripID string, latest repository.LatestSuggestion) (*SuggestParams, error) {
	if latest.Outline != nil {
		var asked askedSuggestion
		if err := json.Unmarshal(latest.Outline.Asked.Suggestion, &asked); err != nil {
			return nil, fmt.Errorf("read what the khung was planned with: %w", err)
		}
		params, err := asked.params(tripID)
		if err != nil {
			return nil, err
		}
		// Every stay is planned again, also one that failed before.
		outline := latest.Outline.Clone()
		outline.Asked = nil
		for index := range outline.Stays {
			outline.Stays[index].Failed = ""
		}
		params.Part, params.StartDate, params.Request.Days = WholeOutline(outline), outline.StartDate, outline.DayCount()
		return params, nil
	}
	var stored struct {
		Provenance askedSuggestion `json:"provenance"`
	}
	if err := json.Unmarshal(latest.Instance, &stored); err != nil {
		return nil, fmt.Errorf("read plan instance: %w", err)
	}
	if stored.Provenance.Request == nil {
		var instance solverInstance
		if err := json.Unmarshal(latest.Instance, &instance); err != nil {
			return nil, fmt.Errorf("read plan instance: %w", err)
		}
		known, err := decodeInstance(latest.Instance)
		if err != nil {
			return nil, err
		}
		stored.Provenance.Request = &model.PlanRequest{Days: instance.Config.Days, PlanCount: instance.Config.KAlternatives, BudgetVND: known.BudgetVND}
	}
	return stored.Provenance.params(tripID)
}
