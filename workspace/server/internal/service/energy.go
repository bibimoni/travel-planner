package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// energyTolerance is the one the solver allows on a sum of energy.
const energyTolerance = 1e-9

// DayEnergy is what the days of one lịch trình are judged with: the places with the energy of a visit, the Compendium
// table and the limit of each member.
type DayEnergy struct {
	Places []Place
	METs   map[string]float64
	Limits []float64
}

// DayEnergy takes each member's limit from their pace, or the one the plan was solved with when its instance is kept.
//
// shortcut: a lịch trình joined from several stays keeps no instance, so what the AI noted about a member's condition
// does not lower their limit here; store the limits with the lịch trình when that must count.
func (s *planService) DayEnergy(ctx context.Context, plan model.Plan) (DayEnergy, error) {
	members, err := s.preferences.ForTrip(ctx, plan.TripID)
	if err != nil {
		return DayEnergy{}, err
	}
	rows, err := s.places.List(ctx)
	if err != nil {
		return DayEnergy{}, err
	}
	mets, err := s.places.ActivityMETs(ctx)
	if err != nil {
		return DayEnergy{}, err
	}
	places, err := placesFromRows(rows, mets)
	if err != nil {
		return DayEnergy{}, err
	}
	snapshot, err := s.plans.SolvedInstance(ctx, plan.ID)
	if err != nil {
		return DayEnergy{}, err
	}
	var solved struct {
		Party solverParty `json:"party"`
	}
	if snapshot != nil {
		if err := json.Unmarshal(snapshot, &solved); err != nil {
			return DayEnergy{}, fmt.Errorf("decode the limits of plan %s: %w", plan.ID, err)
		}
	}
	energy := DayEnergy{Places: places, METs: mets}
	for _, member := range asPlanMembers(members) {
		limit, kept := solved.Party.FatigueLimit[member.UserID]
		if !kept {
			limit = s.config.Defaults.fatigueLimit(member.Pace)
		}
		energy.Limits = append(energy.Limits, limit)
	}
	return energy, nil
}

// fatiguePerMinute is the kcal a minute of one way of travelling costs, from its Compendium activity.
func (d InstanceDefaults) fatiguePerMinute(mode string, mets map[string]float64) (kcal float64, code string, ok bool) {
	code = d.ModeActivityCodes[d.roadMode(mode)]
	met, ok := mets[code]
	return (met - 1) * model.BodyMassKG / minutesPerHour, code, ok && met > 0
}

// overLimit counts the members who pass their limit at some step of a day, replayed in visiting order as F7 of the
// worker's checker does: each chặng, each visit (a meal gives energy back) and the way back.
func (d InstanceDefaults) overLimit(day model.PlanDay, energy DayEnergy) (over int) {
	var spent, most float64
	add := func(kcal float64) {
		spent += kcal
		most = max(most, spent)
	}
	travel := func(leg *model.TravelLeg) {
		if leg != nil {
			perMinute, _, _ := d.fatiguePerMinute(leg.Mode, energy.METs)
			add(perMinute * leg.Minutes)
		}
	}
	ways := tripWays{places: energy.Places}
	for _, stop := range day.Items {
		travel(stop.Travel)
		place, _ := ways.place(stop.PlaceID)
		kcal, _ := d.visitEnergy(place)
		add(kcal)
	}
	travel(day.Return)
	for _, limit := range energy.Limits {
		if most > limit+energyTolerance {
			over++
		}
	}
	return over
}
