package service

import (
	"context"
	"encoding/json"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// Solver job contract with the Rust worker (workspace/worker/README.md is the source
// of truth; workspace/worker/src/contract.rs is the Rust twin of these types).

// SolverJob is one Redis list entry: the solver instance Gin built, plus the plan row
// it will fill. Entry JSON: {"job": {...}, "attempts": 0}.
type SolverJob struct {
	PlanID      string          `json:"plan_id"`
	TripID      string          `json:"trip_id"`
	Instance    json.RawMessage `json:"instance"` // spip-instance/1
	Traceparent string          `json:"traceparent,omitempty"`
}

type SolverJobEntry struct {
	Job      SolverJob `json:"job"`
	Attempts int       `json:"attempts"`
}

type SolverStatus string

const (
	// SolverFeasible: every plan in the output passed the solver's evaluator.
	SolverFeasible SolverStatus = "feasible"
	// SolverNoFeasiblePlan: the solver proved no plan can exist; Reason says what to relax.
	SolverNoFeasiblePlan SolverStatus = "no_feasible_plan"
	// SolverNotFoundInTime: the solver did not find a plan in time; not a proof of impossibility.
	SolverNotFoundInTime SolverStatus = "not_found_in_time"
	// SolverError: the worker/checker produced no acceptable output; answer an error at once.
	SolverError SolverStatus = "error"
)

// SolveOutput is one entry of the worker's result list; Gin collects it and fills the
// plan row from it.
type SolveOutput struct {
	Schema             string                 `json:"schema"`
	PlanID             string                 `json:"plan_id"`
	Status             SolverStatus           `json:"status"`
	Reason             *string                `json:"reason"`
	Constraint         *string                `json:"constraint,omitempty"`
	Detail             *string                `json:"detail,omitempty"`
	Relax              []model.PlanRelaxation `json:"relax,omitempty"`
	Plans              []SolvedPlan           `json:"plans"`
	Requested          int                    `json:"requested"`
	Found              int                    `json:"found"`
	DiversitySatisfied bool                   `json:"diversity_satisfied"`
	Metadata           SolverRunMetadata      `json:"metadata"`
}

type SolvedPlan struct {
	Days      []SolvedDay     `json:"days"`
	Objective SolvedObjective `json:"objective"`
}

type SolvedDay struct {
	Day       uint32        `json:"day"`
	StartBase string        `json:"start_base"`
	EndBase   string        `json:"end_base"`
	Visits    []SolvedVisit `json:"visits"`
	// ReturnTravel is the chặng from the last visit back to EndBase.
	ReturnTravel SolvedLeg `json:"return_travel"`
}

// SolvedLeg is one chặng of the plan, with the minutes at the hour it leaves.
type SolvedLeg struct {
	Mode    string  `json:"mode"`
	Minutes float64 `json:"minutes"`
	KM      float64 `json:"km"`
	// Long marks a walk above the usual limit, taken because the budget does not pay a ride.
	Long bool `json:"long,omitempty"`
}

// SolvedVisit carries absolute minutes of the instance epoch (arrive/start/depart) and
// `offset`, minutes after the day's own start, which is what a timestamp on the trip's
// dates needs.
type SolvedVisit struct {
	PlaceID string  `json:"place_id"`
	Offset  float64 `json:"offset"`
	Arrive  float64 `json:"arrive"`
	Start   float64 `json:"start"`
	Depart  float64 `json:"depart"`
	// Travel is the chặng that ends at this visit.
	Travel SolvedLeg `json:"travel"`
}

type SolvedObjective struct {
	L1            float64 `json:"L1"`
	L2            float64 `json:"L2"`
	Mu            float64 `json:"mu"`
	Nu            float64 `json:"nu"`
	Money         float64 `json:"money"`
	TravelMinutes float64 `json:"travel_minutes"`
	MoneyUnitVND  uint64  `json:"money_unit_vnd"`
}

type SolverRunMetadata struct {
	Method    string  `json:"method"`
	Seed      uint64  `json:"seed"`
	WallTimeS float64 `json:"wall_time_s"`
}

// SolveQueue is the worker's side of the queue as Gin sees it.
type SolveQueue interface {
	// Enqueue posts a job for the Rust worker.
	Enqueue(ctx context.Context, job SolverJob) error
}
